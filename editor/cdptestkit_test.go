//go:build cdp

package editor

// cdptestkit_test.go is the chromedp counterpart of e2e/testkit.ts: the
// helpers every *_cdp_test.go file shares (launchEditorCDP,
// docState/field, checkCDP/reportCDP for #doc-state assertions,
// clearDocCDP/pickFontCDP/refocusCDP/resetScrollCDP for common
// interaction patterns, pressKey for keyboard shortcuts) -- a
// from-scratch Go port of the Playwright-driven e2e/*.ts suite this
// package's own *_e2e_test.go files already run via bun, at the
// user's own request to try chromedp (a pure-Go CDP client, no
// Node/bun/Playwright runtime dependency) as an alternative -- NOT a
// replacement: e2e/*.ts and the Go tests that drive them stay exactly
// as they are; every *_cdp_test.go file here is purely additive,
// covering the same scenarios a second, independent way.
//
// The one semantic difference worth calling out, since it's the thing
// most likely to make a straight port flaky if missed: Playwright's
// locator-based actions (page.click, page.fill, ...) auto-wait for an
// element to be visible/stable/actionable before acting, retrying
// under the hood; chromedp's query actions (chromedp.Click,
// chromedp.SendKeys, ...) wait for the node to exist and be visible
// (NodeVisible is every QueryAction's own default) but do NOT retry
// the way Playwright's actionability checks do -- an element that's
// visible but still mid-transition (a CSS transition, a panel still
// animating open) can be clicked "successfully" by chromedp before
// Playwright would have considered it stable. Where that distinction
// actually matters (a panel-open animation, a debounced hover-close
// timer), an explicit chromedp.Sleep/WaitVisible bridges the gap; see
// each ported test's own comments for where that was needed.
import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// chromiumProbeOnce/chromiumExePathCDP/chromiumSkipReasonCDP cache
// requireChromiumCDP's own availability check across every call in
// this test binary run, the same one-time-probe shape
// playwrightProbeOnce (editor_test.go) already uses for the Playwright
// suite -- chromedp needs only the browser binary itself, no bun/npm
// module to also check for.
var (
	chromiumProbeOnceCDP  sync.Once
	chromiumExePathCDP    string
	chromiumSkipReasonCDP string
)

// requireChromiumCDP skips the calling test when no chromium
// executable is available, mirroring requirePlaywright's own
// PLAYWRIGHT_CHROMIUM env var / /opt/pw-browsers/chromium fallback so
// both suites find the exact same pre-installed browser in this
// environment.
func requireChromiumCDP(t *testing.T) string {
	t.Helper()
	chromiumProbeOnceCDP.Do(func() {
		chromiumExePathCDP = os.Getenv("PLAYWRIGHT_CHROMIUM")
		if chromiumExePathCDP == "" {
			chromiumExePathCDP = "/opt/pw-browsers/chromium"
		}
		if _, err := os.Stat(chromiumExePathCDP); err != nil {
			chromiumSkipReasonCDP = fmt.Sprintf("no chromium executable at %s: %v", chromiumExePathCDP, err)
		}
	})
	if chromiumSkipReasonCDP != "" {
		t.Skip(chromiumSkipReasonCDP)
	}
	return chromiumExePathCDP
}

// cdpEditor is this file's counterpart to testkit.ts's LaunchedEditor:
// everything a launchEditorCDP caller needs to drive the page and
// check for console/page errors afterward.
type cdpEditor struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu                sync.Mutex
	errors            []string
	logs              []string // every console message, any type -- see addLog
	requests          []string // every network request URL since navigation began -- see addRequest
	dialogAccept      bool     // defaults to true (see launchEditorCDP)
	dialogPromptText  string
	dialogResponder   func(message string) (accept bool, promptText string) // see setDialogResponder
	lastDialog        string
	lastDialogDefault string // DefaultPrompt of the most recent dialog -- Playwright's own d.defaultValue()

	downloads     chan cdpDownload  // non-nil once enableDownloadsCDP has been called
	downloadNames map[string]string // guid -> suggestedFilename, until EventDownloadProgress completes it
}

// cdpDownload is one completed download -- the chromedp counterpart of
// Playwright's own Download object (suggestedFilename()/path()).
type cdpDownload struct {
	SuggestedFilename string
	Path              string
}

// addError records a console/page error, safe for concurrent use
// since chromedp's own event listener callback runs on a separate
// goroutine from the test's main flow.
func (e *cdpEditor) addError(s string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.errors = append(e.errors, s)
}

// addLog records one console message of *any* type (log/info/warn/
// error/...), the counterpart of Playwright's own unfiltered
// page.on('console', ...) listener -- unlike addError/snapshotErrors,
// which only ever see type "error" (report's own filtering job).
// Scripts that need to inspect ordinary console.log output directly
// (verify_debuglog.ts's own ?debug=1 [doc-state] lines) read this via
// snapshotLogs instead.
func (e *cdpEditor) addLog(s string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.logs = append(e.logs, s)
}

// snapshotLogs returns a copy of every console message recorded so
// far, in arrival order.
func (e *cdpEditor) snapshotLogs() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.logs...)
}

// addRequest records one network request's own URL, safe for
// concurrent use like addError/addLog above.
func (e *cdpEditor) addRequest(url string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.requests = append(e.requests, url)
}

// snapshotRequests returns a copy of every network request URL seen
// since navigation began, in arrival order -- the chromedp
// counterpart of Playwright's own page.on('request', ...) listener,
// which (unlike testkit.ts's own launchEditor) has to be attached
// before navigation to catch every request, including whatever fires
// during the very first page load. Unlike routeFuncCDP's own request
// visibility (Fetch domain, scoped to one URL pattern, and only ever
// sees requests a test explicitly chose to intercept), this captures
// *every* request unconditionally via the Network domain, enabled
// unconditionally in launchEditorCDP -- cheap enough to always run,
// and exactly what a test proving a request never fires at all (no
// third-party font CDN call, say) needs.
func (e *cdpEditor) snapshotRequests() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.requests...)
}

// countRequestsCDP counts how many network requests seen so far
// (snapshotRequests) contain substr -- for tests proving something
// was fetched exactly once (or never re-fetched), where routeFuncCDP's
// own Fetch-domain interception would work too but is the wrong tool:
// interception requires a live paused-request handshake per match,
// and enabling it late (mid-test, right before the action that
// triggers the request) leaves a real, sometimes-losing race against
// that very next request -- confirmed by exactly this flaking 2 of 5
// runs in TestSpellCheckEndToEndCDP before switching to this. Network
// domain observation (snapshotRequests' own doc comment) carries none
// of that risk: it's enabled unconditionally at launch, well before
// any test-specific action.
func countRequestsCDP(ed *cdpEditor, substr string) int {
	n := 0
	for _, u := range ed.snapshotRequests() {
		if strings.Contains(u, substr) {
			n++
		}
	}
	return n
}

