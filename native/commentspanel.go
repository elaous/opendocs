// commentspanel.go mounts ui.CommentPanel() (the Add Comment dialog)
// and ui.CommentsPanel() (the review-comments sidebar) with real
// content: a direct port of editor/comment.go's own
// openCommentPanel/commitCommentPanel/openCommentsPanel/
// wireCommentFilterTabs/setCommentsFilter/renderComments against the
// identical portable editor/model methods (Document.AddComment/
// HasSelection/SetCommentResolved/DeleteComment/CommentRange,
// model.FilterComments/CommentSegments) real wasm-only glue already
// calls -- same steps, same order, no new comment logic here, only a
// new caller of logic that already existed and was already portable.
//
// Comments sidebar items are built fresh every frame from
// doc.Doc.Comments (filtered through cs.Filter), the same
// "rebuild the tree, don't mutate a live DOM" posture every other
// panel in this thread takes -- see historypanel.go's own doc comment
// for why. Each item's own Resolve/Delete buttons carry a per-comment
// id ("comment-resolve-"+c.ID etc.), re-registered by WireCommentsPanel
// every frame: goxgio.Renderer.On's own doc comment (render.go)
// confirms re-registering the same id+event just replaces the handler,
// and every native.WireXxx call already happens once per frame from
// cmd/native/main.go's own FrameEvent case -- so a comment added or
// removed since the last frame is wired correctly with no separate
// invalidation step, the same reasoning already applies to
// commentFilterTabIDs' four static ids below.
//
// commentAuthorName is always "You": native has no signed-in-user
// concept the way editor/identity.go's own ed.currentUser does (OIDC
// sign-in is wasm-only, session-cookie-based), so every comment added
// here carries the same fallback name commentAuthorName's own "nobody
// signed in" case does on the real web build. For the same reason, the
// "To Me" filter tab's own myEmail argument to model.FilterComments is
// always "" here -- mentionsUser never matches anything, exactly the
// behavior commentAuthorEmail's own "ed.currentUser == nil" case
// already produces on the real web build too.
//
// Two real goxgio (gojiberry) gaps blocked a faithful port and were
// closed as part of this phase, not worked around: ui.CommentPanel()'s
// own "comment-text" field is a real <textarea>, which goxgio's own
// Layout previously had no case for at all (it silently fell to the
// generic "unrecognized tag: still lay out children" default -- no
// widget.Editor, so no real typing, no Focus, no change event ever);
// and renderComments' own #comment-item-<id> text div is a real click
// target with no nested <button>, which only "button" ever registered
// a Clickable for. See gojiberry/goxgio/render.go's own updated package
// doc comment for both: textarea now shares input's own layoutInput
// plumbing (SingleLine forced false), and any div carrying a real click
// handler (Attr or Renderer.On) now gets the identical persisted
// widget.Clickable treatment button already had, wrapping its content
// rather than replacing it (so a div's other children, e.g. a nested
// mention span, still render -- unlike routing the same content through
// a "button" node instead, which would have discarded anything but its
// own direct text via textOf).
//
// As of task #107 Phase 49, Edit comment is done too: editComment's
// own ed.promptText modal-prompt mechanism now has a real native
// equivalent (native/prompt.go, built for Phase 48's own Explode
// tool) -- OpenEditCommentPrompt below is this file's own thin caller
// of it, mirroring editComment's own shape exactly.
//
// Deliberately out of scope this phase (disclosed, not silently
// dropped):
//   - The hover tooltip (showCommentPreview/hideCommentPreview, task
//     #139) -- needs pointer-move tracking interact.go doesn't have,
//     same reasoning CommentPreviewNode stays in panels.go's own
//     remainingPanels table rather than getting real content here.
//   - @mention autocomplete and email notification -- out of scope on
//     both platforms per mention.go's own doc comment; only the
//     highlighting half (CommentSegments) is real here, same as on the
//     real web build.
package native

import (
	"strconv"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/ui"
)

// commentAuthorName is every new comment's own Author field -- see
// this file's own package doc comment for why it's always "You" here.
const commentAuthorName = "You"

// CommentsState holds the sidebar's own current filter tab -- the
// native equivalent of ed.commentsFilter, seeded to the same default
// commentfilter.go's own DefaultCommentFilter gives the real web
// build.
type CommentsState struct {
	Filter string
}

