//go:build js && wasm

// rendering.go paints one frame of the canvas: page rectangles and
// margin guides, each page's own background image and header/footer/
// page-number furniture, and every logical line's gutter/background
// decoration (bullets, numbering, quote bars, code shading, column
// rules, inline images, table cells). Called from redrawImpl
// (main.gox) once per redraw, after layoutDocument has produced the
// *layout this frame paints against.
package editor

import (
	"math"
	"strconv"

	"github.com/elaous/opendocs/editor/model"
)

// drawPages paints every page rectangle spanning the current
// viewport -- white fill, background image (task #82), border, an
// optional margin guide (task #85's View Margins toggle), and header/
// footer/page-number furniture (task #84) -- or, in Pageless mode, a
// single endless white band with none of that page furniture at all.
func (ed *editor) drawPages(viewportH float64) {
	w, h := ed.doc.PageDimensions()
	if ed.doc.Pageless {
		// Continuous view: one endless sheet of paper -- no page
		// rectangles, borders, or gaps to draw at all, just white
		// under the whole content band for as far as the viewport
		// can see.
		ed.ctx.SetFillStyle("rgb(255, 255, 255)")
		ed.ctx.FillRect(0, 0, w, viewportH)
		return
	}
	footnotesByPage := ed.footnotesByPage()
	first, last := ed.doc.PagesSpanning(ed.scrollY, viewportH)
	for p := first; p <= last; p++ {
		y := ed.doc.PageTop(p) - ed.scrollY
		ed.ctx.SetFillStyle("rgb(255, 255, 255)")
		ed.ctx.FillRect(0, y, w, h)
		ed.drawPageBackground(p, 0, y, w, h)
		ed.ctx.SetStrokeStyle("rgb(209, 213, 219)")
		ed.ctx.SetLineWidth(1)
		ed.ctx.StrokeRect(0, y, w, h)
		if ed.showMargins {
			ed.ctx.SetStrokeStyle("rgb(191, 219, 254)")
			ed.ctx.SetLineWidth(1)
			ml, mt, mr, mb := ed.doc.EffectiveMarginLeft(), ed.doc.EffectiveMarginTop(), ed.doc.EffectiveMarginRight(), ed.doc.EffectiveMarginBottom()
			ed.ctx.StrokeRect(ml, y+mt, w-ml-mr, h-mt-mb)
		}
		ed.drawPageElements(p, 0, y, w, h)
		ed.drawFootnotes(0, y, w, h, footnotesByPage[p])
	}
}

// numberedFootnote pairs a footnote's own current ordinal (task #84's
// own "never stale" property, FootnoteNumbers -- see footnote.go's own
// package doc comment) with its Text, footnotesByPage/drawFootnotes'
// own draw-ready shape.
type numberedFootnote struct {
	Number int
	Text   string
}

// footnotesByPage groups every footnote in the document by the page
// its own FootnoteMark character landed on (ed.lastLayout.Chars[i].Page
// -- the exact same page LayoutDocument's own footnoteReserved
// accumulated room for), in document order -- computed once per redraw
// (an O(document length) pass over the buffer, not once per page), the
// same "once per redraw" cost commentResolved/footnoteNumbers already
// establish in main.gox's own redrawImpl.
func (ed *editor) footnotesByPage() map[int][]numberedFootnote {
	out := make(map[int][]numberedFootnote)
	numbers := model.FootnoteNumbers(ed.doc)
	n := ed.doc.Len()
	for i := 0; i < n; i++ {
		if ed.doc.RuneAt(i) != model.FootnoteMark {
			continue
		}
		id := ed.doc.FmtAt(i).FootnoteID
		num, ok := numbers[id]
		if !ok {
			continue
		}
		text, ok := ed.doc.FootnoteText(id)
		if !ok {
			continue
		}
		page := ed.lastLayout.Chars[i].Page
		out[page] = append(out[page], numberedFootnote{Number: num, Text: text})
	}
	return out
}

// footnoteAreaInset/footnoteRuleGap are drawFootnotes' own fixed
// styling -- footnoteAreaInset matches drawPageElements' own
// pageElementInset (footer text and the footnote area both sit inside
// the same bottom-margin band), footnoteRuleGap is the small gap
// between the area's own top divider rule and its first line of text.
const (
	footnoteAreaInset = pageElementInset
	footnoteRuleGap   = 6.0
)

