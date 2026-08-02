package native

import (
	"bytes"
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/goxgio"

	"github.com/elaous/OnDesign/editor/model"
)

// TestSetZoomFixedSetsExactFactor proves SetZoom's own model.ZoomFixed
// branch: canvas.zoom becomes exactly factor, independent of whatever
// it was before -- mirrors editor/viewport.go's own "toolbar-zoom"
// change handler's `case "1"/"0.5": ed.zoomMode = model.ZoomFixed;
// ed.zoom = z` branch exactly.
func TestSetZoomFixedSetsExactFactor(t *testing.T) {
	canvas := scrollTestCanvas(t)
	canvas.SetZoom(model.ZoomFixed, 0.5)
	if canvas.zoomMode != model.ZoomFixed || canvas.zoom != 0.5 {
		t.Fatalf("after SetZoom(ZoomFixed, 0.5): zoomMode=%v zoom=%v, want ZoomFixed/0.5", canvas.zoomMode, canvas.zoom)
	}
}

// TestSetZoomFitModeIgnoresFactor proves the other half of SetZoom's
// own contract: model.ZoomFitWidth/ZoomFitHeight set zoomMode but
// leave canvas.zoom itself untouched -- RenderDocumentWidget's own
// model.ResolveZoom call recomputes the real effective factor fresh
// every frame for either fit mode, so a stale factor value here would
// never actually be read, the same reasoning editor/viewport.go's own
// "case fit-width"/"fit-height" branches never touch ed.zoom directly
// either.
func TestSetZoomFitModeIgnoresFactor(t *testing.T) {
	canvas := scrollTestCanvas(t)
	canvas.SetZoom(model.ZoomFixed, 0.5)
	canvas.SetZoom(model.ZoomFitWidth, 999)
	if canvas.zoomMode != model.ZoomFitWidth {
		t.Fatalf("zoomMode = %v after SetZoom(ZoomFitWidth, 999), want ZoomFitWidth", canvas.zoomMode)
	}
	if canvas.zoom != 0.5 {
		t.Fatalf("zoom = %v after SetZoom(ZoomFitWidth, 999), want unchanged at 0.5 (factor is ignored for a fit mode)", canvas.zoom)
	}
}