// commentFilterTabIDs maps each commentfilter.go filter value onto its
// own tab button's id -- comment.go's own table, reused verbatim (same
// four ids ui.CommentsPanel()'s own commentFilterTab calls already
// authored).
var commentFilterTabIDs = map[string]string{
	model.CommentFilterAll:      "comments-filter-all",
	model.CommentFilterToMe:     "comments-filter-tome",
	model.CommentFilterOpen:     "comments-filter-open",
	model.CommentFilterResolved: "comments-filter-resolved",
}

// commentButton mirrors editor/ui/toolbar.gox.go's own unexported btn
// helper (package ui, not reusable from here) -- a plain button whose
// content is its own label text.
func commentButton(id, title, label string) gox.Node {
	attrs := []gox.Attr{gox.A("id", id)}
	if title != "" {
		attrs = append(attrs, gox.A("title", title))
	}
	return gox.El("button", attrs, gox.Text(label))
}

// commentSegmentNode mirrors editor/comment.go's own commentSegmentNode
// for one model.CommentSegment: a styled span for a mention/bold/
// italic/strikethrough run, or plain text otherwise. Every kind except
// SegRef renders inert here -- a plain "span" carrying only text
// children renders as a bare material.Label with no click wiring at
// all, regardless of any r.On(id, "click", ...) registration
// (goxgio/render.go's own Layout: only "div" (layoutDivContent) and
// "button" (layoutButton) ever check for/wrap a click handler in a
// real widget.Clickable), so SegRef renders as a real "button" node
// instead (commentButton, the same helper Resolve/Edit/Delete already
// use) -- a small clickable "#<N>" pill, not a plain inline span, a
// real (if visually blunter than the web build's own inline anchor-
// styled span) tradeoff for actually being interactive here. Its own
// id ("comment-ref-"+itemID+"-"+i) is wired in WireCommentsPanel,
// switching to the All filter tab the same way the real web build's
// own revealComment does (see that wiring's own doc comment for the
// one real gap: no ScrollIntoView equivalent exists here). SegLink (a
// Markdown/auto-linked URL) is deliberately NOT wired to anything
// here: native has no "open an external URL" mechanism anywhere yet
// (unlike canvascontextmenu.go's own js.Global().Call("open", ...) on
// the real web build) -- a real, disclosed gap, not silently dropped;
// the link still renders with its own distinct class so it's visually
// recognizable even though clicking it does nothing yet.
func commentSegmentNode(seg model.CommentSegment, itemID string, i int) gox.Node {
	class := ""
	switch seg.Kind {
	case model.SegMentionEmail:
		class = "comment-mention"
	case model.SegMentionMe:
		class = "comment-mention comment-mention-me"
	case model.SegMentionHere:
		class = "comment-mention comment-mention-here"
	case model.SegRef:
		id := "comment-ref-" + itemID + "-" + strconv.Itoa(i)
		return commentButton(id, "Jump to comment "+seg.Text, seg.Text)
	case model.SegBold:
		class = "comment-bold"
	case model.SegItalic:
		class = "comment-italic"
	case model.SegStrike:
		class = "comment-strike"
	case model.SegLink:
		class = "comment-link"
	default:
		return gox.Text(seg.Text)
	}
	return gox.El("span", []gox.Attr{gox.A("class", class)}, gox.Text(seg.Text))
}

// commentItemNode mirrors renderComments' own per-comment item: an
// author div, a text div whose content is c.Text run through
// model.CommentSegments (mention/#ref/bold/italic/strikethrough/link
// spans, same as the real web build's own loop -- commentSegmentNode
// above), and an actions div with Resolve/Reopen, Edit, and Delete
// buttons -- the same order renderComments' own actions.AppendChild
// calls build them in. allComments is the document's own full,
// unfiltered Comment slice, passed straight through to
// model.CommentSegments for #<N> resolution (see that function's own
// doc comment on why it needs the stable, unfiltered order).
func commentItemNode(c model.Comment, allComments []model.Comment) gox.Node {
	class := "comment-item"
	if c.Resolved {
		class += " comment-resolved"
	}

	var textChildren []gox.Node
	for i, seg := range model.CommentSegments(c.Text, allComments) {
		textChildren = append(textChildren, commentSegmentNode(seg, c.ID, i))
	}

	resolveLabel, resolveTitle := "Resolve", "Mark this comment resolved"
	if c.Resolved {
		resolveLabel, resolveTitle = "Reopen", "Reopen this comment"
	}

	return gox.El("div", []gox.Attr{gox.A("id", "comment-item-"+c.ID), gox.A("class", class)},
		gox.El("div", []gox.Attr{gox.A("class", "comment-author")}, gox.Text(c.Author)),
		gox.El("div", []gox.Attr{gox.A("id", "comment-text-"+c.ID), gox.A("class", "comment-text")}, textChildren...),
		gox.El("div", []gox.Attr{gox.A("class", "comment-actions")},
			commentButton("comment-resolve-"+c.ID, resolveTitle, resolveLabel),
			commentButton("comment-edit-"+c.ID, "Edit this comment's own text", "Edit"),
			commentButton("comment-delete-"+c.ID, "Delete this comment", "Delete"),
		),
	)
}