// setNextDialog controls how the *next* native
// confirm()/alert()/prompt() dialog is handled -- the chromedp
// counterpart of Playwright's own one-shot page.once('dialog', d =>
// d.accept(promptText) / d.dismiss()). Stays in effect for every
// subsequent dialog too until changed again (there's no real
// "one-shot" concept here, just whatever the most recent call set),
// which is fine for this suite's own scripts: each one sets exactly
// the behavior it wants immediately before triggering the action that
// shows a dialog, the same way a fresh page.once call would.
// promptText is ignored for a plain confirm()/alert() (only a real
// prompt() dialog reads it); pass "" when not signing/naming
// something.
func (e *cdpEditor) setNextDialog(accept bool, promptText string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dialogAccept = accept
	e.dialogPromptText = promptText
	e.dialogResponder = nil
}

// setDialogResponder installs fn as every subsequent dialog's own
// answer source, called with that dialog's own message -- for a
// sequence of *different* native prompt() calls in a row (Custom page
// size's own width-then-height prompts, viewport.go's own
// promptText("Custom page width (inches)", ...) chaining straight into
// a second promptText("Custom page height (inches)", ...) the instant
// the first's synchronous window.prompt() call returns, no event-loop
// tick in between for a test to call setNextDialog again between them)
// where setNextDialog's own single fixed answer can't tell the two
// apart. Pass nil to go back to setNextDialog's own fixed-answer
// behavior.
func (e *cdpEditor) setDialogResponder(fn func(message string) (accept bool, promptText string)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dialogResponder = fn
}

// lastDialogMessage returns the message text of the most recent
// native dialog this editor has seen, "" if none yet.
func (e *cdpEditor) lastDialogMessage() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lastDialog
}

// lastDialogDefaultValue returns the DefaultPrompt of the most recent
// native prompt() dialog this editor has seen, "" if none yet or the
// most recent dialog wasn't a prompt() -- the chromedp counterpart of
// Playwright's own d.defaultValue().
func (e *cdpEditor) lastDialogDefaultValue() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lastDialogDefault
}

// snapshotErrors returns a copy of every error recorded so far.
func (e *cdpEditor) snapshotErrors() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.errors...)
}

// newCdpEditorCDP allocates a fresh headless Chromium instance and
// wires up its console/network/dialog/download listeners, but does
// NOT navigate anywhere yet -- split out of launchEditorCDP so a
// caller that needs to set up request routing (routeCDP/routeFuncCDP)
// or an init script (chromedp.Run with
// page.AddScriptToEvaluateOnNewDocument, the counterpart of
// Playwright's page.addInitScript) before the first navigation can do
// so, exactly like verify_signingate.ts's own second scenario needs:
// AppConfig.StorageRemoteURL has to be sitting in localStorage before
// main.gox's Main() ever runs, well before any post-navigation test
// code could get a word in. Most callers don't need this and should
// keep using launchEditorCDP, which calls this and then navigates.
func newCdpEditorCDP(t *testing.T) *cdpEditor {
	t.Helper()
	chromiumPath := requireChromiumCDP(t)

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(),
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.ExecPath(chromiumPath),
			chromedp.Flag("no-sandbox", true),
			// Matches testkit.ts's own
			// --use-fake-device-for-media-stream/--use-fake-ui-for-media-stream:
			// no real microphone/camera exists in this headless sandbox,
			// and nothing here prompts for one regardless.
			chromedp.Flag("use-fake-device-for-media-stream", true),
			chromedp.Flag("use-fake-ui-for-media-stream", true),
			chromedp.WindowSize(1280, 900),
		)...,
	)
	ctx, cancel := chromedp.NewContext(allocCtx)

	ed := &cdpEditor{ctx: ctx, dialogAccept: true}
	ed.cancel = func() {
		cancel()
		allocCancel()
	}
	t.Cleanup(ed.cancel)

	chromedp.ListenTarget(ctx, func(ev any) {
		switch e := ev.(type) {
		case *network.EventRequestWillBeSent:
			ed.addRequest(e.Request.URL)
		case *runtime.EventConsoleAPICalled:
			var parts []string
			for _, a := range e.Args {
				parts = append(parts, string(a.Value))
			}
			msg := strings.Join(parts, " ")
			ed.addLog(msg)
			if e.Type == "error" {
				ed.addError(msg)
			}
		case *runtime.EventExceptionThrown:
			if e.ExceptionDetails != nil {
				ed.addError(e.ExceptionDetails.Error())
			}
		case *page.EventJavascriptDialogOpening:
			ed.mu.Lock()
			ed.lastDialog = e.Message
			ed.lastDialogDefault = e.DefaultPrompt
			accept, promptText := ed.dialogAccept, ed.dialogPromptText
			responder := ed.dialogResponder
			ed.mu.Unlock()
			if responder != nil {
				accept, promptText = responder(e.Message)
			}
			go func() {
				handle := page.HandleJavaScriptDialog(accept)
				if promptText != "" {
					handle = handle.WithPromptText(promptText)
				}
				if err := chromedp.Run(ctx, handle); err != nil {
					ed.addError(fmt.Sprintf("handling dialog: %v", err))
				}
			}()
		case *browser.EventDownloadWillBegin:
			ed.mu.Lock()
			if ed.downloadNames != nil {
				ed.downloadNames[e.GUID] = e.SuggestedFilename
			}
			ed.mu.Unlock()
		case *browser.EventDownloadProgress:
			if e.State != browser.DownloadProgressStateCompleted {
				return
			}
			ed.mu.Lock()
			name := ed.downloadNames[e.GUID]
			delete(ed.downloadNames, e.GUID)
			ch := ed.downloads
			ed.mu.Unlock()
			if ch != nil {
				ch <- cdpDownload{SuggestedFilename: name, Path: e.FilePath}
			}
		}
	})

	if err := chromedp.Run(ctx, runtime.Enable(), page.Enable(), network.Enable(), chromedp.EmulateViewport(1280, 900)); err != nil {
		t.Fatalf("newCdpEditorCDP: enabling CDP domains: %v", err)
	}

	return ed
}

