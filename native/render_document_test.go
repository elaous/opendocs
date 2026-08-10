package native

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/opendocs/editor/model"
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

// TestRenderDocumentPaintsCustomTextColorAndHighlight proves the main
// character loop (task #107, Phase 37) now paints CharFormat.Color/
// Highlight -- a real, previously-silent gap: Phase 19 first wired the
// toolbar color/highlight pickers to set these fields
// (Document.SetSelectionColorAllCursors/SetSelectionHighlightAllCursors,
// the same real methods "toolbar-color"/"toolbar-highlight" call), but
// nothing in RenderDocument's own per-character loop ever read either
// field back out while drawing until this phase. Built by selecting
// real inserted text and applying both, the same real toolbar path;
// confirms real red ink exists somewhere in the character's own cell
// (not just default black) and a real green pixel exists in that same
// cell's own background (away from the glyph's own ink, in the row's
// own bottom-left corner where "Hi" has no descenders to paint over
// it).
func TestRenderDocumentPaintsCustomTextColorAndHighlight(t *testing.T) {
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

	plain := model.NewDocumentWithReplica("render-document-plain-text-format")
	plain.Insert("Hi")
	plainFrame, _ := frame(plain)

	formatted := model.NewDocumentWithReplica("render-document-colored-highlighted")
	// "Hi" plus trailing padding: format only "Hi" (position 0-2), then
	// collapse the cursor to the far end of the padding before
	// rendering. Without the padding, collapsing to position 2 (right
	// after "Hi") would still draw a caret right at the run's own edge
	// -- and *not* collapsing at all leaves RenderDocument's own
	// selection-highlight rect (a translucent rgba(37, 99, 235, 0.25)
	// overlay, painted after the character loop) blended over both the
	// red glyph and the green highlight below, tinting every sampled
	// pixel toward blue and masking the real Color/Highlight signal
	// this test means to check -- exactly what this test's own first
	// draft hit (every sampled pixel carrying an identical, unexplained
	// blue channel value).
	formatted.Insert("Hi" + strings.Repeat(" ", 40))
	formatted.Cursor, formatted.Anchor = 0, 2
	formatted.SetSelectionColorAllCursors("#ff0000")
	formatted.SetSelectionHighlightAllCursors("#00ff00")
	formatted.Cursor, formatted.Anchor = formatted.Len(), formatted.Len()

	formattedFrame, lay := frame(formatted)
	if bytes.Equal(plainFrame.Pix, formattedFrame.Pix) {
		t.Fatal("a colored+highlighted run painted identically to a plain one -- Color/Highlight aren't reaching the canvas")
	}

	lines := formatted.LogicalLines()
	cl := lay.Chars[lines[0].Start]
	rh := model.RowHeightForLine(formatted.StyleForBlock(0), model.FontSize)
	boxTop := model.RowBoxTop(cl.Y, rh)

	// The full row box, not just the band from the baseline downward --
	// a capital letter's own ink sits ABOVE the baseline (smaller Y),
	// so a scan anchored at cl.Y (the baseline) would miss it entirely.
	region, ok := formattedFrame.SubImage(image.Rect(int(cl.X), int(boxTop), int(cl.X)+40, int(boxTop)+int(rh))).(*image.RGBA)
	if !ok {
		t.Fatal("SubImage did not return a *image.RGBA")
	}
	b := region.Bounds()
	foundRed, foundGreen := false, false
	for y := b.Min.Y; y < b.Max.Y && !(foundRed && foundGreen); y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := region.At(x, y).RGBA()
			if r>>8 > 200 && g>>8 < 60 && bl>>8 < 60 {
				foundRed = true
			}
			if r>>8 < 60 && g>>8 > 200 && bl>>8 < 60 {
				foundGreen = true
			}
		}
	}
	if !foundRed {
		t.Error("no strongly-red pixel found in the run's own cell -- CharFormat.Color isn't painting the glyph")
	}
	if !foundGreen {
		t.Error("no strongly-green pixel found in the run's own cell -- CharFormat.Highlight isn't painting the background")
	}
}