// CommentsPanelNode returns ui.CommentsPanel()'s own real tree with its
// four filter tabs' "active" class state driven by cs.Filter and its
// #comments-list div's children replaced by doc's own real comments,
// filtered through cs.Filter -- mirrors renderComments' own empty-state
// split (no comments at all, versus none matching this filter).
func CommentsPanelNode(doc *DocState, cs *CommentsState) gox.Node {
	n := ui.CommentsPanel()
	for filter, id := range commentFilterTabIDs {
		n = setNodeClassActive(n, id, filter == cs.Filter)
	}

	comments := doc.Doc.Comments
	filtered := model.FilterComments(comments, cs.Filter, "")
	var items []gox.Node
	if len(filtered) == 0 {
		msg := "No comments yet"
		if len(comments) != 0 {
			msg = "No comments match this filter"
		}
		items = []gox.Node{gox.El("div", []gox.Attr{gox.A("class", "outline-empty")}, gox.Text(msg))}
	} else {
		for _, c := range filtered {
			items = append(items, commentItemNode(c, comments))
		}
	}
	return replaceChildByID(n, "comments-list", items)
}

// RenderCommentsPanel lays out CommentsPanelNode(doc, cs) via r.
func RenderCommentsPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer, doc *DocState, cs *CommentsState) layout.Dimensions {
	return r.Layout(gtx, th, CommentsPanelNode(doc, cs))
}

// RenderCommentPanel lays out the real, unmodified ui.CommentPanel()
// via r -- unlike CommentsPanelNode, CommentPanel's own tree needs no
// rebuilding at all (it's a single textarea plus two static buttons,
// same posture RenderMarginsPanel's own doc comment describes for
// MarginsPanel).
func RenderCommentPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, ui.CommentPanel())
}

// WireCommentPanel wires #comment-panel's own controls: mirrors
// wireCommentUI's own "comment-insert"/"comment-cancel" registrations.
// text is the panel's own live #comment-text value, captured the same
// way MarginsState's own fields are (goxgio has no way to read a
// widget.Editor's current text back out except through its own
// "change" event) -- WireToolbarAddCommentButton (below) is what resets
// it to "" and pushes that reset into the real widget on open, mirroring
// openCommentPanel's own SetValue("") call.
//
// commitCommentPanel's own text=="" guard (a stray Insert click can't
// add a blank comment) and its own hasSelection() re-check both carry
// over: AddComment needs a real selection to anchor to, and Insert
// could in principle be clicked after the panel opened but the
// selection collapsed some other way (no known trigger does that on
// native today, but the guard is free and matches the real web build's
// own belt-and-suspenders shape -- addComment's own doc comment,
// editor/model/comment.go, explains why AddComment itself already
// guards on HasSelection too).
func WireCommentPanel(r *goxgio.Renderer, doc *DocState, text *string, onClose func()) {
	r.On("comment-text", "change", func(e gox.Event) {
		*text = gox.EventValue[string](e)
	})
	r.On("comment-insert", "click", func(gox.Event) {
		if *text == "" || !doc.Doc.HasSelection() {
			return
		}
		doc.Doc.AddComment(*text, commentAuthorName)
		doc.RecordUndoPoint()
		onClose()
	})
	r.On("comment-cancel", "click", func(gox.Event) { onClose() })
}

// WireToolbarAddCommentButton registers onOpen to fire when Toolbar's
// own "toolbar-add-comment" button is clicked -- mirrors
// openCommentPanel exactly: a no-op with no selection to anchor to,
// else resets text and pushes that reset into the real widget via
// SetValue (the same "never show a stale value" reasoning
// OpenMarginsPanel's own doc comment gives) before opening.
func WireToolbarAddCommentButton(r *goxgio.Renderer, doc *DocState, text *string, onOpen func()) {
	r.On("toolbar-add-comment", "click", func(gox.Event) {
		if !doc.Doc.HasSelection() {
			return
		}
		*text = ""
		r.SetValue("comment-text", "")
		onOpen()
	})
}

