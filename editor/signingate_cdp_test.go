//go:build cdp

package editor

// signingate_cdp_test.go is the chromedp port of
// e2e/verify_signingate.ts/TestSignInGateEndToEnd (authgate_test.go)
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// TestSignInGateEndToEndCDP mirrors TestSignInGateEndToEnd: builds
// main.wasm the same way `make wasm-signin-required` does
// (requireSignInBuildFlag set, no dev bypass), then confirms two
// scenarios. First, with no document server configured at all, the
// gate still shows with a no-server-configured explanation. Second,
// with a document server configured and a provider registered (seeded
// into localStorage via an init script running before Main() ever
// boots, and the provider list/login page mocked via routeCDP), the
// gate lists a real "Sign in with ..." button, and clicking it
// navigates the page to that provider's own login URL.
func TestSignInGateEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	port := buildWASMVariant(t, "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1")

	// --- With no document server configured at all, the gate still
	// shows (sign-in is required, but there's nothing to sign in
	// against) with a message explaining why. ---
	ed := launchEditorCDP(t, port, "")
	checkCDP(t, isVisibleCDP(t, ed, "#signin-gate"), "expected #signin-gate visible with no document server configured")
	content := textContentCDP(t, ed, "#signin-gate-content")
	checkCDP(t, strings.Contains(content, "no document server is configured"),
		"expected a no-server-configured explanation, got %q", content)
	reportCDP(t, ed)

	// --- With a document server configured and a provider registered,
	// the gate lists a real "Sign in with ..." button, and clicking it
	// navigates the whole page to that provider's own login URL. Needs
	// newCdpEditorCDP (not launchEditorCDP) directly: both the route
	// interception and the localStorage seed have to be in place
	// *before* the first navigation, since main.gox's Main() reads
	// AppConfig.StorageRemoteURL and fetches the provider list
	// synchronously at boot.
	ed2 := newCdpEditorCDP(t)
	// One routeFuncCDP call dispatching on URL, not two separate
	// routeCDP calls: routeFuncCDP's own doc comment warns Fetch.enable's
	// patterns list is replaced, not merged, on each call, so a second
	// call here would silently stop intercepting the first pattern --
	// confirmed by exactly this happening (the providers request fell
	// through to a real, failing DNS lookup once the login route's own
	// Fetch.enable call overwrote the providers pattern).
	routeFuncCDP(t, ed2, "*fakedocstore.test/auth/*", func(_, url, _ string) (routeResponseCDP, bool) {
		if strings.Contains(url, "/auth/providers") {
			return routeResponseCDP{Status: 200, ContentType: "application/json", Body: `[{"name":"google","displayName":"Google"}]`}, true
		}
		return routeResponseCDP{Status: 200, ContentType: "text/html", Body: "<html><body>mock provider login page</body></html>"}, true
	})

	initJS := `localStorage.setItem('opendocs-editor-config', JSON.stringify({storageRemoteURL: 'https://fakedocstore.test'}));`
	if err := chromedp.Run(ed2.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(initJS).Do(ctx)
		return err
	})); err != nil {
		t.Fatalf("seeding config via an init script: %v", err)
	}

	if err := chromedp.Run(ed2.ctx,
		chromedp.Navigate(fmt.Sprintf("http://localhost:%s/index.html", port)),
		chromedp.Sleep(800*time.Millisecond),
	); err != nil {
		t.Fatalf("navigating with a document server configured: %v", err)
	}

	checkCDP(t, isVisibleCDP(t, ed2, "#signin-gate"), "expected #signin-gate visible with a document server configured but nobody signed in")
	content2 := textContentCDP(t, ed2, "#signin-gate-content")
	checkCDP(t, strings.Contains(content2, "Sign in with Google"), "expected a Google sign-in button, got %q", content2)

	if err := chromedp.Run(ed2.ctx, chromedp.Click("#signin-gate-content button")); err != nil {
		t.Fatalf("clicking the sign-in button: %v", err)
	}
	// Not chromedp.Poll here: the click triggers a real full-page
	// navigation (identity.go's beginSignIn does
	// browser.Window().SetLocation, not a fetch), which destroys the
	// JS execution context Poll's own long-running evaluate is running
	// in mid-flight -- observed as "Cannot find context with specified
	// id (-32000)". A Go-side retry loop re-querying
	// chromedp.Location fresh each time tolerates that: the one attempt
	// racing the navigation just fails and gets retried.
	var currentURL string
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := chromedp.Run(ed2.ctx, chromedp.Location(&currentURL))
		if err == nil && strings.Contains(currentURL, "/auth/google/login") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for navigation to the provider's own login URL: last seen %q (err: %v)", currentURL, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	checkCDP(t, strings.Contains(currentURL, "/auth/google/login"),
		"expected clicking the provider button to navigate to its own login URL, got %s", currentURL)

	reportCDP(t, ed2)
}
