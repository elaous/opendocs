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
//
// The Add Comment dialog itself opens anchored to the selection it's
// commenting on (positionCommentPanel/positionPanelNearSelection,
// called from openCommentPanel) rather than sitting at .find-panel's
// own fixed viewport corner the way find/table/footnote's dialogs do,
// and can be dragged anywhere afterward via its own grip handle
// (#comment-panel-drag, wirePanelDrag) -- both exist so the dialog
// never has to sit on top of the text it's about to annotate.
// link.go's own Insert Link dialog reuses both directly.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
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
	ed.wirePanelDrag("comment-panel-drag", "comment-panel")
}

// openCommentPanel resets #comment-panel's own text field, positions
// it fresh against the current selection (positionCommentPanel), and
// shows it -- a no-op with no selection, since a comment needs a real
// range to anchor to (addComment's own guard would reject it anyway;
// this just skips opening the dialog at all rather than opening one
// whose own Add button would do nothing). Positioning runs after
// ClassListRemove("hidden"), not before: it measures the panel's own
// rendered width/height (OffsetWidth/OffsetHeight), both 0 while
// "hidden" (display: none) still applies.
func (ed *editor) openCommentPanel() {
	if !ed.doc.HasSelection() {
		return
	}
	ed.element("comment-text").SetValue("")
	ed.element("comment-panel").ClassListRemove("hidden")
	ed.positionCommentPanel()
	ed.element("comment-text").Focus()
}

// positionCommentPanel sets #comment-panel's own left/top so it opens
// at the bottom-right corner of the current selection's own bounding
// box -- a thin wrapper over positionPanelNearSelection (below), which
// link.go's own openLinkPanel reuses directly rather than duplicating
// this geometry (docs/ROADMAP.md's own Links entry called this out as
// "a directly reusable pattern here, not a from-scratch design").
func (ed *editor) positionCommentPanel() {
	ed.positionPanelNearSelection("comment-panel")
}

// positionPanelNearSelection sets panelID's own left/top so it opens
// at the bottom-right corner of the current selection's own bounding
// box -- called fresh on every open, so wherever a previous open was
// left after being dragged (wirePanelDrag) never carries over to
// anchor a different selection. Leaves .find-panel's own CSS default
// (fixed, top-right of the viewport) in place instead whenever the
// selection's own screen position can't be computed (guard below) --
// a coarse but safe fallback rather than risking an off-screen or
// zero-sized panel.
//
// Anchored below the selection, not beside its top the way an earlier
// revision of this function did: opening below every selected row
// (rather than just clear of one particular row's own text) means the
// dialog can never land on top of the selection at all, however many
// lines it wraps across, without needing a second fallback to guess
// where the empty space actually is -- a long or Select-All'd
// multi-line selection no longer needs special-casing the way it did
// when this anchored to the top-right corner instead.
func (ed *editor) positionPanelNearSelection(panelID string) {
	lo, hi := ed.doc.Selection()
	lay := ed.lastLayout
	if lay == nil || lo < 0 || hi < lo || hi >= len(lay.Chars) {
		return
	}

	// The selection's own bottom-right corner: the bottommost row it
	// reaches (by baseline Y -- highest wins), then the rightmost X
	// reached *within that same row specifically*, not the widest row
	// anywhere in the selection -- otherwise a short last line below a
	// much longer earlier one would anchor to the earlier line's own
	// far-right edge while sitting vertically below the last one,
	// landing well past the last line's own visible end. Two passes:
	// the first finds bottomY (and that row's own height, for
	// RowBoxTop below); the second, now that bottomY is known, finds
	// rightX only among same-row characters. i runs through hi
	// inclusive (not just hi-1) in both: lay.Chars has one extra
	// trailing entry per document character (see Layout's own doc
	// comment), so Chars[hi] is the caret position immediately after
	// the last selected character -- exactly its own right edge, when
	// hi's own row is the bottom one.
	bottomY, bottomRH := lay.Chars[lo].Y, ed.doc.RowHeightAt(lo)
	for i := lo; i <= hi; i++ {
		if c := lay.Chars[i]; c.Y > bottomY {
			bottomY, bottomRH = c.Y, ed.doc.RowHeightAt(i)
		}
	}
	rightX := lay.Chars[lo].X
	for i := lo; i <= hi; i++ {
		if c := lay.Chars[i]; c.Y == bottomY && c.X > rightX {
			rightX = c.X
		}
	}
	rowBottom := model.RowBoxTop(bottomY, bottomRH) + bottomRH

	rect := ed.canvasElem.BoundingRect()
	anchorX := rect.Left + rightX*ed.zoom
	anchorY := rect.Top + (rowBottom-ed.scrollY)*ed.zoom

	panel := ed.element(panelID)
	w, h := float64(panel.OffsetWidth()), float64(panel.OffsetHeight())
	win := browser.Window()
	vw, vh := float64(win.InnerWidth()), float64(win.InnerHeight())

	// Opens extending right and down from that corner -- if that runs
	// past the viewport's own right edge, flip to extend left instead
	// (always safe here, unlike a top-anchored version would be: the
	// dialog already starts below every selected row, so shifting it
	// horizontally never brings it back over the text). Pinned to the
	// viewport's bottom if it would run past that too, and clamped to
	// 0 on both axes last, for a selection near the very edge where
	// even the fallback position would otherwise go off-screen.
	const gap = 8 // px between the selection's own corner and the panel
	left := anchorX + gap
	if left+w > vw {
		left = anchorX - gap - w
	}
	if left < 0 {
		left = 0
	}
	top := anchorY + gap
	if top+h > vh {
		top = vh - h
	}
	if top < 0 {
		top = 0
	}

	// .find-panel's own base rule centers itself via left/top/
	// transform (every sibling that isn't anchored to a selection --
	// Find & Replace, Table/Footnote insert -- wants that default now,
	// see its own doc comment) -- transform: none cancels that
	// centering translate so this function's own left/top land as a
	// plain top-left corner, not a center point offset by it.
	panel.Style().Set("left", itoa(int(left))+"px")
	panel.Style().Set("top", itoa(int(top))+"px")
	panel.Style().Set("right", "auto")
	panel.Style().Set("transform", "none")
}

