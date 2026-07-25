package editor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gomutex/godocx"
)

// buildDocxFixture writes a small, real .docx file (a heading and a
// paragraph with a bold run) to a fresh temp directory and returns its
// path -- built via godocx's own public Paragraph/Run API (the same
// package editor/docximport parses, and editor/export/docx.go already
// writes with), not editor/docximport itself, so this fixture is
// genuinely independent of the code under test: a bug that made
// FromBytes silently accept its own broken output wouldn't be caught
// by a fixture built the same broken way.
func buildDocxFixture(t *testing.T) string {
	t.Helper()
	doc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("godocx.NewDocument() error = %v", err)
	}
	heading := doc.AddEmptyParagraph()
	heading.Style("Heading1")
	heading.AddText("Imported Title")
	p := doc.AddEmptyParagraph()
	p.AddText("plain ")
	p.AddText("bold").Bold(true)

	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("os.Create(%s) error = %v", path, err)
	}
	defer func() { _ = f.Close() }()
	if err := doc.Write(f); err != nil {
		t.Fatalf("doc.Write() error = %v", err)
	}
	return path
}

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
