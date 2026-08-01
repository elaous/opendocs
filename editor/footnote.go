//go:build js && wasm

// footnote.go is task #84's own previously-deferred third slice's
// browser-side half -- the toolbar's Insert Footnote button, wired to
// the identical lightweight ed.promptText flow editComment/
// openBlockTagPrompt already use for a single text field (comment.go/
// tag.go) rather than a whole new .gox panel: a footnote's own note
// text is exactly that, one field, the same shape those two already
// established as not needing a dedicated panel for. See
// editor/model/footnote.go's own package doc comment for the real
// layout-engine work (LayoutDocument's own footnoteReserved) this
// button's real effect (Document.AddFootnote) now depends on, and
// rendering.go's own drawFootnotes/footnotesByPage for how the result
// actually paints.
package editor

// wireFootnoteUI wires the toolbar's "toolbar-insert-footnote" button:
// prompts for the new footnote's own note text, then inserts it at the
// current cursor position via Document.AddFootnote -- a no-op (prompt
// just closes) for an empty or cancelled answer, the same guard
// commitCommentPanel/editComment already apply so a stray Enter/click
// can't add a blank footnote.
func (ed *editor) wireFootnoteUI() {
	ed.on("toolbar-insert-footnote", "click", func() {
		ed.promptText("Insert footnote", "", func(text string, ok bool) {
			if !ok || text == "" {
				return
			}
			ed.doc.AddFootnote(text)
			ed.redraw()
			ed.save()
		})
	})
}