// TestRenderDocumentWidgetReportsZoomedDimensions proves the real
// end-to-end path (task #107, Phase 63, MOBILE.md's own Tier B item 5
// "toolbar-zoom" gap): a real GioCanvas.SetZoom(ZoomFixed, 2) call,
// run through the real RenderDocumentWidget, doubles the widget's own
// reported Dimensions -- both width (page width * zoom, mirroring
// editor/main.gox.go's own resizeCanvas -- canvas.SetWidth(pw*zoom))
// and height (the content's own real height * zoom, this widget's own
// Phase-26 "report the content's height when it's shorter than the
// available window" contract still respected, just scaled).
func TestRenderDocumentWidgetReportsZoomedDimensions(t *testing.T) {
	w, err := headless.NewWindow(2000, 2200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	canvas1 := NewGioCanvas(th.Shaper)
	d1 := model.NewDocumentWithReplica("zoom-dims-1x")
	d1.Insert("hello")
	var router1 input.Router
	dims1 := scrollTestFrame(t, w, &router1, canvas1, d1, 2000, 2200)

	canvas2 := NewGioCanvas(th.Shaper)
	canvas2.SetZoom(model.ZoomFixed, 2)
	d2 := model.NewDocumentWithReplica("zoom-dims-2x")
	d2.Insert("hello")
	var router2 input.Router
	dims2 := scrollTestFrame(t, w, &router2, canvas2, d2, 2000, 2200)

	if dims2.Size.X != dims1.Size.X*2 {
		t.Errorf("Dimensions.Size.X at zoom=2 = %d, want %d (2x zoom=1's own %d)", dims2.Size.X, dims1.Size.X*2, dims1.Size.X)
	}
	if dims2.Size.Y != dims1.Size.Y*2 {
		t.Errorf("Dimensions.Size.Y at zoom=2 = %d, want %d (2x zoom=1's own %d)", dims2.Size.Y, dims1.Size.Y*2, dims1.Size.Y)
	}
}

// TestRenderDocumentWidgetPaintsScaledContentAtDifferentZoom proves
// zoom actually reaches painting, not just the reported Dimensions
// number -- the same "prove real painting differs" rigor
// TestRenderDocumentPaintsScrolledContentDifferently already
// established for scrollY, applied here to zoom instead: the same
// document, rendered once at zoom 1 and once at zoom 2 within an
// identically-sized real screenshot buffer, produces different pixels.
func TestRenderDocumentWidgetPaintsScaledContentAtDifferentZoom(t *testing.T) {
	w, err := headless.NewWindow(2000, 2200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(zoom float64) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		if zoom != 1 {
			canvas.SetZoom(model.ZoomFixed, zoom)
		}
		d := model.NewDocumentWithReplica("zoom-paint-test")
		d.Insert("real zoomed content")
		var router input.Router
		scrollTestFrame(t, w, &router, canvas, d, 2000, 2200)
		img := image.NewRGBA(image.Rect(0, 0, 2000, 2200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	at1 := frame(1)
	at2 := frame(2)

	if bytes.Equal(at1.Pix, at2.Pix) {
		t.Fatal("frame pixels identical at zoom=1 vs zoom=2: zoom never actually reached painting")
	}
}

// TestClickAtZoomHitsTheCorrectDocumentPosition proves the real reason
// this feature is safe to build on an op.Affine scale transform rather
// than manually threading a zoom divisor through every pointer-to-
// document-coordinate conversion in interact.go/hover.go/design.go
// (see RenderDocumentWidget's own doc comment): Gio's own
// gioui.org/io/input package already inverts a transform for any
// pointer.Filter registered inside it (pointerQueue.invTransform,
// confirmed by reading that package directly, not assumed) -- a real
// click at screen coordinates (docX*zoom, docY*zoom) must land the
// cursor at exactly docX/docY's own document position, with zero
// changes needed anywhere HandleDocumentInput/hover.go/design.go
// already compute lx/docY from a raw pointer.Event.
func TestClickAtZoomHitsTheCorrectDocumentPosition(t *testing.T) {
	w, err := headless.NewWindow(2000, 2200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("zoom-click-test")
	d.Insert("Hello World")
	d.ResetCursorTo(0)
	canvas.SetZoom(model.ZoomFixed, 2)

	var router input.Router
	lay := model.LayoutDocument(canvas, d)
	target := 7 // inside "World"
	targetChar := lay.Chars[target]

	scrollTestFrame(t, w, &router, canvas, d, 2000, 2200)

	router.Queue(pressAt(targetChar.X*2, targetChar.Y*2))
	scrollTestFrame(t, w, &router, canvas, d, 2000, 2200)

	if d.Cursor != target {
		t.Fatalf("d.Cursor after clicking at zoom=2's own screen coordinates (docX*2, docY*2) = %d, want %d (the real document position those screen coordinates represent)", d.Cursor, target)
	}
}

// TestRenderDocumentWidgetRecomputesFitWidthZoomEveryFrame proves
// model.ZoomFitWidth isn't resolved once and cached -- a live window
// resize (a second frame at a different width, no new SetZoom call in
// between) must produce a different real canvas.zoom, mirroring
// editor/main.gox.go's own resizeCanvas being called again on every
// window resize, not just on the toolbar's own change event.
func TestRenderDocumentWidgetRecomputesFitWidthZoomEveryFrame(t *testing.T) {
	w, err := headless.NewWindow(2000, 2200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetZoom(model.ZoomFitWidth, 0)
	d := model.NewDocumentWithReplica("zoom-fitwidth-test")
	d.Insert("hello")
	pw, _ := d.PageDimensions()

	var router input.Router
	scrollTestFrame(t, w, &router, canvas, d, 1000, 2200)
	firstZoom := canvas.zoom
	if want := 1000.0 / pw; firstZoom != want {
		t.Fatalf("zoom at availW=1000 = %v, want %v (1000/%v)", firstZoom, want, pw)
	}

	scrollTestFrame(t, w, &router, canvas, d, 500, 2200)
	secondZoom := canvas.zoom
	if want := 500.0 / pw; secondZoom != want {
		t.Fatalf("zoom at availW=500 = %v, want %v (500/%v)", secondZoom, want, pw)
	}
	if firstZoom == secondZoom {
		t.Fatal("zoom unchanged across two frames with different available widths -- ZoomFitWidth isn't actually recomputing every frame")
	}
}

// TestToolbarZoomWiringSetsRealZoomFactor proves task #107 Phase 63's
// own real gap closure: a real click through the real Toolbar's own
// "toolbar-zoom" <select>, routed through WireToolbarFormatting (not a
// direct canvas.SetZoom call), picks "50%" and sets canvas.zoom/
// zoomMode to exactly (model.ZoomFixed, 0.5) -- mirrors
// TestToolbarFormattingAppliesRealStyleFromAPick's own real open-
// trigger-then-click-a-row mechanism, just for a canvas-scoped field
// instead of a doc.Doc one.
func TestToolbarZoomWiringSetsRealZoomFactor(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-zoom")

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-zoom") {
		t.Fatal(`Click("toolbar-zoom"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	rowKey := "toolbar-zoom\x00" + "0.5"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "50%%" (value "0.5") option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if canvas.zoomMode != model.ZoomFixed || canvas.zoom != 0.5 {
		t.Fatalf("after picking 50%%: zoomMode=%v zoom=%v, want ZoomFixed/0.5", canvas.zoomMode, canvas.zoom)
	}
}
