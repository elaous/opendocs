// layout.go (this file, in editor/model) holds the kind-aware sizing
// helpers and the layout/charLayout/hitTest types -- split out so they
// carry no js/wasm build tag: only layoutDocument itself (editor's own
// layout.go) actually needs a real Context2D to measure text.
package model

import "fmt"

const (
	FontSize   = 16.0
	LineHeight = 22.0

	// Page geometry: content is laid out onto discrete, fixed-size
	// pages (not the viewport-width-based single continuous flow this
	// editor started with) -- the minimal pagination multi-column
	// layout depends on, since "text continues onto the next page"
	// only means something once there's a real page to continue onto.
	// Each page's own left/top/right/bottom margin -- where its
	// content starts, and where layoutDocument wraps/breaks against --
	// is a per-document choice (document.marginLeft/marginTop/
	// marginRight/marginBottom, task #85's own margins.go),
	// defaulting to defaultMargin (1in) when never touched. The
	// specific page dimensions (pageWidth/pageHeight below) are also a
	// per-document choice -- see document.pageSize/pageSizePresets.

	// pageGap is the visual (and scroll-space) gap between one page's
	// bottom edge and the next page's top -- what makes scrolling
	// through a multi-page document read as discrete pages rather than
	// one seamless strip.
	pageGap = 24.0

	// DefaultColumnGap is the horizontal whitespace between two
	// adjacent columns (wherever a block's own effective column count,
	// blocks.go's BlockMeta.ColumnCount, is more than 1) before task
	// #136's own column-spacing sub-feature existed -- and still is,
	// for a document that's never touched the Column Spacing picker.
	// ColumnContentWidth/ColumnLeft below no longer read this directly:
	// every real call site instead resolves BlockMeta.ColumnGap via
	// EffectiveColumnGap/ColumnGapsByLine (blocks.go), which both fall
	// back to this same constant, the same "0/unset degrades to a sane
	// default" footing resolveMargin (margins.go) already established
	// for margins.
	DefaultColumnGap = 24.0
)

// pageSizeName is a document's page-size choice: one of the two named
// presets, or "custom" (an explicit document.PageW/PageH pair). A
// plain string on the wire (see document.PageSize) rather than its own
// type, the same choice BlockKind.String()/parseBlockKind's serialized
// form makes, so an unrecognized future value still degrades instead
// of failing to parse.
type pageSizeName string

const (
	pageSizeLetter pageSizeName = "letter"
	pageSizeA4     pageSizeName = "a4"
	pageSizeCustom pageSizeName = "custom"
)

// pageSizePresets holds the two named presets' pixel dimensions at CSS
// 96dpi: US Letter (8.5in x 11in = 816 x 1056) and ISO A4 (210mm x
// 297mm = 793.7 x 1122.9, rounded to whole px). Letter is also the
// zero-value fallback (see document.pageDimensions): an empty
// PageSize -- every document before this feature existed, and any new
// one that's never touched the picker -- means Letter, matching the
// size this editor already defaulted to.
var pageSizePresets = map[pageSizeName][2]float64{
	pageSizeLetter: {816, 1056},
	pageSizeA4:     {794, 1123},
}

// ParsePageSizeName maps the toolbar picker's string values to a
// pageSizeName, unrecognized strings degrading to Letter the same way
// parseBlockKind degrades to paragraph.
func ParsePageSizeName(s string) pageSizeName {
	switch pageSizeName(s) {
	case pageSizeA4:
		return pageSizeA4
	case pageSizeCustom:
		return pageSizeCustom
	default:
		return pageSizeLetter
	}
}

// PageDimensions resolves d's own page-size choice to actual pixel
// width/height: a named preset's fixed values, or (pageSizeCustom) the
// document's own PageW/PageH -- falling back to Letter if those are
// somehow unset (0), the same "never a degenerate 0x0 page" guarantee
// resolveStyle's Normal fallback provides for styles.
func (d *Document) PageDimensions() (w, h float64) {
	switch ParsePageSizeName(d.PageSize) {
	case pageSizeA4:
		p := pageSizePresets[pageSizeA4]
		return p[0], p[1]
	case pageSizeCustom:
		if d.PageW > 0 && d.PageH > 0 {
			return d.PageW, d.PageH
		}
		fallthrough
	default:
		p := pageSizePresets[pageSizeLetter]
		return p[0], p[1]
	}
}

