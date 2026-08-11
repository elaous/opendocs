//go:build e2e

package editor

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// buildWASMVariant lives in wasmbuild_test.go, shared with the
// cdp-tagged suite -- see that file's own doc comment for why.

// runE2EScript runs script (bun + Playwright) against a server already
// listening on port, the same pass/fail contract TestEditorEndToEnd's
// own subtests use.
func runE2EScript(t *testing.T, port, script string) {
	t.Helper()
	bunPath, chromiumPath := requirePlaywright(t)
	cmd := exec.Command(bunPath, script)
	cmd.Env = append(os.Environ(), "PORT="+port, "PLAYWRIGHT_CHROMIUM="+chromiumPath)
	out, err := cmd.CombinedOutput()
	t.Logf("%s output:\n%s", script, out)
	if err != nil {
		t.Fatalf("%s failed: %v", script, err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("%s did not report success", script)
	}
}

// TestSignInGateEndToEnd builds main.wasm the same way `make
// wasm-signin-required` does (requireSignInBuildFlag set, no dev
// bypass) and drives e2e/verify_signingate.ts against it.
func TestSignInGateEndToEnd(t *testing.T) {
	requirePlaywright(t)
	port := buildWASMVariant(t, "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1")
	runE2EScript(t, port, "e2e/verify_signingate.ts")
}

// TestDevAuthBypassEndToEnd builds main.wasm the same way `make
// wasm-dev` does (both requireSignInBuildFlag and
// devAuthBypassBuildFlag set) and drives e2e/verify_devauthbypass.ts
// against it.
func TestDevAuthBypassEndToEnd(t *testing.T) {
	requirePlaywright(t)
	port := buildWASMVariant(t, "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1 -X github.com/elaous/opendocs/editor.devAuthBypassBuildFlag=1")
	runE2EScript(t, port, "e2e/verify_devauthbypass.ts")
}
