//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/domrt/html"
)

// layoutDocument measures d against ctx (so it uses the exact same
// font metrics rendering will) and returns where every character (and
// the position just past the last one) ends up, indenting and sizing
// each logical line according to its own BlockMeta.Kind, and paginating
// onto discrete, fixed-width/height pages (see layoutmodel.go's page
// geometry constants) rather than one indefinitely tall single-column
// flow. The only part of layout genuinely wasm-only is this function's
// dependency on a real Context2D to measure text -- charLayout/layout/
// hitTest and the kind-aware sizing helpers (fontFor/indentFor/
// lineHeightFor) are pure logic and live in layoutmodel.go instead, so
// model_test.go/layoutmodel_test.go can exercise them natively without
// a browser.
func layoutDocument(ctx *html.Context2D, d *document) *layout {
	n := d.Len()
	lay := &layout{Chars: make([]charLayout, n+1)}

	logicalLine := 0
	kindOf := func(li int) BlockKind {
		if li >= 0 && li < len(d.Blocks) {
			return d.Blocks[li].Kind
		}
		return BlockParagraph
	}

	page := 0
	ind := indentFor(kindOf(0))
	rowHeight := lineHeightFor(kindOf(0))
	x, y, line := leftMargin+ind, pageTop(0)+topMargin, 0

	// advanceRow moves to the start of the next row, using the
	// (possibly just-updated) ind/rowHeight -- flowing onto the next
	// page instead of the current one's next row whenever that row
	// wouldn't fit within the current page's own content bottom. This
	// is pagination's entire reason for existing: without it, rows
	// would keep stacking indefinitely down one endless column.
	advanceRow := func() {
		nextY := y + rowHeight
		if nextY > pageContentBottom(page) {
			page++
			nextY = pageTop(page) + topMargin
		}
		x, y, line = leftMargin+ind, nextY, line+1
	}

	// rightEdge is the absolute X coordinate content must not cross --
	// fixed per page regardless of a line's own indent, so an indented
	// line (a list item, say) gets a narrower effective content width
	// (less room between its own start and this same right edge)
	// rather than the right edge itself shifting outward.
	const rightEdge = pageWidth - pageMarginRight

	for i := 0; i < n; i++ {
		ch := d.runeAt(i)
		if ch == '\n' {
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: page}
			logicalLine++
			ind = indentFor(kindOf(logicalLine))
			rowHeight = lineHeightFor(kindOf(logicalLine))
			advanceRow()
			continue
		}
		if ch == softLineBreak {
			// A soft break (Shift+Enter) forces a new visual row without
			// starting a new logical line/block -- unlike '\n' above,
			// logicalLine/ind/rowHeight stay put, since it's still the
			// same BlockMeta.
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: page}
			advanceRow()
			continue
		}
		ctx.SetFont(fontFor(kindOf(logicalLine), d.fmtAt(i)))
		w := ctx.MeasureTextWidth(string(ch))
		if x+w > rightEdge && x > leftMargin+ind {
			advanceRow()
		}
		lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: page}
		x += w
	}
	lay.Chars[n] = charLayout{X: x, Y: y, Line: line, Page: page}
	lay.Lines = line + 1
	lay.Pages = page + 1
	return lay
}
