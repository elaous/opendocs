//go:build js && wasm

// footnote.go is task #84's own previously-deferred third slice's
// browser-side half -- the toolbar's Insert Footnote button and its
// own dialog (#footnote-panel, ui/footnotepanel.gox), the same real
// panel shape comment.go's own wireCommentUI/openCommentPanel/
// commitCommentPanel already establish for Add Comment (task #80): a
// footnote's own note text is prose, potentially long, the identical
// reason Add Comment uses a real textarea-backed panel rather than
// tag.go's own lightweight ed.promptText single-field flow. See
// editor/model/footnote.go's own package doc comment for the real
// layout-engine work (LayoutDocument's own footnoteReserved) this
// panel's real effect (Document.AddFootnote) now depends on, and
// rendering.go's own drawFootnotes/footnotesByPage for how the result
// actually paints.
package editor

// wireFootnoteUI wires the toolbar's Insert Footnote button and the
// dialog's own Insert/Cancel controls -- mirrors wireCommentUI's own
// three-registration shape exactly, minus a comments-sidebar
// counterpart (footnotes have no browse/resolve panel of their own
// yet, task #84's own still-open "Edit-footnote-text and
// delete-footnote UI" gap, see docs/ROADMAP.md).
func (ed *editor) wireFootnoteUI() {
	ed.on("toolbar-insert-footnote", "click", ed.openFootnotePanel)
	ed.on("footnote-insert", "click", ed.commitFootnotePanel)
	ed.on("footnote-cancel", "click", func() {
		ed.element("footnote-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
}

// openFootnotePanel resets #footnote-panel's own text field and shows
// it -- mirrors openCommentPanel exactly, minus that function's own
// HasSelection guard: a footnote's own reference mark is new inline
// content inserted at the cursor (AddFootnote), not applied to an
// existing selection the way a comment's own anchor is, so there's no
// equivalent precondition to check before opening.
func (ed *editor) openFootnotePanel() {
	ed.element("footnote-text").SetValue("")
	ed.element("footnote-panel").ClassListRemove("hidden")
	ed.element("footnote-text").Focus()
}

// commitFootnotePanel reads #footnote-text and inserts a new footnote
// at the current cursor position -- a no-op (panel stays open) if the
// text is still empty, the same guard commitCommentPanel's own doc
// comment explains (a stray Enter/click can't add a blank footnote).
func (ed *editor) commitFootnotePanel() {
	text := ed.element("footnote-text").GetValue()
	if text == "" {
		return
	}
	ed.doc.AddFootnote(text)
	ed.element("footnote-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}
