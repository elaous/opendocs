//go:build cdp

package editor

// identity_cdp_test.go is the chromedp port of e2e/verify_identity.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestIdentityEndToEndCDP mirrors verify_identity.ts: landing on a URL
// with a #auth_token=... fragment stores it and scrubs the address
// bar (identity.go's consumeAuthTokenFromLocation), the Account panel
// tells you to configure a document server when none is set, and a
// configured-but-unreachable server (aborted at the Fetch-domain
// level, not a real dead socket) degrades to "no providers" instead
// of hanging or throwing.
func TestIdentityEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")

	// --- Landing with #auth_token=... stores it and scrubs the URL. ---
	{
		ed := launchEditorCDP(t, port, "#auth_token=test-token-abc123")

		var stored string
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`localStorage.getItem('opendocs-auth-token')`, &stored)); err != nil {
			t.Fatalf("reading the stored auth token: %v", err)
		}
		checkCDP(t, stored == "test-token-abc123", "expected the auth token stored in localStorage, got %q", stored)

		var hash string
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.location.hash`, &hash)); err != nil {
			t.Fatalf("reading the URL hash: %v", err)
		}
		checkCDP(t, hash == "", "expected the #auth_token fragment scrubbed from the address bar, got %q", hash)

		reportCDP(t, ed)
	}

	// --- A fresh load with no fragment leaves any earlier token alone,
	// and the Account panel with no document server configured tells
	// you where to go configure one instead of silently doing nothing. ---
	{
		ed := launchEditorCDP(t, port, "")

		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-account", chromedp.ByID),
			chromedp.Sleep(150*time.Millisecond),
		); err != nil {
			t.Fatalf("opening File > Account: %v", err)
		}
		checkCDP(t, isVisibleCDP(t, ed, "#account-panel"), "expected the Account panel to open")

		content := textContentCDP(t, ed, "#account-content")
		checkCDP(t, strings.Contains(content, "Configure a document server"), "expected a no-server-configured hint, got %q", content)

		if err := chromedp.Run(ed.ctx, chromedp.Click("#account-close", chromedp.ByID)); err != nil {
			t.Fatalf("closing the Account panel: %v", err)
		}
		checkCDP(t, !isVisibleCDP(t, ed, "#account-panel"), "expected the Account panel closed")

		reportCDP(t, ed)
	}

	// --- A configured-but-unreachable server degrades to "no
	// providers" rather than hanging or throwing. ---
	{
		ed := launchEditorCDP(t, port, "")
		abortRouteCDP(t, ed, "*fakeauthserver.test/*")

		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
			t.Fatalf("opening Settings: %v", err)
		}
		selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
		setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://fakeauthserver.test")
		if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
			t.Fatalf("saving Settings: %v", err)
		}

		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-account", chromedp.ByID),
		); err != nil {
			t.Fatalf("opening File > Account: %v", err)
		}

		// renderAccountPanel only repaints #account-content once the
		// rejected fetch actually completes -- poll for the real end
		// state rather than a fixed sleep racing that completion.
		var degraded bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`(document.getElementById('account-content')?.textContent || '').includes('No sign-in providers are configured')`,
			&degraded, chromedp.WithPollingTimeout(10*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the account panel to degrade: %v", err)
		}

		content := textContentCDP(t, ed, "#account-content")
		checkCDP(t, strings.Contains(content, "No sign-in providers are configured"),
			"expected an unreachable-server fetch to degrade to the no-providers message, got %q", content)

		// Reset back to the default so this script leaves no state
		// behind for whatever runs against this same server next.
		if err := chromedp.Run(ed.ctx, chromedp.Click("#account-close", chromedp.ByID), chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
			t.Fatalf("reopening Settings: %v", err)
		}
		selectOptionCDP(t, ed, "#settings-storage-backend", "localstorage")
		if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
			t.Fatalf("resetting Settings to LocalStorage: %v", err)
		}

		reportCDP(t, ed)
	}
}
