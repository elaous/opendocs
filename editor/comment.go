//go:build js && wasm

// comment.go is the browser-side half of task #80's review comments:
// the Add Comment dialog (#comment-panel, opened only with a real
// selection to anchor to -- see comment.go's addComment doc
// comment for why a comment needs a real range) and the comments
// sidebar (#comments-panel, listing every comment with Resolve/
// Reopen/Delete actions and a click-to-jump body, the same shape
// outline.go's own renderOutline gives the document outline).
//
// Task #137's own filter tabs (All/To Me/Open/Resolved,
// commentfilter.go's filterComments) and task #138's own
// @mention highlighting (mention.go's commentSegments) both live
// here too, in renderComments -- both are rendering-only additions to
// the same list, not separate panels of their own.
//
// Task #139's own hover tooltip (#comment-preview,
// showCommentPreview/hideCommentPreview, wired from main.gox's
// OnMouseMove the same way link.go's own showLinkPreview/
// hideLinkPreview already are) and click-reveal (revealComment, wired
// from OnMouseDown) round out the canvas-side half of the same
// feature -- the reverse direction of renderComments' own existing
// click-to-jump body (sidebar -> canvas), this is canvas -> sidebar.
package editor

import (
	"github.com/elaous/OnDesign/editor/model"
)