// ColumnContentWidth returns the width of one column when a page's
// content area (this document's own page width minus its left/right
// margins) is divided into n even columns with gap of whitespace
// between each -- the caller's own resolved EffectiveColumnGap/
// ColumnGapsByLine value (task #136), not a bare package constant.
func (d *Document) ColumnContentWidth(n int, gap float64) float64 {
	w, _ := d.PageDimensions()
	total := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()
	return (total - float64(n-1)*gap) / float64(n)
}

// ColumnLeft returns the absolute X coordinate of column index c's own
// left edge (0-based) when a page is divided into n columns with gap
// of whitespace between each. Degenerate case n=1 reduces to exactly
// d.marginLeft() regardless of gap, the single-column position this
// editor started with -- so a ColumnCount-1 document lays out
// identically to before columns existed.
func (d *Document) ColumnLeft(n, c int, gap float64) float64 {
	return d.EffectiveMarginLeft() + float64(c)*(d.ColumnContentWidth(n, gap)+gap)
}

// ColumnWidthAt returns column c's own content width, honoring an
// explicit per-column weight-ratio list (task #136's asymmetric 2+1/
// 1+2 layouts, BlockMeta.ColumnWidths) instead of assuming n equal
// columns the way ColumnContentWidth does -- e.g. weights [2, 1] gives
// column 0 twice column 1's width, both narrower than an even 2-way
// split so the two still sum (plus gap) to the same page content
// width. A nil weights (or one whose length doesn't match n -- a
// stale inherited marker left over from a since-changed ColumnCount,
// see EffectiveColumnWidths' own doc comment) falls back to
// ColumnContentWidth's plain even split, so every caller already
// written against the uniform case keeps working unchanged.
func (d *Document) ColumnWidthAt(n, c int, gap float64, weights []float64) float64 {
	if len(weights) != n {
		return d.ColumnContentWidth(n, gap)
	}
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	if sum <= 0 {
		return d.ColumnContentWidth(n, gap)
	}
	pw, _ := d.PageDimensions()
	total := pw - d.EffectiveMarginLeft() - d.EffectiveMarginRight() - float64(n-1)*gap
	return total * weights[c] / sum
}

// ColumnLeftAt returns column c's own left edge X, honoring weights
// the exact same way ColumnWidthAt does -- summing every earlier
// column's own weighted width plus its trailing gap, rather than
// ColumnLeft's plain c*(evenWidth+gap). Falls back to ColumnLeft
// itself under the same "nil or mismatched-length weights" condition
// ColumnWidthAt falls back to ColumnContentWidth under.
func (d *Document) ColumnLeftAt(n, c int, gap float64, weights []float64) float64 {
	if len(weights) != n {
		return d.ColumnLeft(n, c, gap)
	}
	x := d.EffectiveMarginLeft()
	for i := 0; i < c; i++ {
		x += d.ColumnWidthAt(n, i, gap, weights) + gap
	}
	return x
}

// pageForY returns which page absolute Y coordinate y falls within --
// the step hitTest's caller uses to resolve a click to a page before
// calling hitTest, since a raw nearest-Y search across the whole tall
// multi-page document could otherwise match some other page's row
// (or the visual gap between two pages) instead of the page actually
// clicked.
func (d *Document) pageForY(y float64) int {
	_, h := d.PageDimensions()
	p := int(y / (h + pageGap))
	if p < 0 {
		p = 0
	}
	return p
}

// PageAt is the document-aware wrapper mouse handlers actually use:
// pageless view has exactly one endless "page" (see document.Pageless),
// so every Y belongs to page 0 there -- raw pageForY division would
// invent page numbers for coordinates deep in a continuous document,
// making hitTest filter out every real character.
func (d *Document) PageAt(y float64) int {
	if d.Pageless {
		return 0
	}
	return d.pageForY(y)
}

// PageTop returns the absolute Y coordinate of page index p's own top
// edge -- page 0 sits at Y=0, and every subsequent page starts
// pageHeight+pageGap further down, so the whole document lays out as
// one tall vertical strip of pages stacked with a visible gap between
// them (the same "continuous scroll, discrete pages" model Google
// Docs' page view or Word's print layout use) rather than needing any
// separate per-page canvas or coordinate space.
func (d *Document) PageTop(p int) float64 {
	_, h := d.PageDimensions()
	return float64(p) * (h + pageGap)
}