// drawFootnotes paints page's own footnote area at its bottom -- a
// thin divider rule followed by each footnote's own "N. wrapped note
// text" block, stacked top-to-bottom in document order, inside the
// exact room LayoutDocument's own footnoteReserved already reserved
// for it (textlayout.go). A no-op for a page with none. Uses the
// identical model.FootnoteBodyFont/model.WrapPlainText pair
// LayoutDocument's own reservation measurement used, so the wrapped
// line count drawn here always matches the height that was actually
// reserved -- a font/wrap mismatch between the two would either leave
// unused blank space or silently overflow past the reserved area.
// Deliberately spans the page's own full content width regardless of
// how many columns the page's body text is flowing through (a real
// footnote area conventionally runs under every column, not just the
// one its own reference mark happened to be discovered in) -- see
// footnoteReserved's own doc comment in textlayout.go for the
// resulting, disclosed v1 approximation this shares: the reservation
// itself is measured against whichever column's own (usually
// page-width, in the single-column case this mechanism is scoped to)
// frame the mark landed in, not always this exact full-width figure.
func (ed *editor) drawFootnotes(x, y, w, h float64, footnotes []numberedFootnote) {
	if len(footnotes) == 0 {
		return
	}
	ml, mr, mb := ed.doc.EffectiveMarginLeft(), ed.doc.EffectiveMarginRight(), ed.doc.EffectiveMarginBottom()
	contentWidth := w - ml - mr

	ed.ctx.Save()
	ed.ctx.SetFont(model.FootnoteBodyFont())
	ed.ctx.SetTextAlign("left")
	ed.ctx.SetTextBaseline("alphabetic")

	lineSets := make([][]string, len(footnotes))
	totalLines := 0
	for i, f := range footnotes {
		lines := model.WrapPlainText(ed.ctx, strconv.Itoa(f.Number)+". "+f.Text, contentWidth)
		lineSets[i] = lines
		totalLines += len(lines)
	}

	areaBottom := y + h - mb + footnoteAreaInset
	areaTop := areaBottom - float64(totalLines)*model.FootnoteLineHeight
	ed.ctx.SetStrokeStyle("rgb(209, 213, 219)")
	ed.ctx.SetLineWidth(1)
	ed.ctx.BeginPath()
	ed.ctx.MoveTo(x+ml, areaTop-footnoteRuleGap)
	ed.ctx.LineTo(x+ml+contentWidth, areaTop-footnoteRuleGap)
	ed.ctx.Stroke()

	ed.ctx.SetFillStyle("rgb(75, 85, 99)")
	lineY := areaTop
	for _, lines := range lineSets {
		for _, line := range lines {
			ed.ctx.FillText(line, x+ml, lineY+model.FootnoteBodyFontSize)
			lineY += model.FootnoteLineHeight
		}
	}

	ed.ctx.Restore()
}

// drawPageBackground paints page's own background image (task #82),
// if one is configured, at rect (x, y, w, h) -- called from drawPages
// right after that page's own white fill and before its border, so
// the background sits under the border/margin-guide strokes and
// under all real content but over the plain white base. A no-op with
// no image (backgroundImageForPage's own "" result) or before the
// image has finished decoding (ed.imageFor's own Complete() check,
// the same "pops in a frame later" tolerance every other image draw
// in this app already has). coverFit's own overflow is clipped to
// the page rect (Save/Rect/Clip/Restore) rather than left to paint
// outside it, since "cover" by definition scales past the box in
// whichever dimension doesn't match the image's own aspect ratio.
func (ed *editor) drawPageBackground(page int, x, y, w, h float64) {
	src := model.BackgroundImageForPage(model.ParseBackgroundMode(ed.doc.BackgroundMode), ed.doc.BackgroundImages, page)
	if src == "" {
		return
	}
	img := ed.imageFor(src)
	if !img.Complete() {
		return
	}
	dw, dh, ox, oy := model.CoverFit(float64(img.NaturalWidth()), float64(img.NaturalHeight()), w, h)
	if dw <= 0 || dh <= 0 {
		return
	}
	ed.ctx.Save()
	ed.ctx.BeginPath()
	ed.ctx.Rect(x, y, w, h)
	ed.ctx.Clip()
	ed.ctx.DrawImageScaled(img.JSValue(), x+ox, y+oy, dw, dh)
	ed.ctx.Restore()
}

