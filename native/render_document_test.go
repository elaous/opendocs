package native

import (
	"bytes"
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
)

// TestRenderDocumentPaintsARealPageAndRealGlyphs proves GioCanvas/
// RenderDocument end to end through Gio's own headless GPU backend,
// the same rigor render_test.go's own
// TestOutlinePanelRendersThroughGoxgio established for a real
// editor/ui component: a blank frame establishes what "nothing
// painted" looks like here, then a real *model.Document (seeded with
// real text via Document.Insert, the same portable model.Document
// every other test in this package already uses) is drawn through
// RenderDocument and diffed against that baseline. This is the first
// proof that a real document genuinely paints through
// model.LayoutDocument/model.FontFor on native, not just that the
// layout math itself runs (doc_test.go/textlayout_test.go already
// cover that without a GPU at all).
func TestRenderDocumentPaintsARealPageAndRealGlyphs(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(paint func(gtx layout.Context)) *image.RGBA {
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Constraints: layout.Constraints{Max: image.Pt(900, 700)},
		}
		paint(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 700))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	blank := frame(func(gtx layout.Context) {})

	d := model.NewDocumentWithReplica("render-document-test")
	d.Insert("Hello, native canvas!")
	canvas := NewGioCanvas(th.Shaper)

	got := frame(func(gtx layout.Context) {
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
	})

	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to a blank frame: RenderDocument never actually painted the page/text")
	}
}

// TestRenderDocumentPaintsMoreForLongerText proves the painted result
// actually reflects the real document's own content, not just that
// *something* non-blank always paints regardless of what's in it: a
// document with real inserted text paints a different frame than an
// empty one.
func TestRenderDocumentPaintsMoreForLongerText(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Constraints: layout.Constraints{Max: image.Pt(900, 700)},
		}
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 700))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	empty := model.NewDocumentWithReplica("render-document-empty")
	withText := model.NewDocumentWithReplica("render-document-text")
	withText.Insert("Real content that should paint real glyphs.")

	emptyFrame := frame(empty)
	textFrame := frame(withText)

	if bytes.Equal(emptyFrame.Pix, textFrame.Pix) {
		t.Fatal("a document with real inserted text painted identically to an empty document -- text isn't actually reaching the canvas")
	}
}