// launchEditorCDP opens a fresh headless Chromium instance (via
// chromedp) and navigates to index.html (plus an optional query-string
// suffix, e.g. "?fonts=http://..."), the direct counterpart of
// testkit.ts's launchEditor. Registers t.Cleanup to close the browser,
// so callers don't need their own defer/Close bookkeeping.
func launchEditorCDP(t *testing.T, port, querySuffix string) *cdpEditor {
	t.Helper()
	ed := newCdpEditorCDP(t)

	url := fmt.Sprintf("http://localhost:%s/index.html%s", port, querySuffix)
	if err := chromedp.Run(ed.ctx,
		chromedp.Navigate(url),
		// chromedp.Navigate already waits for the page's own load event
		// (the rough equivalent of Playwright's default waitUntil:
		// 'load'); this extra sleep is testkit.ts's own belt-and-
		// suspenders 800ms wait for main.gox's post-load boot work
		// (loadFonts' background fetch, initial redraw, etc.) to settle,
		// kept here for the same reason.
		chromedp.Sleep(800*time.Millisecond),
	); err != nil {
		t.Fatalf("launchEditorCDP: navigating to %s: %v", url, err)
	}

	return ed
}

// routeResponseCDP is one fulfillment routeFuncCDP's own handler
// returns: the counterpart of Playwright's route.fulfill({status,
// contentType, body}).
type routeResponseCDP struct {
	Status      int64
	ContentType string
	Body        string
}

// routeFuncCDP intercepts every request matching urlPattern (Fetch
// domain wildcard syntax: '*' zero-or-more, '?' exactly one) and calls
// handler with the request's own method and URL for each one --
// handler returns (response, true) to fulfill it, or (_, false) to let
// it continue to the real network untouched (the counterpart of
// Playwright's own route.fallback()/route.continue()). The returned
// counter's own Load() reports how many requests matched the pattern
// so far, fulfilled or not. handler may be called many times and must
// be safe for concurrent use if the test itself mutates state it
// reads (verify_saveerror.ts's own retry-until-recovery scenario does
// exactly this).
//
// Fulfillment happens from within chromedp's own event-listener
// goroutine (chromedp.Run against the same long-lived ed.ctx every
// other action in this harness already uses -- unlike a bare cdproto
// params struct's own .Do(ctx), which needs an executor chromedp.Run
// itself attaches, ed.ctx already carries one for its own whole
// lifetime, so calling chromedp.Run(ed.ctx, ...) from any goroutine
// works, not just the test's own).
//
// Only one routeFuncCDP/routeCDP call per test is supported today:
// Fetch.enable's own "patterns" list is replaced, not merged, on each
// call, so a second one would silently stop intercepting the first
// pattern. None of the scripts ported so far need more than one active
// route at once; revisit (a shared per-editor pattern/handler
// registry) if one does.
func routeFuncCDP(t *testing.T, ed *cdpEditor, urlPattern string, handler func(method, url, postData string) (routeResponseCDP, bool)) *atomic.Int32 {
	t.Helper()
	var calls atomic.Int32
	if err := chromedp.Run(ed.ctx, fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: urlPattern}})); err != nil {
		t.Fatalf("routeFuncCDP(%q): enabling Fetch domain: %v", urlPattern, err)
	}
	chromedp.ListenTarget(ed.ctx, func(ev any) {
		e, ok := ev.(*fetch.EventRequestPaused)
		if !ok {
			return
		}
		if e.Request.Method == "OPTIONS" {
			// A cross-origin request using a method other than GET/HEAD/
			// POST (a mocked PUT, say) is never "simple" under the CORS
			// spec -- the real browser always sends a preflight OPTIONS
			// request first, and won't attempt the real request at all
			// until that preflight itself succeeds with permissive
			// enough Access-Control-Allow-* headers. Against a fake
			// domain (fakedocstore.test and friends) there's nothing to
			// answer it, so it has to be answered here, transparently,
			// before handler ever sees the real request -- found by a
			// PUT-mocking test's own retry-after-recovery step never
			// firing a second time: chromedp.Nodes/Evaluate showed
			// exactly one intercepted request, an OPTIONS, and the real
			// PUT never even reached this listener at all. Not counted
			// toward calls or passed to handler: this is CORS plumbing,
			// not a request any caller here actually wants to see or
			// count.
			preflight := fetch.FulfillRequest(e.RequestID, 200).WithResponseHeaders([]*fetch.HeaderEntry{
				{Name: "Access-Control-Allow-Origin", Value: "*"},
				{Name: "Access-Control-Allow-Methods", Value: "GET, POST, PUT, DELETE, PATCH, OPTIONS"},
				{Name: "Access-Control-Allow-Headers", Value: "*"},
			})
			go func() {
				if err := chromedp.Run(ed.ctx, preflight); err != nil {
					ed.addError(fmt.Sprintf("routeFuncCDP(%q): answering CORS preflight: %v", urlPattern, err))
				}
			}()
			return
		}
		calls.Add(1)
		go func() {
			var postData string
			for _, entry := range e.Request.PostDataEntries {
				raw, err := base64.StdEncoding.DecodeString(entry.Bytes)
				if err != nil {
					continue
				}
				postData += string(raw)
			}
			resp, fulfill := handler(e.Request.Method, e.Request.URL, postData)
			if !fulfill {
				if err := chromedp.Run(ed.ctx, fetch.ContinueRequest(e.RequestID)); err != nil {
					ed.addError(fmt.Sprintf("routeFuncCDP(%q): continuing request: %v", urlPattern, err))
				}
				return
			}
			action := fetch.FulfillRequest(e.RequestID, resp.Status).
				WithResponseHeaders([]*fetch.HeaderEntry{
					{Name: "Content-Type", Value: resp.ContentType},
					// Every mocked endpoint in this suite is a fake
					// cross-origin domain (fakevoiceserver.test and
					// friends) by design -- without this, the browser's
					// own CORS check blocks the page's fetch() from ever
					// seeing the response ("TypeError: Failed to fetch",
					// even though Fetch-domain interception itself
					// succeeded, confirmed by the same request still
					// incrementing this route's own call counter). The
					// original Playwright script this mirrors doesn't
					// need this: page.route operates below the browser's
					// CORS enforcement layer, chromedp's raw CDP Fetch
					// domain interception does not.
					{Name: "Access-Control-Allow-Origin", Value: "*"},
				}).
				WithBody(base64.StdEncoding.EncodeToString([]byte(resp.Body)))
			if err := chromedp.Run(ed.ctx, action); err != nil {
				ed.addError(fmt.Sprintf("routeFuncCDP(%q): fulfilling request: %v", urlPattern, err))
			}
		}()
	})
	return &calls
}

