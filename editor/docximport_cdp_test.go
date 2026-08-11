//go:build cdp

package editor

// docximport_cdp_test.go is the chromedp port of
// e2e/verify_docximport.ts/TestDocxImportEndToEnd
// (docximport_e2e_test.go) -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestDocxImportEndToEndCDP mirrors TestDocxImportEndToEnd: sets a
// real .docx fixture (buildDocxFixture, docximport_e2e_test.go) on
// #docx-import-file-input directly (chromedp.SetUploadFiles, the
// counterpart of Playwright's own setInputFiles -- works on a hidden
// input, no visibility/actionability check needed), waits for the
// import to land, and confirms both the imported text/block kinds and
// that a real new document was saved to LocalStorage (not just new
// text in the old one).
func TestDocxImportEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	fixturePath := buildDocxFixture(t)

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	before := docStateCDP(t, ed)
	checkCDP(t, field(before, "text") != "Imported Title\nplain bold",
		"expected the editor to start on its own ordinary default document, not already showing the fixture's content")

	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#docx-import-file-input", []string{fixturePath}, chromedp.ByID)); err != nil {
		t.Fatalf("setting the docx fixture on #docx-import-file-input: %v", err)
	}
	var imported bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('doc-state').textContent || '').includes('Imported Title')`,
		&imported, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the import to land: %v", err)
	}

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Imported Title\nplain bold",
		"expected the imported paragraphs' own text, got %q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "heading1,paragraph",
		"expected the heading and paragraph block kinds to survive import, got %q", field(state, "blocks"))

	// A real new document, not just new text in the old one --
	// flushSave (docximport_wire.go's importDocxFile reuses it) writes
	// it to LocalStorage right away.
	const storedJS = `Object.keys(localStorage).some(k => k.startsWith('ondesign-doc-') && (localStorage.getItem(k) || '').includes('Imported Title'))`
	var stored bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(storedJS, &stored)); err != nil {
		t.Fatalf("checking LocalStorage: %v", err)
	}
	checkCDP(t, stored, "expected the imported document to have been saved as a real new document")

	reportCDP(t, ed)
}
