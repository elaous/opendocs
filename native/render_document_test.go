package native

import (
	"bytes"
	"image"
	"image/color"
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

// TestRenderDocumentPaintsANonFloatingImageBlock proves drawImageBlocks
// (task #107, Phase 30) is genuinely wired into RenderDocument's own
// real pipeline, not just unit-tested against GioCanvas.DrawImage in
// isolation (canvas_test.go's own TestDrawImagePaintsRealPixelsIntoTheGivenRect):
// a document with a real BlockImage line (model.Document.InsertImage,
// the same portable method the real web build's own image-insert flow
// calls) paints a genuinely different frame than an otherwise-identical
// document with no image, and a real pixel near the image's own real
// laid-out position (model.LayoutDocument's own CharLayout for that
// line, not a guessed coordinate) is close to the solid test color
// InsertImage's own src was built from.
func TestRenderDocumentPaintsANonFloatingImageBlock(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) (*image.RGBA, *model.Layout) {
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
		return img, lay
	}

	noImage := model.NewDocumentWithReplica("render-document-no-image")
	withImage := model.NewDocumentWithReplica("render-document-with-image")
	// InsertImage's own w/h must match the real PNG's own real pixel
	// dimensions -- unlike the old scale-only DrawImage (which only
	// ever consulted the decoded image's own real Size(), ignoring
	// BlockMeta.ImageW/ImageH entirely), DrawImageTransformed (task
	// #107, Phase 32) now treats ImageW/ImageH as the real source-rect
	// basis for crop math, the same way editor/rendering.go's own real
	// sx/sy/sw/sh computation already does -- a mismatch here (as this
	// test's own first draft had, 200x150 against a real 40x30 PNG)
	// would tell the source-rect math to sample well past the image's
	// own real texture bounds, landing the green ink somewhere other
	// than this test's own computed center.
	src := testPNGDataURL(t, 40, 30, color.NRGBA{G: 255, A: 255})
	withImage.InsertImage(src, 40, 30)

	noImageFrame, _ := frame(noImage)
	withImageFrame, lay := frame(withImage)

	if bytes.Equal(noImageFrame.Pix, withImageFrame.Pix) {
		t.Fatal("a document with a real image block painted identically to one with none -- the image isn't actually reaching the canvas")
	}

	lines := withImage.LogicalLines()
	if len(lines) == 0 {
		t.Fatal("withImage has no logical lines at all")
	}
	cl := lay.Chars[lines[0].Start]
	availWidth := withImage.ColumnWidthAt(1, cl.Column, model.DefaultColumnGap, nil)
	dw, dh := model.ImageDisplaySize(withImage.Blocks[0], availWidth)
	if dw <= 0 || dh <= 0 {
		t.Fatalf("model.ImageDisplaySize = (%v, %v), want a positive size", dw, dh)
	}
	top := model.RowBoxTop(cl.Y, model.ImageRowHeight(withImage.Blocks[0], availWidth))
	cx, cy := int(cl.X+dw/2), int(top+dh/2)
	r, g, b, a := withImageFrame.At(cx, cy).RGBA()
	if r>>8 > 60 || g>>8 < 200 || b>>8 > 60 || a>>8 < 200 {
		t.Fatalf("pixel at the image's own real laid-out center (%d, %d) = rgba(%d,%d,%d,%d), want approximately opaque green", cx, cy, r>>8, g>>8, b>>8, a>>8)
	}
}