// routeCDP is routeFuncCDP's fixed-response convenience wrapper --
// every request matching urlPattern gets the exact same
// status/contentType/body, the chromedp counterpart of Playwright's
// page.route(pattern, route => route.fulfill(...)).
func routeCDP(t *testing.T, ed *cdpEditor, urlPattern string, status int64, contentType, body string) *atomic.Int32 {
	t.Helper()
	return routeFuncCDP(t, ed, urlPattern, func(string, string, string) (routeResponseCDP, bool) {
		return routeResponseCDP{Status: status, ContentType: contentType, Body: body}, true
	})
}

// abortRouteCDP fails every request matching urlPattern outright (the
// counterpart of Playwright's route.abort('connectionrefused')) --
// unlike routeFuncCDP/routeCDP, which always fulfill or continue, this
// is for verify_identity.ts's own "configured but unreachable server"
// scenario, where the point is a real connection failure, not a slow
// or error-status response. Same one-active-route-per-test limitation
// as routeFuncCDP (Fetch.enable's own patterns list is replaced, not
// merged, on each call).
func abortRouteCDP(t *testing.T, ed *cdpEditor, urlPattern string) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: urlPattern}})); err != nil {
		t.Fatalf("abortRouteCDP(%q): enabling Fetch domain: %v", urlPattern, err)
	}
	chromedp.ListenTarget(ed.ctx, func(ev any) {
		e, ok := ev.(*fetch.EventRequestPaused)
		if !ok {
			return
		}
		go func() {
			if err := chromedp.Run(ed.ctx, fetch.FailRequest(e.RequestID, network.ErrorReasonConnectionRefused)); err != nil {
				ed.addError(fmt.Sprintf("abortRouteCDP(%q): failing request: %v", urlPattern, err))
			}
		}()
	})
}

// enableDownloadsCDP arms real-file download capture for ed: every
// completed download afterward lands on awaitDownloadCDP's own
// channel, with the actual bytes readable from disk at the returned
// directory. The chromedp counterpart of Playwright's own automatic
// download-event support (nothing needs arming there); chromedp needs
// explicit opt-in (browser.SetDownloadBehavior) since most tests never
// trigger a download at all.
func enableDownloadsCDP(t *testing.T, ed *cdpEditor) string {
	t.Helper()
	dir := t.TempDir()
	ed.mu.Lock()
	ed.downloads = make(chan cdpDownload, 4)
	ed.downloadNames = map[string]string{}
	ed.mu.Unlock()
	behavior := browser.SetDownloadBehavior(browser.SetDownloadBehaviorBehaviorAllow).
		WithDownloadPath(dir).
		WithEventsEnabled(true)
	if err := chromedp.Run(ed.ctx, behavior); err != nil {
		t.Fatalf("enableDownloadsCDP: %v", err)
	}
	return dir
}

// awaitDownloadCDP blocks until the next download ed has seen since
// enableDownloadsCDP completes, or timeout elapses -- the chromedp
// counterpart of Playwright's own await page.waitForEvent('download').
// Call enableDownloadsCDP before triggering the action that starts the
// download (a click, say), then call this after -- the channel is
// already buffered and listening from enableDownloadsCDP's own call,
// so the ordering relative to the triggering click doesn't matter the
// way a bare one-shot Promise-based listener's setup order would in
// Playwright.
func awaitDownloadCDP(t *testing.T, ed *cdpEditor, timeout time.Duration) cdpDownload {
	t.Helper()
	select {
	case d := <-ed.downloads:
		return d
	case <-time.After(timeout):
		t.Fatalf("awaitDownloadCDP: no download completed within %s", timeout)
		return cdpDownload{}
	}
}

// newFileServerCDP starts an httptest.Server rooted at dir (typically
// "."), returning it and its own bare port string -- the chromedp
// suite's exact counterpart of editor_test.go's own inline
// httptest.NewServer(http.FileServer(http.Dir("."))) setup, pulled out
// here since every *_cdp_test.go file needs it.
func newFileServerCDP(t *testing.T, dir string) string {
	t.Helper()
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv.URL[strings.LastIndex(srv.URL, ":")+1:]
}

// textContentCDP reads sel's own textContent (chromedp.TextContent,
// not chromedp.Text -- see docStateCDP's own doc comment for why),
// the chromedp counterpart of Playwright's
// page.locator(sel).textContent().
func textContentCDP(t *testing.T, ed *cdpEditor, sel string) string {
	t.Helper()
	var s string
	if err := chromedp.Run(ed.ctx, chromedp.TextContent(sel, &s)); err != nil {
		t.Fatalf("textContentCDP(%q): %v", sel, err)
	}
	return s
}

// awaitPromise is an EvaluateOption that tells chromedp to wait for an
// async expression's own Promise to resolve before returning --
// chromedp.Evaluate doesn't do this by default (unlike Playwright's
// own page.evaluate, which always awaits an async function), so any
// ported script whose original .ts used an async page.evaluate needs
// this passed explicitly.
func awaitPromise(p *runtime.EvaluateParams) *runtime.EvaluateParams {
	return p.WithAwaitPromise(true)
}

// isVisibleCDP reports whether sel matches an element that's actually
// visible (present, laid out, and not hidden via display:none on
// itself or an ancestor) -- the chromedp counterpart of Playwright's
// page.isVisible(sel).
//
// Deliberately NOT el.offsetParent !== null (an earlier version of
// this function used exactly that, and its own doc comment even
// predicted the failure mode below without catching it): offsetParent
// is null not only for a display:none element, but *also* for any
// position:fixed element regardless of visibility -- and every modal
// panel in this app (#specialchar-panel, #signin-gate, ...) is
// position:fixed (style.css's own .style-editor/.signin-gate rules).
// Found for real when TestSpecialCharPickerFontBrowseEndToEndCDP's own
// "the panel opened" check failed despite the panel's own class list
// and computed display both confirming it genuinely had. The one
// earlier caller of this function (checking that #signin-gate, itself
// also position:fixed, stayed *hidden*) happened to pass either way,
// since a display:none position:fixed element reads as invisible under
// both definitions -- only the "should be visible" direction actually
// exposed the bug. getClientRects().length is the standard, position-
// scheme-agnostic visibility proxy (empty for display:none anywhere in
// the ancestor chain, non-empty for anything actually laid out,
// regardless of its own position value) -- the same base check
// widely-used visibility helpers (jQuery's :visible, Testing
// Library's isVisible) build on.
func isVisibleCDP(t *testing.T, ed *cdpEditor, sel string) bool {
	t.Helper()
	var visible bool
	js := fmt.Sprintf(`(() => { const el = document.querySelector(%q); return el !== null && el.getClientRects().length > 0; })()`, sel)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &visible)); err != nil {
		t.Fatalf("isVisibleCDP(%q): %v", sel, err)
	}
	return visible
}

