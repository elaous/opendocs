//go:build cdp

package editor

// saveerror_cdp_test.go is the chromedp port of e2e/verify_saveerror.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestSaveErrorEndToEndCDP mirrors verify_saveerror.ts: a Remote
// backend whose own PUT always fails falls back to LocalStorage and
// reports a distinct status (never the misleading "Saved" the pre-
// #161 code always showed), the fallback write really lands in
// LocalStorage, and once the backend recovers the next automatic
// retry (no further typing needed) clears the status back to "Saved".
// It also covers task OPE-44's own reconciliation check: if the
// backend's content has moved on independently by the time a fallback
// retry reaches it again, that retry must not blindly overwrite it --
// it reports a distinct conflict status instead, and only actually
// resolves back to "Saved" once the backend's content matches this
// client's own last-known baseline again.
func TestSaveErrorEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// putAttempts/putSuccesses/getCalls are tracked separately (rather
	// than relying on routeFuncCDP's own returned counter, which counts
	// every matched request regardless of method) since this test's own
	// conflict assertion below needs to tell "a PUT was attempted and
	// failed" apart from "a PUT actually landed and overwrote the
	// backend" -- the two outage phases below rely on that distinction.
	var putShouldFail atomic.Bool
	putShouldFail.Store(true)
	var backendContent atomic.Value // string: the fake backend's own current content
	backendContent.Store("")
	var conflictGetBody atomic.Value // string: non-empty overrides GET's own response body, simulating a write from elsewhere
	conflictGetBody.Store("")
	var putAttempts, putSuccesses, getCalls atomic.Int32
	routeFuncCDP(t, ed, "*fakedocstore.test/docs/*", func(method, _, postData string) (routeResponseCDP, bool) {
		switch method {
		case "PUT":
			putAttempts.Add(1)
			if putShouldFail.Load() {
				return routeResponseCDP{Status: 503, ContentType: "text/plain", Body: "backend unavailable"}, true
			}
			putSuccesses.Add(1)
			backendContent.Store(postData)
			return routeResponseCDP{Status: 200, ContentType: "application/json", Body: "{}"}, true
		case "GET":
			getCalls.Add(1)
			if body := conflictGetBody.Load().(string); body != "" {
				return routeResponseCDP{Status: 200, ContentType: "application/json", Body: body}, true
			}
			cur := backendContent.Load().(string)
			if cur == "" {
				return routeResponseCDP{Status: 404, ContentType: "text/plain", Body: "not found"}, true
			}
			return routeResponseCDP{Status: 200, ContentType: "application/json", Body: cur}, true
		default:
			return routeResponseCDP{}, false
		}
	})

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
	setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://fakedocstore.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	// --- A failing save falls back to LocalStorage and says so. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "will this survive a backend outage")
	var fellBack bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Not saved -- using local backup'`,
		&fellBack, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the fallback status: %v", err)
	}
	checkCDP(t, putAttempts.Load() >= 1, "expected at least one failed PUT attempt, got %d", putAttempts.Load())

	const storedJS = `Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('will this survive a backend outage'))`
	var stored bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(storedJS, &stored)); err != nil {
		t.Fatalf("checking LocalStorage: %v", err)
	}
	checkCDP(t, stored, "expected the failed save's own bytes to actually be sitting in LocalStorage as a fallback")

	// --- Once the backend recovers, the next automatic retry (no
	// further typing needed) clears the fallback status. This is also
	// this test's own baseline-establishing save -- no prior save had
	// ever succeeded against this backend yet, so OPE-44's own
	// reconciliation check has nothing to compare against and is not
	// exercised by this recovery. ---
	putShouldFail.Store(false)
	var recovered bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Saved'`,
		&recovered, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the automatic retry to recover: %v", err)
	}
	status := textContentCDP(t, ed, "#save-status")
	checkCDP(t, status == "Saved", `expected the automatic retry to clear the fallback status back to "Saved" once the backend recovered, with no further typing needed, got %q`, status)

	// --- A second outage, but this time the backend's own content
	// changes out from under it while the client is offline (simulating
	// another replica, or docstore restoring from an older snapshot).
	// The automatic retry must detect that instead of blindly
	// overwriting it. ---
	putShouldFail.Store(true)
	typeTextCDP(t, ed, " -- more edits made while offline")
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Not saved -- using local backup'`,
		&fellBack, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the second fallback status: %v", err)
	}
	putSuccessesBeforeConflict := putSuccesses.Load()

	conflictGetBody.Store(`{"diverged":"something else wrote to this document while the client was offline"}`)
	putShouldFail.Store(false) // if the conflict check is skipped, this would wrongly let the retry "recover"
	var conflicted bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Not saved -- remote changed while offline, edits kept locally'`,
		&conflicted, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the conflict status: %v", err)
	}
	checkCDP(t, getCalls.Load() >= 1, "expected the recovering retry to re-Load the backend's own content at least once, got %d GETs", getCalls.Load())
	checkCDP(t, putSuccesses.Load() == putSuccessesBeforeConflict, "expected a detected conflict to skip the PUT entirely (never overwrite the backend), but put-success count went from %d to %d", putSuccessesBeforeConflict, putSuccesses.Load())

	var stillLocal bool
	const stillLocalJS = `Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('more edits made while offline'))`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stillLocalJS, &stillLocal)); err != nil {
		t.Fatalf("checking LocalStorage after the conflict: %v", err)
	}
	checkCDP(t, stillLocal, "expected the local edits to still be sitting safely in LocalStorage despite the conflict")

	// --- The conflict resolves itself once the backend's content
	// matches this client's own baseline again (e.g. the "other write"
	// turns out to have been transient) -- no merge, just a plain
	// recovery once there's nothing left to reconcile. ---
	conflictGetBody.Store("")
	var reallyRecovered bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Saved'`,
		&reallyRecovered, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the conflict to resolve back to Saved: %v", err)
	}

	// --- Reset to LocalStorage for cleanliness. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "localstorage")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("resetting Settings to LocalStorage: %v", err)
	}

	reportCDP(t, ed)
}