// wireCommentUI wires the toolbar's Add Comment button, the Add
// Comment dialog's own Insert/Cancel controls, and the comments
// sidebar's own open/close toggle. wireCommentFilterTabs (below) wires
// the sidebar's own filter tabs separately, since that's a distinct
// static id per tab rather than one open/close pair.
func (ed *editor) wireCommentUI() {
	ed.on("toolbar-add-comment", "click", ed.openCommentPanel)
	ed.on("comment-insert", "click", ed.commitCommentPanel)
	ed.on("comment-cancel", "click", func() {
		ed.element("comment-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
	ed.on("toolbar-comments", "click", ed.openCommentsPanel)
	ed.on("comments-close", "click", func() {
		ed.element("comments-panel").ClassListAdd("hidden")
	})
	ed.wireCommentFilterTabs()
}

// openCommentPanel resets #comment-panel's own text field and shows
// it -- a no-op with no selection, since a comment needs a real range
// to anchor to (addComment's own guard would reject it anyway; this
// just skips opening the dialog at all rather than opening one whose
// own Add button would do nothing).
func (ed *editor) openCommentPanel() {
	if !ed.doc.HasSelection() {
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
	ed.doc.AddComment(text, ed.commentAuthorName())
	ed.element("comment-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}

// openCommentsPanel renders the comments list fresh (in case the
// document changed since it was last open, the same reasoning
// openOutlinePanel's own doc comment gives) and shows the panel.
func (ed *editor) openCommentsPanel() {
	releaseJSFuncs(ed.commentsListFuncs)
	ed.commentsListFuncs = nil
	ed.renderComments()
	ed.element("comments-panel").ClassListRemove("hidden")
}

// commentFilterTabIDs maps each commentfilter.go filter value
// onto its own tab button's id -- the single place that mapping lives,
// so wireCommentFilterTabs/setCommentsFilter never drift apart.
var commentFilterTabIDs = map[string]string{
	model.CommentFilterAll:      "comments-filter-all",
	model.CommentFilterToMe:     "comments-filter-tome",
	model.CommentFilterOpen:     "comments-filter-open",
	model.CommentFilterResolved: "comments-filter-resolved",
}

// wireCommentFilterTabs hooks up each of the four filter tabs to
// setCommentsFilter, and marks the default tab (ed.commentsFilter,
// seeded to defaultCommentFilter in newEditor) active up front --
// directly, not via setCommentsFilter itself, since that would also
// trigger a renderComments() call before the panel's ever been
// opened.
func (ed *editor) wireCommentFilterTabs() {
	for filter, id := range commentFilterTabIDs {
		filter := filter
		ed.on(id, "click", func() { ed.setCommentsFilter(filter) })
	}
	ed.element(commentFilterTabIDs[ed.commentsFilter]).ClassListAdd("active")
}

// setCommentsFilter switches which of the four tabs is active
// (commentFilterTabIDs) and re-renders the list against it.
func (ed *editor) setCommentsFilter(filter string) {
	ed.commentsFilter = filter
	for f, id := range commentFilterTabIDs {
		if f == filter {
			ed.element(id).ClassListAdd("active")
		} else {
			ed.element(id).ClassListRemove("active")
		}
	}
	releaseJSFuncs(ed.commentsListFuncs)
	ed.commentsListFuncs = nil
	ed.renderComments()
}

// editComment prompts for comment id's own new text, prefilled with
// its current text (current, passed by the caller rather than looked
// up again here, since renderComments' own loop already has it to
// hand) -- the same lightweight promptText pattern tag.go's
// openBlockTagPrompt uses for a single text field rather than a whole
// new panel. A cancelled or empty prompt is a no-op (setCommentText's
// own guard), so Cancel can never wipe out a comment's own text.
func (ed *editor) editComment(id, current string) {
	ed.promptText("Edit comment", current, func(answer string, ok bool) {
		if !ok || answer == "" {
			return
		}
		ed.doc.SetCommentText(id, answer)
		ed.renderComments()
		ed.save()
	})
}

// commentAuthorEmail is the "me" task #137's own To Me filter checks
// mentions against -- the signed-in user's own email (identity.go),
// or "" with nobody signed in, in which case filterComments' own
// mentionsUser never matches anything.
func (ed *editor) commentAuthorEmail() string {
	if ed.currentUser == nil {
		return ""
	}
	return ed.currentUser.Email
}

// renderComments rebuilds #comments-list from ed.doc.Comments,
// filtered through ed.commentsFilter (task #137, commentfilter.go's
// filterComments) -- an empty-state message reflecting which filter
// produced it (no comments at all, versus none matching this
// particular tab), the same posture renderOutline's own empty state
// takes. Each entry shows its own author/text (task #138's own
// @mention highlighting, mention.go's commentSegments), a
// Resolve/Reopen toggle, a Delete button, and jumps the cursor to the
// comment's own anchor range (commentRange) when its text is clicked.
//
// Deliberately does not release commentsListFuncs itself: resolveBtn's
// own handler below, and editBtn's (via editComment), both call this
// function again synchronously from inside their own still-executing
// click -- releasing here would release that handler's own underlying
// js.Func mid-call, the same hazard documentmanager.go's
// closeDocManagerMenu doc comment covers in more detail.
// openCommentsPanel/setCommentsFilter release before their own (safe,
// non-reentrant) calls here instead.
func (ed *editor) renderComments() {
	list := ed.element("comments-list")
	list.SetInnerHTML("")
	filtered := model.FilterComments(ed.doc.Comments, ed.commentsFilter, ed.commentAuthorEmail())
	if len(filtered) == 0 {
		empty := ed.document.CreateElement("div")
		if len(ed.doc.Comments) == 0 {
			empty.SetTextContent("No comments yet")
		} else {
			empty.SetTextContent("No comments match this filter")
		}
		empty.ClassListAdd("outline-empty")
		list.AppendChild(empty)
		return
	}
	for _, c := range filtered {
		c := c
		item := ed.document.CreateElement("div")
		item.SetAttribute("id", "comment-item-"+c.ID)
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
		for _, seg := range model.CommentSegments(c.Text) {
			if seg.IsMention {
				mention := ed.document.CreateElement("span")
				mention.ClassListAdd("comment-mention")
				mention.SetTextContent(seg.Text)
				text.AppendChild(mention)
			} else {
				text.AppendChild(ed.document.CreateTextNode(seg.Text))
			}
		}
		textFn := jsFuncOf(func() {
			lo, _, ok := ed.doc.CommentRange(c.ID)
			if !ok {
				return
			}
			ed.doc.Cursor, ed.doc.Anchor = lo, lo
			ed.doc.ExtraCursors = nil
			ed.element("comments-panel").ClassListAdd("hidden")
			ed.redraw()
		})
		text.AddEventListener("click", textFn)
		ed.commentsListFuncs = append(ed.commentsListFuncs, textFn)
		item.AppendChild(text)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("comment-actions")

		resolveBtn := ed.document.CreateElement("button")
		if c.Resolved {
			resolveBtn.SetTextContent("Reopen")
			resolveBtn.SetAttribute("title", "Reopen this comment")
		} else {
			resolveBtn.SetTextContent("Resolve")
			resolveBtn.SetAttribute("title", "Mark this comment resolved")
		}
		resolveFn := jsFuncOf(func() {
			ed.doc.SetCommentResolved(c.ID, !c.Resolved)
			ed.renderComments()
			ed.redraw()
			ed.save()
		})
		resolveBtn.AddEventListener("click", resolveFn)
		ed.commentsListFuncs = append(ed.commentsListFuncs, resolveFn)
		actions.AppendChild(resolveBtn)

		editBtn := ed.document.CreateElement("button")
		editBtn.SetTextContent("Edit")
		editBtn.SetAttribute("title", "Edit this comment's own text")
		editFn := jsFuncOf(func() {
			ed.editComment(c.ID, c.Text)
		})
		editBtn.AddEventListener("click", editFn)
		ed.commentsListFuncs = append(ed.commentsListFuncs, editFn)
		actions.AppendChild(editBtn)

		deleteBtn := ed.document.CreateElement("button")
		deleteBtn.SetTextContent("Delete")
		deleteBtn.SetAttribute("title", "Delete this comment")
		deleteFn := jsFuncOf(func() {
			ed.doc.DeleteComment(c.ID)
			ed.renderComments()
			ed.redraw()
			ed.save()
		})
		deleteBtn.AddEventListener("click", deleteFn)
		ed.commentsListFuncs = append(ed.commentsListFuncs, deleteFn)
		actions.AppendChild(deleteBtn)

		item.AppendChild(actions)
		list.AppendChild(item)
	}
}

// commentTextByID returns comment id's own Text, for the hover
// preview -- CommentAt only ever returns an id, not the comment
// itself, so this is the lookup in between. ok is false for an id
// with no matching entry in ed.doc.Comments (CommentIndex's own -1
// case; shouldn't happen from a live CommentAt result, guarded
// anyway).
func (ed *editor) commentTextByID(id string) (string, bool) {
	i := ed.doc.CommentIndex(id)
	if i < 0 {
		return "", false
	}
	return ed.doc.Comments[i].Text, true
}

// showCommentPreview positions #comment-preview just below-right of
// the pointer, the same clientX/clientY positioning showLinkPreview
// already uses (both tooltips share that CSS rule in index.html).
func (ed *editor) showCommentPreview(text string, x, y float64) {
	el := ed.element("comment-preview")
	el.SetTextContent(text)
	el.Style().Set("left", itoa(int(x))+"px")
	el.Style().Set("top", itoa(int(y)+16)+"px")
	el.ClassListRemove("hidden")
}

// hideCommentPreview hides the hover tooltip -- called whenever the
// pointer moves off commented text, or off the canvas entirely.
func (ed *editor) hideCommentPreview() {
	ed.element("comment-preview").ClassListAdd("hidden")
}

// revealComment opens the comments sidebar and scrolls comment id's
// own item into view -- OnMouseDown's own click-on-commented-text
// effect (task #139), the reverse direction of renderComments' own
// click-to-jump body (sidebar -> canvas). Switches to the All filter
// first: whichever tab was previously selected (e.g. Open) might not
// include the comment the user just clicked (e.g. it's actually
// resolved), and unlike ed.element's own cached lookup (meant for
// always-present static ids, not renderComments' own freshly-rebuilt-
// every-time list items), this looks the item up fresh via
// GetElementByID -- which, unlike QuerySelector, never itself reports
// "not found" as a nil result, hence the explicit IsNull check before
// scrolling to it.
func (ed *editor) revealComment(id string) {
	if ed.doc.CommentIndex(id) < 0 {
		return
	}
	ed.setCommentsFilter(model.CommentFilterAll)
	ed.element("comments-panel").ClassListRemove("hidden")
	if el := ed.document.GetElementByID("comment-item-" + id); !el.Element.IsNull() {
		el.ScrollIntoView(true)
	}
}
