//go:build js && wasm

// comment.go is the browser-side half of task #80's review comments:
// the Add Comment dialog (#comment-panel, opened only with a real
// selection to anchor to -- see commentmodel.go's addComment doc
// comment for why a comment needs a real range) and the comments
// sidebar (#comments-panel, listing every comment with Resolve/
// Reopen/Delete actions and a click-to-jump body, the same shape
// outline.go's own renderOutline gives the document outline).
package main

import "github.com/elaous/gojiberry/domrt/browser"

// openCommentPanel resets #comment-panel's own text field and shows
// it -- a no-op with no selection, since a comment needs a real range
// to anchor to (addComment's own guard would reject it anyway; this
// just skips opening the dialog at all rather than opening one whose
// own Add button would do nothing).
func (ed *editor) openCommentPanel() {
	if !ed.doc.hasSelection() {
		return
	}
	ed.element("comment-text").SetValue("")
	ed.element("comment-panel").ClassListRemove("hidden")
	ed.element("comment-text").Focus()
}

// commitCommentPanel reads #comment-text and anchors a new comment to
// the current selection -- a no-op (panel stays open) if the text is
// still empty, so a stray Enter/click can't add a blank comment.
func (ed *editor) commitCommentPanel() {
	text := ed.element("comment-text").GetValue()
	if text == "" {
		return
	}
	ed.doc.addComment(text, commentAuthor)
	ed.element("comment-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}

// commentAuthor is every comment's own Author field -- this app has
// no user-account/identity system anywhere else either (spell check,
// translate, and every other per-user setting are all just local
// browser config), so there's no real name to attach beyond a fixed
// placeholder. A per-browser "your name" setting is future work, not
// attempted here.
const commentAuthor = "You"

// openCommentsPanel renders the comments list fresh (in case the
// document changed since it was last open, the same reasoning
// openOutlinePanel's own doc comment gives) and shows the panel.
func (ed *editor) openCommentsPanel() {
	ed.renderComments()
	ed.element("comments-panel").ClassListRemove("hidden")
}

// editComment prompts for comment id's own new text, prefilled with
// its current text (current, passed by the caller rather than looked
// up again here, since renderComments' own loop already has it to
// hand) -- the same lightweight Window.Prompt pattern tag.go's
// openBlockTagPrompt uses for a single text field rather than a whole
// new panel. A cancelled or empty prompt is a no-op (setCommentText's
// own guard), so Cancel can never wipe out a comment's own text.
func (ed *editor) editComment(id, current string) {
	answer := browser.Window().Prompt("Edit comment", current)
	if answer == "" {
		return
	}
	ed.doc.setCommentText(id, answer)
	ed.renderComments()
	ed.save()
}

// renderComments rebuilds #comments-list from scratch against
// ed.doc.Comments -- an empty-state message with nothing to list, the
// same posture renderOutline's own empty state takes. Each entry
// shows its own author/text, a Resolve/Reopen toggle, a Delete
// button, and jumps the cursor to the comment's own anchor range
// (commentRange) when its text is clicked.
func (ed *editor) renderComments() {
	list := ed.element("comments-list")
	list.SetInnerHTML("")
	if len(ed.doc.Comments) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No comments yet")
		empty.ClassListAdd("outline-empty")
		list.AppendChild(empty)
		return
	}
	for _, c := range ed.doc.Comments {
		c := c
		item := ed.document.CreateElement("div")
		item.ClassListAdd("comment-item")
		if c.Resolved {
			item.ClassListAdd("comment-resolved")
		}

		author := ed.document.CreateElement("div")
		author.ClassListAdd("comment-author")
		author.SetTextContent(c.Author)
		item.AppendChild(author)

		text := ed.document.CreateElement("div")
		text.ClassListAdd("comment-text")
		text.SetTextContent(c.Text)
		text.AddEventListener("click", jsFuncOf(func() {
			lo, _, ok := ed.doc.commentRange(c.ID)
			if !ok {
				return
			}
			ed.doc.Cursor, ed.doc.Anchor = lo, lo
			ed.doc.ExtraCursors = nil
			ed.element("comments-panel").ClassListAdd("hidden")
			ed.redraw()
		}))
		item.AppendChild(text)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("comment-actions")

		resolveBtn := ed.document.CreateElement("button")
		if c.Resolved {
			resolveBtn.SetTextContent("Reopen")
		} else {
			resolveBtn.SetTextContent("Resolve")
		}
		resolveBtn.AddEventListener("click", jsFuncOf(func() {
			ed.doc.setCommentResolved(c.ID, !c.Resolved)
			ed.renderComments()
			ed.redraw()
			ed.save()
		}))
		actions.AppendChild(resolveBtn)

		editBtn := ed.document.CreateElement("button")
		editBtn.SetTextContent("Edit")
		editBtn.AddEventListener("click", jsFuncOf(func() {
			ed.editComment(c.ID, c.Text)
		}))
		actions.AppendChild(editBtn)

		deleteBtn := ed.document.CreateElement("button")
		deleteBtn.SetTextContent("Delete")
		deleteBtn.AddEventListener("click", jsFuncOf(func() {
			ed.doc.deleteComment(c.ID)
			ed.renderComments()
			ed.redraw()
			ed.save()
		}))
		actions.AppendChild(deleteBtn)

		item.AppendChild(actions)
		list.AppendChild(item)
	}
}
