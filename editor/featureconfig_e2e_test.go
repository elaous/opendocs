//go:build e2e

package editor

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/elaous/opendocs/editor/featureserver"
)

// TestFeatureConfigEndToEnd serves this directory through
// featureserver.NewHandler (task #244) with a fixed feature config
// baked in, instead of the plain http.FileServer TestEditorEndToEnd's
// own subtests use, then drives e2e/verify_featureconfig.ts against it
// through a real headless Chromium to confirm the injected config
// actually hides/disables the right toolbar elements client-side (not
// just that the server injects the right JSON -- featureserver's own
// unit tests already cover that half in isolation).
func TestFeatureConfigEndToEnd(t *testing.T) {
	bunPath, chromiumPath := requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	cfg := map[string]string{
		"comments":    "hidden",
		"grammar":     "disabled",
		"images":      "hidden",
		"formatting":  "disabled",
		"findreplace": "hidden",
		"toc":         "disabled",
	}
	srv := httptest.NewServer(featureserver.NewHandler(".", cfg))
	t.Cleanup(func() { srv.Close() })
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]

	cmd := exec.Command(bunPath, "e2e/verify_featureconfig.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+port,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_featureconfig.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("verify_featureconfig.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("verify_featureconfig.ts did not report success")
	}
}
