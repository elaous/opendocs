//go:build cdp

package editor

// storagequota_cdp_test.go is the chromedp port of
// e2e/verify_storagequota.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestStorageQuotaEndToEndCDP mirrors verify_storagequota.ts: opens
// Settings, waits for #settings-storage-quota to resolve past its own
// initial "checking" placeholder to a real "X used of Y" answer from
// the browser's own real Storage API (LocalStorage, the default
// backend), and confirms it never falls back to "isn't available" --
// something only a genuinely unsupported/blocked Storage API would
// produce in a real browser.
func TestStorageQuotaEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}

	// chromedp.Poll is this file's counterpart to Playwright's own
	// page.waitForFunction: the real check runs in its own goroutine
	// (config.go's own doc comment on why), so this waits for it to
	// resolve past its initial placeholder rather than asserting on
	// whatever's there the instant the panel opens.
	const pollJS = `(() => {
		const t = document.getElementById('settings-storage-quota')?.textContent || '';
		return t.startsWith('Storage: ') && t.includes(' used of ') && !t.includes('checking');
	})()`
	var ready bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(pollJS, &ready, chromedp.WithPollingTimeout(10*time.Second))); err != nil {
		t.Fatalf("waiting for #settings-storage-quota to resolve: %v", err)
	}

	text := textContentCDP(t, ed, "#settings-storage-quota")
	checkCDP(t, strings.Contains(text, " used of "),
		`expected #settings-storage-quota to report a real "X used of Y" answer for the default LocalStorage backend, got %q`, text)
	checkCDP(t, !strings.Contains(text, "isn't available"),
		`expected a real answer, not "not available", for LocalStorage in a real browser -- got %q`, text)

	reportCDP(t, ed)
}
