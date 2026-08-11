// layout.go (this file, in editor/model) holds the kind-aware sizing
// helpers and the layout/charLayout/hitTest types -- split out so they
// carry no js/wasm build tag: only layoutDocument itself (editor's own
// layout.go) actually needs a real Context2D to measure text.
//
// This file itself holds page/column geometry: page-size presets and
// dimensions, and the column-position math (ColumnContentWidth/
// ColumnLeft/ColumnWidthAt/ColumnLeftAt) task #136's multi-column
// layout uses. Font/row/image/table sizing is layoutmetrics.go;
// floating-image exclusions and the text-wrap math around them is
// layoutfloat.go; the actual per-character Layout result type, hit
// testing, and line navigation is layoutresult.go; row alignment
// (center/right/justify) is layoutalign.go.
package model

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
