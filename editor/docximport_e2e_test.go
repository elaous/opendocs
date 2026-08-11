//go:build e2e

package editor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// buildDocxFixture lives in wasmbuild_test.go, shared with the
// cdp-tagged suite -- see that file's own doc comment for why.

// TestDocxImportEndToEnd drives task #171's own Import Word Document…
// flow against a real .docx file built by buildDocxFixture above --
// unlike every other e2e script here, which all share
// TestEditorEndToEnd's own single httptest server and never touch the
// local filesystem, this one needs a real file on disk to hand
// Playwright's own setInputFiles (the only way to drive a real
// <input type=file> from an automated test), so it gets its own Test
// function and its own httptest server rather than joining
// editorE2EScripts.
func TestDocxImportEndToEnd(t *testing.T) {
	requirePlaywright(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fixturePath := buildDocxFixture(t)

	srv := httptest.NewServer(http.FileServer(http.Dir(".")))
	t.Cleanup(func() { srv.Close() })
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]

	bunPath, chromiumPath := requirePlaywright(t)
	cmd := exec.Command(bunPath, "e2e/verify_docximport.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+port,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
		"DOCX_FIXTURE_PATH="+fixturePath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("e2e/verify_docximport.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_docximport.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_docximport.ts did not report success")
	}
}
