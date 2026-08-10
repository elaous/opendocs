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

	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/ui"
)

// footnotePanelFrame lays out ToolbarNode() and (if visible)
// ui.FootnotePanel() through renderer/router against w -- mirrors
// commentsPanelFrame's own combined-tree shape, since
// WireToolbarInsertFootnoteButton is registered against the toolbar
// and WireFootnotePanel against the panel.
func footnotePanelFrame(t *testing.T, w *headless.Window, renderer *goxgio.Renderer, th *material.Theme, router *input.Router, visible bool) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	renderer.Layout(gtx, th, ToolbarNode())
	if visible {
		renderer.Layout(gtx, th, ui.FootnotePanel())
	}
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestWireToolbarInsertFootnoteButtonOpensAndResetsText proves a real
// click on "toolbar-insert-footnote" fires onOpen and resets text to
// "" -- mirrors openFootnotePanel exactly (no HasSelection guard,
// unlike WireToolbarAddCommentButton's own equivalent test: a
// footnote's own mark is new inline content inserted at the cursor,
// not applied to an existing selection).
func TestWireToolbarInsertFootnoteButtonOpensAndResetsText(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	text := "stale"
	var opened bool
	WireToolbarInsertFootnoteButton(renderer, &text, func() { opened = true })

	var router input.Router
	footnotePanelFrame(t, w, renderer, th, &router, false)

	if opened {
		t.Fatal("onOpen fired before any click")
	}
	if !renderer.Click("toolbar-insert-footnote") {
		t.Fatal(`Click("toolbar-insert-footnote"): no clickable registered for that id after the first Layout`)
	}
	footnotePanelFrame(t, w, renderer, th, &router, false)

	if !opened {
		t.Fatal("onOpen never fired after a real click on \"toolbar-insert-footnote\"")
	}
	if text != "" {
		t.Fatalf("text = %q, want \"\" after a real open (openFootnotePanel's own reset)", text)
	}
}

// TestWireFootnotePanelInsertNoOpWhenTextEmpty proves commit-footnote
// mirrors commitFootnotePanel's own empty-text guard: a real click on
// footnote-insert with no typed text never adds a footnote or closes
// the panel.
func TestWireFootnotePanelInsertNoOpWhenTextEmpty(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("footnote-insert-empty-test")
	text := ""
	var closed bool
	WireFootnotePanel(renderer, doc, &text, func() { closed = true })

	var router input.Router
	footnotePanelFrame(t, w, renderer, th, &router, true)

	before := len(doc.Doc.Footnotes)
	if !renderer.Click("footnote-insert") {
		t.Fatal(`Click("footnote-insert"): no clickable registered for that id after the first Layout`)
	}
	footnotePanelFrame(t, w, renderer, th, &router, true)

	if closed {
		t.Fatal("onClose fired despite empty text -- want a no-op")
	}
	if len(doc.Doc.Footnotes) != before {
		t.Fatalf("len(doc.Doc.Footnotes) = %d, want %d (no footnote added)", len(doc.Doc.Footnotes), before)
	}
}

// TestFootnoteTextTypingThenInsertAddsRealFootnoteAndRecordsUndo
// proves the full real Insert Footnote flow end to end: a real
// key.EditEvent typed into the real "footnote-text" textarea, routed
// through WireFootnotePanel's own "change" handler, then a real click
// on footnote-insert -- mirrors
// TestCommentTextTypingThenInsertAddsRealCommentAndRecordsUndo's own
// Focus-then-type mechanics.
func TestFootnoteTextTypingThenInsertAddsRealFootnoteAndRecordsUndo(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("footnote-insert-real-test")
	text := ""
	var closed bool
	WireFootnotePanel(renderer, doc, &text, func() { closed = true })

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	frame := func() {
		renderer.Layout(gtx, th, ToolbarNode())
		renderer.Layout(gtx, th, ui.FootnotePanel())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Focus("footnote-text") {
		t.Fatal(`Focus("footnote-text"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "a real footnote"})
	gtx.Reset()
	frame()

	if text != "a real footnote" {
		t.Fatalf("text = %q, want %q", text, "a real footnote")
	}

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go
	if !renderer.Click("footnote-insert") {
		t.Fatal(`Click("footnote-insert"): no clickable registered for that id`)
	}
	gtx.Reset()
	frame()

	if !closed {
		t.Fatal("onClose never fired after a real Insert click with real text")
	}
	if len(doc.Doc.Footnotes) != 1 {
		t.Fatalf("len(doc.Doc.Footnotes) = %d, want 1", len(doc.Doc.Footnotes))
	}
	if got, want := doc.Doc.Footnotes[0].Text, "a real footnote"; got != want {
		t.Fatalf("doc.Doc.Footnotes[0].Text = %q, want %q", got, want)
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d (a real undo point)", len(doc.History()), historyBefore+1)
	}
}
