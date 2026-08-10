//go:build js && wasm

// indexmarks.go is the browser-side half of task #87's back-of-book
// index: marking a term (canvas context menu's own "Mark for
// Index…", gated the same Edit-mode-and-has-a-selection way Add
// Comment is, canvascontextmenu.go) and generating the alphabetized
// listing (the File menu's own Insert Index item) via
// model.GenerateIndex, reusing toc.go's own charPage for the page-
// number lookup neither model function can compute on its own. See
// model/indexmarks.go's own doc comment for why a mark is a plain
// position, not a per-character anchor, and why the generated index
// is a static snapshot, not a live-updating field.
package editor

import (
	"github.com/elaous/opendocs/editor/model"
)

// wireIndex hooks up the File menu's own Insert Index item.
func (ed *editor) wireIndex() {
	ed.on("file-menu-index", "click", func() {
		ed.closeFileMenu()
		ed.insertIndex()
	})
}

// markSelectionForIndex prompts for the term to index the current
// selection under (prefilled with the selected text itself, the
// common case where the marked phrase and the indexed term are the
// same word) and appends a mark anchored to the selection's own
// start. A no-op with no selection (nothing to anchor to, the same
// gating openCommentPanel's own doc comment describes for Add
// Comment) or a cancelled/blank prompt (MarkForIndex's own no-op
// rule).
func (ed *editor) markSelectionForIndex() {
	if !ed.doc.HasSelection() {
		return
	}
	lo, _ := ed.doc.Selection()
	ed.promptText("Index term", ed.selectedText(), func(term string, ok bool) {
		// MarkForIndex itself no-ops on an empty term, so Cancel (which
		// always pairs with term=="") and an explicitly-blanked confirm
		// both fall out the same way without a separate check here.
		ed.doc.MarkForIndex(lo, term)
		ed.save()
	})
}

// insertIndex generates a fresh alphabetized index from every
// IndexMark ever added (document.IndexMarks) and the document's own
// current page layout, and inserts it as plain text at the cursor --
// a no-op for a document with no marks, rather than inserting an
// empty block. Layout is computed fresh (not read from ed.lastLayout)
// for the same reason insertTableOfContents' own doc comment gives.
func (ed *editor) insertIndex() {
	lay := layoutDocument(ed.ctx, ed.doc)
	text := model.GenerateIndex(ed.doc.IndexMarks, charPage(lay))
	if text == "" {
		return
	}
	ed.doc.InsertPlain(text)
	ed.redraw()
	ed.save()
}