// WireCommentsPanel wires every control inside CommentsPanelNode --
// mirrors wireCommentUI's own "comments-close" registration plus
// wireCommentFilterTabs/setCommentsFilter (the four filter tabs) plus
// renderComments' own per-item Resolve/Edit/Delete/click-to-jump
// handlers, re-registered fresh every frame (see this file's own
// package doc comment for why that's safe with no separate
// invalidation step). ps is threaded through to OpenEditCommentPrompt
// (task #107, Phase 49) the same way every other real caller of
// native/prompt.go's own OpenPrompt needs a live *PromptState to open
// against. onClose is the caller's own visibility toggle, same split
// every other WireXPanel in this thread already establishes.
func WireCommentsPanel(r *goxgio.Renderer, doc *DocState, cs *CommentsState, ps *PromptState, onClose func()) {
	r.On("comments-close", "click", func(gox.Event) { onClose() })

	for filter, id := range commentFilterTabIDs {
		filter := filter
		r.On(id, "click", func(gox.Event) { cs.Filter = filter })
	}

	for _, c := range doc.Doc.Comments {
		id := c.ID
		resolved := c.Resolved
		text := c.Text
		r.On("comment-resolve-"+id, "click", func(gox.Event) {
			doc.Doc.SetCommentResolved(id, !resolved)
			doc.RecordUndoPoint()
		})
		r.On("comment-edit-"+id, "click", func(gox.Event) {
			OpenEditCommentPrompt(r, ps, doc, id, text)
		})
		r.On("comment-delete-"+id, "click", func(gox.Event) {
			doc.Doc.DeleteComment(id)
			doc.RecordUndoPoint()
		})
		r.On("comment-text-"+id, "click", func(gox.Event) {
			lo, _, ok := doc.Doc.CommentRange(id)
			if !ok {
				return
			}
			doc.Doc.Cursor, doc.Doc.Anchor = lo, lo
			doc.Doc.ExtraCursors = nil
			onClose()
		})

		// One click handler per #ref span (task: rich comment text) --
		// each is its own real, separately-registered Clickable nested
		// inside "comment-text-"+id's own (see commentSegmentNode's own
		// doc comment for why that nesting is safe), so clicking a ref
		// switches to the All filter tab (revealing its target
		// regardless of which tab was active, the same half of the real
		// web build's own revealComment this can actually do) without
		// also firing the surrounding text's own click-to-jump-to-anchor
		// handler above. Real, disclosed gap: no ScrollIntoView
		// equivalent exists here, so (unlike revealComment) this doesn't
		// scroll the target into view within the list -- see
		// commentSegmentNode's own doc comment.
		for i, seg := range model.CommentSegments(text, doc.Doc.Comments) {
			if seg.Kind != model.SegRef {
				continue
			}
			refID := "comment-ref-" + id + "-" + strconv.Itoa(i)
			r.On(refID, "click", func(gox.Event) { cs.Filter = model.CommentFilterAll })
		}
	}
}

// OpenEditCommentPrompt mirrors editor/comment.go's own editComment
// exactly: opens native/prompt.go's own real modal titled "Edit
// comment", prefilled with current, and on a real (non-empty) answer,
// calls Document.SetCommentText then records a real undo point --
// mirrors editComment's own SetCommentText/renderComments/save()
// sequence (renderComments has no native counterpart to call:
// CommentsPanelNode already rebuilds fresh from doc.Doc.Comments every
// frame, same as every other dynamic panel in this thread). An empty
// or cancelled answer is a silent no-op, the same guard
// SetCommentText's own doc comment already describes one level down.
func OpenEditCommentPrompt(r *goxgio.Renderer, ps *PromptState, doc *DocState, id, current string) {
	OpenPrompt(r, ps, "Edit comment", current, func(answer string, ok bool) {
		if !ok || answer == "" {
			return
		}
		doc.Doc.SetCommentText(id, answer)
		doc.RecordUndoPoint()
	})
}

// WireToolbarCommentsButton registers onOpen to fire when Toolbar's
// own "toolbar-comments" button is clicked -- mirrors
// openCommentsPanel's own "show the panel" half; unlike the real web
// build's own releaseJSFuncs+renderComments call (resetting stale
// js.Func handles before rebuilding the list), native has no js.Func
// handles to release -- CommentsPanelNode already rebuilds fresh from
// doc.Doc.Comments every single frame, panel open or not.
func WireToolbarCommentsButton(r *goxgio.Renderer, onOpen func()) {
	r.On("toolbar-comments", "click", func(gox.Event) { onOpen() })
}
