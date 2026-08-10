package editor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildWASMVariant builds cmd/ondesign into a fresh temp directory
// with the given -ldflags, copies index.html/wasm_exec.js alongside
// it, and serves that directory from its own httptest.Server --
// unlike every other e2e test in this package, which all share one
// plain build (buildWASM/TestEditorEndToEnd's own server), task #170's
// signInRequired()/devAuthBypassActive() build flags (authgate.go)
// only take effect at compile time, so testing them for real needs a
// genuinely different compiled main.wasm per flag combination, not
// just a different runtime config against the same binary.
func buildWASMVariant(t *testing.T, ldflags string) (port string) {
	t.Helper()
	dir := t.TempDir()

	cmd := exec.Command("go", "build", "-ldflags", ldflags, "-o", filepath.Join(dir, "main.wasm"), "./cmd/ondesign")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building main.wasm with ldflags %q: %v\n%s", ldflags, err, out)
	}

	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	// fonts.css/style.css (index.html's own two <link>s, since CSS
	// moved out of an inline <style> block): missing here originally,
	// which 404'd -- and Go's own http.NotFound response body is
	// "text/plain", so the browser's own error ("Refused to apply
	// style... because its MIME type ('text/plain') is not a supported
	// stylesheet MIME type") read exactly like a real MIME
	// misconfiguration rather than what it actually was, a missing
	// file this helper's own curated copy list never got updated for.
	for _, name := range []string{"index.html", "wasm_exec.js", "fonts.css", "style.css"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatalf("writing %s into %s: %v", name, dir, err)
		}
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(func() { srv.Close() })
	return srv.URL[strings.LastIndex(srv.URL, ":")+1:]
}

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
	port := buildWASMVariant(t, "-X github.com/elaous/OnDesign/editor.requireSignInBuildFlag=1")
	runE2EScript(t, port, "e2e/verify_signingate.ts")
}

// TestDevAuthBypassEndToEnd builds main.wasm the same way `make
// wasm-dev` does (both requireSignInBuildFlag and
// devAuthBypassBuildFlag set) and drives e2e/verify_devauthbypass.ts
// against it.
func TestDevAuthBypassEndToEnd(t *testing.T) {
	requirePlaywright(t)
	port := buildWASMVariant(t, "-X github.com/elaous/OnDesign/editor.requireSignInBuildFlag=1 -X github.com/elaous/OnDesign/editor.devAuthBypassBuildFlag=1")
	runE2EScript(t, port, "e2e/verify_devauthbypass.ts")
}
