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

	var saveShouldFail atomic.Bool
	saveShouldFail.Store(true)
	putCalls := routeFuncCDP(t, ed, "*fakedocstore.test/docs/*", func(method, _ string) (routeResponseCDP, bool) {
		if method != "PUT" {
			return routeResponseCDP{}, false
		}
		if saveShouldFail.Load() {
			return routeResponseCDP{Status: 503, ContentType: "text/plain", Body: "backend unavailable"}, true
		}
		return routeResponseCDP{Status: 200, ContentType: "application/json", Body: "{}"}, true
	})

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
	if err := chromedp.Run(ed.ctx, chromedp.SetValue("#settings-storage-remote-url", "https://fakedocstore.test", chromedp.ByID)); err != nil {
		t.Fatalf("setting the remote storage URL: %v", err)
	}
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
	checkCDP(t, putCalls.Load() >= 1, "expected at least one failed PUT attempt, got %d", putCalls.Load())

	const storedJS = `Object.keys(localStorage).some(k => k.startsWith('ondesign-doc-') && (localStorage.getItem(k) || '').includes('will this survive a backend outage'))`
	var stored bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(storedJS, &stored)); err != nil {
		t.Fatalf("checking LocalStorage: %v", err)
	}
	checkCDP(t, stored, "expected the failed save's own bytes to actually be sitting in LocalStorage as a fallback")

	// --- Once the backend recovers, the next automatic retry (no
	// further typing needed) clears the fallback status. ---
	saveShouldFail.Store(false)
	var recovered bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('save-status').textContent === 'Saved'`,
		&recovered, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the automatic retry to recover: %v", err)
	}
	status := textContentCDP(t, ed, "#save-status")
	checkCDP(t, status == "Saved", `expected the automatic retry to clear the fallback status back to "Saved" once the backend recovered, with no further typing needed, got %q`, status)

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