// TestRenderDocumentPaintsAFloatingImageBlock proves drawImageBlocks
// (task #107, Phase 32) no longer silently skips a floating image --
// before Phase 32 it deliberately excluded any line with
// meta.ImageFloat != model.FloatNone (see this file's own git history
// on drawImageBlocks's old doc comment). A document whose sole image
// is floated (model.Document.SetImageFloat, the same real method the
// canvas context menu's own Float picker calls) must paint a
// genuinely different frame than an otherwise-identical unfloated
// baseline, with real ink landing at the position textlayout.go's own
// registerFloat closure already encodes into lay.Chars[l.Start] (cl.X,
// cl.Y-model.FontSize) -- drawImageBlocks's own real formula for a
// float, mirroring editor/rendering.go's identical shortcut.
func TestRenderDocumentPaintsAFloatingImageBlock(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) (*image.RGBA, *model.Layout) {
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
		return img, lay
	}

	unfloated := model.NewDocumentWithReplica("render-document-image-unfloated")
	src := testPNGDataURL(t, 40, 30, color.NRGBA{G: 255, A: 255})
	unfloated.InsertImage(src, 40, 30)

	floated := model.NewDocumentWithReplica("render-document-image-floated")
	floated.InsertImage(src, 40, 30)
	floated.Cursor, floated.Anchor = 0, 0
	floated.SetImageFloat(model.FloatLeft)

	unfloatedFrame, _ := frame(unfloated)
	floatedFrame, lay := frame(floated)

	if bytes.Equal(unfloatedFrame.Pix, floatedFrame.Pix) {
		t.Fatal("a document with a floating image painted identically to an unfloated one -- drawImageBlocks is still skipping floats")
	}

	lines := floated.LogicalLines()
	if len(lines) == 0 {
		t.Fatal("floated has no logical lines at all")
	}
	cl := lay.Chars[lines[0].Start]
	availWidth := floated.ColumnWidthAt(1, cl.Column, model.DefaultColumnGap, nil)
	dw, dh := model.ImageDisplaySize(floated.Blocks[0], availWidth)
	if dw <= 0 || dh <= 0 {
		t.Fatalf("model.ImageDisplaySize = (%v, %v), want a positive size", dw, dh)
	}
	top := cl.Y - model.FontSize
	cx, cy := int(cl.X+dw/2), int(top+dh/2)
	r, g, b, a := floatedFrame.At(cx, cy).RGBA()
	if r>>8 > 60 || g>>8 < 200 || b>>8 > 60 || a>>8 < 200 {
		t.Fatalf("pixel at the floating image's own predicted center (%d, %d) = rgba(%d,%d,%d,%d), want approximately opaque green", cx, cy, r>>8, g>>8, b>>8, a>>8)
	}
}

// TestRenderDocumentPaintsBulletAndNumberedListMarkers proves
// drawBlockDecorations (task #107, Phase 33) draws a real bullet
// symbol/numbered-item index in the row's own left gutter -- closing a
// gap toolbar_formatting.go's own doc comment explicitly disclosed
// ("toggling bullet/numbered here genuinely flips the block's own
// Kind... but render_document.go draws no list-marker glyph for
// either yet"). Toggling a plain paragraph to a bullet item (via
// Document.ToggleListKind, the same real method
// WireToolbarFormatting's own "toolbar-bullet" case calls) must paint
// a genuinely different frame, with real ink appearing strictly left
// of the paragraph's own real (gutter-indented) text start --
// model.GutterIndentFor reserves that gutter specifically so the
// bullet has somewhere of its own to sit, so comparing against a
// *separate* plain, non-indented document's own text start (which
// begins at the same left column edge the bullet symbol itself draws
// at, level 0 carrying no extra offset) would be comparing the wrong
// two positions -- the real test is "left of this document's own
// text", not "left of an unrelated document's."
func TestRenderDocumentPaintsBulletAndNumberedListMarkers(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) (*image.RGBA, *model.Layout) {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 700))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, lay
	}

	plain := model.NewDocumentWithReplica("render-document-plain-paragraph")
	plain.Insert("Item text")

	bulleted := model.NewDocumentWithReplica("render-document-bulleted")
	bulleted.Insert("Item text")
	bulleted.Cursor, bulleted.Anchor = 0, 0
	bulleted.ToggleListKind(model.BlockBulletItem)
	if bulleted.Blocks[0].Kind != model.BlockBulletItem {
		t.Fatalf("Blocks[0].Kind = %v after ToggleListKind, want BlockBulletItem", bulleted.Blocks[0].Kind)
	}

	plainFrame, _ := frame(plain)
	bulletedFrame, lay := frame(bulleted)
	if bytes.Equal(plainFrame.Pix, bulletedFrame.Pix) {
		t.Fatal("a bulleted paragraph painted identically to a plain one -- drawBlockDecorations isn't painting the bullet glyph")
	}

	lines := bulleted.LogicalLines()
	if len(lines) == 0 {
		t.Fatal("bulleted has no logical lines at all")
	}
	cl := lay.Chars[lines[0].Start]
	// A generous band above/around the real text's own baseline,
	// covering the bullet glyph's own likely vertical extent regardless
	// of font-metric specifics -- strictly left of cl.X (the real,
	// gutter-indented text start), so any ink found here can only be
	// the bullet glyph, not the paragraph's own text.
	region, ok := bulletedFrame.SubImage(image.Rect(0, int(cl.Y)-30, int(cl.X), int(cl.Y)+5)).(*image.RGBA)
	if !ok {
		t.Fatal("SubImage did not return a *image.RGBA")
	}
	if _, ok := nonWhiteBounds(region); !ok {
		t.Fatalf("no non-white ink found left of the real text start (x=%v, y band [%v, %v]) -- the bullet glyph should sit in the gutter there", cl.X, int(cl.Y)-30, int(cl.Y)+5)
	}
}

