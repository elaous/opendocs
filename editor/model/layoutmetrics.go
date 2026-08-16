package model

import "fmt"

// FontFor returns the CSS font string Context2D.SetFont expects for a
// character with format f under style -- style's own Bold/Italic/
// FontSizeMultiplier (see styles.go) cascade the same way a paragraph's
// or character's named style resolved them, ORed with f's own manual
// Bold/Italic toggle ("more specific wins", the same rule effectiveStyle
// itself uses). f's own FontSize/FontFamily are the cascade's most
// specific layer: an explicit per-character size replaces the
// style-derived one outright (24px means 24px whatever the paragraph
// style says), and an explicit family wins over the style's own
// FontFamily, which in turn wins over the sans-serif default and
// BlockCode's monospace. k contributes only the quirks intrinsic to
// the block's structural Kind rather than part of the style/format
// cascade: BlockCode's monospace family (when neither the style nor
// an explicit character format overrides it), BlockQuote's
// always-italic text, and BlockFormula's own italic-serif look (task
// #99, the closest this codebase gets to real math typesetting -- see
// BlockFormula's own doc comment).
func FontFor(k BlockKind, style Style, f CharFormat) string {
	weight := ""
	if f.Bold || style.Bold {
		weight = "bold "
	}
	fontStyle := ""
	if f.Italic || style.Italic || k == BlockQuote || k == BlockFormula {
		fontStyle = "italic "
	}
	size := FontSize * style.FontSizeMultiplier
	if f.FontSize > 0 {
		size = f.FontSize
	}
	family := "sans-serif"
	switch k {
	case BlockCode:
		family = "monospace"
	case BlockFormula:
		family = "serif"
	}
	if style.FontFamily != "" {
		family = cssFontFamily(style.FontFamily)
	}
	if f.FontFamily != "" {
		family = cssFontFamily(f.FontFamily)
	}
	if f.Superscript || f.Subscript {
		// Shrunk here (not just visually raised/lowered at draw time in
		// main.gox) so layoutDocument's own MeasureTextWidth call --
		// which also goes through fontFor -- reserves the narrower
		// width a smaller glyph actually needs, keeping layout and
		// rendering in agreement. Subscript uses the same 0.65x shrink
		// Superscript already does -- only the baseline offset direction
		// differs between them (main.gox's own draw pass), not the size.
		size *= 0.65
	}
	return fmt.Sprintf("%s%s%gpx %s", fontStyle, weight, size, family)
}

// cssFontFamily quotes a font-family name for the CSS font shorthand
// when it needs it: a name containing a space ("Source Serif") is a
// syntax error unquoted, while generic families (sans-serif,
// monospace) must NOT be quoted -- quoting turns them into a literal
// (almost certainly missing) family name. Single-word non-generic
// names are valid either way; left bare.
func cssFontFamily(name string) string {
	for _, r := range name {
		if r == ' ' {
			return `"` + name + `"`
		}
	}
	return name
}

// markerTextGapPx is the whitespace a bullet/numbered marker glyph
// (drawn flush at the start of its own reserved gutter width, see
// (*editor).drawBlockDecorations in main.gox) leaves before the text
// that follows it -- task #230's own reported bug ("need some spacing
// between the text and the checkbox/bullet/ordinal") was this gap
// being zero: the marker's reserved width doubled as the text's own
// start offset with nothing left over as breathing room.
const markerTextGapPx = 6

// GutterIndentFor is the extra left margin a block kind reserves for its
// own intrinsic gutter decoration (a bullet/number, a quote bar) -- see
// (*editor).drawBlockDecorations in main.gox. Kind-intrinsic and
// unrelated to the named-style system; indentFor adds a style's own
// IndentExtra on top of this. level is a BlockBulletItem's own nesting
// depth (bulletlist.go's BlockMeta.Level) -- meaningless, and
// ignored, for every other Kind; a nested bullet steps in by one
// bulletLevelIndentPx per level on top of its own base 20px gutter.
func GutterIndentFor(k BlockKind, level int) float64 {
	switch k {
	case BlockBulletItem:
		return 20 + float64(level)*BulletLevelIndentPx + markerTextGapPx
	case BlockNumberedItem:
		return 20 + markerTextGapPx
	case BlockQuote:
		return 16
	case BlockCode:
		return 8
	default:
		return 0
	}
}

// IndentFor is the total extra left margin a line needs: k's own
// intrinsic gutter reservation (gutterIndentFor), plus style's own
// IndentExtra (paragraph indentation, from the "paragraph formatting"
// roadmap item) on top -- the two are independent and additive, one
// Kind-driven and structural, the other Style-driven and visual.
func IndentFor(k BlockKind, style Style, level int) float64 {
	return GutterIndentFor(k, level) + style.IndentExtra
}