// PageContentBottom returns the Y coordinate below which page p's
// content must not be laid out: a row whose bottom would cross this
// line advances to the next page's top instead (see layoutDocument).
func (d *Document) PageContentBottom(p int) float64 {
	_, h := d.PageDimensions()
	return d.PageTop(p) + h - d.EffectiveMarginBottom()
}

// PagesSpanning returns the inclusive range of page indices at least
// partially visible within the viewport [scrollY, scrollY+viewportH)
// -- the pages (*editor).redrawImpl needs to paint a background/border
// for, so pages well outside the current scroll position aren't drawn
// (and measured/cleared) at all.
func (d *Document) PagesSpanning(scrollY, viewportH float64) (first, last int) {
	_, h := d.PageDimensions()
	first = int(scrollY / (h + pageGap))
	if first < 0 {
		first = 0
	}
	last = int((scrollY + viewportH) / (h + pageGap))
	return first, last
}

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

// TableCellOverflowSlack is how far past a table cell's own nominal
// right edge layoutDocument lets a character land before it would
// otherwise trigger the ordinary word-wrap-to-a-new-row path -- v1's
// cells don't wrap (BlockMeta's own TableRow doc comment), so text
// longer than its cell is simply allowed to render past the cell's
// nominal bounds rather than forcing a spurious extra outer-flow row;
// main.gox's own table-drawing step clips each cell's own text to its
// real rect instead, so the visual result still reads as "this cell,"
// just without a hard content limit inside the layout math itself.
const TableCellOverflowSlack = 1e7