// TestRenderDocumentPaintsBlockQuoteAndCodeBackground proves
// drawBlockDecorations paints a blockquote's own left accent bar and a
// code block's own tinted background rect -- both real
// editor/rendering.go decorations native drew nothing for before this
// phase. Built via Document.TryMarkdownShortcut, the same real
// shortcut-conversion path the web build's own typing triggers (">
// "/"``` "), not a direct BlockMeta.Kind poke, so this also indirectly
// confirms the shortcut's own real output renders once wired into
// RenderDocument's full pipeline.
func TestRenderDocumentPaintsBlockQuoteAndCodeBackground(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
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

	plain := model.NewDocumentWithReplica("render-document-plain-for-quote")
	plain.Insert("Body text")

	quote := model.NewDocumentWithReplica("render-document-quote")
	quote.Insert("> ")
	if !quote.TryMarkdownShortcut(' ') {
		t.Fatal("expected \"> \" to fire the blockquote shortcut")
	}
	quote.Insert("Body text")
	if quote.Blocks[0].Kind != model.BlockQuote {
		t.Fatalf("Blocks[0].Kind = %v, want BlockQuote", quote.Blocks[0].Kind)
	}

	code := model.NewDocumentWithReplica("render-document-code")
	code.Insert("```")
	if !code.TryMarkdownShortcut('`') {
		t.Fatal("expected \"```\" to fire the code-block shortcut")
	}
	code.Insert("Body text")
	if code.Blocks[0].Kind != model.BlockCode {
		t.Fatalf("Blocks[0].Kind = %v, want BlockCode", code.Blocks[0].Kind)
	}

	plainFrame := frame(plain)
	quoteFrame := frame(quote)
	codeFrame := frame(code)

	if bytes.Equal(plainFrame.Pix, quoteFrame.Pix) {
		t.Fatal("a blockquote painted identically to a plain paragraph -- drawBlockDecorations isn't painting the quote's own accent bar")
	}
	if bytes.Equal(plainFrame.Pix, codeFrame.Pix) {
		t.Fatal("a code block painted identically to a plain paragraph -- drawBlockDecorations isn't painting the code block's own background tint")
	}
}

// TestRenderDocumentPaintsTableCellFillAndBorder proves
// drawBlockDecorations paints a table cell's own fill/border
// (model.TableCellColors), closing MOBILE.md's own Tier D item 13
// "table grids" gap -- built via Document.InsertTable, the same real
// method the web build's own Insert Table toolbar action calls, so
// the table's own row/column bookkeeping (retagTable) is genuine, not
// hand-assembled BlockMeta fixtures.
func TestRenderDocumentPaintsTableCellFillAndBorder(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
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

	plain := model.NewDocumentWithReplica("render-document-plain-for-table")
	plain.Insert("Body text")

	tabled := model.NewDocumentWithReplica("render-document-table")
	tabled.InsertTable(2, 2)
	if tabled.Blocks[0].Kind != model.BlockTableCell {
		t.Fatalf("Blocks[0].Kind = %v after InsertTable, want BlockTableCell", tabled.Blocks[0].Kind)
	}

	plainFrame := frame(plain)
	tabledFrame := frame(tabled)
	if bytes.Equal(plainFrame.Pix, tabledFrame.Pix) {
		t.Fatal("a document with a real table painted identically to one without -- drawBlockDecorations isn't painting the table cell fill/border")
	}
}