// pageElementFontSize/pageElementInset are drawPageElements' own fixed
// styling -- deliberately independent of the document's own body
// font/style (the same "page furniture, not document content" posture
// the margin guide's own fixed light-blue stroke already takes): a
// small sans-serif line, inset from the page's own top/bottom edge so
// it lands roughly centered inside the document's own top/bottom
// margin band (marginTop/marginBottom -- task #85, margins.go)
// rather than crowding the border or the content start.
const (
	pageElementFontSize = 10.0
	pageElementInset    = 50.0
)

// drawPageElements paints page's own header/footer text and page
// number (task #84), if configured, at rect (x, y, w, h) -- called
// from drawPages right after that page's own border/margin-guide
// strokes, so the text sits on top of both. A no-op for whichever
// piece isn't configured (empty HeaderText/FooterText,
// PageNumberPosition == pageNumberOff), the same "pay for only what
// you use" posture drawPageBackground's own doc comment describes.
// Save/Restore brackets the whole draw since SetTextAlign/
// SetTextBaseline are otherwise never touched anywhere else in this
// file (every character glyph draws at the canvas's own default
// start/alphabetic alignment) -- without it, this function's own
// center/right alignment would leak into every subsequent glyph
// FillText call for the rest of this redraw pass.
func (ed *editor) drawPageElements(page int, x, y, w, h float64) {
	total := ed.lastLayout.Pages
	header := model.ResolveHeaderFooterText(ed.doc.HeaderText, page, total)
	footer := model.ResolveHeaderFooterText(ed.doc.FooterText, page, total)
	pos := model.ParsePageNumberPosition(ed.doc.PageNumberPosition)
	if header == "" && footer == "" && pos == model.PageNumberOff {
		return
	}

	ed.ctx.Save()
	ed.ctx.SetFont(strconv.Itoa(int(pageElementFontSize)) + "px sans-serif")
	ed.ctx.SetFillStyle("rgb(107, 114, 128)")
	ed.ctx.SetTextBaseline("middle")

	if header != "" {
		ed.ctx.SetTextAlign("center")
		ed.ctx.FillText(header, x+w/2, y+pageElementInset)
	}
	if footer != "" {
		ed.ctx.SetTextAlign("center")
		ed.ctx.FillText(footer, x+w/2, y+h-pageElementInset)
	}

	if pos != model.PageNumberOff {
		text := model.FormatPageNumber(model.ParsePageNumberFormat(ed.doc.PageNumberFormat), page, total)
		ml, mr := ed.doc.EffectiveMarginLeft(), ed.doc.EffectiveMarginRight()
		var tx, ty float64
		switch pos {
		case model.PageNumberTopLeft:
			ed.ctx.SetTextAlign("left")
			tx, ty = x+ml, y+pageElementInset
		case model.PageNumberTopCenter:
			ed.ctx.SetTextAlign("center")
			tx, ty = x+w/2, y+pageElementInset
		case model.PageNumberTopRight:
			ed.ctx.SetTextAlign("right")
			tx, ty = x+w-mr, y+pageElementInset
		case model.PageNumberBottomLeft:
			ed.ctx.SetTextAlign("left")
			tx, ty = x+ml, y+h-pageElementInset
		case model.PageNumberBottomRight:
			ed.ctx.SetTextAlign("right")
			tx, ty = x+w-mr, y+h-pageElementInset
		default: // pageNumberBottomCenter
			ed.ctx.SetTextAlign("center")
			tx, ty = x+w/2, y+h-pageElementInset
		}
		ed.ctx.FillText(text, tx, ty)
	}

	ed.ctx.Restore()
}

