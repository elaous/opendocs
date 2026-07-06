// layoutmodel.go holds layout.go's pure-logic pieces -- the kind-aware
// sizing helpers and the layout/charLayout/hitTest types -- split out
// so they carry no js/wasm build tag: only layoutDocument itself
// (layout.go) actually needs a real Context2D to measure text.
package main

import "fmt"

const (
	fontSize   = 16.0
	lineHeight = 22.0
	leftMargin = 12.0
	topMargin  = 24.0

	// Page geometry: content is laid out onto discrete, fixed-size
	// pages (not the viewport-width-based single continuous flow this
	// editor started with) -- the minimal pagination multi-column
	// layout depends on, since "text continues onto the next page"
	// only means something once there's a real page to continue onto.
	// leftMargin/topMargin double as the page's own left/top margins
	// (each page's content starts at the same offset from its own
	// top-left corner); pageMarginRight/pageMarginBottom are the
	// matching right/bottom margins layoutDocument wraps/breaks
	// against. These are prototype proportions (roughly a Letter-page
	// aspect ratio), not yet configurable or DPI-accurate -- that's
	// part of the fuller layout/design layer this is a first step
	// toward, not this milestone's job.
	pageWidth        = 680.0
	pageHeight       = 880.0
	pageMarginRight  = 40.0
	pageMarginBottom = 40.0
	// pageGap is the visual (and scroll-space) gap between one page's
	// bottom edge and the next page's top -- what makes scrolling
	// through a multi-page document read as discrete pages rather than
	// one seamless strip.
	pageGap = 24.0
)

// pageTop returns the absolute Y coordinate of page index p's own top
// edge -- page 0 sits at Y=0, and every subsequent page starts
// pageHeight+pageGap further down, so the whole document lays out as
// one tall vertical strip of pages stacked with a visible gap between
// them (the same "continuous scroll, discrete pages" model Google
// Docs' page view or Word's print layout use) rather than needing any
// separate per-page canvas or coordinate space.
func pageTop(p int) float64 {
	return float64(p) * (pageHeight + pageGap)
}

// pageContentBottom returns the Y coordinate below which page p's
// content must not be laid out: a row whose bottom would cross this
// line advances to the next page's top instead (see layoutDocument).
func pageContentBottom(p int) float64 {
	return pageTop(p) + pageHeight - pageMarginBottom
}

// pagesSpanning returns the inclusive range of page indices at least
// partially visible within the viewport [scrollY, scrollY+viewportH)
// -- the pages (*editor).redrawImpl needs to paint a background/border
// for, so pages well outside the current scroll position aren't drawn
// (and measured/cleared) at all.
func pagesSpanning(scrollY, viewportH float64) (first, last int) {
	first = int(scrollY / (pageHeight + pageGap))
	if first < 0 {
		first = 0
	}
	last = int((scrollY + viewportH) / (pageHeight + pageGap))
	return first, last
}

// fontFor returns the CSS font string Context2D.SetFont expects for a
// character with format f on a line of kind k -- headings are bigger
// and always bold, code is monospace, quotes are always italic.
func fontFor(k BlockKind, f charFormat) string {
	weight := ""
	if f.Bold || k == BlockHeading1 || k == BlockHeading2 || k == BlockHeading3 {
		weight = "bold "
	}
	style := ""
	if f.Italic || k == BlockQuote {
		style = "italic "
	}
	size := fontSize
	family := "sans-serif"
	switch k {
	case BlockHeading1:
		size = fontSize * 1.6
	case BlockHeading2:
		size = fontSize * 1.35
	case BlockHeading3:
		size = fontSize * 1.15
	case BlockCode:
		family = "monospace"
	}
	if f.Superscript {
		// Shrunk here (not just visually raised at draw time in
		// main.gox) so layoutDocument's own MeasureTextWidth call --
		// which also goes through fontFor -- reserves the narrower
		// width a smaller glyph actually needs, keeping layout and
		// rendering in agreement.
		size *= 0.65
	}
	return fmt.Sprintf("%s%s%gpx %s", style, weight, size, family)
}

// indentFor is the extra left margin a block kind reserves for its
// gutter decoration (a bullet/number, a quote bar) -- see
// (*editor).drawBlockDecorations in main.gox.
func indentFor(k BlockKind) float64 {
	switch k {
	case BlockBulletItem, BlockNumberedItem:
		return 20
	case BlockQuote:
		return 16
	case BlockCode:
		return 8
	default:
		return 0
	}
}

// lineHeightFor is the vertical space a line of kind k needs -- bigger
// for headings, whose font is bigger too.
func lineHeightFor(k BlockKind) float64 {
	switch k {
	case BlockHeading1:
		return lineHeight * 1.6
	case BlockHeading2:
		return lineHeight * 1.35
	case BlockHeading3:
		return lineHeight * 1.15
	default:
		return lineHeight
	}
}

// charLayout is where character i is drawn: X is its left edge, Y its
// baseline (an absolute coordinate in the whole tall multi-page
// document, not relative to Page's own top), Line the index into
// layout's Lines, and Page which page (see pageTop) it's laid out on.
type charLayout struct {
	X, Y float64
	Line int
	Page int
}

// layout is the computed position of every character in a document,
// word-wrapped to a page's content width and broken onto a new page
// (Pages) whenever a row wouldn't fit within the current one's content
// bottom. Line breaks within a page happen on '\n' (an explicit
// Enter), a soft break, or, failing to fit a whole word, mid-word --
// this is a character-based wrap, not word-based, so very long
// unbroken words can still overflow a line; a real editor would look
// ahead to the next space before committing to a break.
type layout struct {
	Chars []charLayout // parallel to document's characters, plus one extra trailing entry for the end-of-document caret position
	Lines int
	Pages int // total page count (at least 1, even for an empty document)
}

// hitTest returns the index of the character position closest to
// (clickX, clickY) -- the same index space as document.Cursor, so its
// result can be assigned directly to Cursor/Anchor on a click. Finds
// the target row from the actual per-character Y layoutDocument
// computed (not a fixed-lineHeight guess), since a heading's row is
// taller than a plain paragraph's -- guessing from a constant would
// misidentify which row a click below a heading landed on.
func hitTest(lay *layout, clickX, clickY float64) int {
	targetLine := 0
	bestYDist := 1e18
	for _, cl := range lay.Chars {
		dist := cl.Y - clickY
		if dist < 0 {
			dist = -dist
		}
		if dist < bestYDist {
			bestYDist = dist
			targetLine = cl.Line
		}
	}

	best, bestDist := 0, 1e18
	for i, cl := range lay.Chars {
		if cl.Line != targetLine {
			continue
		}
		dist := cl.X - clickX
		if dist < 0 {
			dist = -dist
		}
		if dist < bestDist {
			best, bestDist = i, dist
		}
	}
	return best
}