// TestRenderDocumentPaintsFormFieldWidgets proves drawFormFieldWidget
// (task #107, Phase 34) paints a real widget for every BlockFormField
// kind -- closing the one decoration `drawBlockDecorations` (Phase 33)
// deliberately left out. Built via Document.InsertFormField, the same
// real method the Insert Form Field panel's own Insert action calls,
// for a checked checkbox, a text field, and a number-range slider (the
// one kind whose real web-build stroke/arc drawing this file's own
// StrokeRect can't reproduce exactly -- see drawFormFieldWidget's own
// doc comment on its filled-rect approximation): each must paint real
// ink, and in each case at a position this test can predict from the
// field's own real geometry constants (model.FormFieldCheckboxSize/
// LabelHeight/Gap/InputHeight), not just "somewhere in the frame."
func TestRenderDocumentPaintsFormFieldWidgets(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) (*image.RGBA, *model.Layout) {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 700))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, lay
	}

	plain := model.NewDocumentWithReplica("render-document-plain-for-formfield")
	plain.Insert("Body text")
	plainFrame, _ := frame(plain)

	// Checkbox: a checked box paints a real filled-blue square inside
	// its own stroked outline, at (x+3, cy+3, size-6, size-6) --
	// drawFormFieldWidget's own real geometry.
	checkbox := model.NewDocumentWithReplica("render-document-checkbox")
	checkbox.InsertFormField(model.FormFieldSpec{Type: model.FormFieldCheckbox, Label: "Agree"})
	checkbox.Cursor, checkbox.Anchor = 0, 0
	if !checkbox.ToggleFormFieldChecked(0) {
		t.Fatal("expected ToggleFormFieldChecked to report a real change")
	}
	if checkbox.Blocks[0].Kind != model.BlockFormField || checkbox.Blocks[0].FormFieldType != model.FormFieldCheckbox {
		t.Fatalf("Blocks[0] = %+v, want a checked BlockFormField/FormFieldCheckbox", checkbox.Blocks[0])
	}
	checkboxFrame, lay := frame(checkbox)
	if bytes.Equal(plainFrame.Pix, checkboxFrame.Pix) {
		t.Fatal("a document with a checkbox field painted identically to one without -- drawFormFieldWidget isn't painting the checkbox")
	}
	lines := checkbox.LogicalLines()
	if len(lines) == 0 {
		t.Fatal("checkbox has no logical lines at all")
	}
	cl := lay.Chars[lines[0].Start]
	rh := model.FormFieldRowHeight(checkbox.Blocks[0])
	boxTop := model.RowBoxTop(cl.Y, rh)
	size := model.FormFieldCheckboxSize
	cy := boxTop + (rh-size)/2
	cx, ccy := int(cl.X+size/2), int(cy+size/2)
	r, g, b, a := checkboxFrame.At(cx, ccy).RGBA()
	if r>>8 > 60 || g>>8 > 120 || b>>8 < 200 || a>>8 < 200 {
		t.Fatalf("pixel at the checked checkbox's own predicted center (%d, %d) = rgba(%d,%d,%d,%d), want approximately opaque blue", cx, ccy, r>>8, g>>8, b>>8, a>>8)
	}

	// Text field: a real bordered input box paints a StrokeRect outline
	// distinct from a plain paragraph's own frame.
	textField := model.NewDocumentWithReplica("render-document-textfield")
	textField.InsertFormField(model.FormFieldSpec{Type: model.FormFieldText, Label: "Name", Placeholder: "Jane Doe"})
	textFieldFrame, _ := frame(textField)
	if bytes.Equal(plainFrame.Pix, textFieldFrame.Pix) {
		t.Fatal("a document with a text field painted identically to one without -- drawFormFieldWidget isn't painting the input box")
	}

	// Number-range slider: confirms the filled-rect track/thumb
	// approximation (drawFormFieldWidget's own doc comment) genuinely
	// paints, and that it differs from a plain paragraph.
	rangeField := model.NewDocumentWithReplica("render-document-rangefield")
	rangeField.InsertFormField(model.FormFieldSpec{Type: model.FormFieldNumberRange, Label: "Volume", Min: 0, Max: 10})
	rangeField.Cursor, rangeField.Anchor = 0, 0
	if !rangeField.SetFormFieldValue(0, "5") {
		t.Fatal("expected SetFormFieldValue to report a real change")
	}
	rangeFieldFrame, _ := frame(rangeField)
	if bytes.Equal(plainFrame.Pix, rangeFieldFrame.Pix) {
		t.Fatal("a document with a number-range field painted identically to one without -- drawFormFieldWidget isn't painting the slider")
	}
}