// LineHeightFor is the vertical space a line needs, driven entirely by
// style's own LineHeightMultiplier (see styles.go) rather than by
// BlockKind directly -- Heading 1/2/3's built-in multipliers
// (1.6/1.35/1.15) exactly match what used to be a BlockKind switch here,
// so a document that's never touched styles lays out identically to
// before this function resolved through the style system.
func LineHeightFor(style Style) float64 {
	return LineHeight * style.LineHeightMultiplier
}

// RowHeightForLine is lineHeightFor plus the per-character font-size
// override's effect on the row: a run set to an explicit size larger
// than the style's own (maxCharSize, the biggest charFormat.FontSize
// anywhere on the line -- see maxFontSizeByLine) needs the row to grow
// proportionally (lineHeight/fontSize keeps the same
// height-to-font-size ratio the defaults use), while a smaller-than-
// style run never *shrinks* the row below the style's own height --
// the same "the tallest thing on the line sets the line's height" rule
// every text engine uses.
func RowHeightForLine(style Style, maxCharSize float64) float64 {
	h := LineHeightFor(style)
	if scaled := maxCharSize * (LineHeight / FontSize); scaled > h {
		h = scaled
	}
	return h
}

// RowBoxTop is the top edge of the row box for a row whose baseline
// sits at baselineY with row height rh. Rows hang *above* their
// baseline: layoutDocument's advanceRow moves the baseline down by the
// *new* row's own height, so the vertical band a row occupies is the
// rh pixels ending just under its baseline -- (lineHeight - fontSize)
// is the small descent allowance under the baseline, chosen so a
// default 22px text row's box is exactly [baseline-16, baseline+6],
// the same box the renderer always drew. For a taller row (a grown
// font run, an image), the extra height extends the box upward, where
// the space was actually reserved -- boxing it downward from
// baseline-fontSize (the old hardcoded rule) would paint into rows
// below.
//
//nolint:unused // called from main.gox (js/wasm-only); invisible to a native-only lint pass, see ../.golangci.yml
func RowBoxTop(baselineY, rh float64) float64 {
	return baselineY - rh + (LineHeight - FontSize)
}

// FrameTopBaseline is the baseline a row of height rh should land at
// when it starts a fresh frame/column/page (task #159), chosen so
// RowBoxTop's own upward overhang above frameY never exceeds the
// (LineHeight-FontSize) overhang an *ordinary* row -- rh == LineHeight,
// the common case -- already has: for rh <= LineHeight this returns
// frameY unchanged (byte-identical to before this fix, so an ordinary
// document's layout is untouched), and for rh > LineHeight it shifts
// the baseline down by exactly (rh - LineHeight), which makes
// RowBoxTop(FrameTopBaseline(frameY, rh), rh) equal frameY-FontSize
// for *every* rh > LineHeight -- the same small, already-shipped
// overhang, never a bigger one no matter how tall rh actually is.
//
// The bug this fixes: landing a row directly at frameY itself (baseline
// = frameY, what every fresh-frame-top landing used to do
// unconditionally) leaves RowBoxTop's overhang scaling with rh --
// negligible for an ordinary text row, but for a non-floating image
// (rh can run into the hundreds of pixels, task #108's own portrait-
// rotation making it worse still) that overhang pushes the image's own
// top edge far above frameY, off the page/frame entirely, clipping it.
// Every place layoutDocument lands a row at a fresh frame/column/
// page's own top -- the document's very first row, advanceRow's
// frame-overflow branch, and a column-region transition's own fresh
// page -- must derive its baseline from this function instead of using
// the frame's Y directly.
//
//nolint:unused // called from layout.go (js/wasm-only); invisible to a native-only lint pass, see ../.golangci.yml
func FrameTopBaseline(frameY, rh float64) float64 {
	if rh <= LineHeight {
		return frameY
	}
	return frameY + (rh - LineHeight)
}

// ImageCaptionExtraHeight is how much taller a non-floating BlockImage
// row grows when its own ImageCaption is set (task #158) -- one extra
// LineHeight, reserved at the bottom of the row's own box (RowBoxTop
// grows a box upward from its baseline, and rendering.go's own
// BlockImage case already draws the image anchored to the box's top
// edge, so this extra height lands as empty space below the image
// with no other adjustment needed) for the caption text to draw into.
// Only ever added for an in-flow image (ImageFloat == FloatNone) --
// see BlockMeta.ImageCaption's own doc comment for why a floating
// image's caption isn't reflected in layout at all.
const ImageCaptionExtraHeight = LineHeight