// TestRenderDocumentPaintsStrikethrough proves the main character loop
// (task #107, Phase 37) paints CharFormat.Strikethrough as a thin
// horizontal line through the run -- another silent gap since Phase 19
// wired "toolbar-strikethrough". Built via the real
// Document.ToggleSelectionFormatAllCursors(model.FormatStrikethrough),
// the same real toolbar method: the frame must differ from an
// unformatted baseline, and a real dark pixel must exist at the line's
// own predicted position (y - FontSize*0.3, roughly through a
// lowercase glyph's own middle, matching drawStrikethrough's own real
// formula).
func TestRenderDocumentPaintsStrikethrough(t *testing.T) {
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

	plain := model.NewDocumentWithReplica("render-document-plain-for-strikethrough")
	plain.Insert("Hi")
	plainFrame, _ := frame(plain)

	struck := model.NewDocumentWithReplica("render-document-strikethrough")
	struck.Insert("Hi")
	struck.Cursor, struck.Anchor = 0, 2
	struck.ToggleSelectionFormatAllCursors(model.FormatStrikethrough)

	struckFrame, lay := frame(struck)
	if bytes.Equal(plainFrame.Pix, struckFrame.Pix) {
		t.Fatal("a strikethrough run painted identically to a plain one -- Strikethrough isn't reaching the canvas")
	}

	lines := struck.LogicalLines()
	cl := lay.Chars[lines[0].Start]
	next := lay.Chars[lines[0].Start+1]
	width := next.X - cl.X
	if width <= 0 {
		width = 8
	}
	mx, my := int(cl.X+width/2), int(cl.Y-model.FontSize*0.3)
	r, g, b, a := struckFrame.At(mx, my).RGBA()
	if r>>8 > 150 || g>>8 > 150 || b>>8 > 150 || a>>8 < 200 {
		t.Errorf("pixel at the strikethrough line's own predicted position (%d, %d) = rgba(%d,%d,%d,%d), want dark ink", mx, my, r>>8, g>>8, b>>8, a>>8)
	}
}

// TestRenderDocumentPaintsUnderlineViaLinkStyle proves the main
// character loop (task #107, Phase 37) paints an underline for a run
// whose Underline comes from a resolved character style (the "Link"
// style, Underline: true) -- checking effStyle.Underline, mirroring
// editor/main.gox.go's own real fix for task #223 exactly, including
// that fix's own real limitation: a *raw*, non-style-driven
// CharFormat.Underline (set by plain
// Document.ToggleSelectionFormatAllCursors(model.FormatUnderline), the
// toolbar Underline button's own direct effect) is never actually
// read by EffectiveStyle at all and so never paints on the real web
// build either -- a genuine, pre-existing editor/ bug found while
// porting this phase, not introduced by it and deliberately not fixed
// here (out of scope for a native port; see this phase's own
// ROADMAP.md writeup). Built via the real Document.InsertLink (the
// Insert Link dialog's own commit action), the one real path that
// does resolve to a real Underline: real ink must appear at the
// underline's own predicted position (y+2, just under the baseline).
func TestRenderDocumentPaintsUnderlineViaLinkStyle(t *testing.T) {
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

	plain := model.NewDocumentWithReplica("render-document-plain-for-underline")
	plain.Insert("Hi")
	plainFrame, _ := frame(plain)

	linked := model.NewDocumentWithReplica("render-document-link-underline")
	linked.InsertLink("Hi", "https://example.com")
	if linked.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("Blocks[0].Kind = %v, want BlockParagraph (InsertLink only sets CharFormat, not block Kind)", linked.Blocks[0].Kind)
	}

	linkedFrame, lay := frame(linked)
	if bytes.Equal(plainFrame.Pix, linkedFrame.Pix) {
		t.Fatal("a Link-styled run painted identically to a plain one -- effStyle.Underline isn't reaching the canvas")
	}

	lines := linked.LogicalLines()
	cl := lay.Chars[lines[0].Start]
	next := lay.Chars[lines[0].Start+1]
	width := next.X - cl.X
	if width <= 0 {
		width = 8
	}
	// The underline itself now paints in the Link style's own color
	// (task: link/anchor preview, "Links should be blue like Google
	// Docs" -- EffectiveStyle merges Style.Color the same way it
	// already merges Underline, and this file's own main render loop
	// reuses charColor, already resolved through that same effStyle
	// fallback chain, for both the glyph and its underline/
	// strikethrough) -- #1a73e8, not generic "dark ink" the way a plain
	// character's own default-black underline would be.
	mx, my := int(cl.X+width/2), int(cl.Y)+2
	r, g, b, a := linkedFrame.At(mx, my).RGBA()
	if r>>8 > 60 || g>>8 < 90 || g>>8 > 140 || b>>8 < 200 || a>>8 < 200 {
		t.Errorf("pixel at the underline's own predicted position (%d, %d) = rgba(%d,%d,%d,%d), want the Link style's own #1a73e8 (rgb 26,115,232)", mx, my, r>>8, g>>8, b>>8, a>>8)
	}
}

