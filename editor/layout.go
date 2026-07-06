//go:build js && wasm

package main

import (
	"fmt"

	"github.com/elaous/gojiberry/domrt/html"
)

const (
	fontSize   = 16.0
	lineHeight = 22.0
	leftMargin = 12.0
	topMargin  = 24.0
)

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
// baseline, and Line the index into layout's Lines.
type charLayout struct {
	X, Y float64
	Line int
}

// layout is the computed position of every character in a document,
// word-wrapped to maxWidth. Line breaks happen on '\n' (an explicit
// Enter) or, failing to fit a whole word, mid-word -- this is a
// character-based wrap, not word-based, so very long unbroken words
// can still overflow a line; a real editor would look ahead to the
// next space before committing to a break.
type layout struct {
	Chars []charLayout // parallel to document.Chars, plus one extra trailing entry for the end-of-document caret position
	Lines int
}

// layoutDocument measures d against ctx (so it uses the exact same
// font metrics rendering will) and returns where every character (and
// the position just past the last one) ends up, indenting and sizing
// each logical line according to its own BlockMeta.Kind.
func layoutDocument(ctx *html.Context2D, d *document, maxWidth float64) *layout {
	lay := &layout{Chars: make([]charLayout, len(d.Chars)+1)}

	logicalLine := 0
	kindOf := func(li int) BlockKind {
		if li >= 0 && li < len(d.Blocks) {
			return d.Blocks[li].Kind
		}
		return BlockParagraph
	}

	ind := indentFor(kindOf(0))
	rowHeight := lineHeightFor(kindOf(0))
	x, y, line := leftMargin+ind, topMargin, 0

	for i, ch := range d.Chars {
		if ch == '\n' {
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line}
			logicalLine++
			ind = indentFor(kindOf(logicalLine))
			rowHeight = lineHeightFor(kindOf(logicalLine))
			x, y, line = leftMargin+ind, y+rowHeight, line+1
			continue
		}
		ctx.SetFont(fontFor(kindOf(logicalLine), d.Fmt[i]))
		w := ctx.MeasureTextWidth(string(ch))
		if x+w > maxWidth && x > leftMargin+ind {
			x, y, line = leftMargin+ind, y+rowHeight, line+1
		}
		lay.Chars[i] = charLayout{X: x, Y: y, Line: line}
		x += w
	}
	lay.Chars[len(d.Chars)] = charLayout{X: x, Y: y, Line: line}
	lay.Lines = line + 1
	return lay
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
