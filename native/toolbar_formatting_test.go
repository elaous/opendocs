package native

import (
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/goxgio"
)

// toolbarFormattingFrame lays out ToolbarNode() through renderer/router
// against w -- the same frame shape every other "FiresThroughReal*"
// test in render_test.go already uses, factored out here since this
// file's own tests each drive several frames in a row.
func toolbarFormattingFrame(t *testing.T, w *headless.Window, renderer *goxgio.Renderer, th *material.Theme, router *input.Router) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	renderer.Layout(gtx, th, ToolbarNode())
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestToolbarFormattingTogglesRealCharacterFormat proves
// WireToolbarFormatting's own character-format toggles end to end: a
// real click on the toolbar's own "toolbar-bold"/"toolbar-italic"
// buttons, routed through the real, unmodified Toolbar tree (not a
// direct doc.Doc.ToggleSelectionFormatAllCursors call), flips the real
// selected text's own CharFormat -- and clicking the same button again
// flips it back, proving this is a real toggle, not a one-way set.
func TestToolbarFormattingTogglesRealCharacterFormat(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-bold")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true) // select the first 5 characters

	WireToolbarFormatting(renderer, doc)

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("selection starts bold before any click")
	}
	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if !doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold, the selection's own first character isn't bold")
	}

	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold") (second click): no clickable registered`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold a second time, the selection is still bold -- want it toggled back off")
	}
}

// TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount proves the
// paragraph-level side of WireToolbarFormatting: real clicks on
// "toolbar-align-center" and "toolbar-columns-3" set the cursor's own
// block's real BlockMeta.Alignment/ColumnCount fields, the same
// document-model state model.LayoutDocument itself reads.
func TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-align-columns")
	doc.Doc.ResetCursorTo(0)

	WireToolbarFormatting(renderer, doc)

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got := doc.Doc.Blocks[0].Alignment; got == model.AlignCenter {
		t.Fatalf("block starts center-aligned before any click (Alignment = %q)", got)
	}
	if !renderer.Click("toolbar-align-center") {
		t.Fatal(`Click("toolbar-align-center"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].Alignment; got != model.AlignCenter {
		t.Fatalf("after clicking Align Center, Blocks[0].Alignment = %q, want %q", got, model.AlignCenter)
	}

	if !renderer.Click("toolbar-columns-3") {
		t.Fatal(`Click("toolbar-columns-3"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].ColumnCount; got != 3 {
		t.Fatalf("after clicking the 3-column button, Blocks[0].ColumnCount = %d, want 3", got)
	}
}

// TestToolbarFormattingAppliesRealFontSizeFromAPick proves the value-
// change side of WireToolbarFormatting: opening the real "Font size"
// select and picking its real "12" option (toolbar.gox's own second
// entry -- the first, "0", is the picker's placeholder for "no
// override") sets the selection's own real FontSize through
// model.Document.SetSelectionFontSizeAllCursors, the same open-
// trigger-then-click-a-row mechanism render_test.go's own
// TestToolbarSelectsAllFireThroughRealPicks already established for
// this same real <select>.
func TestToolbarFormattingAppliesRealFontSizeFromAPick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-fontsize")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true)

	WireToolbarFormatting(renderer, doc)

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-fontsize") {
		t.Fatal(`Click("toolbar-fontsize"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	rowKey := "toolbar-fontsize\x00" + "12"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "12" option row -- the dropdown should be open after the previous click`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got, want := doc.Doc.FmtAt(0).FontSize, 12.0; got != want {
		t.Fatalf("after picking font size 12, the selection's own FontSize = %v, want %v", got, want)
	}
}

// TestToolbarFormattingRecordsARealUndoPoint proves task #107 Phase
// 20's own extension to WireToolbarFormatting: a real toolbar click
// doesn't just mutate doc.Doc, it also calls doc.RecordUndoPoint (the
// same real *model.UndoState WireToolbarUndoRedo's own Undo/Redo
// buttons already read), so a real Undo click afterward genuinely
// reverts a toolbar-driven edit -- not just typing (interact_test.go's
// own TestUndoRevertsARealKeystroke).
func TestToolbarFormattingRecordsARealUndoPoint(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-undo-formatting")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true)
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go

	WireToolbarFormatting(renderer, doc)

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if !doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold, the selection's own first character isn't bold")
	}

	if !doc.Undo() {
		t.Fatal("Undo() returned false -- expected the real Bold click to have recorded a real undo point")
	}
	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("after Undo, the selection is still bold -- want the toolbar click reverted")
	}
}