// ImageRowHeight is the row height a BlockImage line needs: the
// image's natural height, scaled down proportionally when its natural
// width exceeds the available frame width (never scaled up -- a small
// image stays its own size), and never below lineHeight, so the
// caret, hit-testing, and selection on the image's line keep at least
// a text row to work with even for a sliver of an image. Grown by
// ImageCaptionExtraHeight when a non-floating image carries a caption
// (see that constant's own doc comment).
// imageDisplaySize is the matching width/height pair the renderer
// draws at, from the same math, so layout and drawing can't disagree.
func ImageRowHeight(meta BlockMeta, availWidth float64) float64 {
	_, h := ImageDisplaySize(meta, availWidth)
	if h < LineHeight {
		h = LineHeight
	}
	if meta.ImageCaption != "" && meta.ImageFloat == FloatNone {
		h += ImageCaptionExtraHeight
	}
	return h
}

// ImageDisplaySize returns the on-page width/height for meta's image
// within availWidth -- natural (post-crop, post-rotation) size, scaled
// down to fit when wider. Crop is applied first, against the source's
// own unrotated axes (ImageClipLeft/Right trim ImageW, ImageClipTop/
// Bottom trim ImageH -- see BlockMeta.ImageClipTop's own doc comment
// for why that order), then a 90/270 ImageRotation swaps the resulting
// width and height for display, matching how rendering.go's own draw
// pass rotates about the image's own center.
func ImageDisplaySize(meta BlockMeta, availWidth float64) (w, h float64) {
	if meta.ImageW <= 0 || meta.ImageH <= 0 {
		return 0, 0
	}
	croppedW := meta.ImageW * (1 - meta.ImageClipLeft - meta.ImageClipRight)
	croppedH := meta.ImageH * (1 - meta.ImageClipTop - meta.ImageClipBottom)
	if croppedW <= 0 || croppedH <= 0 {
		return 0, 0
	}
	if meta.ImageRotation == 90 || meta.ImageRotation == 270 {
		croppedW, croppedH = croppedH, croppedW
	}
	scale := 1.0
	if availWidth > 0 && croppedW > availWidth {
		scale = availWidth / croppedW
	}
	return croppedW * scale, croppedH * scale
}

// TableCellRect returns cell (meta.TableRow, meta.TableCol)'s own X
// offset and width within a table frame frameX/frameW wide --
// TableColWidths' own fractions (falling back to an even split when
// they don't match TableCols, the same defensive fallback retagTable
// itself uses) scaled against the table's frame, left to right by
// column index. Pure geometry, no text measurement -- a cell's own
// column width never depends on its content (TableCellWrapLineCount
// below is what depends on the width, not the other way around). A
// merge's own owner cell (EffectiveTableSpan(meta.TableColSpan) > 1)
// claims the sum of every column its span covers, exactly as if its
// own column boundary had been widened -- the same rect a caller
// walking column-by-column would get by summing each spanned column's
// own individual TableCellRect call, computed directly instead so
// there's one obvious way to ask "how wide is this cell really." A
// covered cell (TableMergeOwner set) still gets its own ordinary
// single-column rect back -- callers that care about coverage at all
// check TableMergeOwner themselves (LayoutDocument's own inTableCell
// handling) rather than this function silently returning a zero-width
// rect that would make an uninformed caller's own math degenerate.
func TableCellRect(meta BlockMeta, frameX, frameW float64) (x, w float64) {
	widths := meta.TableColWidths
	if len(widths) != meta.TableCols {
		widths = equalColWidths(meta.TableCols)
	}
	x = frameX
	for c := 0; c < meta.TableCol && c < len(widths); c++ {
		x += widths[c] * frameW
	}
	colSpan := EffectiveTableSpan(meta.TableColSpan)
	for c := meta.TableCol; c < meta.TableCol+colSpan && c >= 0 && c < len(widths); c++ {
		w += widths[c] * frameW
	}
	return x, w
}

// TableGeometryOK guards every table-aware layout branch against a
// table whose own BlockMeta bookkeeping doesn't actually describe
// start..start+rows*cols consecutive blocks that exist -- corrupted or
// desynced table metadata (e.g. a live sync merge with a remote peer;
// sync.go's docSync doesn't carry TableRow/TableCol/TableRows/
// TableCols/TableColWidths across a merge any more than it carries
// ImageSrc, a pre-existing, documented gap this simply inherits)
// degrades to laying the cell out like an ordinary paragraph line
// instead of indexing past the end of d.Blocks.
func (d *Document) TableGeometryOK(start, rows, cols int) bool {
	return start >= 0 && rows > 0 && cols > 0 && start+rows*cols <= len(d.Blocks)
}

