//go:build js && wasm

// pdfimport_wire.go is the browser-side half of Import PDF…: File
// menu > Import PDF… (index.html's own #file-menu-import-pdf, wired
// the same hidden-<input type=file>-plus-visible-trigger way
// docximport_wire.go's own wireDocxImport already established for
// Import Word Document…) opens #pdf-import-file-input, reads the
// picked file's own bytes, and hands them to editor/pdftext's own
// ExtractPagesBytes (dslipak/pdf, pure Go, no external binary or
// filesystem access -- see that package's own doc comment) to recover
// plain text, one page's worth of text per PDF page. Unlike DOCX
// import (editor/docximport, a real structured-document parser),
// there is no reasonable pure-Go way to recover a PDF's own
// formatting/layout -- this only reads the text back out, each page
// landing as its own paragraph in a fresh document, the same
// "extract-what-we-honestly-can" posture pdftext's own doc comments
// already take for the test suite's own PDF-export round-trip checks.
// A real fidelity gap worth knowing up front: dslipak/pdf reconstructs
// neither inter-glyph nor inter-line whitespace from a PDF's own
// positioning data, so multiple lines that shared one PDF page come
// back glued into a single run with no space or break between them at
// all -- confirmed by pdfimport_cdp_test.go's own fixture, a
// two-line page that lands as one glued paragraph. Good enough for
// "get the words back," not for anything claiming to preserve a PDF's
// own paragraph structure.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/pdftext"
)

func (ed *editor) wirePDFImport() {
	fileInput := ed.element("pdf-import-file-input")
	ed.on("file-menu-import-pdf", "click", func() {
		ed.closeFileMenu()
		fileInput.Click()
	})
	ed.on("pdf-import-file-input", "change", func() {
		files := fileInput.AsInput().Files()
		if len(files) == 0 {
			return
		}
		ed.importPDFFile(browser.WrapFile(files[0]), func() {
			fileInput.SetValue("") // so re-picking the same file fires change again
		})
	})
}

// importPDFFile reads file, extracts its own plain text page by page
// (editor/pdftext), and -- on success -- replaces the current session
// with a brand new document populated from it, the same flush-current/
// fresh-ID-and-replica/save-immediately shape importDocxFile
// (docximport_wire.go) already shares with the document manager
// panel's own NewDocument (editor/docmanager) and
// newDocumentFromTemplate. Runs in its own goroutine -- see
// copySelection's own doc comment (clipboard.go) for why
// File.ReadAsArrayBuffer can never be awaited directly inside a DOM
// event callback. Guarded by tryBeginAsync/endAsync (task #164, key
// "pdf-import") the same way DOCX import is, so picking a second file
// while the first is still being read/parsed can't race it. A read or
// extract failure surfaces via a plain window.alert, matching
// importDocxFile's own posture for a corrupt/unsupported file the user
// explicitly picked. done, if non-nil, runs once the attempt finishes
// either way, success or failure.
func (ed *editor) importPDFFile(file browser.File, done func()) {
	if !ed.tryBeginAsync("pdf-import") {
		return
	}
	go func() {
		defer ed.endAsync("pdf-import")
		if done != nil {
			defer done()
		}

		raw, err := file.ReadAsArrayBuffer()
		if err != nil {
			browser.Window().Alert("Couldn't read " + file.Name() + ": " + err.Error())
			return
		}
		pages, err := pdftext.ExtractPagesBytes(raw)
		if err != nil || len(pages) == 0 {
			browser.Window().Alert("Couldn't import " + file.Name() + " -- it doesn't look like a valid PDF file.")
			return
		}

		ed.flushSave()
		id := model.NewDocumentID()
		d := model.NewDocumentWithReplica(newReplicaID())
		d.PageSize = ed.config.DefaultPageSize
		for i, text := range pages {
			if i > 0 {
				d.NewlineSmart()
			}
			if text != "" {
				d.Insert(text)
			}
		}
		ed.doc = d
		ed.docID = id
		saveCurrentDocID(id)
		ed.initUndo()
		ed.setSaveStatus(saveStatusPending)
		ed.resizeCanvas()
		ed.redraw()
		ed.flushSave() // saved immediately, not debounced -- see docmanager.Manager.NewDocument's own doc comment
	}()
}