// TestRenderDocumentShiftsSuperscriptAndSubscriptGlyphs proves the
// main character loop (task #107, Phase 37) shifts a Superscript/
// Subscript glyph's own real drawn baseline -- FontFor already shrinks
// the font size for both (measurement and drawing already agreed on
// that much before this phase), but nothing moved the glyph's own Y
// position until now. Built via the real
// Document.ToggleSelectionFormatAllCursors(model.FormatSuperscript/
// FormatSubscript): a superscript run's own real ink must sit above
// (smaller Y than) an unshifted baseline run's, and a subscript run's
// own ink below it -- the same "assert the real shifted position, not
// just that painting differs" rigor
// TestFillTextBaselineMiddleShiftsInkBelowTheDefaultAlphabeticBaseline
// (canvas_test.go, Phase 31) already established for SetTextBaseline.
func TestRenderDocumentShiftsSuperscriptAndSubscriptGlyphs(t *testing.T) {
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

	// ink crops each frame to a generous band around the real
	// (unshifted) glyph position before scanning for non-white ink --
	// scanning the whole frame would also catch the page's own gray
	// backdrop (rgb(229, 231, 235), which nonWhiteBounds' own <250
	// threshold treats as "non-white" too) wherever the page rect
	// doesn't fully cover the window, landing a false bounds.Min.Y=0
	// for every frame regardless of the glyph's own real position.
	ink := func(img *image.RGBA, lay *model.Layout) (image.Rectangle, bool) {
		cl := lay.Chars[0]
		region, ok := img.SubImage(image.Rect(int(cl.X)-5, int(cl.Y)-40, int(cl.X)+30, int(cl.Y)+10)).(*image.RGBA)
		if !ok {
			t.Fatal("SubImage did not return a *image.RGBA")
		}
		return nonWhiteBounds(region)
	}

	// Each document inserts "H" followed by 40 trailing spaces, selects
	// just the "H" (position 0-1) to apply its own format, then
	// collapses the cursor to the very end of the padding -- far
	// outside ink's own crop window above. Without the padding, the
	// primary cursor's own real paint (RenderDocument's selection-
	// highlight rect while [0,1) stays selected, or its caret once
	// collapsed back to position 1, immediately after "H") would
	// dominate the very same region this test measures, at the same
	// full-row-height Y extent regardless of the glyph's own much
	// smaller Superscript/Subscript shift -- masking the real signal
	// entirely, exactly what this test's own first draft hit
	// (superscript/subscript/baseline all reporting an identical ink
	// top).
	baseline := model.NewDocumentWithReplica("render-document-baseline-glyph")
	baseline.Insert("H" + strings.Repeat(" ", 40))
	baseline.Cursor, baseline.Anchor = baseline.Len(), baseline.Len()
	baselineFrame, baselineLay := frame(baseline)
	baselineBounds, ok := ink(baselineFrame, baselineLay)
	if !ok {
		t.Fatal("no non-white ink found in the baseline frame at all")
	}

	super := model.NewDocumentWithReplica("render-document-superscript-glyph")
	super.Insert("H" + strings.Repeat(" ", 40))
	super.Cursor, super.Anchor = 0, 1
	super.ToggleSelectionFormatAllCursors(model.FormatSuperscript)
	super.Cursor, super.Anchor = super.Len(), super.Len()
	superFrame, superLay := frame(super)
	superBounds, ok := ink(superFrame, superLay)
	if !ok {
		t.Fatal("no non-white ink found in the superscript frame at all")
	}
	if superBounds.Min.Y >= baselineBounds.Min.Y {
		t.Errorf("superscript ink top (y=%d) is not above the baseline ink top (y=%d)", superBounds.Min.Y, baselineBounds.Min.Y)
	}

	sub := model.NewDocumentWithReplica("render-document-subscript-glyph")
	sub.Insert("H" + strings.Repeat(" ", 40))
	sub.Cursor, sub.Anchor = 0, 1
	sub.ToggleSelectionFormatAllCursors(model.FormatSubscript)
	sub.Cursor, sub.Anchor = sub.Len(), sub.Len()
	subFrame, subLay := frame(sub)
	subBounds, ok := ink(subFrame, subLay)
	if !ok {
		t.Fatal("no non-white ink found in the subscript frame at all")
	}
	if subBounds.Min.Y <= baselineBounds.Min.Y {
		t.Errorf("subscript ink top (y=%d) is not below the baseline ink top (y=%d)", subBounds.Min.Y, baselineBounds.Min.Y)
	}
}