// TableCellWrapLineCount returns how many wrapped visual lines cell li
// needs once its own text is laid out at width cellW -- the exact
// character-by-character overflow rule layoutDocument's own paragraph
// wrap already applies by default (this codebase's wrap is
// character-granular, not word-boundary-aware, except where the
// opt-in Hyphenatable lookahead picks a linguistically valid break
// point -- see LayoutDocument's own doc comment), just scoped to one
// cell's own text run instead of the whole document flow. A soft
// break (Shift+Enter, NewlineSmart's own doc comment on why that's
// what Enter inside a cell inserts) forces a line the same way it does
// in an ordinary paragraph. Always at least 1, even for an empty
// cell or a degenerate (<=0) width, so a table row is never
// zero-height.
func (d *Document) TableCellWrapLineCount(ctx TextMeasurer, li int, cellW float64) int {
	lines := d.LogicalLines()
	if li < 0 || li >= len(lines) || cellW <= 0 {
		return 1
	}
	ln := lines[li]
	lineCount := 1
	x := 0.0
	for i := ln.Start; i < ln.End; i++ {
		ch := d.RuneAt(i)
		if ch == SoftLineBreak {
			lineCount++
			x = 0
			continue
		}
		ctx.SetFont(FontFor(BlockTableCell, d.EffectiveStyle(li, i), d.FmtAt(i)))
		w := ctx.MeasureTextWidth(string(ch))
		if x+w > cellW && x > 0 {
			lineCount++
			x = 0
		}
		x += w
	}
	return lineCount
}

// tableRowSpanNeed is TableRowHeightsAt's own bookkeeping for a
// row-spanning merge owner: how much total height its own content
// needs (lineHeight x wrapped line count, exactly like an ordinary
// cell's), recorded once per owner rather than forced onto any single
// row it starts at -- see TableRowHeightsAt's own doc comment for why.
type tableRowSpanNeed struct {
	row, span int
	needed    float64
}

// TableRowHeightsAt computes, for the table of rows*cols cells
// starting at block index start, the shared height each row needs:
// each cell's own line height (RowHeightForLine, from that cell's
// tallest font size) times how many lines it wraps to at its own
// column width (TableCellWrapLineCount) -- the max across that row's
// own cols cells, the same "the tallest thing on the row sets the
// row's height" rule RowHeightForLine itself already applies within a
// single line, now applied across a table row's cells sharing one Y
// instead of one line's own characters sharing one baseline.
// lineMaxSizes is maxFontSizeByLine's own result -- computed once by
// the caller (layoutDocument) and reused here rather than recomputed
// per table. frameX/frameW are the table's own frame geometry
// (TableCellRect's own arguments), needed now that a cell's height
// depends on its content wrapped at its own real width.
//
// A cell a merge covers (TableMergeOwner set) contributes nothing of
// its own -- it has no independent content to wrap, and its owner
// already accounts for it. A row-spanning owner
// (EffectiveTableSpan(TableRowSpan) > 1) doesn't force the single row
// it starts at any taller either: its own needed height is recorded as
// a tableRowSpanNeed and resolved in a second pass, once every row's
// own ordinary (non-spanning) height is known -- if the rows it spans
// don't already sum to enough on their own, the shortfall is added to
// the *last* spanned row (a simple, deterministic v1 choice, not an
// attempt to solve the generally underdetermined "which of several
// spanned rows should grow" problem properly).
func (d *Document) TableRowHeightsAt(ctx TextMeasurer, start, rows, cols int, frameX, frameW float64, lineMaxSizes []float64) []float64 {
	heights := make([]float64, rows)
	var pending []tableRowSpanNeed
	for r := 0; r < rows; r++ {
		h := 0.0
		for c := 0; c < cols; c++ {
			li := start + r*cols + c
			b := d.Blocks[li]
			if b.TableMergeOwner != "" {
				continue
			}
			maxSize := 0.0
			if li < len(lineMaxSizes) {
				maxSize = lineMaxSizes[li]
			}
			lineHeight := RowHeightForLine(d.StyleForBlock(li), maxSize)
			_, cellW := TableCellRect(b, frameX, frameW)
			need := lineHeight * float64(d.TableCellWrapLineCount(ctx, li, cellW))
			if rowSpan := EffectiveTableSpan(b.TableRowSpan); rowSpan > 1 {
				pending = append(pending, tableRowSpanNeed{row: r, span: rowSpan, needed: need})
				continue
			}
			if need > h {
				h = need
			}
		}
		heights[r] = h
	}
	for _, p := range pending {
		sum, last := 0.0, p.row
		for r := p.row; r < p.row+p.span && r < rows; r++ {
			sum += heights[r]
			last = r
		}
		if p.needed > sum {
			heights[last] += p.needed - sum
		}
	}
	return heights
}
