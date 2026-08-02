package native

import (
	"image"
	"strings"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/goxgio"
)

// TestToolbarNodeWithCopyFormatActiveReflectsRealArmedState is a pure
// test (no GPU) for the tree-rewriting half: mirrors setNodeClassActive
// itself already being proven correct in findpanel_test.go, here
// specifically for the real "toolbar-copyformat" button id.
func TestToolbarNodeWithCopyFormatActiveReflectsRealArmedState(t *testing.T) {
	canvas := NewGioCanvas(material.NewTheme().Shaper)

	unarmed, ok := findNodeByID(ToolbarNodeWithCopyFormatActive(canvas), "toolbar-copyformat")
	if !ok {
		t.Fatal(`no node with id "toolbar-copyformat"`)
	}
	if strings.Contains(classOf(unarmed), "active") {
		t.Fatalf(`class = %q while unarmed, want no "active" token`, classOf(unarmed))
	}

	f := model.CharFormat{Bold: true}
	canvas.SetCopiedFormat(&f)
	armed, ok := findNodeByID(ToolbarNodeWithCopyFormatActive(canvas), "toolbar-copyformat")
	if !ok {
		t.Fatal(`no node with id "toolbar-copyformat" once armed`)
	}
	if !strings.Contains(classOf(armed), "active") {
		t.Fatalf(`class = %q while armed, want an "active" token`, classOf(armed))
	}
}

// TestFormatPainterCopiesAndAppliesRealFormatOnRealDragRelease proves
// task #107 Phase 56's own real Format Painter end to end, chaining
// two real components the way task #107 Phase 53's own e2e_test.go
// first established for this package: a real click on the real
// Toolbar's own "toolbar-copyformat" button (WireToolbarCopyFormat)
// arms it against a real bold selection, and a real Press/Drag/Release
// sequence through the real canvas router (the identical mechanics
// interact_test.go's own TestDragSelectsARealRange already proves)
// paints that copied format onto whatever new selection the drag
// leaves behind -- interact.go's own new pointer.Release case.
func TestFormatPainterCopiesAndAppliesRealFormatOnRealDragRelease(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("copyformat-test")
	d.SelectAll()
	d.Delete()
	d.Insert("Hello native world")
	// Bold "Hello" (indices 0-5) -- the real source format to copy.
	d.Anchor, d.Cursor = 0, 5
	d.ToggleSelectionFormatAllCursors(model.FormatBold)
	if !d.FmtAt(0).Bold {
		t.Fatal("setup: \"Hello\" isn't bold")
	}
	d.Anchor, d.Cursor = 0, 5 // re-select it: ToggleSelectionFormatAllCursors doesn't collapse, but be explicit

	doc := &DocState{Doc: d}

	// Arm Format Painter through a real click on the real Toolbar's own
	// "toolbar-copyformat" button -- a throwaway renderer/router of its
	// own, the same "goxgio.Renderer.Click needs no real pointer
	// routing" shape TestToolbarUndoRedoFireThroughRealClicks already
	// establishes, sharing only the real *GioCanvas/*DocState values
	// with the canvas-drag half below.
	toolbarRenderer := goxgio.New()
	WireToolbarCopyFormat(toolbarRenderer, doc, canvas)
	toolbarFrame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 400)},
		}
		toolbarRenderer.Layout(gtx, th, ToolbarNodeWithCopyFormatActive(canvas))
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	toolbarFrame()
	if canvas.CopiedFormat() != nil {
		t.Fatal("CopiedFormat() non-nil before any click")
	}
	if !toolbarRenderer.Click("toolbar-copyformat") {
		t.Fatal(`Click("toolbar-copyformat"): no clickable registered for that id`)
	}
	toolbarFrame()
	if canvas.CopiedFormat() == nil {
		t.Fatal("CopiedFormat() = nil after clicking toolbar-copyformat with a real bold selection, want non-nil")
	}
	if !canvas.CopiedFormat().Bold {
		t.Fatal("CopiedFormat().Bold = false, want true (the copied source was bold)")
	}

	// Now a real drag-select over "native" (indices 6-12, not bold),
	// then a real Release -- the real canvas router this time.
	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	start, end := lay.Chars[6], lay.Chars[11]

	router.Queue(pressAt(start.X, start.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	router.Queue(dragTo(end.X, end.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Anchor == d.Cursor {
		t.Fatal("setup: the real drag produced an empty selection")
	}
	if d.FmtAt(6).Bold {
		t.Fatal("setup: \"native\" is already bold before Format Painter ever ran")
	}

	router.Queue(releaseAt(end.X, end.Y))
	interactFrame(t, w, &router, canvas, d, nil)

	if !d.FmtAt(6).Bold {
		t.Fatal("after a real drag-select + Release with Format Painter armed, \"native\" isn't bold")
	}
	if canvas.CopiedFormat() != nil {
		t.Fatal("CopiedFormat() still non-nil after a real successful paint, want nil (disarmed)")
	}
}