// TestRenderDocumentPaintsCommentHighlightWash proves the main
// character loop (task #107, Phase 38) paints a comment's own light
// amber anchor wash behind text carrying a real CharFormat.CommentID
// -- closing part of Tier D item 13's own "comments" gap (rendering
// fidelity for a document that already carries a comment; native
// still has no UI of its own to add/browse/resolve one). Built via
// the real Document.AddComment, the same real method the toolbar's
// own "Add Comment" action calls: the frame must differ from an
// uncommented baseline, and a real amber-ish pixel (high red, high-
// but-lower green, low blue -- rgba(255, 193, 7, 0.35) over white)
// must exist somewhere in the run's own row. A second, separately
// highlighted+commented run confirms the real precedence
// redrawImpl's own CommentID branch establishes: a user's own
// Highlight wins outright over the comment wash on the same
// character, so that run's own row must show the highlight's real
// blue, not amber.
func TestRenderDocumentPaintsCommentHighlightWash(t *testing.T) {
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

	scanFor := func(img *image.RGBA, region image.Rectangle, match func(r, g, b uint32) bool) bool {
		for y := region.Min.Y; y < region.Max.Y; y++ {
			for x := region.Min.X; x < region.Max.X; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if match(r>>8, g>>8, b>>8) {
					return true
				}
			}
		}
		return false
	}

	plain := model.NewDocumentWithReplica("render-document-plain-for-comment")
	plain.Insert("Hi" + strings.Repeat(" ", 40))
	plain.Cursor, plain.Anchor = plain.Len(), plain.Len()
	plainFrame := frame(plain)

	commented := model.NewDocumentWithReplica("render-document-commented")
	commented.Insert("Hi" + strings.Repeat(" ", 40))
	commented.Cursor, commented.Anchor = 0, 2
	if id := commented.AddComment("a real comment", "reviewer"); id == "" {
		t.Fatal("AddComment returned \"\", expected a real comment ID")
	}
	commented.Cursor, commented.Anchor = commented.Len(), commented.Len()

	commentedFrame := frame(commented)
	if bytes.Equal(plainFrame.Pix, commentedFrame.Pix) {
		t.Fatal("a commented run painted identically to a plain one -- the comment wash isn't reaching the canvas")
	}

	row := image.Rect(90, 75, 140, 105)
	amber := func(r, g, b uint32) bool { return r > 240 && g > 220 && g < 250 && b > 190 && b < 225 && b < g }
	if !scanFor(commentedFrame, row, amber) {
		t.Error("no amber-ish pixel found in the commented run's own row -- the comment wash isn't painting the expected color")
	}

	// A highlighted+commented run: the user's own Highlight must win,
	// not the comment wash -- confirming the charFmt.Highlight == ""
	// guard redrawImpl's own CommentID branch depends on actually
	// suppresses the wash here too, not just skips it by coincidence.
	highlightedAndCommented := model.NewDocumentWithReplica("render-document-highlighted-commented")
	highlightedAndCommented.Insert("Hi" + strings.Repeat(" ", 40))
	highlightedAndCommented.Cursor, highlightedAndCommented.Anchor = 0, 2
	highlightedAndCommented.SetSelectionHighlightAllCursors("#0000ff")
	if id := highlightedAndCommented.AddComment("a real comment", "reviewer"); id == "" {
		t.Fatal("AddComment returned \"\", expected a real comment ID")
	}
	highlightedAndCommented.Cursor, highlightedAndCommented.Anchor = highlightedAndCommented.Len(), highlightedAndCommented.Len()

	highlightedFrame := frame(highlightedAndCommented)
	blue := func(r, g, b uint32) bool { return r < 60 && g < 60 && b > 200 }
	if !scanFor(highlightedFrame, row, blue) {
		t.Error("no strongly-blue pixel found in the highlighted+commented run's own row -- Highlight should win over the comment wash, not the other way around")
	}
	if scanFor(highlightedFrame, row, amber) {
		t.Error("an amber-ish pixel was found in the highlighted+commented run's own row -- the comment wash painted even though Highlight was also set, want Highlight to win outright")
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

// TestFootnotesByPageGroupsByPageAndOrdinal proves footnotesByPage
// (task #107, footnotes phase) groups every real footnote by the page
// its own FootnoteMark actually landed on (via a real
// model.LayoutDocument call, not a hand-built Layout), in document
// order, each carrying its own real 1-based ordinal from
// model.FootnoteNumbers -- a plain unit test, no headless GPU needed,
// mirroring editor/rendering.go's own identically-named function this
// mirrors.
func TestFootnotesByPageGroupsByPageAndOrdinal(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)

	d := model.NewDocumentWithReplica("footnotes-by-page-test")
	d.Insert("Hello world")
	d.ResetCursorTo(5) // right after "Hello"
	d.AddFootnote("first note")
	d.ResetCursorTo(d.Len())
	d.AddFootnote("second note")

	lay := model.LayoutDocument(canvas, d)
	byPage := footnotesByPage(d, lay)

	entries, ok := byPage[0]
	if !ok || len(entries) != 2 {
		t.Fatalf("byPage[0] = %+v, want 2 entries", entries)
	}
	if entries[0].Number != 1 || entries[0].Text != "first note" {
		t.Fatalf("entries[0] = %+v, want Number=1 Text=%q", entries[0], "first note")
	}
	if entries[1].Number != 2 || entries[1].Text != "second note" {
		t.Fatalf("entries[1] = %+v, want Number=2 Text=%q", entries[1], "second note")
	}
}