// drawBlockDecorations paints each logical line's gutter/background
// decoration -- a bullet or sequence number to the left of a list
// item, a vertical bar left of a quote, a tinted background behind a
// code block, and (when that line's own effective column count is
// more than 1) a light vertical rule at each internal column boundary,
// spanning just that one row -- before any text, since the code
// background must sit underneath it. Every decoration's X position/
// width is anchored to the specific column that logical line's first
// character actually laid out into (lay.Chars[l.Start].Column) using
// that SAME line's own column count (columnCountsByLine(ed.doc.Blocks)
// -- computed once for every line up front, not a single page-wide
// value): a page can have one region in two columns and another in
// one, so there is no single n that would be correct for every line on
// the page.
func (ed *editor) drawBlockDecorations(lay *model.Layout) {
	lines := ed.doc.LogicalLines()
	lineCols := model.ColumnCountsByLine(ed.doc.Blocks)
	lineGaps := model.ColumnGapsByLine(ed.doc.Blocks)
	lineWidths := model.ColumnWidthsByLine(ed.doc.Blocks)
	lineMaxSizes := ed.doc.MaxFontSizeByLine()
	for li, l := range lines {
		kind := ed.doc.Blocks[li].Kind
		if kind == model.BlockTableCell && ed.doc.Blocks[li].TableMergeOwner != "" {
			// Covered by a merge elsewhere in this table (BlockMeta's own
			// doc comment on TableMergeOwner) -- no independent content
			// or rect of its own to decorate; the owner already draws
			// across the whole merged extent below (TableCellRect's own
			// span-aware width, and this same loop's row-span-aware rh
			// just below for its height).
			continue
		}
		style := ed.doc.StyleForBlock(li)
		cl := lay.Chars[l.Start]
		y := cl.Y - ed.scrollY
		maxSize := 0.0
		if li < len(lineMaxSizes) {
			maxSize = lineMaxSizes[li]
		}
		rh := model.RowHeightForLine(style, maxSize)
		gap := lineGaps[li]
		widths := lineWidths[li]
		if kind == model.BlockImage {
			rh = model.ImageRowHeight(ed.doc.Blocks[li], ed.doc.ColumnWidthAt(lineCols[li], cl.Column, gap, widths))
		}
		if kind == model.BlockTableCell {
			// A cell's own row height is shared with every other cell in
			// its table row (tableRowHeightsAt), not just this one
			// line's own rowHeightForLine -- the same "row height as a
			// table concept, not a per-cell one" rule layout.go's own
			// table branch applies when reserving the row's vertical
			// space in the outer flow. A merge owner's own drawn box
			// spans every row its TableRowSpan covers, not just the one
			// it starts at -- summed here the same way TableCellRect's
			// own width already sums every column a colSpan covers.
			if start, rows, tblCols, ok := ed.doc.TableBoundsAt(li); ok && ed.doc.TableGeometryOK(start, rows, tblCols) {
				frameX := ed.doc.ColumnLeftAt(lineCols[li], cl.Column, gap, widths)
				frameW := ed.doc.ColumnWidthAt(lineCols[li], cl.Column, gap, widths)
				heights := ed.doc.TableRowHeightsAt(ed.ctx, start, rows, tblCols, frameX, frameW, lineMaxSizes)
				meta := ed.doc.Blocks[li]
				rowSpan := model.EffectiveTableSpan(meta.TableRowSpan)
				rh = 0
				for r := meta.TableRow; r < meta.TableRow+rowSpan && r < len(heights); r++ {
					rh += heights[r]
				}
			}
		}
		if kind == model.BlockFormField {
			rh = model.FormFieldRowHeight(ed.doc.Blocks[li])
		}
		if y < ed.doc.EffectiveMarginTop()-rh*2 || y > float64(ed.canvas.Height())/ed.zoom+rh*2 {
			continue
		}
		n := lineCols[li]
		colX := ed.doc.ColumnLeftAt(n, cl.Column, gap, widths)

		boxTop := model.RowBoxTop(y, rh)
		if n > 1 {
			ed.ctx.SetStrokeStyle("rgb(229, 231, 235)")
			for c := 0; c < n-1; c++ {
				gutterX := ed.doc.ColumnLeftAt(n, c, gap, widths) + ed.doc.ColumnWidthAt(n, c, gap, widths) + gap/2
				ed.ctx.BeginPath()
				ed.ctx.MoveTo(gutterX, boxTop)
				ed.ctx.LineTo(gutterX, boxTop+rh)
				ed.ctx.Stroke()
			}
		}

		switch kind {
		case model.BlockBulletItem:
			ed.ctx.SetFillStyle("rgb(55, 65, 81)")
			ed.ctx.SetFont(model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{}))
			level := ed.doc.Blocks[li].Level
			bulletX := colX + float64(level)*model.BulletLevelIndentPx
			ed.ctx.FillText(model.BulletSymbolForLevel(ed.doc, ed.config, level), bulletX, y)
		case model.BlockNumberedItem:
			ed.ctx.SetFillStyle("rgb(55, 65, 81)")
			ed.ctx.SetFont(model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{}))
			ed.ctx.FillText(strconv.Itoa(model.NumberedItemIndex(ed.doc.Blocks, li))+".", colX, y)
		case model.BlockQuote:
			ed.ctx.SetFillStyle("rgb(148, 163, 184)")
			ed.ctx.FillRect(colX+4, boxTop, 3, rh)
		case model.BlockCode:
			ed.ctx.SetFillStyle("rgba(243, 244, 246, 1)")
			ed.ctx.FillRect(colX, boxTop, ed.doc.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		case model.BlockFormula:
			// A distinct light-lavender tint from BlockCode's own gray,
			// so a formula reads as its own kind of box at a glance --
			// FontFor's own italic-serif choice for BlockFormula is the
			// text-side half of the same "visually distinct, not really
			// typeset" treatment (see BlockFormula's own doc comment).
			ed.ctx.SetFillStyle("rgba(238, 235, 255, 0.6)")
			ed.ctx.FillRect(colX, boxTop, ed.doc.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		case model.BlockImage:
			meta := ed.doc.Blocks[li]
			w, h := model.ImageDisplaySize(meta, ed.doc.ColumnWidthAt(n, cl.Column, gap, widths))
			img := ed.imageFor(meta.ImageSrc)
			top := boxTop
			if meta.ImageFloat != model.FloatNone {
				// A float's '\n' is laid out at the exclusion rect's
				// top-left plus one fontSize of baseline offset (see
				// layout.go's floatCharPos), so the rect's own top is
				// exactly fontSize above the char's baseline.
				top = y - model.FontSize
			}
			if w > 0 && img.Complete() {
				// Drawn at the row's own box (see rowBoxTop -- a tall
				// image row's space is reserved above its baseline),
				// using the line's actual laid-out X so the image
				// follows its column, not just the column's computed
				// left edge. Crop (task #108) is a source-rect trim in
				// the image's own unrotated natural pixels -- see
				// BlockMeta.ImageClipTop's own doc comment for why crop
				// is applied before rotation. Rotation draws the
				// (already-cropped) source at its pre-rotation size,
				// centered on the same point ImageDisplaySize's post-
				// rotation w/h box occupies (a 90/180/270 rotation of a
				// rectangle about its own center never moves that
				// center), then a canvas rotate transform turns it into
				// place -- matching FloatExclusion/ContourExclusions,
				// which both reserve space using ImageDisplaySize's own
				// already-rotated w/h.
				sx := meta.ImageW * meta.ImageClipLeft
				sy := meta.ImageH * meta.ImageClipTop
				sw := meta.ImageW * (1 - meta.ImageClipLeft - meta.ImageClipRight)
				sh := meta.ImageH * (1 - meta.ImageClipTop - meta.ImageClipBottom)
				if meta.ImageRotation == 0 {
					ed.ctx.DrawImageClipped(img.JSValue(), sx, sy, sw, sh, cl.X, top, w, h)
				} else {
					dw, dh := w, h
					if meta.ImageRotation == 90 || meta.ImageRotation == 270 {
						dw, dh = h, w
					}
					cx, cy := cl.X+w/2, top+h/2
					ed.ctx.Save()
					ed.ctx.Translate(cx, cy)
					ed.ctx.Rotate(float64(meta.ImageRotation) * math.Pi / 180)
					ed.ctx.DrawImageClipped(img.JSValue(), sx, sy, sw, sh, -dw/2, -dh/2, dw, dh)
					ed.ctx.Restore()
				}
			}
			// Caption (task #158): drawn into the strip
			// ImageCaptionExtraHeight reserved below the image -- only
			// for a non-floating image, matching ImageRowHeight's own
			// guard for reserving that space at all in the first place
			// (see BlockMeta.ImageCaption's own doc comment for why a
			// floating image's caption isn't rendered). Small muted
			// italic text, the same "page furniture, not document
			// content" styling drawPageElements' own header/footer text
			// uses.
			if meta.ImageCaption != "" && meta.ImageFloat == model.FloatNone {
				ed.ctx.Save()
				ed.ctx.SetFont("italic " + strconv.Itoa(int(pageElementFontSize)) + "px sans-serif")
				ed.ctx.SetFillStyle("rgb(107, 114, 128)")
				ed.ctx.SetTextBaseline("top")
				ed.ctx.FillText(meta.ImageCaption, cl.X, top+h+2)
				ed.ctx.Restore()
			}
		case model.BlockTableCell:
			// cl.X is already this cell's own true left edge (see
			// layout.go's table branch); tableCellRect only needs to
			// supply the matching width, computed against the same
			// column content width imageDisplaySize/imageRowHeight
			// already use for their own frame-width approximation.
			meta := ed.doc.Blocks[li]
			_, cellW := model.TableCellRect(meta, 0, ed.doc.ColumnWidthAt(n, cl.Column, gap, widths))
			// Task #153's own color scheme picks the fill/border colors
			// -- meta.TableRow doubles as "is this the header row" (row
			// 0), the same simplification TableCellColors' own doc
			// comment explains. TableSchemeDefault (every table's own
			// zero-value) reproduces the exact fixed colors this cell
			// always drew with before that task.
			fill, border := model.TableCellColors(meta.TableScheme, meta.TableRow)
			// A cell's own manual TableCellBackground/TableCellBorderColor
			// override (per-cell background/border styling) layers above
			// the scheme's own colors just resolved -- see
			// TableCellOverride's own doc comment for the inherit/none/
			// preset three-way.
			fill, border = model.TableCellOverride(meta, fill, border)
			if fill != "" {
				ed.ctx.SetFillStyle(fill)
				ed.ctx.FillRect(cl.X, boxTop, cellW, rh)
			}
			if border != "" {
				ed.ctx.SetStrokeStyle(border)
				ed.ctx.StrokeRect(cl.X, boxTop, cellW, rh)
			}
			// A cell-range drag (tableCelldrag.go) highlights every cell
			// it currently covers, on top of the scheme's own fill/
			// border above -- painted here (not a separate pass) since
			// this loop already has this exact cell's own final rect
			// (cl.X/boxTop/cellW/rh, span-aware for a merge owner) on
			// hand.
			if start, _, _, ok := ed.doc.TableBoundsAt(li); ok && ed.tableCellInDragRange(start, meta.TableRow, meta.TableCol) {
				ed.ctx.SetFillStyle("rgba(37, 99, 235, 0.15)")
				ed.ctx.FillRect(cl.X, boxTop, cellW, rh)
				ed.ctx.SetStrokeStyle("rgb(37, 99, 235)")
				ed.ctx.StrokeRect(cl.X, boxTop, cellW, rh)
			}
		case model.BlockFormField:
			ed.drawFormField(ed.doc.Blocks[li], cl.X, boxTop, ed.doc.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		}
	}
}

// formFieldLabelFont/formFieldValueFont are the fixed, document-font-
// independent sizes every form-field widget draws its label/value text
// at -- UI chrome for a fixed-size widget, the same "real px value, not
// derived from the document's own style" reasoning FormFieldRowHeight's
// own doc comment gives for the widget's geometry.
var (
	formFieldLabelFont = model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{Bold: true, FontSize: 13})
	formFieldValueFont = model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{FontSize: 15})
)

