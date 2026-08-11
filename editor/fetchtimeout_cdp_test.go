//go:build cdp

package editor

// fetchtimeout_cdp_test.go is the chromedp port of
// e2e/verify_fetchtimeout.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestFetchTimeoutEndToEndCDP mirrors verify_fetchtimeout.ts: a Remote
// backend whose own PUT hangs forever (the mocked handler never calls
// fetch.FulfillRequest/ContinueRequest for it -- a genuine hang, not a
// slow-but-eventually-answering response) doesn't leave the save
// hanging with no feedback forever. Confirms the fallback status
// doesn't appear too early (well before storage/browser.go's own
// remoteFetchTimeout, 15s), and that once that timeout elapses the
// AbortController fires, Save returns an error, and the LocalStorage
// fallback kicks in exactly as it would for any other failed save.
func TestFetchTimeoutEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	putCalls := routeFuncCDP(t, ed, "*hangingdocstore.test/docs/*", func(method, _, _ string) (routeResponseCDP, bool) {
		if method != "PUT" {
			return routeResponseCDP{}, false
		}
		select {} // never resolves -- a genuine hang, not a slow response
	})

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
	setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://hangingdocstore.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "will this ever get an answer from a backend that never answers")

	// --- Once save()'s own debounce fires, the request is in flight
	// but hasn't been aborted yet -- the save status shouldn't already
	// show the fallback (that would mean the timeout fired far too
	// early). ---
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(2500*time.Millisecond)); err != nil {
		t.Fatalf("waiting for the debounced save to fire: %v", err)
	}
	checkCDP(t, putCalls.Load() >= 1, "expected the hanging PUT to have actually been attempted, got putCount=%d", putCalls.Load())
	statusRightAfterTyping := textContentCDP(t, ed, "#save-status")
	checkCDP(t, statusRightAfterTyping != "Not saved -- using local backup",
		"expected the fallback status not to appear this early (well before the 15s timeout), got %q", statusRightAfterTyping)

	// --- Once storage/browser.go's own remoteFetchTimeout (15s)
	// elapses, the AbortController fires, Save returns an error, and
	// the fallback kicks in. ---
	var fellBack bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Not saved -- using local backup'`,
		&fellBack, chromedp.WithPollingTimeout(20*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the automatic fallback: %v", err)
	}

	const storedJS = `Object.keys(localStorage).some(k => k.startsWith('ondesign-doc-') && (localStorage.getItem(k) || '').includes('will this ever get an answer from a backend that never answers'))`
	var stored bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(storedJS, &stored)); err != nil {
		t.Fatalf("checking LocalStorage: %v", err)
	}
	checkCDP(t, stored, "expected the timed-out save's own bytes to have landed in the LocalStorage fallback")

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