// TestRenderDocumentPaintsFootnoteArea proves drawFootnotes/
// footnotesByPage (task #107, footnotes phase) are genuinely wired
// into RenderDocument's own real per-page pipeline: a document with a
// real footnote (Document.AddFootnote, the same real method
// FootnotePanel's own Insert calls) paints a different frame than an
// otherwise-identical document with none -- the same "differs from an
// unconfigured baseline" rigor
// TestRenderDocumentPaintsPageHeaderFooterAndPageNumber's own doc
// comment already establishes for header/footer/page-number -- with
// real ink specifically inside the page's own bottom-margin band,
// where the footnote area draws.
func TestRenderDocumentPaintsFootnoteArea(t *testing.T) {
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

	plain := model.NewDocumentWithReplica("render-document-no-footnote")
	plain.Insert("Real body text.")

	withFootnote := model.NewDocumentWithReplica("render-document-with-footnote")
	withFootnote.Insert("Real body text.")
	withFootnote.ResetCursorTo(4) // right after "Real"
	withFootnote.AddFootnote("A real footnote note, long enough to be visible.")
	withFootnote.ResetCursorTo(withFootnote.Len())

	plainFrame := frame(plain)
	footnoteFrame := frame(withFootnote)

	if bytes.Equal(plainFrame.Pix, footnoteFrame.Pix) {
		t.Fatal("a document with a real footnote painted identically to one with none -- drawFootnotes isn't actually reaching the canvas")
	}

	w2, h2 := withFootnote.PageDimensions()
	mb := withFootnote.EffectiveMarginBottom()
	// The bottom-margin band on page 0, where the footnote area draws
	// (drawFootnotes' own areaBottom = pageBottom - marginBottom +
	// footnoteAreaInset) -- narrower than the full margin band so this
	// can't accidentally match the page's own border stroke instead.
	band := image.Rect(0, int(h2-mb), int(w2), int(h2)-5)
	nonWhite := func(r, g, b uint32) bool { return r < 250 || g < 250 || b < 250 }
	found := false
	for y := band.Min.Y; y < band.Max.Y && !found; y++ {
		for x := band.Min.X; x < band.Max.X; x++ {
			r, g, b, _ := footnoteFrame.At(x, y).RGBA()
			if nonWhite(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no non-white ink found in the page's own bottom-margin band -- the footnote area should have painted its own divider rule and note text there")
	}
}

// TestRenderDocumentPaintsSpellcheckSquiggle proves canvas.SetSpellCheck/
// RenderDocument's own squiggle pass (task #107, Phase 42) genuinely
// reaches the canvas: with no SetSpellCheck call at all, canvas.spell.
// dict stays nil (its own zero value) and a document with a real
// misspelled word paints identically to a plain baseline -- the exact
// pre-Phase-42 behavior every earlier native test in this package
// already relies on. Once SetSpellCheck is given the real embedded
// English dictionary (model.DictFor("en"), the same one
// SpellDictFor/spellcheck_test.go already exercise), the same document
// paints a real red pixel in the misspelled word's own row -- proving
// this isn't just "the frame changed somewhere" but specifically that
// spellSquiggleColor (rgb(220, 38, 38)) landed where the squiggle draw
// block computes it.
func TestRenderDocumentPaintsSpellcheckSquiggle(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	dict, ok := model.DictFor("en")
	if !ok {
		t.Fatal(`model.DictFor("en") returned ok=false -- can't test squiggles without a real dictionary`)
	}
	const misspelled = "zzxyqnonword"
	if _, known := dict[misspelled]; known {
		t.Fatalf("test bug: %q is apparently a real dictionary word, pick a different one", misspelled)
	}

	frame := func(spellCheckOn bool) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		if spellCheckOn {
			canvas.SetSpellCheck(dict, nil)
		}
		d := model.NewDocumentWithReplica("render-document-spellcheck-test")
		d.Insert(misspelled)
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

	withoutSpellCheck := frame(false)
	withSpellCheck := frame(true)
	if bytes.Equal(withoutSpellCheck.Pix, withSpellCheck.Pix) {
		t.Fatal("frame with SetSpellCheck given a real dict painted identically to one with spellcheck never enabled -- the squiggle isn't reaching the canvas")
	}

	row := image.Rect(0, 60, 200, 100)
	red := func(r, g, b uint32) bool { return r > 180 && r < 255 && g < 100 && b < 100 }
	found := false
	for y := row.Min.Y; y < row.Max.Y && !found; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withSpellCheck.At(x, y).RGBA()
			if red(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no red squiggle-colored pixel found in the misspelled word's own row")
	}

	// The "off" frame must never show that same red pixel anywhere --
	// confirms the earlier byte-diff wasn't coincidentally caused by
	// something else entirely.
	for y := row.Min.Y; y < row.Max.Y; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withoutSpellCheck.At(x, y).RGBA()
			if red(r>>8, g>>8, b>>8) {
				t.Fatal("a red squiggle-colored pixel was found even with SetSpellCheck never called -- canvas.spell.dict isn't defaulting to off")
			}
		}
	}
}