// hasClassCDP reports whether the element with id id has class cls in
// its own classList -- the chromedp counterpart of the
// classList(id).split(/\s+/).includes(cls) pattern several verify_*.ts
// scripts use (most often for "hidden" or "active").
func hasClassCDP(t *testing.T, ed *cdpEditor, id, cls string) bool {
	t.Helper()
	var has bool
	js := fmt.Sprintf(`document.getElementById(%q).classList.contains(%q)`, id, cls)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &has)); err != nil {
		t.Fatalf("hasClassCDP(%q, %q): %v", id, cls, err)
	}
	return has
}

// isDisabledCDP reports whether the element with id id has its own
// disabled property set -- the chromedp counterpart of Playwright's
// page.locator(...).isDisabled().
func isDisabledCDP(t *testing.T, ed *cdpEditor, id string) bool {
	t.Helper()
	var disabled bool
	js := fmt.Sprintf(`!!document.getElementById(%q).disabled`, id)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &disabled)); err != nil {
		t.Fatalf("isDisabledCDP(%q): %v", id, err)
	}
	return disabled
}

// countCDP reports how many elements sel (a plain CSS selector) currently
// matches -- the chromedp counterpart of Playwright's
// page.locator(sel).count().
func countCDP(t *testing.T, ed *cdpEditor, sel string) int {
	t.Helper()
	var n int
	js := fmt.Sprintf(`document.querySelectorAll(%q).length`, sel)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &n)); err != nil {
		t.Fatalf("countCDP(%q): %v", sel, err)
	}
	return n
}

// allTextContentsCDP returns the textContent of every element sel (a
// plain CSS selector) currently matches, in document order -- the
// chromedp counterpart of Playwright's
// page.locator(sel).allTextContents().
func allTextContentsCDP(t *testing.T, ed *cdpEditor, sel string) []string {
	t.Helper()
	var out []string
	js := fmt.Sprintf(`Array.from(document.querySelectorAll(%q)).map(el => el.textContent)`, sel)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &out)); err != nil {
		t.Fatalf("allTextContentsCDP(%q): %v", sel, err)
	}
	return out
}

// nthCDP builds a CSS :nth-child-free "nth match" selector by simply
// indexing sel's own matches via a small JS wrapper -- chromedp has no
// direct counterpart to Playwright's own locator.nth(n), and CSS alone
// can't express "the nth element matching this arbitrary selector"
// (:nth-child counts *all* siblings, not just ones matching sel) --
// nthTextContentCDP/nthAttrCDP below use this to read one specific
// match's own textContent/attribute directly via document.querySelectorAll(sel)[n].
func nthTextContentCDP(t *testing.T, ed *cdpEditor, sel string, n int) string {
	t.Helper()
	var v string
	js := fmt.Sprintf(`document.querySelectorAll(%q)[%d].textContent`, sel, n)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &v)); err != nil {
		t.Fatalf("nthTextContentCDP(%q, %d): %v", sel, n, err)
	}
	return v
}

func nthAttrCDP(t *testing.T, ed *cdpEditor, sel string, n int, name string) string {
	t.Helper()
	var v string
	js := fmt.Sprintf(`document.querySelectorAll(%q)[%d].getAttribute(%q) || ""`, sel, n, name)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &v)); err != nil {
		t.Fatalf("nthAttrCDP(%q, %d, %q): %v", sel, n, name, err)
	}
	return v
}

func nthClickCDP(t *testing.T, ed *cdpEditor, sel string, n int) {
	t.Helper()
	js := fmt.Sprintf(`document.querySelectorAll(%q)[%d].click()`, sel, n)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("nthClickCDP(%q, %d): %v", sel, n, err)
	}
}

// clickButtonWithTextCDP clicks the first <button> whose own
// textContent includes text, scoped within the nth element sel
// matches -- the chromedp counterpart of Playwright's
// page.locator(sel).nth(n).locator('button', { hasText: text
// }).click(), used by list-item rows (version/tag/comment/document
// entries, ...) whose action buttons share no id or CSS hook of their
// own, only their own label text.
func clickButtonWithTextCDP(t *testing.T, ed *cdpEditor, sel string, n int, text string) {
	t.Helper()
	js := fmt.Sprintf(`(() => {
		const item = document.querySelectorAll(%q)[%d];
		const btn = Array.from(item.querySelectorAll('button')).find(b => b.textContent.includes(%q));
		if (!btn) throw new Error('no button with text ' + %q + ' found in item ' + %d);
		btn.click();
	})()`, sel, n, text, text, n)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("clickButtonWithTextCDP(%q, %d, %q): %v", sel, n, text, err)
	}
}

// waitForCountCDP blocks until document.querySelectorAll(sel).length
// equals want, or timeout elapses -- the chromedp counterpart of
// Playwright's own page.waitForFunction(() =>
// document.querySelectorAll(sel).length === want).
func waitForCountCDP(t *testing.T, ed *cdpEditor, sel string, want int, timeout time.Duration) {
	t.Helper()
	js := fmt.Sprintf(`document.querySelectorAll(%q).length === %d`, sel, want)
	waitForConditionCDP(t, ed, js, timeout)
}

// waitForConditionCDP blocks until the given JS boolean expression is
// true, or timeout elapses -- the chromedp counterpart of Playwright's
// own page.waitForFunction(exprAsFn), for conditions waitForCountCDP's
// own fixed "count equals N" shape doesn't cover (>=, text content,
// ...).
func waitForConditionCDP(t *testing.T, ed *cdpEditor, jsBoolExpr string, timeout time.Duration) {
	t.Helper()
	var ok bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(jsBoolExpr, &ok, chromedp.WithPollingTimeout(timeout))); err != nil {
		t.Fatalf("waitForConditionCDP(%q): %v", jsBoolExpr, err)
	}
}

// attrCDP reads sel's own attribute name (getAttribute, so an unset
// attribute reads back as "" the same way Playwright's own
// getAttribute returns null -> "" -- callers here always immediately
// compare against a specific expected string, never distinguish unset
// from empty) -- the chromedp counterpart of Playwright's
// page.locator(sel).getAttribute(name).
func attrCDP(t *testing.T, ed *cdpEditor, sel, name string) string {
	t.Helper()
	var v string
	js := fmt.Sprintf(`document.querySelector(%q).getAttribute(%q) || ""`, sel, name)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &v)); err != nil {
		t.Fatalf("attrCDP(%q, %q): %v", sel, name, err)
	}
	return v
}

