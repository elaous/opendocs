//go:build js && wasm

// toc.go is the browser-side half of task #87's table of contents:
// wiring the File menu's own Insert Table of Contents item to
// model.GenerateTableOfContents, supplying the one thing that
// function needs and can't compute itself without a real layout pass
// -- a page number for a given document position (charPage, backed by
// layoutDocument's own Layout.Chars[pos].Page). See
// model/toc.go's own doc comment for why this inserts a static
// snapshot, not a live-updating field.
package editor

import "github.com/elaous/opendocs/editor/model"

// wireTableOfContents hooks up the File menu's own Insert Table of
// Contents item.
func (ed *editor) wireTableOfContents() {
	ed.on("file-menu-toc", "click", func() {
		ed.closeFileMenu()
		ed.insertTableOfContents()
	})
}

// charPage returns a lookup from a document position to its own
// 0-indexed page number (Layout.Chars[pos].Page), clamped to
// lay.Chars' own valid range -- a position from a stale Outline()
// entry or IndexMark can't actually go out of range in practice
// (both are always read fresh, against the same document lay was
// just computed from), but clamping costs nothing and turns a
// hypothetical off-by-one into "the nearest real page" instead of an
// out-of-bounds panic.
func charPage(lay *model.Layout) func(pos int) int {
	return func(pos int) int {
		if len(lay.Chars) == 0 {
			return 0
		}
		if pos < 0 {
			pos = 0
		}
		if pos >= len(lay.Chars) {
			pos = len(lay.Chars) - 1
		}
		return lay.Chars[pos].Page
	}
}

// insertTableOfContents generates a fresh table of contents from the
// document's own current heading structure (Outline) and page layout,
// and inserts it as plain text at the cursor -- a no-op for a
// document with no headings, rather than inserting an empty block.
// Layout is computed fresh (not read from ed.lastLayout) so a heading
// added/removed since the last redraw is still reflected.
func (ed *editor) insertTableOfContents() {
	lay := layoutDocument(ed.ctx, ed.doc)
	text := model.GenerateTableOfContents(ed.doc.Outline(), charPage(lay))
	if text == "" {
		return
	}
	ed.doc.InsertPlain(text)
	ed.redraw()
	ed.save()
}