// TestRenderDocumentPaintsGrammarSquiggle proves canvas.SetGrammarCheck/
// RenderDocument's own grammar-issue squiggle pass (task #107, Phase
// 46) genuinely reaches the canvas, mirroring
// TestRenderDocumentPaintsSpellcheckSquiggle's own shape exactly: with
// SetGrammarCheck never called, canvas.grammar.enabled stays false (its
// own zero value) and a document containing a real repeated word (one
// of model.GrammarCheckRanges' own three offline rules,
// repeatedWordIssues) paints identically to a plain baseline. Once
// SetGrammarCheck(true, nil) is given, the same document paints a real
// blue pixel in the repeated word's own row -- proving this isn't just
// "the frame changed somewhere" but specifically that
// grammarSquiggleColor (rgb(37, 99, 235)) landed where the grammar
// squiggle draw block computes it, a few pixels below where the
// spellcheck squiggle test above finds its own red pixel.
func TestRenderDocumentPaintsGrammarSquiggle(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	const repeated = "the the"

	frame := func(grammarCheckOn bool) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		if grammarCheckOn {
			canvas.SetGrammarCheck(true, nil)
		}
		d := model.NewDocumentWithReplica("render-document-grammar-test")
		d.Insert(repeated)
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

	withoutGrammarCheck := frame(false)
	withGrammarCheck := frame(true)
	if bytes.Equal(withoutGrammarCheck.Pix, withGrammarCheck.Pix) {
		t.Fatal("frame with SetGrammarCheck(true, nil) painted identically to one with grammar checking never enabled -- the squiggle isn't reaching the canvas")
	}

	row := image.Rect(0, 60, 300, 120)
	blue := func(r, g, b uint32) bool { return b > 180 && b < 255 && r < 100 && g < 160 }
	found := false
	for y := row.Min.Y; y < row.Max.Y && !found; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withGrammarCheck.At(x, y).RGBA()
			if blue(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no blue squiggle-colored pixel found in the repeated word's own row")
	}

	// The "off" frame must never show that same blue pixel anywhere --
	// confirms the earlier byte-diff wasn't coincidentally caused by
	// something else entirely.
	for y := row.Min.Y; y < row.Max.Y; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withoutGrammarCheck.At(x, y).RGBA()
			if blue(r>>8, g>>8, b>>8) {
				t.Fatal("a blue squiggle-colored pixel was found even with SetGrammarCheck never called -- canvas.grammar.enabled isn't defaulting to off")
			}
		}
	}
}

// TestRenderDocumentPaintsPeerCursor proves canvas.SetPeers/
// drawPeerCursors (task #107, Phase 43) genuinely reach the canvas: a
// real model.PresencePeer (built via model.LocalPresence, the same
// real constructor a live sync tick would use, not a hand-built
// struct literal) resolves through model.ResolvePeerCursor and paints
// a real caret in the peer's own color plus a name-label background,
// neither present in a baseline frame with no peers set.
func TestRenderDocumentPaintsPeerCursor(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	// docReplica is deliberately shared between the peer's own source
	// document below and every frame() call's own freshly built one:
	// Document.nextBlockID derives a block's own ID from d.Replica plus
	// a per-instance counter starting at 0 (document.go's own
	// nextBlockID), so two separate *model.Document instances built
	// from the identical replica string and identical Insert calls
	// deterministically land on the identical first BlockID -- the real
	// property ResolvePeerCursor's own BlockID lookup depends on. Using
	// two different replica strings here (this test's own first draft)
	// silently made every peer unresolvable (ok=false), the exact "peer
	// simply skipped this redraw" no-op case drawPeerCursors' own doc
	// comment describes for a genuinely stale peer -- caught by the
	// very frame-diff assertion below, not a passing-for-the-wrong-
	// reason test.
	const docReplica = "render-document-peer-test"

	frame := func(peers []model.PresencePeer) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		if peers != nil {
			canvas.SetPeers(peers)
		}
		d := model.NewDocumentWithReplica(docReplica)
		d.Insert("Hello peer")
		d.Cursor, d.Anchor = 0, 0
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

	// Build the real peer against a separate *model.Document sharing
	// docReplica (own cursor left at index 5, "Hello|peer") so its own
	// BlockID resolves against every frame() document's own identical
	// first block.
	peerDoc := model.NewDocumentWithReplica(docReplica)
	peerDoc.Insert("Hello peer")
	peerDoc.Cursor, peerDoc.Anchor = 5, 5
	peer := model.LocalPresence(peerDoc, "peer-replica", "Ada", "#e11d48")

	withoutPeers := frame(nil)
	withPeers := frame([]model.PresencePeer{peer})
	if bytes.Equal(withoutPeers.Pix, withPeers.Pix) {
		t.Fatal("frame with a real peer set painted identically to one with no peers -- drawPeerCursors isn't reaching the canvas")
	}

	d := model.NewDocumentWithReplica(docReplica)
	d.Insert("Hello peer")
	canvas := NewGioCanvas(th.Shaper)
	lay := model.LayoutDocument(canvas, d)
	pos, ok := model.ResolvePeerCursor(d, peer)
	if !ok {
		t.Fatal("ResolvePeerCursor returned ok=false for a freshly built peer against an identical document")
	}
	cl := lay.Chars[pos]

	region := image.Rect(int(cl.X)-2, int(cl.Y)-20, int(cl.X)+60, int(cl.Y)+20)
	roseish := func(r, g, b uint32) bool { return r > 180 && r < 255 && g < 80 && b < 80 }
	found := false
	for y := region.Min.Y; y < region.Max.Y && !found; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r, g, b, _ := withPeers.At(x, y).RGBA()
			if roseish(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no rose-colored (#e11d48) pixel found near the peer's own resolved cursor position -- caret/label aren't painting where expected")
	}
}

// TestRenderDocumentPaintsDesignOverlay proves canvas.SetDesignMode/
// drawDesignOverlay (task #107, Phase 44) genuinely reach the canvas:
// a document's own default (synthesized, no explicit Frame overrides)
// column frame paints a real blue border/handle overlay once
// SetDesignMode(true) is set, absent from a baseline frame with Design
// mode left off (canvas.designMode's own zero value, false) -- the
// exact pre-Phase-44 behavior every earlier native test in this
// package already relies on.
func TestRenderDocumentPaintsDesignOverlay(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(designMode bool) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		if designMode {
			canvas.SetDesignMode(true)
		}
		d := model.NewDocumentWithReplica("render-document-design-overlay-test")
		d.Insert("Hello frames")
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

	withoutOverlay := frame(false)
	withOverlay := frame(true)
	if bytes.Equal(withoutOverlay.Pix, withOverlay.Pix) {
		t.Fatal("frame with SetDesignMode(true) painted identically to one with Design mode off -- drawDesignOverlay isn't reaching the canvas")
	}

	w2, h2 := (&model.Document{}).PageDimensions()
	region := image.Rect(0, 0, int(w2), int(h2))
	blue := func(r, g, b uint32) bool { return r < 80 && g > 70 && g < 140 && b > 200 }
	found := false
	for y := region.Min.Y; y < region.Max.Y && !found; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r, g, b, _ := withOverlay.At(x, y).RGBA()
			if blue(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no design-overlay-colored (rgb(37, 99, 235)) pixel found anywhere on the page -- border/handles aren't painting")
	}

	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r, g, b, _ := withoutOverlay.At(x, y).RGBA()
			if blue(r>>8, g>>8, b>>8) {
				t.Fatal("a design-overlay-colored pixel was found even with Design mode off -- canvas.designMode isn't defaulting to off")
			}
		}
	}
}