// inputValueCDP reads sel's own .value DOM property -- the chromedp
// counterpart of Playwright's page.locator(sel).inputValue().
func inputValueCDP(t *testing.T, ed *cdpEditor, sel string) string {
	t.Helper()
	var v string
	js := fmt.Sprintf(`document.querySelector(%q).value`, sel)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &v)); err != nil {
		t.Fatalf("inputValueCDP(%q): %v", sel, err)
	}
	return v
}

// selectOptionCDP sets a <select>'s own value and dispatches a real
// "change" event -- the chromedp counterpart of Playwright's
// page.selectOption(sel, value). chromedp.SetValue alone (used
// elsewhere in this harness for plain text inputs, paired with a
// synthetic keystroke to trigger an "input" listener) doesn't fit a
// <select> as cleanly: a <select>'s own wiring listens for "change",
// not "input", so this dispatches that event directly instead.
func selectOptionCDP(t *testing.T, ed *cdpEditor, sel, value string) {
	t.Helper()
	js := fmt.Sprintf(`(() => { const el = document.querySelector(%q); el.value = %q; el.dispatchEvent(new Event('change', {bubbles: true})); })()`, sel, value)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("selectOptionCDP(%q, %q): %v", sel, value, err)
	}
}

// selectOptionByLabelCDP selects the <option> whose own visible text
// (not its value attribute) exactly equals label and dispatches a real
// "change" event -- the chromedp counterpart of Playwright's
// page.selectOption(sel, { label }), needed wherever an option's own
// value is an opaque internal id the test can't predict (link.go's own
// #link-anchor picker, whose value is an anchor id, not the anchor's
// own display text) and only the label is known ahead of time.
func selectOptionByLabelCDP(t *testing.T, ed *cdpEditor, sel, label string) {
	t.Helper()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		const opt = Array.from(el.options).find(o => o.textContent === %q);
		if (!opt) throw new Error('no option with label ' + %q);
		el.value = opt.value;
		el.dispatchEvent(new Event('change', {bubbles: true}));
	})()`, sel, label, label)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("selectOptionByLabelCDP(%q, %q): %v", sel, label, err)
	}
}

// setInputValueCDP sets sel's own .value DOM property and dispatches
// real "input" and "change" events -- the chromedp counterpart of
// Playwright's page.fill(sel, value), and the safe alternative to
// chromedp.SetValue for anything that might set an *empty* string.
//
// chromedp.SetValue (SetJavascriptAttribute under the hood) passes
// value as a CDP CallFunctionOn *argument*; found by a real "could not
// set value on node" failure that an empty string specifically (never
// a non-empty one) always: CDP/chromedp's own argument serialization
// drops an empty-string argument's value entirely, so the JS function
// receives `undefined`, not `""` -- for an <input>'s own .value
// property, assigning `undefined` coerces to the literal four-
// character string "undefined", not emptiness. This function sidesteps
// the whole argument-passing path by embedding value directly into the
// JS source text via %q (a real "" in the generated source, never
// passed as a separate CDP argument at all), the same technique
// selectOptionCDP above already uses for the same underlying reason.
func setInputValueCDP(t *testing.T, ed *cdpEditor, sel, value string) {
	t.Helper()
	js := fmt.Sprintf(`(() => { const el = document.querySelector(%q); el.value = %q; el.dispatchEvent(new Event('input', {bubbles: true})); el.dispatchEvent(new Event('change', {bubbles: true})); })()`, sel, value)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("setInputValueCDP(%q, %q): %v", sel, value, err)
	}
}

// docStateCDP reads #doc-state's own text content, the only way to
// read a canvas-rendered document's state back at all -- see
// testkit.ts's own docState for the shared rationale.
//
// chromedp.TextContent, not chromedp.Text: #doc-state is deliberately
// `display: none` (style.css) until a real person flips on
// .debug-visible, and chromedp.Text reads the DOM's own innerText --
// which, like a real screen's rendered text, is always empty for a
// display:none element, regardless of its actual textContent.
// chromedp.TextContent reads textContent directly, ignoring
// visibility/layout entirely, matching what Playwright's own
// page.locator(...).textContent() already does in testkit.ts's own
// docState. Found by actually running this against a real page and
// seeing an empty string back, not by reasoning about it in advance --
// left here as a concrete flag for the next *_cdp_test.go port: don't
// reach for chromedp.Text on anything this suite reads while hidden.
func docStateCDP(t *testing.T, ed *cdpEditor) string {
	t.Helper()
	var s string
	if err := chromedp.Run(ed.ctx, chromedp.TextContent("#doc-state", &s, chromedp.ByID)); err != nil {
		t.Fatalf("docStateCDP: %v", err)
	}
	return s
}

// fieldSpecialPatterns mirrors testkit.ts's field() special-casing:
// these field values can themselves legitimately contain the " " that
// otherwise delimits #doc-state's own "key=value ..." pairs, so each
// is anchored to the next known field's own name instead of a bare
// space. Keep this in sync with testkit.ts's own field() -- there is
// no single shared source of truth between the Go and TypeScript
// suites, the same drift risk that function's own doc comment already
// flags for the three original TypeScript copies it replaced.
var fieldSpecialPatterns = map[string]*regexp.Regexp{
	"text":           regexp.MustCompile(`^text=([\s\S]*) cursor=`),
	"selStyleName":   regexp.MustCompile(` selStyleName=([\s\S]*?) selFontSize=`),
	"blockStyleName": regexp.MustCompile(` blockStyleName=([\s\S]*?) scrollY=`),
	"imageCaption":   regexp.MustCompile(` imageCaption=([\s\S]*?) cursorX=`),
	"formFieldValue": regexp.MustCompile(` formFieldValue=([\s\S]*?) formFieldChecked=`),
}

// field extracts one space-delimited key=value pair out of state, the
// Go port of testkit.ts's field().
func field(state, name string) string {
	if re, ok := fieldSpecialPatterns[name]; ok {
		m := re.FindStringSubmatch(state)
		if m == nil {
			return ""
		}
		return m[1]
	}
	re := regexp.MustCompile(regexp.QuoteMeta(name) + `=([^ ]*)`)
	m := re.FindStringSubmatch(state)
	if m == nil {
		return ""
	}
	return m[1]
}

// checkCDP is this file's counterpart to testkit.ts's assert(): logs
// "ok: msg" on success, fails the test immediately on failure --
// t.Fatalf, not t.Errorf, matching assert()'s own throw-and-halt
// behavior, since most ported scripts assume later steps run only
// after earlier ones actually held.
func checkCDP(t *testing.T, cond bool, format string, args ...any) {
	t.Helper()
	msg := fmt.Sprintf(format, args...)
	if !cond {
		t.Fatalf("FAIL: %s", msg)
	}
	t.Logf("ok: %s", msg)
}

// reportCDP is testkit.ts's report(): fails the test if any recorded
// console/page error survives filtering out "Failed to load resource"
// (expected degradation, not a real application failure -- see
// testkit.ts's own doc comment on why fonts are no longer on that
// list). Call this at the end of every *_cdp_test.go scenario.
func reportCDP(t *testing.T, ed *cdpEditor) {
	t.Helper()
	var real []string
	for _, e := range ed.snapshotErrors() {
		if !strings.Contains(e, "Failed to load resource") {
			real = append(real, e)
		}
	}
	if len(real) > 0 {
		t.Fatalf("console/page errors encountered: %v", real)
	}
}

// canvasBoxCDP reads #editor-canvas's own bounding box in viewport
// coordinates (getBoundingClientRect), the chromedp counterpart of
// Playwright's page.locator(...).boundingBox() -- every hand-computed
// canvas click in the ported tests starts from this the same way the
// original .ts scripts start from `const box = await
// page.locator('#editor-canvas').boundingBox()`.
type box struct{ X, Y, W, H float64 }