// panelDragState is captured at #comment-panel-drag's own MouseDown
// and read by every MouseMove until the matching MouseUp clears it --
// mirrors main.gox's own dragFrameState shape, just for the comment
// dialog's screen position instead of a Design-mode frame's document-
// space geometry.
type panelDragState struct {
	Panel                      string  // the dragged panel's own element id
	StartClientX, StartClientY float64 // pointer position when the drag began
	StartLeft, StartTop        float64 // panel's own left/top (px) at that same moment
}

// wirePanelDrag wires handleID (a small grip glyph, e.g.
// ui/commentpanel.gox's own #comment-panel-drag) to let panelID's
// whole dialog be dragged anywhere on screen -- positionPanelNearSelection
// only sets its *initial* position each time the dialog opens; this is
// what lets the user then move it out of the way of the text it's
// about. Call once per handle/panel pair (link.go's own wireLinkPanel
// and this file's wireCommentUI both do); the shared body-level
// MouseMove/MouseUp pair below is itself only ever registered once
// (ed.panelDragMoveWired guards it) regardless of how many times this
// is called, since it's generic over whichever panel ed.panelDrag.Panel
// currently names -- registering it again per panel would double- (or
// triple-, ...) apply every subsequent drag's own delta.
//
// Deliberately a single persistent MouseMove/MouseUp pair on the whole
// document body guarded by ed.panelDrag's own nil check -- not a fresh
// AddEventListener/RemoveEventListener pair added and torn down on
// every individual drag, which is exactly the leak shape task #190/
// #191 eliminated everywhere else in this codebase (a new js.Func
// handed to AddEventListener on every MouseDown, over a dialog a user
// might open/drag/close hundreds of times in a session). MouseMove is
// wired on the body, not the panel itself: a fast drag can easily move
// the pointer past the panel's own (fairly small) bounds mid-drag, and
// these dialogs aren't confined to the canvas the way dragFrame is.
func (ed *editor) wirePanelDrag(handleID, panelID string) {
	handle := ed.element(handleID)
	handle.OnMouseDown(func(evt html.MouseEvent) {
		if evt.Button != 0 {
			return
		}
		evt.PreventDefault()
		rect := ed.element(panelID).BoundingRect()
		ed.panelDrag = &panelDragState{
			Panel:        panelID,
			StartClientX: evt.X, StartClientY: evt.Y,
			StartLeft: rect.Left, StartTop: rect.Top,
		}
		ed.element(panelID).ClassListAdd("dragging")
	})
	if ed.panelDragMoveWired {
		return
	}
	ed.panelDragMoveWired = true
	body := ed.document.Body()
	body.OnMouseMove(func(evt html.MouseEvent) {
		if ed.panelDrag == nil {
			return
		}
		st := ed.panelDrag
		panel := ed.element(st.Panel)
		left := st.StartLeft + (evt.X - st.StartClientX)
		top := st.StartTop + (evt.Y - st.StartClientY)
		panel.Style().Set("left", itoa(int(left))+"px")
		panel.Style().Set("top", itoa(int(top))+"px")
		panel.Style().Set("right", "auto")
		panel.Style().Set("transform", "none") // see positionPanelNearSelection's own doc comment on this
	})
	body.OnMouseUp(func(evt html.MouseEvent) {
		if ed.panelDrag == nil {
			return
		}
		ed.element(ed.panelDrag.Panel).ClassListRemove("dragging")
		ed.panelDrag = nil
	})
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
		// The whole div keeps ONE click listener -- jump to the
		// comment's own canvas anchor -- exactly as it always did:
		// Playwright (and a real pointer) can click anywhere inside the
		// div's own box, including empty space past a short line's own
		// last glyph, that no individual segment's own span actually
		// covers, so the click target has to stay the whole container,
		// not each segment separately. A #ref/link span (task: rich
		// comment text) needs a *different* action instead, which is
		// why commentSegmentNode gives each of those its own nested
		// listener that calls stopPropagation -- without it, a real DOM
		// click on a nested span still bubbles up and would fire this
		// div's own listener too, immediately jumping-and-closing right
		// after the ref/link's own action.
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
		for _, seg := range model.CommentSegments(c.Text, ed.doc.Comments) {
			text.AppendChild(ed.commentSegmentNode(seg))
		}
		item.AppendChild(text)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("comment-actions")

		resolveLabel, resolveTitle := "Resolve", "Mark this comment resolved"
		if c.Resolved {
			resolveLabel, resolveTitle = "Reopen", "Reopen this comment"
		}
		resolveBtn, resolveFn := ed.newButton(resolveLabel, resolveTitle, func() {
			ed.doc.SetCommentResolved(c.ID, !c.Resolved)
			ed.renderComments()
			ed.redraw()
			ed.save()
		})
		ed.commentsListFuncs = append(ed.commentsListFuncs, resolveFn)
		actions.AppendChild(resolveBtn)

		editBtn, editFn := ed.newButton("Edit", "Edit this comment's own text", func() {
			ed.editComment(c.ID, c.Text)
		})
		ed.commentsListFuncs = append(ed.commentsListFuncs, editFn)
		actions.AppendChild(editBtn)

		deleteBtn, deleteFn := ed.newButton("Delete", "Delete this comment", func() {
			ed.doc.DeleteComment(c.ID)
			ed.renderComments()
			ed.redraw()
			ed.save()
		})
		ed.commentsListFuncs = append(ed.commentsListFuncs, deleteFn)
		actions.AppendChild(deleteBtn)

		item.AppendChild(actions)
		list.AppendChild(item)
	}
}