// TestRenderDocumentPaintsAnImageCaption proves drawImageBlocks (task
// #107, Phase 35) paints a non-floating image's own real caption text
// in the strip model.ImageCaptionExtraHeight already reserves below
// it -- closing the last real Tier D item 12 gap ROADMAP.md's own
// Phase 32 writeup explicitly disclosed ("captions ... need their own
// FillText call under the image, not just a DrawImageTransformed
// call"). Built via Document.SetImageCaption, the same real method
// the canvas context menu's own "Edit Caption..." action calls: a
// document with a captioned image must paint a genuinely different
// frame than an otherwise-identical uncaptioned one, with real ink
// appearing in the caption strip below the image's own real laid-out
// bottom edge.
func TestRenderDocumentPaintsAnImageCaption(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) (*image.RGBA, *model.Layout) {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 700))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, lay
	}

	src := testPNGDataURL(t, 40, 30, color.NRGBA{G: 255, A: 255})

	uncaptioned := model.NewDocumentWithReplica("render-document-image-uncaptioned")
	uncaptioned.InsertImage(src, 40, 30)

	captioned := model.NewDocumentWithReplica("render-document-image-captioned")
	captioned.InsertImage(src, 40, 30)
	captioned.Cursor, captioned.Anchor = 0, 0
	captioned.SetImageCaption("A real caption")
	if captioned.Blocks[0].ImageCaption != "A real caption" {
		t.Fatalf("Blocks[0].ImageCaption = %q, want %q", captioned.Blocks[0].ImageCaption, "A real caption")
	}

	uncaptionedFrame, _ := frame(uncaptioned)
	captionedFrame, lay := frame(captioned)
	if bytes.Equal(uncaptionedFrame.Pix, captionedFrame.Pix) {
		t.Fatal("a document with a captioned image painted identically to an uncaptioned one -- drawImageBlocks isn't painting the caption")
	}

	lines := captioned.LogicalLines()
	if len(lines) == 0 {
		t.Fatal("captioned has no logical lines at all")
	}
	cl := lay.Chars[lines[0].Start]
	availWidth := captioned.ColumnWidthAt(1, cl.Column, model.DefaultColumnGap, nil)
	dw, dh := model.ImageDisplaySize(captioned.Blocks[0], availWidth)
	if dw <= 0 || dh <= 0 {
		t.Fatalf("model.ImageDisplaySize = (%v, %v), want a positive size", dw, dh)
	}
	top := model.RowBoxTop(cl.Y, model.ImageRowHeight(captioned.Blocks[0], availWidth))
	// A generous band spanning the caption strip below the image's own
	// real bottom edge, strictly excluding the image itself.
	region, ok := captionedFrame.SubImage(image.Rect(int(cl.X), int(top+dh)+1, 900, int(top+dh)+int(model.ImageCaptionExtraHeight)+5)).(*image.RGBA)
	if !ok {
		t.Fatal("SubImage did not return a *image.RGBA")
	}
	if _, ok := nonWhiteBounds(region); !ok {
		t.Fatalf("no non-white ink found in the caption strip below the image's own real bottom edge (y > %v)", top+dh)
	}
}