func canvasBoxCDP(t *testing.T, ed *cdpEditor) box {
	t.Helper()
	var b box
	const js = `(() => { const r = document.getElementById('editor-canvas').getBoundingClientRect(); return {X: r.x, Y: r.y, W: r.width, H: r.height}; })()`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &b)); err != nil {
		t.Fatalf("canvasBoxCDP: %v", err)
	}
	return b
}

// boundingBoxCDP reads sel's own bounding box in viewport coordinates
// (getBoundingClientRect) -- the chromedp counterpart of Playwright's
// page.locator(sel).boundingBox(), a nil-if-absent *box the way
// Playwright's own version returns null for a detached/nonexistent
// element (canvasBoxCDP's own #editor-canvas is always present, so it
// can return a plain box; this one can't assume that).
func boundingBoxCDP(t *testing.T, ed *cdpEditor, sel string) *box {
	t.Helper()
	var b *box
	js := fmt.Sprintf(`(() => { const el = document.querySelector(%q); if (!el) return null; const r = el.getBoundingClientRect(); return {X: r.x, Y: r.y, W: r.width, H: r.height}; })()`, sel)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &b)); err != nil {
		t.Fatalf("boundingBoxCDP(%q): %v", sel, err)
	}
	return b
}

// clickBoxCDP clicks the center of a previously-read box (e.g. from
// boxOfCardWithTitleCDP/boundingBoxCDP) -- opts forwards straight to
// chromedp.MouseClickXY, so chromedp.Button("right") works here the
// same as it does on clickCanvasCDP.
func clickBoxCDP(t *testing.T, ed *cdpEditor, b *box, opts ...chromedp.MouseOption) {
	t.Helper()
	if b == nil {
		t.Fatalf("clickBoxCDP: nil box")
	}
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+b.W/2, b.Y+b.H/2, opts...)); err != nil {
		t.Fatalf("clickBoxCDP: %v", err)
	}
}

// boxOfCardWithTitleCDP finds the first cardSel element whose own
// titleSel descendant's textContent includes text and returns its
// bounding box -- the chromedp counterpart of Playwright's
// page.locator(cardSel, { has: page.locator(titleSel, { hasText: text
// }) }), used by the document manager's own per-card interactions
// (right-click for its context menu, ...) where cards share no id or
// CSS hook of their own, only their own title text. nil if no card
// matches.
func boxOfCardWithTitleCDP(t *testing.T, ed *cdpEditor, cardSel, titleSel, text string) *box {
	t.Helper()
	var b *box
	js := fmt.Sprintf(`(() => {
		const cards = Array.from(document.querySelectorAll(%q));
		const card = cards.find(c => (c.querySelector(%q)?.textContent || '').includes(%q));
		if (!card) return null;
		const r = card.getBoundingClientRect();
		return {X: r.x, Y: r.y, W: r.width, H: r.height};
	})()`, cardSel, titleSel, text)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &b)); err != nil {
		t.Fatalf("boxOfCardWithTitleCDP(%q, %q, %q): %v", cardSel, titleSel, text, err)
	}
	return b
}

// clickCanvasCDP clicks absolute viewport coordinates (x, y) --
// testkit.ts's own clearDoc/most hand-computed clicks work in exactly
// these terms (box.x+dx, box.y+dy), not an element-relative offset, so
// this takes the same absolute coordinates rather than trying to
// mirror clickCanvas's element-relative variant (used far less often
// in the original suite, ported individually where it's actually
// needed instead).
func clickCanvasCDP(t *testing.T, ed *cdpEditor, x, y float64, opts ...chromedp.MouseOption) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, opts...)); err != nil {
		t.Fatalf("clickCanvasCDP(%v, %v): %v", x, y, err)
	}
}

// typeTextCDP types plain text into the currently-focused hidden
// capture input (#editor-hidden-input), the chromedp counterpart of
// Playwright's page.keyboard.type(...) -- unlike pressKey below, this
// never needs to suppress a synthesized char event, since ordinary
// typing is exactly what that event exists for.
func typeTextCDP(t *testing.T, ed *cdpEditor, text string) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, chromedp.SendKeys("#editor-hidden-input", text, chromedp.ByID)); err != nil {
		t.Fatalf("typeTextCDP(%q): %v", text, err)
	}
}

