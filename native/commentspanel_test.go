package native

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// commentsPanelTestDoc builds a *DocState whose real document text is
// "Hello native world" with a real selection over "native" (6..12) --
// a real range for AddComment to anchor to, the same reasoning
// findPanelTestDoc's own doc comment gives for using real, deliberately
// shaped text rather than NewDocState's own seeded "Hello from
// native!" sentence.
func commentsPanelTestDoc(replica string) *DocState {
	doc := NewDocState(replica)
	doc.Doc.SelectAll()
	doc.Doc.Delete()
	doc.Doc.Insert("Hello native world")
	doc.Doc.Anchor, doc.Doc.Cursor = 6, 12 // "native"
	return doc
}

// TestCommentsPanelNodeReflectsFilterActiveState proves CommentsPanelNode
// derives each filter tab's own "active" class from cs.Filter, mirrors
// TestFindPanelNodeReflectsToggleState's own posture for FindPanel.
func TestCommentsPanelNodeReflectsFilterActiveState(t *testing.T) {
	doc := NewDocState("comments-node-filter-test")
	cs := &CommentsState{Filter: model.CommentFilterOpen}
	n := CommentsPanelNode(doc, cs)

	open, ok := findNodeByID(n, "comments-filter-open")
	if !ok {
		t.Fatal(`no node with id "comments-filter-open" in CommentsPanelNode's own tree`)
	}
	if !strings.Contains(classOf(open), "active") {
		t.Fatalf("comments-filter-open class = %q, want it to contain \"active\"", classOf(open))
	}

	all, ok := findNodeByID(n, "comments-filter-all")
	if !ok {
		t.Fatal(`no node with id "comments-filter-all"`)
	}
	if strings.Contains(classOf(all), "active") {
		t.Fatalf("comments-filter-all class = %q, want no \"active\" (Open is the active tab)", classOf(all))
	}
}

// TestCommentsPanelNodeShowsEmptyStateMessages proves CommentsPanelNode's
// own two empty-state messages -- mirrors renderComments' own split
// between "no comments at all" and "none match this filter".
func TestCommentsPanelNodeShowsEmptyStateMessages(t *testing.T) {
	doc := commentsPanelTestDoc("comments-node-empty-test")
	cs := &CommentsState{Filter: model.CommentFilterAll}
	n := CommentsPanelNode(doc, cs)
	list, ok := findNodeByID(n, "comments-list")
	if !ok {
		t.Fatal(`no node with id "comments-list"`)
	}
	if got, want := textOf(list), "No comments yet"; got != want {
		t.Fatalf("comments-list text with zero comments = %q, want %q", got, want)
	}

	doc.Doc.AddComment("a real comment", commentAuthorName)
	cs.Filter = model.CommentFilterResolved
	n2 := CommentsPanelNode(doc, cs)
	list2, _ := findNodeByID(n2, "comments-list")
	if got, want := textOf(list2), "No comments match this filter"; got != want {
		t.Fatalf("comments-list text with an unresolved comment under the Resolved filter = %q, want %q", got, want)
	}
}

// TestCommentsPanelNodeRendersRealCommentsFilteredByTab proves
// CommentsPanelNode actually lists doc's own real comments, filtered
// through cs.Filter, each showing its own author/text -- mirrors
// renderComments' own per-item author/text divs.
func TestCommentsPanelNodeRendersRealCommentsFilteredByTab(t *testing.T) {
	doc := commentsPanelTestDoc("comments-node-list-test")
	id := doc.Doc.AddComment("hello @nobody@example.com", commentAuthorName)
	if id == "" {
		t.Fatal("AddComment returned \"\" -- want a real id from a real selection")
	}
	doc.Doc.SetCommentResolved(id, true)

	open := &CommentsState{Filter: model.CommentFilterOpen}
	nOpen := CommentsPanelNode(doc, open)
	if _, ok := findNodeByID(nOpen, "comment-item-"+id); ok {
		t.Fatal("resolved comment appears under the Open filter, want it excluded")
	}

	resolved := &CommentsState{Filter: model.CommentFilterResolved}
	nResolved := CommentsPanelNode(doc, resolved)
	item, ok := findNodeByID(nResolved, "comment-item-"+id)
	if !ok {
		t.Fatal("resolved comment missing under the Resolved filter")
	}
	if !strings.Contains(textOf(item), commentAuthorName) {
		t.Fatalf("comment item text = %q, want it to contain the author %q", textOf(item), commentAuthorName)
	}
	textNode, ok := findNodeByID(item, "comment-text-"+id)
	if !ok {
		t.Fatal(`no node with id "comment-text-<id>" inside the comment item`)
	}
	if !strings.Contains(textOf(textNode), "hello") {
		t.Fatalf("comment text = %q, want it to contain the real comment body", textOf(textNode))
	}
}

