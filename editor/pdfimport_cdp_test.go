//go:build cdp

package editor

// pdfimport_cdp_test.go exercises Import PDF… (pdfimport_wire.go): a
// real user-facing feature, not just editor/pdftext's own test-support
// role in export_cdp_test.go/model's exportpdf_test.go -- picking a
// real PDF on #pdf-import-file-input should extract its own text and
// replace the current session with a brand new document built from it,
// the same "flush current session, real new document, save
// immediately" shape TestDocxImportEndToEndCDP already covers for
// Import Word Document….
import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/elaous/opendocs/editor/model"
)

// buildPDFFixture writes a small real PDF (via model's own ExportPDF,
// the same encoder Export > PDF uses) to a temp file and returns its
// path, ready for chromedp.SetUploadFiles -- editor/pdftext's own
// ExtractPagesBytes is the thing actually decoding it back out once
// Import PDF… picks it up.
func buildPDFFixture(t *testing.T) string {
	t.Helper()
	d := model.NewDocumentWithReplica("pdfimport-fixture")
	d.Insert("Imported PDF Title")
	d.NewlineSmart()
	d.Insert("plain body text")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("buildPDFFixture: ExportPDF: %v", err)
	}
	p := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatalf("buildPDFFixture: writing %s: %v", p, err)
	}
	return p
}

// TestPDFImportEndToEndCDP mirrors TestDocxImportEndToEndCDP's own
// shape for the new Import PDF… feature: sets a real PDF fixture on
// #pdf-import-file-input directly, waits for the import to land, and
// confirms both the imported text and that a real new document was
// saved to LocalStorage (not just new text in the old one).
func TestPDFImportEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	fixturePath := buildPDFFixture(t)

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	before := docStateCDP(t, ed)
	checkCDP(t, field(before, "text") != "Imported PDF Titleplain body text",
		"expected the editor to start on its own ordinary default document, not already showing the fixture's content")

	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#pdf-import-file-input", []string{fixturePath}, chromedp.ByID)); err != nil {
		t.Fatalf("setting the PDF fixture on #pdf-import-file-input: %v", err)
	}
	var imported bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('doc-state').textContent || '').includes('Imported PDF Title')`,
		&imported, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the import to land: %v", err)
	}

	state := docStateCDP(t, ed)
	// dslipak/pdf reconstructs neither inter-glyph nor inter-line
	// whitespace (see pdftext.ExtractPagesBytes' own doc comment) --
	// "Imported PDF Title" and "plain body text" both land on PDF page
	// 1, so ExtractPagesBytes' own single string for that page glues
	// them together with no separator at all, landing as one paragraph
	// here (importPDFFile only inserts a NewlineSmart *between* pages,
	// never within one).
	checkCDP(t, field(state, "text") == "Imported PDF Titleplain body text",
		"expected the imported (page-glued, not line-glued) text, got %q", field(state, "text"))

	// A real new document, not just new text in the old one --
	// flushSave (pdfimport_wire.go's importPDFFile reuses it) writes
	// it to LocalStorage right away.
	const storedJS = `Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('Imported PDF Title'))`
	var stored bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(storedJS, &stored)); err != nil {
		t.Fatalf("checking LocalStorage: %v", err)
	}
	checkCDP(t, stored, "expected the imported document to have been saved as a real new document")

	reportCDP(t, ed)
}