// pressKey dispatches a single keyboard shortcut -- one of kb's own
// named special keys (kb.Backspace, kb.ArrowLeft, kb.Enter, ...) or a
// plain letter/digit rune -- optionally held with modifiers (e.g.
// input.ModifierCtrl for "Control+a"), the chromedp counterpart of
// Playwright's page.keyboard.press('Control+a')/press('Backspace').
//
// Deliberately does NOT reuse chromedp.KeyEvent when mods is non-empty:
// KeyEvent (via kb.Encode) synthesizes a keyDown+char+keyUp trio for
// any printable rune, and Chrome inserts a char event's own Text into
// whatever's focused *regardless* of any Modifiers flag set on it --
// a Modifiers-carrying char event is not how a real Ctrl+A reaches the
// browser at all; real hardware never generates a char/input event for
// a held-Ctrl combo in the first place. So a modified combo here sends
// only a rawKeyDown+keyUp pair (matching real hardware, and matching
// what Playwright's own press() sends), with no Text field to insert.
func pressKey(t *testing.T, ed *cdpEditor, key string, mods ...input.Modifier) {
	t.Helper()
	for _, r := range key {
		if len(mods) == 0 {
			if err := chromedp.Run(ed.ctx, chromedp.KeyEvent(string(r))); err != nil {
				t.Fatalf("pressKey(%q): %v", key, err)
			}
			continue
		}
		down := &input.DispatchKeyEventParams{Type: input.KeyRawDown, Key: string(r)}
		if k, ok := kb.Keys[r]; ok {
			down.Key, down.Code = k.Key, k.Code
			down.NativeVirtualKeyCode, down.WindowsVirtualKeyCode = k.Native, k.Windows
		}
		for _, m := range mods {
			down.Modifiers |= m
		}
		up := *down
		up.Type = input.KeyUp
		// chromedp.Run, not down.Do(ed.ctx)/up.Do(ed.ctx) directly: a
		// bare cdproto params struct's own Do only has a valid CDP
		// executor to call through once chromedp.Run has attached one to
		// the context for this specific call -- calling Do straight
		// against ed.ctx (never itself passed through Run) fails with
		// "invalid context", found by actually running this against a
		// real browser rather than assuming kb.Encode's own internal
		// k.Do(ctx) calls (always reached *through* a chromedp.Run/
		// ActionFunc already) generalized to a bare top-level call.
		if err := chromedp.Run(ed.ctx, down, &up); err != nil {
			t.Fatalf("pressKey(%q): %v", key, err)
		}
	}
}

// clearDocCDP clicks into the canvas near its own top-left, then
// selects and deletes everything -- the exact chromedp port of
// testkit.ts's clearDoc.
func clearDocCDP(t *testing.T, ed *cdpEditor, b box) {
	t.Helper()
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
}

// regionHasInkCDP scans a w x h canvas-local rectangle centered on
// (x, y) for any non-white pixel -- the chromedp port of
// verify_margins.ts's/verify_pageelements.ts's own regionHasInk, used
// wherever a canvas-rendered guide/stroke/text needs checking with no
// DOM element of its own to query. w/h are the caller's own choice:
// a tall thin strip for a vertical guide line (verify_margins.ts's
// own 10x200), a wide short band for a line of antialiased text
// (verify_pageelements.ts's own 120x20 -- a single exact-pixel sample
// is too fragile for text, which can leave the one literal pixel a
// TextAlign="center" FillText call lands its anchor point on only
// lightly tinted, or in a glyph's own gap).
func regionHasInkCDP(t *testing.T, ed *cdpEditor, w, h int, x, y float64) bool {
	t.Helper()
	var hasInk bool
	js := fmt.Sprintf(`(() => {
		const canvas = document.getElementById('editor-canvas');
		const d = canvas.getContext('2d').getImageData(%f - %d / 2, %f - %d / 2, %d, %d).data;
		for (let i = 0; i < d.length; i += 4) {
			if (d[i] !== 255 || d[i + 1] !== 255 || d[i + 2] !== 255) return true;
		}
		return false;
	})()`, x, w, y, h, w, h)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &hasInk)); err != nil {
		t.Fatalf("regionHasInkCDP(%v, %v): %v", x, y, err)
	}
	return hasInk
}

// refocusCDP restores keyboard focus to #editor-hidden-input -- the
// chromedp port of testkit.ts's refocus. Needed after closing a panel
// (Settings, say) whose own Save/Close button leaves focus wherever it
// was, not back on the canvas's own hidden capture input.
func refocusCDP(t *testing.T, ed *cdpEditor) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#editor-hidden-input", chromedp.ByID)); err != nil {
		t.Fatalf("refocusCDP: %v", err)
	}
}

// setCheckboxCDP sets sel's own .checked DOM property directly and
// dispatches a real "change" event -- idempotent, unlike toggling via
// chromedp.Click, so it matches Playwright's page.check()/
// page.uncheck() semantics (a no-op if already in the wanted state)
// rather than a plain click's unconditional toggle.
func setCheckboxCDP(t *testing.T, ed *cdpEditor, sel string, checked bool) {
	t.Helper()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		el.checked = %t;
		el.dispatchEvent(new Event('change', {bubbles: true}));
	})()`, sel, checked)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("setCheckboxCDP(%q, %t): %v", sel, checked, err)
	}
}

// checkboxCheckedCDP reads sel's own .checked DOM property -- the
// chromedp counterpart of Playwright's page.locator(sel).isChecked().
// Takes a bare id, matching isDisabledCDP/hasClassCDP's own
// convention, not a "#"-prefixed selector.
func checkboxCheckedCDP(t *testing.T, ed *cdpEditor, id string) bool {
	t.Helper()
	var checked bool
	js := fmt.Sprintf(`!!document.getElementById(%q).checked`, id)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &checked)); err != nil {
		t.Fatalf("checkboxCheckedCDP(%q): %v", id, err)
	}
	return checked
}

// resetScrollCDP wheels the editor's own internal scroll position back
// to 0 -- the chromedp port of testkit.ts's resetScroll. Any test that
// computes canvas-local Y coordinates by hand must call this first:
// editing leaves the scroll position wherever scrollToCursor last put
// it. Constructs the wheel event by hand (chromedp has no dedicated
// Wheel/MouseWheel action of its own) the same way pressKey constructs
// modified key events by hand.
func resetScrollCDP(t *testing.T, ed *cdpEditor, b box) {
	t.Helper()
	x, y := b.X+b.W/2, b.Y+b.H/2
	evt := input.DispatchMouseEvent(input.MouseWheel, x, y).
		WithDeltaX(0).WithDeltaY(-100000)
	if err := chromedp.Run(ed.ctx, evt); err != nil {
		t.Fatalf("resetScrollCDP: %v", err)
	}
}

// pickFontCDP, refocusCDP, and hasActiveClassCDP -- testkit.ts's
// pickFont/refocus/hasActiveClass -- aren't ported here yet: no
// *_cdp_test.go file needs them until a test that actually exercises
// the font picker via the shared helper (rather than
// fontpicker_cdp_test.go's own deliberately inline
// open/search/assert/click, which the original .ts script it mirrors
// also doesn't route through pickFont), a toolbar-driven focus
// handoff, or a toggle button's own active state lands. Add each back
// in the same commit as whatever port first needs it, rather than
// speculatively ahead of any real caller.