// stopPropagationFuncOf adapts fn (a handler that needs no argument of
// its own) into a js.Func that, unlike jsFuncOf's plain version, first
// calls the real DOM event's own stopPropagation -- for a click
// listener on an element nested inside another element that ALSO has
// its own "click" listener (renderComments' own text div, wrapping a
// #ref/link span from commentSegmentNode below), a real click bubbles
// up through the DOM by default, so without this the outer listener
// would still fire right after this one, immediately undoing/
// conflicting with whatever this one just did (jumping to the
// comment's own anchor and closing the panel right after a #ref/link
// click, say).
func stopPropagationFuncOf(fn func()) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			args[0].Call("stopPropagation")
		}
		fn()
		return nil
	})
}

// commentSegmentNode builds one real DOM node for seg (a piece of a
// comment's own model.CommentSegments-parsed Text, task: rich comment
// text): a styled <span> for a mention/bold/italic/strikethrough run,
// a clickable <span> for a #ref (revealComment) or a Markdown/auto-
// linked URL (window.open, the same "_blank"/"noopener" pattern
// canvascontextmenu.go's own Open Link action already uses for the
// document body's own real links, not a raw <a> tag), or a plain
// <span> for ordinary prose. Every other segment kind carries no click
// listener of its own at all -- renderComments' own single click
// listener on the whole text div already covers them (a real DOM
// click anywhere inside an element's own box, including empty space
// past a short line's last glyph that no span itself covers, bubbles
// up to that div regardless), so only SegRef/SegLink need their own
// nested listener (via stopPropagationFuncOf, so their own click
// doesn't also bubble up into that same jump-to-anchor listener).
func (ed *editor) commentSegmentNode(seg model.CommentSegment) *html.Element {
	span := ed.document.CreateElement("span")
	span.SetTextContent(seg.Text)
	switch seg.Kind {
	case model.SegMentionEmail:
		span.ClassListAdd("comment-mention")
	case model.SegMentionMe:
		span.ClassListAdd("comment-mention", "comment-mention-me")
	case model.SegMentionHere:
		span.ClassListAdd("comment-mention", "comment-mention-here")
	case model.SegRef:
		span.ClassListAdd("comment-ref")
		target := seg.RefTarget
		refFn := stopPropagationFuncOf(func() { ed.revealComment(target) })
		ed.commentsListFuncs = append(ed.commentsListFuncs, refFn)
		span.AddEventListener("click", refFn)
		return span
	case model.SegBold:
		span.ClassListAdd("comment-bold")
	case model.SegItalic:
		span.ClassListAdd("comment-italic")
	case model.SegStrike:
		span.ClassListAdd("comment-strike")
	case model.SegLink:
		span.ClassListAdd("comment-link")
		href := seg.Href
		linkFn := stopPropagationFuncOf(func() { js.Global().Call("open", href, "_blank", "noopener") })
		ed.commentsListFuncs = append(ed.commentsListFuncs, linkFn)
		span.AddEventListener("click", linkFn)
		return span
	}
	return span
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