// TestCommentItemNodeHighlightsMentions proves commentItemNode runs a
// comment's own text through model.CommentSegments, wrapping a mention
// in its own "comment-mention" span -- mirrors renderComments' own
// per-segment loop (task #138).
func TestCommentItemNodeHighlightsMentions(t *testing.T) {
	c := model.Comment{ID: "c1", Author: "You", Text: "cc @sam@example.com please"}
	n := commentItemNode(c, []model.Comment{c})
	textNode, ok := findNodeByID(n, "comment-text-c1")
	if !ok {
		t.Fatal(`no node with id "comment-text-c1"`)
	}
	var mention gox.Node
	var found bool
	for _, child := range textNode.Children {
		if strings.Contains(classOf(child), "comment-mention") {
			mention, found = child, true
		}
	}
	if !found {
		t.Fatalf("no child with class \"comment-mention\" inside comment-text-c1, children: %+v", textNode.Children)
	}
	if got, want := textOf(mention), "@sam@example.com"; got != want {
		t.Fatalf("mention span text = %q, want %q", got, want)
	}
}

// commentsPanelFrame lays out ToolbarNode(), (if commentOpen)
// ui.CommentPanel() via RenderCommentPanel, and (if commentsOpen)
// CommentsPanelNode via RenderCommentsPanel through renderer/router
// against w -- mirrors findPanelFrame's own combined-tree shape, since
// WireToolbarAddCommentButton/WireToolbarCommentsButton are registered
// against the toolbar and WireCommentPanel/WireCommentsPanel against
// their own panels.
func commentsPanelFrame(t *testing.T, w *headless.Window, renderer *goxgio.Renderer, th *material.Theme, router *input.Router, doc *DocState, cs *CommentsState, commentOpen, commentsOpen bool) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	renderer.Layout(gtx, th, ToolbarNode())
	if commentOpen {
		renderer.Layout(gtx, th, ui.CommentPanel())
	}
	if commentsOpen {
		renderer.Layout(gtx, th, CommentsPanelNode(doc, cs))
	}
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestWireToolbarAddCommentButtonRequiresSelection proves
// WireToolbarAddCommentButton mirrors openCommentPanel's own no-op
// guard: a real click with no selection live never opens the dialog,
// but the identical click with a real selection does.
func TestWireToolbarAddCommentButtonRequiresSelection(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("comment-toolbar-noselect-test")
	doc.Doc.Cursor, doc.Doc.Anchor = 0, 0 // collapsed: no selection
	text := "stale"
	var opened bool
	WireToolbarAddCommentButton(renderer, doc, &text, func() { opened = true })

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, nil, false, false)

	if !renderer.Click("toolbar-add-comment") {
		t.Fatal(`Click("toolbar-add-comment"): no clickable registered for that id after the first Layout`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, nil, false, false)
	if opened {
		t.Fatal("onOpen fired despite no selection -- want a no-op, mirroring openCommentPanel's own guard")
	}
	if text != "stale" {
		t.Fatalf("text = %q, want it untouched (\"stale\") since the click was a no-op", text)
	}

	doc.Doc.Anchor, doc.Doc.Cursor = 0, 5
	if !renderer.Click("toolbar-add-comment") {
		t.Fatal(`Click("toolbar-add-comment"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, nil, false, false)
	if !opened {
		t.Fatal("onOpen never fired despite a real selection")
	}
	if text != "" {
		t.Fatalf("text = %q, want \"\" after a real open (openCommentPanel's own reset)", text)
	}
}

// TestWireCommentPanelInsertNoOpWhenTextEmpty proves commit-comment
// mirrors commitCommentPanel's own empty-text guard: a real click on
// comment-insert with no typed text never adds a comment or closes the
// panel.
func TestWireCommentPanelInsertNoOpWhenTextEmpty(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comment-insert-empty-test")
	text := ""
	var closed bool
	WireCommentPanel(renderer, doc, &text, func() { closed = true })

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, nil, true, false)

	before := len(doc.Doc.Comments)
	if !renderer.Click("comment-insert") {
		t.Fatal(`Click("comment-insert"): no clickable registered for that id after the first Layout`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, nil, true, false)

	if closed {
		t.Fatal("onClose fired despite empty text -- want a no-op")
	}
	if len(doc.Doc.Comments) != before {
		t.Fatalf("len(doc.Doc.Comments) = %d, want %d (no comment added)", len(doc.Doc.Comments), before)
	}
}

// TestCommentTextTypingThenInsertAddsRealCommentAndRecordsUndo proves
// the full real Add Comment flow end to end: a real key.EditEvent typed
// into the real "comment-text" textarea (now a real editable
// widget.Editor via goxgio's own new textarea support, see
// gojiberry/goxgio/render.go's own doc comment), routed through
// WireCommentPanel's own "change" handler, then a real click on
// comment-insert -- mirrors TestFindQueryTypingFindsRealMatches' own
// Focus-then-type mechanics.
func TestCommentTextTypingThenInsertAddsRealCommentAndRecordsUndo(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comment-insert-real-test")
	text := ""
	var closed bool
	WireCommentPanel(renderer, doc, &text, func() { closed = true })

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	frame := func() {
		renderer.Layout(gtx, th, ToolbarNode())
		renderer.Layout(gtx, th, ui.CommentPanel())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Focus("comment-text") {
		t.Fatal(`Focus("comment-text"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "please check this"})
	gtx.Reset()
	frame()

	if text != "please check this" {
		t.Fatalf("text = %q, want %q", text, "please check this")
	}

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go
	if !renderer.Click("comment-insert") {
		t.Fatal(`Click("comment-insert"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()

	if !closed {
		t.Fatal("onClose never fired after a real Insert click with real text")
	}
	if len(doc.Doc.Comments) != 1 {
		t.Fatalf("len(doc.Doc.Comments) = %d, want 1", len(doc.Doc.Comments))
	}
	if got, want := doc.Doc.Comments[0].Text, "please check this"; got != want {
		t.Fatalf("doc.Doc.Comments[0].Text = %q, want %q", got, want)
	}
	if got, want := doc.Doc.Comments[0].Author, commentAuthorName; got != want {
		t.Fatalf("doc.Doc.Comments[0].Author = %q, want %q", got, want)
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d (a real undo point)", len(doc.History()), historyBefore+1)
	}
}

// TestWireCommentsPanelFilterTabsFireThroughRealClick proves each of
// the four filter tabs actually switches cs.Filter through a real
// click -- mirrors wireCommentFilterTabs' own per-tab wiring.
func TestWireCommentsPanelFilterTabsFireThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("comments-filter-click-test")
	cs := &CommentsState{Filter: model.CommentFilterAll}
	WireCommentsPanel(renderer, doc, cs, &PromptState{}, func() {})

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if !renderer.Click("comments-filter-resolved") {
		t.Fatal(`Click("comments-filter-resolved"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if cs.Filter != model.CommentFilterResolved {
		t.Fatalf("cs.Filter = %q, want %q after clicking the Resolved tab", cs.Filter, model.CommentFilterResolved)
	}
}

// TestWireCommentsPanelResolveAndDeleteFireThroughRealClick proves the
// per-comment Resolve/Delete buttons fire through real clicks against
// real per-comment ids, actually mutate doc.Doc.Comments, and record a
// real undo point each -- mirrors renderComments' own resolveBtn/
// deleteBtn handlers, and this file's own package doc comment on why
// re-registering per-comment handlers every frame is safe.
func TestWireCommentsPanelResolveAndDeleteFireThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comments-resolve-delete-test")
	id := doc.Doc.AddComment("needs review", commentAuthorName)
	cs := &CommentsState{Filter: model.CommentFilterAll}
	WireCommentsPanel(renderer, doc, cs, &PromptState{}, func() {})

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go
	if !renderer.Click("comment-resolve-" + id) {
		t.Fatal(`Click("comment-resolve-<id>"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	i := doc.Doc.CommentIndex(id)
	if i < 0 || !doc.Doc.Comments[i].Resolved {
		t.Fatal("comment not marked Resolved after a real click on comment-resolve-<id>")
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after Resolve (a real undo point)", len(doc.History()), historyBefore+1)
	}

	historyBefore = len(doc.History())
	time.Sleep(750 * time.Millisecond)
	if !renderer.Click("comment-delete-" + id) {
		t.Fatal(`Click("comment-delete-<id>"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if doc.Doc.CommentIndex(id) >= 0 {
		t.Fatal("comment still present after a real click on comment-delete-<id>")
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after Delete (a real undo point)", len(doc.History()), historyBefore+1)
	}
}

// TestWireCommentsPanelEditOpensPromptFiresThroughRealClick proves the
// Edit button (task #107, Phase 49) opens a real prompt seeded with
// the comment's own current text, and that answering it calls
// Document.SetCommentText and records a real undo point -- mirrors
// editor/comment.go's own editComment end to end, through a real click
// on "comment-edit-<id>" (not a direct OpenEditCommentPrompt call).
func TestWireCommentsPanelEditOpensPromptFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comments-edit-test")
	id := doc.Doc.AddComment("needs review", commentAuthorName)
	cs := &CommentsState{Filter: model.CommentFilterAll}
	ps := &PromptState{}
	WireCommentsPanel(renderer, doc, cs, ps, func() {})

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if !renderer.Click("comment-edit-" + id) {
		t.Fatal(`Click("comment-edit-<id>"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if !ps.Visible() {
		t.Fatal("prompt not opened after a real click on comment-edit-<id>")
	}
	if ps.Title != "Edit comment" {
		t.Fatalf("ps.Title = %q, want the real Edit comment prompt title", ps.Title)
	}
	if ps.Value != "needs review" {
		t.Fatalf("ps.Value = %q, want the comment's own current text %q", ps.Value, "needs review")
	}

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go
	promptRespond(ps, "looks good now", true)

	i := doc.Doc.CommentIndex(id)
	if i < 0 || doc.Doc.Comments[i].Text != "looks good now" {
		t.Fatalf("comment text after answering the prompt = %+v, want Text %q", doc.Doc.Comments[i], "looks good now")
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after Edit (a real undo point)", len(doc.History()), historyBefore+1)
	}
}

// TestWireCommentsPanelClickToJumpSelectsCommentRangeAndCloses proves
// clicking a comment's own text div moves the real cursor to the
// comment's own anchor start and closes the sidebar -- mirrors
// renderComments' own textFn exactly, including its own real behavior
// of collapsing the cursor to CommentRange's own lo (not selecting the
// full range), the sidebar -> canvas direction of task #139's
// click-to-jump.
func TestWireCommentsPanelClickToJumpSelectsCommentRangeAndCloses(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comments-jump-test")
	id := doc.Doc.AddComment("about this word", commentAuthorName)
	cs := &CommentsState{Filter: model.CommentFilterAll}
	var closed bool
	WireCommentsPanel(renderer, doc, cs, &PromptState{}, func() { closed = true })

	// Move the selection elsewhere first, so a real jump is observable.
	doc.Doc.Cursor, doc.Doc.Anchor = 0, 0

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if !renderer.Click("comment-text-" + id) {
		t.Fatal(`Click("comment-text-<id>"): no clickable registered for that id`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	wantLo, _, ok := doc.Doc.CommentRange(id)
	if !ok {
		t.Fatal("CommentRange returned ok=false for a real comment id")
	}
	if doc.Doc.Cursor != wantLo || doc.Doc.Anchor != wantLo {
		t.Fatalf("Cursor/Anchor = %d/%d, want both %d (the comment's own anchor start)", doc.Doc.Cursor, doc.Doc.Anchor, wantLo)
	}
	if !closed {
		t.Fatal("onClose never fired after a real click-to-jump")
	}
}

// TestWireCommentsPanelRefClickSwitchesToAllFilterWithoutJumping proves
// a #<N> ref span (task: rich comment text) fires its own separate
// "comment-ref-<id>-<i>" click (switching cs.Filter to All, this
// platform's own partial revealComment -- see commentSegmentNode's own
// doc comment for the disclosed ScrollIntoView gap) rather than the
// surrounding text div's "jump to my own anchor" handler: the nested
// Clickable this relies on (layoutDivContent wrapping a div's own
// children, including a nested clickable span, inside its own
// Clickable) must not let the outer div's handler also fire for the
// exact same click.
func TestWireCommentsPanelRefClickSwitchesToAllFilterWithoutJumping(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := commentsPanelTestDoc("comments-ref-test")
	firstID := doc.Doc.AddComment("the original point", commentAuthorName)
	doc.Doc.Anchor, doc.Doc.Cursor = 0, 5 // "Hello" -- a fresh range for the second AddComment
	secondID := doc.Doc.AddComment("see #1 for context", commentAuthorName)
	_ = firstID

	cs := &CommentsState{Filter: model.CommentFilterOpen}
	WireCommentsPanel(renderer, doc, cs, &PromptState{}, func() {})

	doc.Doc.Cursor, doc.Doc.Anchor = 0, 0 // so a wrongly-fired jump would be observable

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	refID := "comment-ref-" + secondID + "-1" // segment index 1: "see " (0), "#1" (1), " for context" (2)
	if !renderer.Click(refID) {
		t.Fatalf("Click(%q): no clickable registered for that id", refID)
	}
	commentsPanelFrame(t, w, renderer, th, &router, doc, cs, false, true)

	if cs.Filter != model.CommentFilterAll {
		t.Fatalf("cs.Filter = %q after a #ref click, want %q", cs.Filter, model.CommentFilterAll)
	}
	if doc.Doc.Cursor != 0 || doc.Doc.Anchor != 0 {
		t.Fatalf("Cursor/Anchor = %d/%d after a #ref click, want both 0 (the surrounding text's own jump-to-anchor handler must not also fire)", doc.Doc.Cursor, doc.Doc.Anchor)
	}
}

// TestWireToolbarCommentsButtonOpensCommentsPanel mirrors
// TestToolbarFindButtonOpensFindPanel exactly, for
// WireToolbarCommentsButton/toolbar-comments.
func TestWireToolbarCommentsButtonOpensCommentsPanel(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var opened bool
	WireToolbarCommentsButton(renderer, func() { opened = true })

	var router input.Router
	commentsPanelFrame(t, w, renderer, th, &router, nil, nil, false, false)

	if opened {
		t.Fatal("onOpen fired before any click")
	}
	if !renderer.Click("toolbar-comments") {
		t.Fatal(`Click("toolbar-comments"): no clickable registered for that id after the first Layout`)
	}
	commentsPanelFrame(t, w, renderer, th, &router, nil, nil, false, false)

	if !opened {
		t.Fatal("WireToolbarCommentsButton's onOpen never fired after a real click on \"toolbar-comments\"")
	}
}