// TestRenderDocumentPaintsFindHighlight proves canvas.SetFindMatches/
// drawFindHighlights (task #107, Phase 57) genuinely reach the canvas,
// mirroring TestRenderDocumentPaintsSpellcheckSquiggle's own shape:
// with no SetFindMatches call at all (canvas.findMatches stays nil,
// its own zero value), a document with real matching text paints
// identically to a plain baseline; once SetFindMatches is given two
// real matches (one of them marked Current), the same document paints
// real amber/orange highlight-colored pixels in their own row, neither
// present in the baseline.
func TestRenderDocumentPaintsFindHighlight(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(withMatches bool) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		d := model.NewDocumentWithReplica("render-document-find-test")
		d.Insert("cat cat cat")
		d.Cursor, d.Anchor = 0, 0
		if withMatches {
			matches := d.FindAll("cat", false, false)
			if len(matches) != 3 {
				t.Fatalf("test bug: FindAll found %d matches, want 3", len(matches))
			}
			canvas.SetFindMatches(matches, 1) // mark the second "cat" current
		}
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

	withoutMatches := frame(false)
	withMatches := frame(true)
	if bytes.Equal(withoutMatches.Pix, withMatches.Pix) {
		t.Fatal("frame with SetFindMatches given real matches painted identically to one with no matches set -- drawFindHighlights isn't reaching the canvas")
	}

	row := image.Rect(0, 60, 200, 100)
	// amber (rgba(250, 204, 21, 0.45)) and orange (rgba(249, 115, 22,
	// 0.65)) alpha-blended over the white page background both land
	// well clear of white/black/blue(selection)/red(spellcheck): high
	// red, mid-to-high green, low-to-mid blue.
	highlight := func(r, g, b uint32) bool { return r > 230 && g > 150 && g < 250 && b < 200 }
	found := false
	for y := row.Min.Y; y < row.Max.Y && !found; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withMatches.At(x, y).RGBA()
			if highlight(r>>8, g>>8, b>>8) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no find-highlight-colored pixel found in the matched text's own row")
	}

	for y := row.Min.Y; y < row.Max.Y; y++ {
		for x := row.Min.X; x < row.Max.X; x++ {
			r, g, b, _ := withoutMatches.At(x, y).RGBA()
			if highlight(r>>8, g>>8, b>>8) {
				t.Fatal("a find-highlight-colored pixel was found even with SetFindMatches never called -- canvas.findMatches isn't defaulting to off")
			}
		}
	}
}

// TestTruncateWithEllipsisLeavesShortTextUnchanged proves
// truncateWithEllipsis (task #107, Phase 62) is a no-op once text
// already fits within maxWidth -- the common case for most real
// tooltips (a short link href, a one-word misspelling suggestion),
// mirroring real CSS text-overflow: ellipsis's own identical
// "unclipped text is untouched" behavior.
func TestTruncateWithEllipsisLeavesShortTextUnchanged(t *testing.T) {
	canvas := scrollTestCanvas(t)
	canvas.SetFont(commentPreviewFont)
	got := truncateWithEllipsis(canvas, "short", 1000)
	if got != "short" {
		t.Errorf("truncateWithEllipsis(%q, 1000) = %q, want unchanged", "short", got)
	}
}

