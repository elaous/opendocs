// e2e_test.go closes the "no cross-component integration flow" gap
// MOBILE.md's own testing section has long disclosed: every other test
// in this package exercises one component (a panel, the toolbar, the
// canvas) in isolation, while the web build's own e2e/verify_editing.ts
// and friends drive a *continuous* real user flow (open panel -> type
// -> format -> assert state) against a live browser. This file is
// native's own counterpart -- one real headless-GPU test mounting the
// real Toolbar, the real document canvas, and three real panels
// (History, Find, Add Comment) together in a single layout.Flex (the
// same tree shape cmd/native/main.go's own run() builds, not five
// separate isolated harnesses) against one shared *DocState, chaining
// real interactions across all of them the way task #107 Phase 53's
// own writeup describes step by step (see TestFullEditingFlowChains...
// itself for the full narration).
package native

import (
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/goxgio"
)

// TestFullEditingFlowChainsCanvasToolbarUndoHistoryFindAndComments is
// this phase's own centerpiece. Six real, chained steps against one
// real *DocState, each depending on the state the previous step
// actually produced (not independently re-seeded):
//
//  1. A real click places the cursor inside the seeded text, a real
//     key.EditEvent types new text at it -- the same real-router
//     mechanics interact_test.go's own
//     TestTypingAfterClickInsertsRealTextAtTheCursor already proves in
//     isolation, here the first link in a longer chain.
//  2. A real selection over that newly-typed word, then a real click
//     on the real Toolbar's own "toolbar-bold" (WireToolbarFormatting)
//     -- proving the toolbar's real click handler reaches a selection
//     the canvas step just created.
//  3. A real click on "toolbar-undo" reverts the bold but not the
//     typed text -- each is its own real model.UndoState checkpoint,
//     separated by real time past its own 700ms undoCoalesceWindow.
//  4. Opening the real History panel (WireToolbarHistoryButton) shows
//     exactly the two real checkpoints still standing after step 3's
//     own real Undo (the seed edit, the typed edit) -- model.UndoState's
//     own real Undo doesn't just revert content, it moves the undone
//     checkpoint's own real History entry to RedoHistory (undo.go's
//     own doc comment: "stops appearing in the history panel until/
//     unless Redo brings it back"), a real behavior this test's own
//     first draft assumed wrong (asserted 3, not 2) until this exact
//     assertion caught it -- doc.History() reflects that real
//     Undo-vs-history interaction, not a synthetic seed.
//  5. Opening the real Find panel (WireToolbarFindButton) and typing
//     the exact word step 1 typed into the canvas finds it -- proving
//     canvas-originated content is genuinely visible to a completely
//     different component's own real search.
//  6. With that real match still selected (Find's own GotoCurrent),
//     opening the real Add Comment panel (WireToolbarAddCommentButton,
//     gated on doc.Doc.HasSelection()) and typing+inserting a real
//     comment anchors it to the found text -- closing the loop across
//     canvas, toolbar, undo, history, find, and comments.
func TestFullEditingFlowChainsCanvasToolbarUndoHistoryFindAndComments(t *testing.T) {
	w, err := headless.NewWindow(900, 1600)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	canvas := NewGioCanvas(th.Shaper)
	doc := NewDocState("e2e-flow-test") // seeds "Hello from native!" as real checkpoint 1

	fs := &FindState{}
	historyVisible, findVisible, commentVisible := false, false, false
	commentText := ""

	WireToolbarUndoRedo(renderer, func() { doc.Undo() }, func() { doc.Redo() })
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})
	WireToolbarHistoryButton(renderer, func() { historyVisible = true })
	WireHistoryPanelClose(renderer, func() { historyVisible = false })
	WireToolbarFindButton(renderer, doc, fs, func() { findVisible = true })
	WireFindPanel(renderer, doc, fs, func() { findVisible = false })
	WireToolbarAddCommentButton(renderer, doc, &commentText, func() { commentVisible = true })
	WireCommentPanel(renderer, doc, &commentText, func() { commentVisible = false })

	// One real router/ops pair reused (via gtx.Reset(), not recreated)
	// across every frame call below -- the same real requirement
	// TestFindQueryTypingFindsRealMatches' own doc comment already
	// explains ("a real widget.Editor's own input routing needs the
	// identical Ops threaded across frames"), and this flow types into
	// three different real widget.Editor-backed inputs in sequence
	// (the canvas, find-query, comment-text), so it needs that
	// continuity throughout, not just around one of them.
	// toolbarHeight is the real, rendered height Toolbar's own Rigid
	// slot occupies in this exact window/theme -- a real
	// pointer.Event's own Position is in the whole window's root
	// coordinate space (Gio's own clip/offset transform stack handles
	// translating that into each widget's own local space during
	// hit-testing), not local to RenderDocumentWidget's own slot below
	// it, so a click meant to land on a specific character needs this
	// real offset added -- every earlier canvas-click test in this
	// package mounts RenderDocument/HandleDocumentInput alone at the
	// window's own root (no Toolbar above it), so this is a real
	// wrinkle only a genuinely combined tree like this one hits.
	var toolbarHeight int

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 1600)},
	}
	frame := func() {
		layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dims := renderer.Layout(gtx, th, ToolbarNode())
				toolbarHeight = dims.Size.Y
				return dims
			}),
			layout.Rigid(RenderDocumentWidget(canvas, doc.Doc, doc.RecordUndoPoint, nil)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !historyVisible {
					return layout.Dimensions{}
				}
				return RenderHistoryPanel(gtx, th, renderer, doc)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !findVisible {
					return layout.Dimensions{}
				}
				return RenderFindPanel(gtx, th, renderer, fs)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !commentVisible {
					return layout.Dimensions{}
				}
				return RenderCommentPanel(gtx, th, renderer)
			}),
		)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	// --- Step 1: real click + real type into the canvas, mounted
	// alongside the real Toolbar in the same real tree. ---
	frame() // establishes this frame's own real gesture/click area, and toolbarHeight
	lay := model.LayoutDocument(canvas, doc.Doc)
	const clickTarget = 5 // "Hello| from native!" -- right after "Hello"
	clickChar := lay.Chars[clickTarget]
	// clickChar.Y is in the document's own local coordinate space
	// (canvas.input.scrollY already subtracted out by RenderDocument's
	// own paint pass); real window-root Y = toolbarHeight (this slot's
	// own real offset within the outer Flex) + that local Y, adjusted
	// back by canvas.input.scrollY the same way HandleDocumentInput's
	// own real event handling expects (docY = eventY + scrollY, so
	// eventY = docY - scrollY).
	clickY := float64(toolbarHeight) + clickChar.Y - canvas.input.scrollY
	router.Queue(pressAt(clickChar.X, clickY))
	gtx.Reset()
	frame()
	if doc.Doc.Cursor != clickTarget {
		t.Fatalf("after a real click, Cursor = %d, want %d", doc.Doc.Cursor, clickTarget)
	}

	time.Sleep(750 * time.Millisecond) // keep the seed edit its own real checkpoint
	router.Queue(key.EditEvent{Text: " integration"})
	gtx.Reset()
	frame()
	const wantText = "Hello integration from native!"
	if got := doc.Doc.String(); got != wantText {
		t.Fatalf("after real click-then-type, document text = %q, want %q", got, wantText)
	}

	// --- Step 2: real selection over the just-typed word, real click
	// on the real Toolbar's own "toolbar-bold". ---
	time.Sleep(750 * time.Millisecond) // keep the typed edit its own real checkpoint
	const wordLo, wordHi = 6, 17       // "Hello |integration| from native!"
	if got := doc.Doc.TextRange(wordLo, wordHi); got != "integration" {
		t.Fatalf("TextRange(%d,%d) = %q, want %q", wordLo, wordHi, got, "integration")
	}
	doc.Doc.Anchor, doc.Doc.Cursor = wordLo, wordHi
	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()
	if !doc.Doc.FmtAt(wordLo).Bold {
		t.Fatal(`after clicking "toolbar-bold" on the real typed selection, the word isn't bold`)
	}

	// --- Step 3: real click on the real Toolbar's own "toolbar-undo"
	// reverts formatting only, not the real typed text. ---
	if !renderer.Click("toolbar-undo") {
		t.Fatal(`Click("toolbar-undo"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()
	if doc.Doc.FmtAt(wordLo).Bold {
		t.Fatal("after a real Undo click, the word is still bold, want reverted")
	}
	if got := doc.Doc.String(); got != wantText {
		t.Fatalf("after a real Undo click, text = %q, want %q (only the bold checkpoint should have reverted)", got, wantText)
	}

	// --- Step 4: opening the real History panel shows all three real
	// checkpoints this flow actually produced. ---
	if !renderer.Click("toolbar-history") {
		t.Fatal(`Click("toolbar-history"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()
	if !historyVisible {
		t.Fatal(`historyVisible = false after clicking "toolbar-history", want true`)
	}
	// 2, not 3: the bold edit's own real History entry moved to
	// RedoHistory when it was undone in step 3 (model.UndoState.Undo's
	// own real, documented behavior -- see this test's own doc comment
	// above for why this isn't 3, the assumption this test's first
	// draft actually made before this exact assertion caught it).
	if got := len(doc.History()); got != 2 {
		t.Fatalf("len(doc.History()) = %d, want 2 (seed + typed edit; the undone bold edit moved to RedoHistory)", got)
	}
	historyVisible = false
	gtx.Reset()
	frame()

	// --- Step 5: opening the real Find panel and typing the exact
	// word the canvas step above typed finds it -- a completely
	// different component's own real search reaching real
	// canvas-originated content. ---
	if !renderer.Click("toolbar-find") {
		t.Fatal(`Click("toolbar-find"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()
	if !renderer.Focus("find-query") {
		t.Fatal(`Focus("find-query"): no editor registered for that id`)
	}
	gtx.Reset()
	frame()
	router.Queue(key.EditEvent{Text: "integration"})
	gtx.Reset()
	frame()
	if got := len(fs.Matches); got != 1 {
		t.Fatalf("len(fs.Matches) = %d, want 1 (\"integration\" appears once in the real document text)", got)
	}
	lo, hi := doc.Doc.Selection()
	if got := doc.Doc.TextRange(lo, hi); got != "integration" {
		t.Fatalf("real document selection after Find = %q, want %q (GotoCurrent should have selected the real match)", got, "integration")
	}
	findVisible = false
	gtx.Reset()
	frame()

	// --- Step 6: with that real match still selected, open the real
	// Add Comment panel, type a real comment, and insert it -- the
	// found text becomes commentable. ---
	if !renderer.Click("toolbar-add-comment") {
		t.Fatal(`Click("toolbar-add-comment"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()
	if !commentVisible {
		t.Fatal(`commentVisible = false after clicking "toolbar-add-comment", want true (a real selection was present)`)
	}
	if !renderer.Focus("comment-text") {
		t.Fatal(`Focus("comment-text"): no editor registered for that id`)
	}
	gtx.Reset()
	frame()
	router.Queue(key.EditEvent{Text: "needs review"})
	gtx.Reset()
	frame()
	if commentText != "needs review" {
		t.Fatalf("commentText = %q, want %q", commentText, "needs review")
	}

	time.Sleep(750 * time.Millisecond) // keep the comment insert its own real checkpoint
	if !renderer.Click("comment-insert") {
		t.Fatal(`Click("comment-insert"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()

	if got := len(doc.Doc.Comments); got != 1 {
		t.Fatalf("len(doc.Doc.Comments) = %d, want 1", got)
	}
	if got := doc.Doc.Comments[0].Text; got != "needs review" {
		t.Fatalf("doc.Doc.Comments[0].Text = %q, want %q", got, "needs review")
	}
	// 3, not 4: still the seed + typed edit from step 4's own real
	// count, plus this real comment-insert checkpoint -- the bold
	// edit's own entry never came back (no Redo was ever clicked).
	if got := len(doc.History()); got != 3 {
		t.Fatalf("len(doc.History()) = %d, want 3 (seed + typed edit + the real comment-insert checkpoint)", got)
	}
}