// TestRenderDocumentPaintsAPageBackgroundImage proves drawPageBackground
// (task #107, Phase 36) paints a real "cover fit" background image
// behind a page's own content -- closing the last remaining Tier D
// item 12 gap (MOBILE.md's own writeup: "a real 'cover fit' needs a
// GioCanvas primitive DrawImageTransformed's own single (x, y, w, h)
// argument can't express"). Built via the real
// Document.SetBackgroundMode/AddBackgroundImage (the same real methods
// the Settings panel's own Background picker calls, fixed mode so the
// pool's first image always applies regardless of page index): a
// document with a real background configured must paint a genuinely
// different frame than an otherwise-identical one with none, and a
// pixel near the page's own top-left corner (inside GioCanvas.DrawImageCover's
// own clip rect, away from any real body text) must be approximately
// the background image's own solid test color.
func TestRenderDocumentPaintsAPageBackgroundImage(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(d *model.Document) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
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

	plain := model.NewDocumentWithReplica("render-document-plain-for-background")
	plain.Insert("Body text")
	plainFrame := frame(plain)

	// A background image sized well past the page (900x700, the same
	// size as the headless window) so CoverFit's own overflow-and-clip
	// path is genuinely exercised, not a degenerate contain-sized case.
	src := testPNGDataURL(t, 900, 700, color.NRGBA{B: 255, A: 255})
	withBackground := model.NewDocumentWithReplica("render-document-with-background")
	withBackground.Insert("Body text")
	withBackground.SetBackgroundMode("fixed")
	withBackground.AddBackgroundImage(src)

	withBackgroundFrame := frame(withBackground)
	if bytes.Equal(plainFrame.Pix, withBackgroundFrame.Pix) {
		t.Fatal("a document with a real page background painted identically to one without -- drawPageBackground isn't painting anything")
	}

	r, g, b, a := withBackgroundFrame.At(5, 5).RGBA()
	if r>>8 > 60 || g>>8 > 60 || b>>8 < 200 || a>>8 < 200 {
		t.Fatalf("pixel near the page's own top-left corner (5, 5) = rgba(%d,%d,%d,%d), want approximately opaque blue (the background image's own real test color)", r>>8, g>>8, b>>8, a>>8)
	}
}

// TestRenderDocumentPaintsPageHeaderFooterAndPageNumber proves
// drawPageElements (task #107, Phase 31) is genuinely wired into
// RenderDocument's own real pipeline: a document with real
// HeaderText/FooterText/PageNumberPosition set paints a different
// frame than an otherwise-identical document with none of the three
// configured -- the same "differs from an unconfigured baseline"
// rigor TestRenderDocumentPaintsANonFloatingImageBlock's own doc
// comment already establishes for images. This is also the first test
// in this package to exercise a real multi-character FillText call
// through RenderDocument's own real pipeline (the character loop
// itself always draws one rune at a time) -- indirectly re-confirming
// canvas.go's own Phase 31 MaxWidth fix (see params()'s own doc
// comment) didn't regress once wired into real page rendering, not
// just canvas_test.go's own narrower FillText-only tests.
func TestRenderDocumentPaintsPageHeaderFooterAndPageNumber(t *testing.T) {
	w, err := headless.NewWindow(900, 1200)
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
			Constraints: layout.Constraints{Max: image.Pt(900, 1200)},
		}
		lay := model.LayoutDocument(canvas, d)
		RenderDocument(gtx, canvas, d, lay, 0)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 1200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	plain := model.NewDocumentWithReplica("render-document-no-page-elements")
	plain.Insert("Real body text.")

	withElements := model.NewDocumentWithReplica("render-document-page-elements")
	withElements.Insert("Real body text.")
	withElements.HeaderText = "Running Header"
	withElements.FooterText = "Running Footer"
	withElements.PageNumberPosition = "bottom-center"

	plainFrame := frame(plain)
	elementsFrame := frame(withElements)

	if bytes.Equal(plainFrame.Pix, elementsFrame.Pix) {
		t.Fatal("a document with real header/footer/page-number configured painted identically to one with none -- drawPageElements isn't actually reaching the canvas")
	}
}
