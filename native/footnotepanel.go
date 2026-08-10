// footnotepanel.go mounts ui.FootnotePanel() (task #84's own
// previously-deferred third slice, "footnotes both web and mobile")
// with real Insert behavior -- the native counterpart to
// editor/footnote.go's own openFootnotePanel/commitFootnotePanel/
// wireFootnoteUI, and structurally the closest thing in this thread to
// commentspanel.go's own CommentPanel half (a real textarea-backed
// dialog, not a whole sidebar the way CommentsPanel is): a footnote's
// own note text is prose, potentially long, the identical reason Add
// Comment gets a real panel rather than a lightweight prompt -- native
// has no prompt mechanism of its own at all, so this was never
// optional here the way it arguably was on the web build.
//
// Unlike CommentPanel's own Insert (which needs doc.Doc.HasSelection()
// to anchor a comment's own range to), FootnotePanel's Insert has no
// such precondition: AddFootnote inserts a brand-new FootnoteMark
// character at the cursor, the same "new inline content, not applied
// to an existing selection" distinction editor/model/footnote.go's
// own package doc comment draws against comment.go's own AddComment.
//
// RenderDocument/render_document.go already draw a real footnote (its
// own ordinal reference mark, its own note text reserved room at the
// bottom of whichever page it lands on) once Insert has added one --
// this file's own job is purely getting a real Footnote into
// doc.Doc.Footnotes in the first place, the same "logic already
// existed and was already portable, only a new caller" posture every
// other real panel in this thread already takes.
package native

import (
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/ui"
)

// RenderFootnotePanel lays out the real, unmodified ui.FootnotePanel()
// via r -- like CommentPanel (see RenderCommentPanel's own doc
// comment), FootnotePanel's own tree needs no rebuilding at all, its
// dynamic behavior lives entirely in what WireFootnotePanel captures
// from real "change"/"click" events, not in the gox.Node tree itself.
func RenderFootnotePanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, ui.FootnotePanel())
}

// WireFootnotePanel wires #footnote-panel's own controls: mirrors
// wireFootnoteUI's own "footnote-insert"/"footnote-cancel"
// registrations. text is the panel's own live #footnote-text value,
// captured the same way CommentPanel's own text pointer is (goxgio has
// no way to read a widget.Editor's current text back out except
// through its own "change" event) -- WireToolbarInsertFootnoteButton
// (below) is what resets it to "" and pushes that reset into the real
// widget on open, mirroring openFootnotePanel's own SetValue("") call.
//
// commitFootnotePanel's own text=="" guard (a stray Insert click can't
// add a blank footnote) carries over unchanged.
func WireFootnotePanel(r *goxgio.Renderer, doc *DocState, text *string, onClose func()) {
	r.On("footnote-text", "change", func(e gox.Event) {
		*text = gox.EventValue[string](e)
	})
	r.On("footnote-insert", "click", func(gox.Event) {
		if *text == "" {
			return
		}
		doc.Doc.AddFootnote(*text)
		doc.RecordUndoPoint()
		onClose()
	})
	r.On("footnote-cancel", "click", func(gox.Event) { onClose() })
}

// WireToolbarInsertFootnoteButton registers onOpen to fire when
// Toolbar's own "toolbar-insert-footnote" button is clicked -- mirrors
// openFootnotePanel exactly: resets text and pushes that reset into
// the real widget via SetValue (the same "never show a stale value"
// reasoning OpenMarginsPanel's own doc comment gives) before opening.
func WireToolbarInsertFootnoteButton(r *goxgio.Renderer, text *string, onOpen func()) {
	r.On("toolbar-insert-footnote", "click", func(gox.Event) {
		*text = ""
		r.SetValue("footnote-text", "")
		onOpen()
	})
}