// drawFormField draws one BlockFormField line's own widget within the
// row box (x, boxTop, w, rh) drawBlockDecorations already computed --
// a checkbox draws as a single inline row (glyph + label); every other
// kind draws a label line above a fixed-height input box/slider (see
// FormFieldRowHeight's own doc comment for why checkbox alone gets the
// single-row treatment). Values/placeholders are read-only decoration
// here regardless of fill mode -- editor/formfields.go's own mouse
// handling is what actually changes FormFieldValue; this function only
// ever reflects whatever the block's current BlockMeta already holds.
func (ed *editor) drawFormField(meta model.BlockMeta, x, boxTop, w, rh float64) {
	ed.ctx.Save()
	defer ed.ctx.Restore()

	if meta.FormFieldType == model.FormFieldCheckbox {
		size := model.FormFieldCheckboxSize
		cy := boxTop + (rh-size)/2
		ed.ctx.SetStrokeStyle("rgb(107, 114, 128)")
		ed.ctx.StrokeRect(x, cy, size, size)
		if model.FormFieldChecked(meta) {
			ed.ctx.SetFillStyle("rgb(37, 99, 235)")
			ed.ctx.FillRect(x+3, cy+3, size-6, size-6)
		}
		ed.ctx.SetFillStyle("rgb(31, 41, 55)")
		ed.ctx.SetFont(formFieldValueFont)
		ed.ctx.FillText(meta.FormFieldLabel, x+size+8, boxTop+rh-model.FontSize/2)
		return
	}

	labelY := boxTop
	ed.ctx.SetTextBaseline("top")
	ed.ctx.SetFillStyle("rgb(55, 65, 81)")
	ed.ctx.SetFont(formFieldLabelFont)
	ed.ctx.FillText(meta.FormFieldLabel, x, labelY)

	inputTop := boxTop + model.FormFieldLabelHeight + model.FormFieldGap
	inputH := model.FormFieldInputHeight

	if meta.FormFieldType == model.FormFieldNumberRange {
		// A slider, not a bordered text box: a track line, a filled
		// portion up to the current value, and a circular thumb --
		// visually distinct from FormFieldNumber's own plain input box,
		// the same "range vs number" distinction a real
		// `<input type=range>` vs `type=number` draws.
		trackY := inputTop + inputH/2
		ed.ctx.SetStrokeStyle("rgb(203, 213, 225)")
		ed.ctx.SetLineWidth(4)
		ed.ctx.BeginPath()
		ed.ctx.MoveTo(x, trackY)
		ed.ctx.LineTo(x+w, trackY)
		ed.ctx.Stroke()

		frac := 0.0
		if meta.FormFieldMax > meta.FormFieldMin {
			if v, err := strconv.ParseFloat(meta.FormFieldValue, 64); err == nil {
				frac = (v - meta.FormFieldMin) / (meta.FormFieldMax - meta.FormFieldMin)
			}
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		thumbX := x + w*frac
		ed.ctx.SetStrokeStyle("rgb(37, 99, 235)")
		ed.ctx.BeginPath()
		ed.ctx.MoveTo(x, trackY)
		ed.ctx.LineTo(thumbX, trackY)
		ed.ctx.Stroke()
		ed.ctx.SetLineWidth(1)

		ed.ctx.SetFillStyle("rgb(37, 99, 235)")
		ed.ctx.BeginPath()
		ed.ctx.Arc(thumbX, trackY, 7, 0, 2*math.Pi, false)
		ed.ctx.Fill()

		ed.ctx.SetFillStyle("rgb(75, 85, 99)")
		ed.ctx.SetFont(formFieldValueFont)
		ed.ctx.SetTextAlign("right")
		valueText := meta.FormFieldValue
		if valueText == "" {
			valueText = "(unset)"
		}
		ed.ctx.FillText(valueText, x+w, inputTop)
		return
	}

	ed.ctx.SetStrokeStyle("rgb(203, 213, 225)")
	ed.ctx.StrokeRect(x, inputTop, w, inputH)

	text := meta.FormFieldValue
	placeholder := text == ""
	if placeholder {
		switch meta.FormFieldType {
		case model.FormFieldSelect:
			text = "Choose one"
		default:
			text = meta.FormFieldPlaceholder
		}
	}
	if placeholder {
		ed.ctx.SetFillStyle("rgb(156, 163, 175)")
	} else {
		ed.ctx.SetFillStyle("rgb(17, 24, 39)")
	}
	ed.ctx.SetFont(formFieldValueFont)
	ed.ctx.SetTextBaseline("middle")
	ed.ctx.FillText(text, x+8, inputTop+inputH/2)

	if meta.FormFieldType == model.FormFieldSelect {
		ed.ctx.SetFillStyle("rgb(107, 114, 128)")
		ed.ctx.SetTextAlign("right")
		ed.ctx.FillText("▾", x+w-8, inputTop+inputH/2)
	}
}
