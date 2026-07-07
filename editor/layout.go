//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/domrt/html"
)

// layoutDocument measures d against ctx (so it uses the exact same
// font metrics rendering will) and returns where every character (and
// the position just past the last one) ends up, indenting and sizing
// each logical line according to its own BlockMeta.Kind, and flowing
// onto discrete, fixed-width/height pages (see layoutmodel.go's page
// geometry constants) -- each divided into that block's own effective
// column count (BlockMeta.ColumnCount, resolved via
// columnCountsByLine) side-by-side columns -- rather than one
// indefinitely tall single-column flow. A page can mix regions of
// different column counts (see the '\n' branch below for how a
// transition between them is placed), since ColumnCount is a per-block
// property, not a single page-wide setting. The only part of layout
// genuinely wasm-only is this function's dependency on a real
// Context2D to measure text -- charLayout/layout/hitTest and the
// kind-aware sizing helpers (fontFor/indentFor/lineHeightFor) are pure
// logic and live in layoutmodel.go instead, so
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
	lineCols := columnCountsByLine(d.Blocks)
	colsAt := func(li int) int {
		if li >= 0 && li < len(lineCols) {
			return lineCols[li]
		}
		return 1
	}

	cols := colsAt(0)
	// slot is a linear index over every (page, column) text-flow
	// position within the *current* column region: column 0 of the
	// region's own starting page fills top-to-bottom first, then column
	// 1, ..., then column cols-1, then column 0 of the next page, and so
	// on -- the same reading order a newspaper/magazine layout uses.
	// pageOf/colOf recover the two-dimensional position from that
	// single counter; both close over cols, so they (and slot itself)
	// are only ever valid to compare/divide while cols hasn't changed
	// since they were last set -- see the '\n' branch, which always
	// updates slot and cols together at a region transition rather than
	// letting a slot computed under one cols be reinterpreted under
	// another.
	slot := 0
	pageOf := func(s int) int { return s / cols }
	colOf := func(s int) int { return s % cols }

	ind := indentFor(kindOf(0))
	rowHeight := lineHeightFor(kindOf(0))
	x, y, line := columnLeft(cols, colOf(slot))+ind, pageTop(pageOf(slot))+topMargin, 0

	// advanceRow moves to the start of the next row, using the
	// (possibly just-updated) ind/rowHeight -- flowing onto the next
	// column (or, from the last column, the next page's first column)
	// instead of the current column's next row whenever that row
	// wouldn't fit within the current page's own content bottom. This
	// is pagination/columns' entire reason for existing: without it,
	// rows would keep stacking indefinitely down one endless column.
	advanceRow := func() {
		nextY := y + rowHeight
		if nextY > pageContentBottom(pageOf(slot)) {
			slot++
			nextY = pageTop(pageOf(slot)) + topMargin
		}
		x, y, line = columnLeft(cols, colOf(slot))+ind, nextY, line+1
	}

	// rightEdge is the absolute X coordinate content must not cross --
	// fixed per column regardless of a line's own indent, so an
	// indented line (a list item, say) gets a narrower effective
	// content width (less room between its own start and this same
	// right edge) rather than the right edge itself shifting outward.
	// Recomputed whenever the column changes (advanceRow can move to a
	// different column), unlike pagination's single page-wide edge,
	// since every column has its own distinct left/right bounds.
	rightEdge := columnLeft(cols, colOf(slot)) + columnContentWidth(cols)

	for i := 0; i < n; i++ {
		ch := d.runeAt(i)
		if ch == '\n' {
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
			logicalLine++
			ind = indentFor(kindOf(logicalLine))
			rowHeight = lineHeightFor(kindOf(logicalLine))

			if newCols := colsAt(logicalLine); newCols != cols {
				// The upcoming block's own column count differs from the
				// region we've been flowing through -- reflowing to a
				// different column grid needs a fresh row, which normally
				// advanceRow already gives every block transition. But if
				// the current column isn't column 0, column 0's own X-band
				// on this page is already packed solid all the way to the
				// page's bottom (that's the only way flow ever reaches a
				// later column), so there's no safe room left on this page
				// for the new grid's own column 0 without overlapping it --
				// the new region has to start on a fresh page instead. If
				// we're still within column 0's own band, though, it's
				// safe to keep going right where that band's content left
				// off, same page: the two regions occupy the same X range
				// in sequence, never at once.
				page, col := pageOf(slot), colOf(slot)
				cols = newCols
				if col != 0 {
					page++
					slot = page * cols
					x, y, line = columnLeft(cols, 0)+ind, pageTop(page)+topMargin, line+1
					rightEdge = columnLeft(cols, 0) + columnContentWidth(cols)
					continue
				}
				slot = page * cols
			}

			advanceRow()
			rightEdge = columnLeft(cols, colOf(slot)) + columnContentWidth(cols)
			continue
		}
		if ch == softLineBreak {
			// A soft break (Shift+Enter) forces a new visual row without
			// starting a new logical line/block -- unlike '\n' above,
			// logicalLine/ind/rowHeight stay put, since it's still the
			// same BlockMeta.
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
			advanceRow()
			rightEdge = columnLeft(cols, colOf(slot)) + columnContentWidth(cols)
			continue
		}
		ctx.SetFont(fontFor(kindOf(logicalLine), d.fmtAt(i)))
		w := ctx.MeasureTextWidth(string(ch))
		if x+w > rightEdge && x > columnLeft(cols, colOf(slot))+ind {
			advanceRow()
			rightEdge = columnLeft(cols, colOf(slot)) + columnContentWidth(cols)
		}
		lay.Chars[i] = charLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
		x += w
	}
	lay.Chars[n] = charLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
	lay.Lines = line + 1
	lay.Pages = pageOf(slot) + 1
	return lay
}