// TestTruncateWithEllipsisClipsLongTextToFitMaxWidth proves the real
// clipping case: a real long string (mirroring what a real long
// comment/grammar message could be) truncates to something both
// strictly shorter than the original and narrower than maxWidth, and
// ends in "..." -- real CSS text-overflow: ellipsis's own visible
// signal that more text exists than is shown.
func TestTruncateWithEllipsisClipsLongTextToFitMaxWidth(t *testing.T) {
	canvas := scrollTestCanvas(t)
	canvas.SetFont(commentPreviewFont)
	long := strings.Repeat("a real long comment that keeps going ", 10)
	const maxWidth = 100.0

	got := truncateWithEllipsis(canvas, long, maxWidth)

	if got == long {
		t.Fatal("truncateWithEllipsis returned the original text unchanged -- it should have clipped")
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("truncateWithEllipsis(long, %v) = %q, want a trailing \"...\"", maxWidth, got)
	}
	if w := canvas.MeasureTextWidth(got); w > maxWidth {
		t.Errorf("truncateWithEllipsis(long, %v) measures %v wide, want <= %v", maxWidth, w, maxWidth)
	}
}

// TestTruncateWithEllipsisHandlesMultiByteRunesWithoutCorruption
// proves truncation walks whole runes, not bytes -- task #134's own
// real non-ASCII text support means a real comment/link/spellcheck
// tooltip could carry CJK, Cyrillic, or Arabic text, and a byte-level
// cut partway through a multi-byte UTF-8 sequence would produce
// invalid, corrupted output.
func TestTruncateWithEllipsisHandlesMultiByteRunesWithoutCorruption(t *testing.T) {
	canvas := scrollTestCanvas(t)
	canvas.SetFont(commentPreviewFont)
	long := strings.Repeat("日本語のテキスト", 5)

	got := truncateWithEllipsis(canvas, long, 60)

	if !utf8.ValidString(got) {
		t.Fatalf("truncateWithEllipsis produced invalid UTF-8: %q", got)
	}
	if got == long {
		t.Fatal("truncateWithEllipsis returned the original multi-byte text unchanged -- it should have clipped")
	}
}

// TestDrawHoverTooltipTruncatesALongCommentToMaxWidth proves the real
// end-to-end path (task #107, Phase 62): a real long comment, shown
// through the real updateCommentHover/drawHoverTooltip pair (task
// #107, Phase 50/58), paints a tooltip box no wider than
// commentPreviewMaxWidth plus its own horizontal padding -- not the
// full, much wider box an untruncated long comment would otherwise
// need. Closes the "no text-wrapping/ellipsis is attempted" gap
// drawHoverTooltip's own doc comment used to disclose.
func TestDrawHoverTooltipTruncatesALongCommentToMaxWidth(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-tooltip-truncate-test")
	d.Insert("Hello native world")
	d.Anchor, d.Cursor = 6, 12 // "native"
	longComment := strings.Repeat("a real long comment that keeps going ", 10)
	d.AddComment(longComment, commentAuthorName)
	d.Cursor, d.Anchor = 0, 0

	lay := model.LayoutDocument(canvas, d)
	mid := lay.Chars[9]
	updateCommentHover(canvas, d, lay, mid.X, mid.Y)
	if !canvas.input.commentPreview.Visible {
		t.Fatal("test bug: commentPreview never became visible")
	}

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 700)}}
	RenderDocument(gtx, canvas, d, lay, 0)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 900, 700))
	if err := w.Screenshot(img); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}

	// drawHoverTooltip's own StrokeRect paints the box's own left and
	// right 1px vertical edges in commentPreviewBorder -- at a row
	// safely inside the box's own height (h=18, padY=4) but away from
	// its top/bottom edges, exactly two such pixels should appear: the
	// tooltip's own real left and right border, however wide the box
	// actually ended up (commentPreviewBg's own white fill in between
	// is indistinguishable from the plain white page background around
	// it, so the border pixels themselves -- not a plain white scan --
	// are what actually delimits the box's own real width here).
	rowY := int(mid.Y+16) + 9
	isBorder := func(x int) bool {
		r, g, b, _ := img.At(x, rowY).RGBA()
		return r>>8 == 209 && g>>8 == 213 && b>>8 == 219
	}
	left, right := -1, -1
	for x := 0; x < 900; x++ {
		if isBorder(x) {
			if left < 0 {
				left = x
			}
			right = x
		}
	}
	if left < 0 {
		t.Fatal("no tooltip-border-colored pixel found in the tooltip's own row -- drawHoverTooltip isn't reaching the canvas")
	}

	const padX = 6.0
	gotWidth := right - left
	wantMaxWidth := int(commentPreviewMaxWidth+padX*2) + 5 // slack for StrokeRect/rounding
	if gotWidth > wantMaxWidth {
		t.Errorf("tooltip's own real painted width = %d px (left=%d right=%d), want <= %d (commentPreviewMaxWidth=%v not enforced -- the full untruncated comment was painted instead)", gotWidth, left, right, wantMaxWidth, commentPreviewMaxWidth)
	}
}