// TableCellRect returns cell (meta.TableRow, meta.TableCol)'s own X
// offset and width within a table frame frameX/frameW wide --
// TableColWidths' own fractions (falling back to an even split when
// they don't match TableCols, the same defensive fallback retagTable
// itself uses) scaled against the table's frame, left to right by
// column index. Pure geometry, no text measurement: v1's table cells
// don't word-wrap (see BlockTableCell's own doc comment on
// blocks.go), so a cell's width never depends on its own content, the
// same reasoning that lets imageDisplaySize be pure math too.
func TableCellRect(meta BlockMeta, frameX, frameW float64) (x, w float64) {
	widths := meta.TableColWidths
	if len(widths) != meta.TableCols {
		widths = equalColWidths(meta.TableCols)
	}
	x = frameX
	for c := 0; c < meta.TableCol && c < len(widths); c++ {
		x += widths[c] * frameW
	}
	if meta.TableCol >= 0 && meta.TableCol < len(widths) {
		w = widths[meta.TableCol] * frameW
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

// TableRowHeightsAt computes, for the table of rows*cols cells
// starting at block index start, the shared height each row needs --
// the max rowHeightForLine across that row's own cols cells, the same
// "the tallest thing on the row sets the row's height" rule
// rowHeightForLine itself already applies within a single line, now
// applied across a table row's cells sharing one Y instead of one
// line's own characters sharing one baseline. lineMaxSizes is
// maxFontSizeByLine's own result -- computed once by the caller
// (layoutDocument) and reused here rather than recomputed per table.
func (d *Document) TableRowHeightsAt(start, rows, cols int, lineMaxSizes []float64) []float64 {
	heights := make([]float64, rows)
	for r := 0; r < rows; r++ {
		h := 0.0
		for c := 0; c < cols; c++ {
			li := start + r*cols + c
			maxSize := 0.0
			if li < len(lineMaxSizes) {
				maxSize = lineMaxSizes[li]
			}
			if ch := RowHeightForLine(d.StyleForBlock(li), maxSize); ch > h {
				h = ch
			}
		}
		heights[r] = h
	}
	return heights
}

// floatStandoff is the whitespace kept between a floating image's
// exclusion rect and the text wrapped around it, on every side --
// InDesign's "text wrap offset".
const floatStandoff = 8.0

// minWrapSpan is the narrowest horizontal interval text will bother
// flowing into when a float splits a row -- a sliver narrower than
// this reads as a broken column of single characters, so it's dropped
// and the text moves on to the next interval (or row) instead.
const minWrapSpan = 24.0

// RowIntervals returns the horizontal spans within [spanLo, spanHi]
// that a text row occupying the vertical band [bandTop, bandBot) may
// flow through, subtracting every exclusion rect (a floating image,
// padded by floatStandoff) that vertically overlaps the band --
// step 3 of the images plan: generalizing a row's single x/rightEdge
// to a per-row interval list. A row that overlaps no exclusion gets
// exactly one interval, the full span, so text without floats lays
// out identically to before intervals existed. Intervals narrower
// than minWrapSpan are dropped (see its doc comment); the result can
// legitimately be empty when a float (plus standoff) swallows the
// whole span, in which case the caller skips the band entirely and
// advances to the next row. Exclusions are subtracted in turn from
// whatever intervals remain, so overlapping floats compose. This is
// deliberately shape-agnostic: step 4 (wrapping an image's alpha
// contour) will feed *tighter per-band rects* for the same image
// instead of one bounding box, and nothing here changes.
func RowIntervals(spanLo, spanHi, bandTop, bandBot float64, exclusions []Frame) [][2]float64 {
	spans := [][2]float64{{spanLo, spanHi}}
	for _, ex := range exclusions {
		if ex.Y-floatStandoff >= bandBot || ex.Y+ex.H+floatStandoff <= bandTop {
			continue // no vertical overlap with this row's band
		}
		exLo, exHi := ex.X-floatStandoff, ex.X+ex.W+floatStandoff
		var next [][2]float64
		for _, s := range spans {
			if exHi <= s[0] || exLo >= s[1] {
				next = append(next, s) // no horizontal overlap
				continue
			}
			if exLo > s[0] {
				next = append(next, [2]float64{s[0], exLo})
			}
			if exHi < s[1] {
				next = append(next, [2]float64{exHi, s[1]})
			}
		}
		spans = next
	}
	out := spans[:0]
	for _, s := range spans {
		if s[1]-s[0] >= minWrapSpan {
			out = append(out, s)
		}
	}
	return out
}

// AlphaBand is one horizontal slice of an image's opaque extent, in
// the image's own natural pixel space: source rows [Y0, Y1) have
// opaque pixels (alpha above the scan's threshold) spanning [Lo, Hi).
// A fully transparent slice simply has no band at all, so text may
// flow straight through it -- see contourExclusions. Produced by the
// wasm-side alpha scan (main.gox's scanAlphaBands, needing a real
// canvas readback) and consumed by pure layout math, which is why the
// type lives here rather than behind the js/wasm build tag.
type AlphaBand struct {
	Y0, Y1, Lo, Hi float64
}

// ContourExclusions is the alpha-contour counterpart of
// floatExclusion: instead of one bounding-box rect, one rect per
// opaque band, each scaled from the image's natural pixel space to
// its display size and offset by the float's own placement -- exactly
// the tighter per-band rects rowIntervals was designed to consume
// unchanged (step 4 of the images plan being a data upgrade, not a
// second layout engine). Text then hugs the image's actual shape:
// wider spans beside a circle's narrow top and bottom, the full span
// through any fully transparent slice.
func ContourExclusions(meta BlockMeta, frame Frame, anchorY float64, bands []AlphaBand) []Frame {
	box := FloatExclusion(meta, frame, anchorY)
	if meta.ImageW <= 0 {
		return []Frame{box}
	}
	scale := box.W / meta.ImageW
	out := make([]Frame, 0, len(bands))
	for _, b := range bands {
		if b.Hi <= b.Lo || b.Y1 <= b.Y0 {
			continue
		}
		out = append(out, Frame{
			X: box.X + b.Lo*scale,
			Y: box.Y + b.Y0*scale,
			W: (b.Hi - b.Lo) * scale,
			H: (b.Y1 - b.Y0) * scale,
		})
	}
	if len(out) == 0 {
		// No usable shape data (an image with no opaque pixels at all,
		// or a scan that produced nothing): fall back to the bounding
		// box rather than letting text overprint the image.
		return []Frame{box}
	}
	return out
}

// FloatExclusion computes the on-page rect a floating image occupies:
// anchored at anchorY (the flow position where its line sat when
// layout reached it), placed against the frame's left or right edge
// or centered between them, sized by the same scale-to-fit math an
// in-flow image row uses.
func FloatExclusion(meta BlockMeta, frame Frame, anchorY float64) Frame {
	w, h := ImageDisplaySize(meta, frame.W)
	x := frame.X
	switch meta.ImageFloat {
	case FloatRight:
		x = frame.X + frame.W - w
	case FloatCenter:
		x = frame.X + (frame.W-w)/2
	}
	return Frame{X: x, Y: anchorY, W: w, H: h}
}

// MaxFontSizeByLine returns, per logical line, the largest explicit
// charFormat.FontSize anywhere on that line (0 for a line with no
// per-character size overrides at all) -- computed for every line in
// one forward pass over the buffer, the same single-sweep shape
// columnCountsByLine uses, since layout needs it per line and a
// per-line rescan would be O(n^2).
func (d *Document) MaxFontSizeByLine() []float64 {
	out := make([]float64, len(d.Blocks))
	li := 0
	n := d.Len()
	for i := 0; i < n && li < len(out); i++ {
		if d.RuneAt(i) == '\n' {
			li++
			continue
		}
		if s := d.FmtAt(i).FontSize; s > out[li] {
			out[li] = s
		}
	}
	return out
}

// CharLayout is where character i is drawn: X is its left edge, Y its
// baseline (an absolute coordinate in the whole tall multi-page
// document, not relative to Page's own top), Line the index into
// layout's Lines, Page which page (see pageTop) it's laid out on, and
// Column which side-by-side column on that page (see columnLeft) --
// how many columns exist there is a per-block property (see
// blocks.go's BlockMeta.ColumnCount), not a single page-wide number,
// so Column's range varies by row rather than being fixed for the
// whole document.
type CharLayout struct {
	X, Y   float64
	Line   int
	Page   int
	Column int
}

// HyphenMark is one soft, computed-at-layout-time hyphen task #97's
// own word-lookahead decided to insert -- never a real document
// character (see hyphenation.go's own doc comment for why), just a
// pixel position for main.gox's redraw to paint a "-" glyph at.
type HyphenMark struct {
	X, Y float64
}

// Layout is the computed position of every character in a document,
// word-wrapped to a page's content width and broken onto a new page
// (Pages) whenever a row wouldn't fit within the current one's content
// bottom. Line breaks within a page happen on '\n' (an explicit
// Enter), a soft break, a hyphenation.go-chosen break point (Hyphens
// records where each inserted "-" glyph goes) for a word marked
// CharFormat.Hyphenatable, or, failing all three, mid-word -- this is
// a character-
// based wrap, not word-based, so a very long unbroken (or
// unhyphenatable) word can still overflow a line.
type Layout struct {
	Chars   []CharLayout // parallel to document's characters, plus one extra trailing entry for the end-of-document caret position
	Hyphens []HyphenMark
	Lines   int
	Pages   int // total page count (at least 1, even for an empty document)
}

// Abs is float64's absolute value -- small enough (and used often
// enough in this file's distance comparisons) that pulling in "math"
// for it isn't worth it.
func Abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// ZoomMode is how the toolbar's Zoom picker (main.gox's resizeCanvas)
// decides the canvas's current scale factor. zoomFixed (100%/50%)
// leaves it exactly as picked, independent of window size;
// zoomFitWidth/zoomFitHeight recompute it (resolveZoom) against
// whatever space is actually available every time resizeCanvas runs
// -- including on a live window resize -- so "Fit Width" keeps
// fitting rather than freezing the last-computed factor. Defaults to
// zoomFixed at zoom 1 (100%), not a fit mode, so a document's canvas
// is exactly page-width wide at startup regardless of window size --
// see newEditor.
type ZoomMode int

const (
	ZoomFixed ZoomMode = iota
	ZoomFitWidth
	ZoomFitHeight
)

// ResolveZoom computes the effective zoom factor for mode:
// zoomFitWidth divides the available width by the page's own width,
// zoomFitHeight divides the available height by the page's own
// height, and zoomFixed (or an invalid availW for Fit Width, e.g. 0
// before the DOM has laid out at all) just returns current unchanged.
// Pulled out of resizeCanvas (which is otherwise all DOM/Canvas calls,
// wasm-only) so this arithmetic -- the actual "what should the zoom
// number be" decision -- has a plain native unit test, the same
// pure-logic-out-of-main.gox split every other sizing helper in this
// file already gets.
func ResolveZoom(mode ZoomMode, current, availW, availH, pageW, pageH float64) float64 {
	switch mode {
	case ZoomFitWidth:
		if availW > 0 && pageW > 0 {
			return availW / pageW
		}
	case ZoomFitHeight:
		if pageH > 0 {
			return availH / pageH
		}
	}
	return current
}

// Alignment values a paragraph's Style/BlockMeta.Alignment can hold --
// AlignLeft is also what "" (unset) normalizes to, so a document/style
// that's never touched alignment renders exactly as before this
// feature existed.
const (
	AlignLeft    = "left"
	AlignCenter  = "center"
	AlignRight   = "right"
	AlignJustify = "justify"
)

// NormalizeAlignment maps "" (unset) and any unrecognized value to
// alignLeft, the same graceful-degrade parsePageSizeName's own doc
// comment describes for an unrecognized page-size string.
func NormalizeAlignment(s string) string {
	switch s {
	case AlignCenter, AlignRight, AlignJustify:
		return s
	default:
		return AlignLeft
	}
}

// ApplyRowAlignment shifts a non-left-aligned row's characters
// horizontally to match its resolved alignment -- layoutDocument's own
// character-by-character stream only ever produces a left-aligned
// position (text starting flush at the row's own available left
// edge), so this is a second pass over its output rather than
// something threaded into that already-dense loop directly.
//
// chars is layoutDocument's own lay.Chars, mutated in place and
// returned for convenience. runes is the document's text, rune-indexed
// the same way chars is (runes[i] is the rune chars[i] positions),
// needed only to find the interior space characters a justified row
// stretches. rowLogicalLine maps each visual row (0-based, matching
// charLayout.Line) to the BlockMeta/logical-line index its text
// belongs to; alignmentByLine is that same logical line's own resolved
// (normalizeAlignment'd) alignment. rowLeft/rowContentRight/rowWidth
// are per-row: rowLeft is the row's own actual left-aligned start X
// (already reflecting indent, first-line-indent, and -- see the scope
// limit below -- NOT any floating-image carve-out), rowContentRight is
// the X immediately past the row's own last character, and rowWidth is
// the frame's full available width from rowLeft to its own right edge.
//
// Known scope limit: rowWidth is always the row's *full* frame width,
// never narrowed for a row a floating image's exclusion rect actually
// split into more than one horizontal interval (layoutDocument itself
// tracks those narrower intervals for word-wrap, but doesn't thread
// them through to here) -- a centered/right/justified row that happens
// to share its band with a float may shift text over the image rather
// than respecting the narrower gap. Floats combined with non-left
// alignment is a rare enough combination that this is an accepted,
// documented gap rather than a reason to thread interval-level
// tracking through ApplyRowAlignment too.
func ApplyRowAlignment(chars []CharLayout, runes []rune, rowLogicalLine []int, alignmentByLine []string, rowLeft, rowContentRight, rowWidth []float64) []CharLayout {
	numRows := len(rowLeft)
	if numRows == 0 {
		return chars
	}
	// Every row's own characters are contiguous in chars (Line only
	// ever increases as layoutDocument's single forward pass runs), so
	// one linear scan finds each row's own [start, end) index range --
	// O(n) total, rather than an O(rows*n) rescan of chars per row.
	rowStart := make([]int, numRows)
	rowEnd := make([]int, numRows)
	cur := 0
	for i, cl := range chars {
		if cl.Line != cur {
			rowEnd[cur] = i
			cur = cl.Line
			rowStart[cur] = i
		}
	}
	rowEnd[cur] = len(chars)

	for row := 0; row < numRows; row++ {
		align := AlignLeft
		if li := rowLogicalLine[row]; li >= 0 && li < len(alignmentByLine) {
			align = alignmentByLine[li]
		}
		if align == AlignLeft {
			continue
		}
		lo, hi := rowStart[row], rowEnd[row]
		extra := rowWidth[row] - (rowContentRight[row] - rowLeft[row])
		if extra <= 0 {
			continue // the row already fills (or overflows) its own available width
		}
		switch align {
		case AlignCenter:
			shiftRange(chars, lo, hi, extra/2)
		case AlignRight:
			shiftRange(chars, lo, hi, extra)
		case AlignJustify:
			// The last row of a justified paragraph stays left-aligned
			// -- every real word processor's own convention, since
			// stretching a short final line out to the full margin
			// reads as a mistake, not a deliberate choice.
			if row == numRows-1 || rowLogicalLine[row+1] != rowLogicalLine[row] {
				continue
			}
			justifyRange(chars, runes, lo, hi, extra)
		}
	}
	return chars
}

// shiftRange adds dx to every character's X in chars[lo:hi).
func shiftRange(chars []CharLayout, lo, hi int, dx float64) {
	for i := lo; i < hi; i++ {
		chars[i].X += dx
	}
}

// justifyRange distributes extra pixels of width evenly across the
// interior space characters within chars[lo:hi) -- InDesign/Word's own
// "justify" stretches the gaps *between* words, not the letters within
// them. A row with no interior space (one long word/run) is left
// exactly as laid out: there's nothing to stretch that wouldn't distort
// the word itself.
func justifyRange(chars []CharLayout, runes []rune, lo, hi int, extra float64) {
	var spaces []int
	for i := lo; i < hi; i++ {
		if i < len(runes) && runes[i] == ' ' {
			spaces = append(spaces, i)
		}
	}
	if len(spaces) == 0 {
		return
	}
	perSpace := extra / float64(len(spaces))
	si, shift := 0, 0.0
	for i := lo; i < hi; i++ {
		chars[i].X += shift
		if si < len(spaces) && spaces[si] == i {
			shift += perSpace
			si++
		}
	}
}

// HitTest returns the index of the character position closest to
// (clickX, clickY) within the given page -- the same index space as
// document.Cursor, so its result can be assigned directly to Cursor/
// Anchor on a click. The caller resolves the page first (pageForY),
// rather than HitTest inferring it from clickY itself, so a click
// below the whole document (or in the visual gap between two pages)
// still resolves to a sensible page instead of whatever a raw
// nearest-Y search across the whole tall document happens to prefer.
//
// Two side-by-side columns on the same page share the same Y range
// (column 2's row 5 sits at roughly the same Y as column 1's row 5),
// which would make a naive "closest Y across the whole page" search
// match whichever column's row happens to be closest to clickY --
// possibly the wrong one, if clickX was actually within the other
// column. Rather than have the caller resolve a column up front the
// way it resolves the page (columns are a per-block property now --
// see BlockMeta.ColumnCount -- so there's no single page-wide count to
// resolve clickX against with columnLeft/columnContentWidth), ties on
// Y distance are broken by X distance instead: among every character
// sharing the minimum Y distance, whichever is also closest in X wins,
// and its Line becomes the target row. Columns never overlap in X
// (columnGap always separates them), so whichever column's characters
// actually sit under clickX will always win that tie-break -- no need
// to know how many columns exist at all.
//
// Finds the target row from the actual per-character Y layoutDocument
// computed (not a fixed-lineHeight guess), since a heading's row is
// taller than a plain paragraph's -- guessing from a constant would
// misidentify which row a click below a heading landed on.
func HitTest(lay *Layout, page int, clickX, clickY float64) int {
	targetLine := -1
	bestYDist, bestXDist := 1e18, 1e18
	for _, cl := range lay.Chars {
		if cl.Page != page {
			continue
		}
		yDist := Abs(cl.Y - clickY)
		xDist := Abs(cl.X - clickX)
		if yDist < bestYDist || (yDist == bestYDist && xDist < bestXDist) {
			bestYDist, bestXDist = yDist, xDist
			targetLine = cl.Line
		}
	}
	if targetLine == -1 {
		// This page has no characters yet (a page past the end of the
		// document) -- fall back to the very end of the document, the
		// closest sensible position to "where text would go next".
		return len(lay.Chars) - 1
	}

	best, bestDist := 0, 1e18
	for i, cl := range lay.Chars {
		if cl.Line != targetLine {
			continue
		}
		dist := Abs(cl.X - clickX)
		if dist < bestDist {
			best, bestDist = i, dist
		}
	}
	return best
}

// LineStart and LineEnd find the first/last character index sharing
// idx's own (word-wrapped visual) line, for Home/End -- promoted here
// from what used to be main.gox's own unexported lineStart/lineEnd
// (task #107's own native mobile backend needed the identical logic,
// and both only ever operate on a *Layout, no wasm dependency, the
// same portability reasoning that already moved HitTest/
// PrevGraphemeBoundary/NextGraphemeBoundary/CaretHeightAt/RowBoxTop
// here rather than leaving them native-only reimplementations).
func LineStart(lay *Layout, idx int) int {
	line := lay.Chars[idx].Line
	for i := idx; i > 0; i-- {
		if lay.Chars[i-1].Line != line {
			return i
		}
	}
	return 0
}

func LineEnd(lay *Layout, idx int) int {
	line := lay.Chars[idx].Line
	for i := idx; i < len(lay.Chars)-1; i++ {
		if lay.Chars[i+1].Line != line {
			return i
		}
	}
	return len(lay.Chars) - 1
}
