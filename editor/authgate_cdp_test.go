//go:build cdp

package editor

// authgate_cdp_test.go is the chromedp port of
// e2e/verify_devauthbypass.ts/TestDevAuthBypassEndToEnd
// (authgate_test.go) -- see cdptestkit_test.go's own doc comment for
// why this exists alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestDevAuthBypassEndToEndCDP mirrors TestDevAuthBypassEndToEnd
// exactly in scenario, driven by chromedp instead of Playwright/bun:
// builds main.wasm the same way `make wasm-dev` does (both
// requireSignInBuildFlag and devAuthBypassBuildFlag set), confirms
// #signin-gate never shows, that typing works normally, and that
// ed.currentUser reflects the fixed dev identity (authgate.go's
// devUser) via the File menu's Account panel.
func TestDevAuthBypassEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	port := buildWASMVariant(t, "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1 -X github.com/elaous/opendocs/editor.devAuthBypassBuildFlag=1")

	ed := launchEditorCDP(t, port, "")

	checkCDP(t, !isVisibleCDP(t, ed, "#signin-gate"), "expected #signin-gate to stay hidden under the dev auth bypass")

	b := canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello from dev bypass")
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello from dev bypass",
		"expected typing to work normally under the dev bypass, got %q", field(state, "text"))

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-account", chromedp.ByID),
		chromedp.Sleep(150*time.Millisecond),
	); err != nil {
		t.Fatalf("opening File > Account: %v", err)
	}
	content := textContentCDP(t, ed, "#account-content")
	checkCDP(t, strings.Contains(content, "Signed in as Dev User"),
		"expected the fixed dev identity signed in, got %q", content)

	reportCDP(t, ed)
}
