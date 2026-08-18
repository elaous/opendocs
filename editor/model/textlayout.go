package model

import "strconv"

// TextMeasurer is LayoutDocument's only real dependency on a real
// canvas: setting a font and measuring how wide a string renders in
// it, in canvas/device-independent pixels. This file's own doc
// comment on layout.go already noted the plan -- "the only part of
// layout genuinely wasm-only is [layoutDocument]'s dependency on a
// real Context2D to measure text" -- this interface is what actually
// closes that gap: gojiberry/domrt/html.Canvas2D (wasm-only, since it
// also carries DrawImage's real js.Value image parameter) already has
// both these methods, so a *html.Context2D satisfies TextMeasurer
// structurally with zero change on that side, and any other real text-
// measuring backend (a Gio-based one on native, say) only needs these
// two methods, not Canvas2D's other ~27 drawing/transform/image ones
// LayoutDocument never touches.
type TextMeasurer interface {
	SetFont(font string)
	MeasureTextWidth(text string) float64
}

// LayoutDocument measures d against ctx (so it uses the exact same
// font metrics rendering will) and returns where every character (and
// the position just past the last one) ends up, indenting and sizing
// each logical line according to its own BlockMeta.Kind, and flowing
// onto discrete, fixed-width/height pages (see this file's own page
// geometry constants) -- each divided into that block's own effective
// column count (BlockMeta.ColumnCount, resolved via
// ColumnCountsByLine) side-by-side columns -- rather than one
// indefinitely tall single-column flow. A page can mix regions of
// different column counts (see the '\n' branch below for how a
// transition between them is placed), since ColumnCount is a per-block
// property, not a single page-wide setting.
//
// Each (page, column) position flows through EffectiveFrames' chain
// of Frames rather than a single computed rect: ordinarily that chain
// is just one Frame, synthesized fresh from ColumnLeft/
// ColumnContentWidth/pageTop/pageContentBottom (today's plain
// column-geometry math, unchanged) -- but once Design mode has broken
// a column into multiple stacked, independently repositioned frames
// (frames.go, editor package), the chain is whatever was explicitly
// stored instead, and text flows through frame 0 top-to-bottom, then
// frame 1, and so on before moving to the next column/page, exactly
// the way a single frame's own rows already worked.
//
// Task #97's own word-lookahead is gated per-character on
// CharFormat.Hyphenatable (see that field's own doc comment for why
// this is on-request/selection-scoped rather than a single always-on
// document-wide toggle): whenever the loop below is about to start a
// word whose own first character carries Hyphenatable and that
// provably won't fit the rest of its row as a whole, it looks for a
// hyph-en-us break point (HyphenatePositions/HyphenationBreak,
// hyphenation.go) whose own prefix does fit, and if one exists, forces
// the row to break there instead of at wherever plain per-character
// overflow would otherwise land -- recording the inserted "-" glyph's
// own position in the returned Layout's Hyphens for a real caller's
// redraw to paint. Finding no valid break point (a very long word, a
// non-alphabetic token, or simply a word nobody ever asked to be
// hyphenated) falls through to that same unchanged per-character wrap,
// exactly as if this whole feature didn't exist.
//
// Moved here from editor/layout.go (task #107, Phase 16): the function
// body itself never depended on anything wasm-only, only on the
// concrete argument type (html.Canvas2D, gojiberry's wasm-gated
// Context2D interface) -- narrowing the parameter to TextMeasurer
// above is what actually makes this portable. editor/layout.go keeps
// its own unexported layoutDocument as a one-line wrapper delegating
// here, so main.gox/indexmarks.go/toc.go's existing call sites needed
// no change at all.
func LayoutDocument(ctx TextMeasurer, d *Document) *Layout {
	n := d.Len()
	lay := &Layout{Chars: make([]CharLayout, n+1)}
	// nextForcedBreak is set by the word-lookahead below to a buffer
	// index a hyphenation decision has already committed to breaking
	// at -- checked once per iteration, right before the ordinary
	// overflow check, so that decision is honored even for a character
	// that would, on its own, still fit the row (the whole point of
	// choosing to break earlier: reserving room for the hyphen glyph
	// itself and landing on a linguistically valid point instead of
	// wherever pixels alone would have cut the word).
	nextForcedBreak := -1

	// footnoteNumbers/footnoteReserved back task #84's own footnote
	// layout (footnote.go): footnoteNumbers is computed once up front
	// (not per-character -- see FootnoteNumbers' own doc comment) so the
	// FootnoteMark branch below can measure/draw each mark's own ordinal
	// without rescanning the document; footnoteReserved accumulates, per
	// page, how much room the footnotes discovered on it so far need at
	// the bottom -- consulted by advanceRow's own overflow check so
	// later rows on that same page stop earlier to leave room. This is a
	// same-pass, forward-only reservation: a footnote's own note area is
	// measured (WrapPlainText) the moment its FootnoteMark character is
	// laid down, using whatever page it lands on at that point, and only
	// ever affects rows *after* it on that page -- never retroactively
	// reflows rows already placed earlier on the same page. Scoped to
	// single-column pages in practice: a multi-column page's earlier
	// columns don't get shrunk by a footnote discovered while laying out
	// a later one (see pageelements.go's own doc comment on why a full
	// two-pass engine is out of scope for v1), and Design mode's
	// explicit frame overrides (frames.go) aren't shrunk at all --
	// EffectiveFrames' own chain is user-authored geometry, not
	// something a computed reservation can silently mutate.
	footnoteNumbers := FootnoteNumbers(d)
	footnoteReserved := make(map[int]float64)

	logicalLine := 0
	kindOf := func(li int) BlockKind {
		if li >= 0 && li < len(d.Blocks) {
			return d.Blocks[li].Kind
		}
		return BlockParagraph
	}
	lineCols := ColumnCountsByLine(d.Blocks)
	lineGaps := ColumnGapsByLine(d.Blocks)
	lineWidths := ColumnWidthsByLine(d.Blocks)
	lineMaxSizes := d.MaxFontSizeByLine()
	// availWidth is the frame width the row will flow in -- an image
	// line's height depends on it (ImageRowHeight scales the image down
	// to fit), while text rows ignore it. Passed by the caller since
	// the current frame is only known at the call sites below.
	rowHeightAtLine := func(li int, availWidth float64) float64 {
		if li >= 0 && li < len(d.Blocks) && d.Blocks[li].Kind == BlockImage {
			// A floating image contributes no row of its own (see the
			// float handling in the '\n' branch below) -- its line gets
			// an ordinary thin row height for the bookkeeping that still
			// wants one, while an in-flow image's row takes the image's
			// scaled height.
			if d.Blocks[li].ImageFloat != FloatNone {
				return LineHeight
			}
			return ImageRowHeight(d.Blocks[li], availWidth)
		}
		if li >= 0 && li < len(d.Blocks) && d.Blocks[li].Kind == BlockFormField {
			return FormFieldRowHeight(d.Blocks[li])
		}
		maxSize := 0.0
		if li >= 0 && li < len(lineMaxSizes) {
			maxSize = lineMaxSizes[li]
		}
		return RowHeightForLine(d.StyleForBlock(li), maxSize)
	}
	colsAt := func(li int) int {
		// Pageless view ignores per-block column counts entirely (see
		// document.Pageless): a column only ever ends where a page's
		// bottom forces it to, and pageless has no page bottom -- text
		// would simply never reach a second column, so pretending the
		// grid exists would only make hit-testing and rendering
		// column-aware for no visible effect.
		if d.Pageless {
			return 1
		}
		if li >= 0 && li < len(lineCols) {
			return lineCols[li]
		}
		return 1
	}
	gapAt := func(li int) float64 {
		if li >= 0 && li < len(lineGaps) {
			return lineGaps[li]
		}
		return DefaultColumnGap
	}
	widthsAt := func(li int) []float64 {
		if li >= 0 && li < len(lineWidths) {
			return lineWidths[li]
		}
		return nil
	}

	cols := colsAt(0)
	gap := gapAt(0)
	widths := widthsAt(0)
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

	// regionStartPage/regionTop track where the *current* column-count
	// region begins, for the one page where that matters: a region that
	// starts partway down a page (the same-page transition in the '\n'
	// branch below) must not let its columns claim the band *above* its
	// own first row -- those rows still belong to the previous region,
	// and a column's default frame spans the full page height, so
	// without clipping, a two-column region following a one-column
	// intro would lay its second column's text straight over the
	// intro's full-width lines at the top of the page. framesFor clips
	// every chain fetched for the region's own start page down to
	// regionTop (see ClampFrameChainTop); pages after the start page
	// belong wholly to the region and need no clip. -1 means "no page
	// needs clipping" -- a region that started at the top of a fresh
	// page (the forced-page transition below, or the document's start).
	regionStartPage, regionTop := -1, 0.0
	framesFor := func(page, col int) []Frame {
		// Pageless: one effectively-bottomless frame -- rows just keep
		// stacking (advanceRow never sees its bottom), which is the
		// whole point of the continuous view. Design mode's stored
		// frame overrides don't apply here (they're positioned against
		// page geometry that pageless doesn't have).
		if d.Pageless {
			w, _ := d.PageDimensions()
			return []Frame{{
				X: d.EffectiveMarginLeft(), Y: d.EffectiveMarginTop(),
				W: w - d.EffectiveMarginLeft() - d.EffectiveMarginRight(),
				H: 1e18,
			}}
		}
		fr := d.EffectiveFrames(page, col, cols, gap, widths)
		if page == regionStartPage {
			fr = ClampFrameChainTop(fr, regionTop)
		}
		return fr
	}

	// frames is the current (page, column)'s frame chain (see
	// EffectiveFrames), and frameIdx which frame within it is currently
	// being filled -- both change together with slot whenever flow
	// crosses into a genuinely different column/page (advanceRow's
	// slot++, or a region transition's forced page++), but frameIdx
	// alone advances when a chain's own frame overflows into the next
	// linked frame without leaving this (page, column) at all.
	frames := framesFor(pageOf(slot), colOf(slot))
	frameIdx := 0

	ind := IndentFor(kindOf(0), d.StyleForBlock(0), d.Blocks[0].Level)
	// indR is the current block's own extra right margin
	// (Style.IndentRight), IndentExtra's mirror image -- unlike ind,
	// it has no gutterIndentFor-style intrinsic component, so it's
	// just the resolved Style value directly, updated alongside ind at
	// every block transition (see the '\n' branch below).
	indR := d.StyleForBlock(0).IndentRight
	rowHeight := rowHeightAtLine(0, frames[frameIdx].W-ind-indR)
	// The document's very first row is the first "fresh frame top"
	// landing task #159 fixed -- see FrameTopBaseline's own doc
	// comment for why frames[frameIdx].Y itself is the wrong baseline
	// whenever rowHeight is taller than an ordinary text row (a
	// non-floating image, most commonly).
	x, y, line := frames[frameIdx].X+ind, FrameTopBaseline(frames[frameIdx].Y, rowHeight), 0

	// rowLeft/rowContentRight/rowWidth/rowLogicalLine are per-visual-row
	// bookkeeping for ApplyRowAlignment (layout.go), the second
	// pass that shifts a non-left-aligned row's characters: rowLeft is
	// each row's own actual left-aligned start X (already reflecting
	// indent/first-line-indent), rowContentRight is the X immediately
	// past that row's own last character, rowWidth is the frame's full
	// available width from rowLeft to its own right edge (see
	// ApplyRowAlignment's own doc comment for why this ignores any
	// float-carved interval), and rowLogicalLine maps the row back to
	// the BlockMeta/Style it resolves Alignment from. rowOpen tracks
	// whether a row is currently open: a floating image's own line
	// commits no row of its own (see isFloatLine below), so without
	// this guard its bracketing '\n's would produce an unmatched close.
	// inTableCell/cellLeft/cellWidth back a table cell's own word-wrap
	// and row-alignment width (openRow just below, and cellNewline
	// further down): unlike an ordinary paragraph, a cell that overflows
	// its own column width must wrap to a new line *within that same
	// cell* (cellLeft, its own left edge) rather than through advanceRow's
	// outer-flow pagination -- the row's own first cell already reserved
	// the whole row's shared height in the outer flow up front (see the
	// '\n' branch's table-cell case below and TableRowHeightsAt's own
	// wrap pre-pass), so a wrapped line deeper into any cell in that row
	// must never re-reserve, paginate, or otherwise touch that
	// bookkeeping again. cellWidth is that same cell's own column width
	// (cellLeft+cellWidth is its right edge), read by openRow so
	// ApplyRowAlignment resolves a cell's own alignment against its own
	// column, not the whole table frame. inTableCell is reset false at
	// every block transition and only re-armed on actually entering a
	// valid table cell, so a stale value from an earlier table can never
	// leak into an unrelated later paragraph's own overflow/alignment
	// handling. Declared here (before openRow, rather than alongside
	// cellLineHeight/cellNewline further down) only because openRow
	// itself already needs to read inTableCell/cellLeft/cellWidth.
	inTableCell := false
	cellLeft := 0.0
	cellWidth := 0.0

	var rowLeft, rowContentRight, rowWidth []float64
	var rowLogicalLine []int
	rowOpen := false
	openRow := func() {
		rowLeft = append(rowLeft, x)
		// A table cell's own available width is its own column
		// (cellLeft+cellWidth), never the frame's full right edge --
		// unlike an ordinary paragraph row, a cell's neighbors already
		// occupy the rest of that span, so ApplyRowAlignment centering/
		// right-aligning/justifying a cell against the whole frame width
		// would shift its text out over its own row-mates.
		width := frames[frameIdx].X + frames[frameIdx].W - indR - x
		if inTableCell {
			width = cellLeft + cellWidth - x
		}
		rowWidth = append(rowWidth, width)
		rowLogicalLine = append(rowLogicalLine, logicalLine)
		rowOpen = true
	}
	closeRow := func() {
		if rowOpen {
			rowContentRight = append(rowContentRight, x)
			rowOpen = false
		}
	}

	// reopenTableCellRow undoes the row openRow() (directly, or via
	// advanceRow) just opened and opens it again -- used the moment a
	// table cell's own cellLeft/cellWidth/inTableCell become known, by
	// the same transition that had to call advanceRow/openRow *before*
	// that (advanceRow's own pagination check needs rowHeight already
	// set to the row's shared, wrap-aware height, which in turn needs
	// the cell's own geometry resolved first for TableRowHeightsAt --
	// a chicken-and-egg ordering openRow's own inTableCell branch can't
	// resolve any other way without duplicating advanceRow's whole
	// pagination logic just to reorder one assignment). Only ever
	// called immediately after exactly one openRow(), so popping
	// exactly one entry off each row-bookkeeping slice is always
	// correct -- never straddles two rows or leaves them unbalanced.
	reopenTableCellRow := func() {
		rowLeft = rowLeft[:len(rowLeft)-1]
		rowWidth = rowWidth[:len(rowWidth)-1]
		rowLogicalLine = rowLogicalLine[:len(rowLogicalLine)-1]
		openRow()
	}

	// firstLineExtra/firstLineIndentPending back Style.FirstLineIndent:
	// firstLineExtra is the current block's own value, recomputed
	// alongside ind at every block transition; firstLineIndentPending
	// says whether the *next row actually committed* (by startRow or
	// advanceRow, whichever runs next) should get it added on top of
	// ind. It's consumed -- read in rowIntervalsHere, cleared only once
	// startRow/advanceRow have actually settled on a real row -- rather
	// than cleared eagerly, so a candidate row a float swallows
	// entirely (advanceRow's own retry loop) doesn't burn the flag
	// before a usable row is found. true here so the document's very
	// first block gets it too, exactly like every later block does.
	firstLineExtra := d.StyleForBlock(0).FirstLineIndent
	firstLineIndentPending := true

	// pendingBlockGap is the vertical space owed before the next row --
	// SpaceAfter of the block flow just left plus SpaceBefore of the
	// block it's entering -- added into exactly one advanceRow call's
	// nextY (see advanceRow), then dropped. Left at 0 (not set) for the
	// document's very first block: there's nothing above it to space
	// away from, and every existing hand-computed "content starts at
	// the page's own top margin" position throughout e2e/verify.js
	// depends on that. Accumulates (+=) rather than overwrites at each
	// block transition, so a transition advanceRow itself never
	// consumes (a floating image's own line, which commits no row of
	// its own) doesn't silently lose an earlier block's SpaceAfter.
	pendingBlockGap := 0.0

	// exclusions collects each floating image's on-page rect as the
	// flow encounters its line (see the '\n' branch): floats are taken
	// out of the linear row flow entirely, and every subsequent row's
	// available horizontal spans subtract them (RowIntervals) -- text
	// wraps around the float instead of laying over or under it.
	// floatCharPos remembers where each float line's own '\n' character
	// should be placed (the image rect's top-left), so clicking the
	// image puts the cursor on the image's line.
	// Table layout state: tableRowHeights/lastTableStart cache
	// TableRowHeightsAt's result across a whole table's own cells
	// (recomputed only when start changes, i.e. flow has moved to a
	// different table), and tableRowY is the Y every cell in the
	// table's *current* row shares -- set once when that row's own
	// first cell (TableCol == 0) reserves the row's space in the outer
	// flow (see the '\n' branch below), read unchanged by every later
	// cell in the same row, which reserves no additional space of its
	// own. See BlockTableCell's own doc comment (blocks.go) for why a
	// table cell needs none of the word-wrap/float machinery every
	// other block kind here does.
	var tableRowHeights []float64
	lastTableStart := -1
	tableRowY := 0.0

	// cellLineHeight is the current table cell's own line height (its
	// own tallest font size, RowHeightForLine) -- may be shorter than
	// the row's shared height when a taller sibling cell is what
	// actually set it. See inTableCell/cellLeft/cellWidth's own doc
	// comment above (declared early, before openRow, since openRow
	// itself already reads them) for the rest of this state.
	cellLineHeight := LineHeight
	// cellNewline moves the flow to the next visual row within the
	// *current table cell only* -- used by both an automatic overflow
	// wrap (below) and Shift+Enter's own explicit soft break inside a
	// cell (the SoftLineBreak branch below), in place of the plain-
	// paragraph advanceRow both would otherwise reach, for the same
	// "never touch outer-flow bookkeeping mid-cell" reason cellLeft's
	// own doc comment above gives. Same convention as advanceRow: the
	// caller closeRow()s the row being left first, this only opens the
	// next one.
	cellNewline := func() {
		y += cellLineHeight
		line++
		x = cellLeft
		openRow()
	}

	var exclusions []Frame
	floatCharPos := map[int][2]float64{}
	isFloatLine := func(li int) bool {
		return li >= 0 && li < len(d.Blocks) &&
			d.Blocks[li].Kind == BlockImage && d.Blocks[li].ImageFloat != FloatNone
	}
	registerFloat := func(li int, anchorTop float64) {
		meta := d.Blocks[li]
		ex := FloatExclusion(meta, frames[frameIdx], anchorTop)
		if bands := d.Contours[meta.ImageSrc]; meta.WrapContour && len(bands) > 0 {
			// Contour wrap: one tighter rect per opaque band of the
			// image's alpha channel instead of the whole bounding box
			// (see ContourExclusions) -- RowIntervals consumes either
			// form identically.
			exclusions = append(exclusions, ContourExclusions(meta, frames[frameIdx], anchorTop, bands)...)
		} else {
			exclusions = append(exclusions, ex)
		}
		floatCharPos[li] = [2]float64{ex.X, ex.Y + FontSize}
	}

	// intervals is the current row's set of available horizontal spans
	// -- exactly one, the frame's full content span, whenever no float
	// overlaps the row's band, so float-free documents lay out
	// identically to the single-x/rightEdge flow this generalizes. iv
	// is the interval currently being filled; text overflows interval
	// to interval before moving to the next row.
	var intervals [][2]float64
	iv := 0
	// curInd is ind, plus firstLineExtra whenever firstLineIndentPending
	// is still set -- read-only here (see startRow/advanceRow for where
	// the flag actually gets consumed) so a candidate row that turns
	// out unusable doesn't burn it.
	curInd := func() float64 {
		if firstLineIndentPending {
			return ind + firstLineExtra
		}
		return ind
	}
	rowIntervalsHere := func(baseline float64) [][2]float64 {
		top := RowBoxTop(baseline, rowHeight)
		return RowIntervals(frames[frameIdx].X+curInd(), frames[frameIdx].X+frames[frameIdx].W-indR,
			top, top+rowHeight, exclusions)
	}
	// startRow resets the interval state for a row at baseline; the
	// empty-interval fallback (a float swallowing the whole span at a
	// position advanceRow's own skip loop didn't choose -- a region
	// transition's forced placement, say) degrades to ignoring the
	// float rather than leaving the row with nowhere to put text.
	// Always used for a row that starts a fresh frame/column/page (the
	// only two call sites are the very first row and a column-region
	// transition's forced placement), so it discards pendingBlockGap
	// outright -- landing at a frame's own top is never owed extra
	// space above it.
	startRow := func(baseline float64) {
		intervals = rowIntervalsHere(baseline)
		if len(intervals) == 0 {
			intervals = [][2]float64{{frames[frameIdx].X + curInd(), frames[frameIdx].X + frames[frameIdx].W - indR}}
		}
		iv = 0
		x = intervals[0][0]
		firstLineIndentPending = false
		pendingBlockGap = 0
	}

	// advanceRow moves to the start of the next row, using the
	// (possibly just-updated) ind/rowHeight -- flowing onto the current
	// column's next linked frame, or (from its last frame) the next
	// column's first frame, or (from the last column) the next page's
	// first column, instead of stacking within the current frame
	// whenever a row wouldn't fit within that frame's own bottom. This
	// is pagination/columns/linked-frames' entire reason for existing:
	// without it, rows would keep stacking indefinitely down one
	// endless column. A band whose spans a float entirely swallows is
	// skipped, band by band, until either usable spans appear or the
	// frame's own bottom moves flow onward -- the loop always
	// terminates because y grows by rowHeight (never zero for a row
	// actually being placed) toward the frame bottom.
	advanceRow := func() {
		// Captured once per call (not read fresh each retry-loop
		// iteration below): only the first candidate row this call
		// considers is owed the gap, and only if that candidate is
		// actually used -- reset to 0 immediately so a later advanceRow
		// call for the same block's second/third wrapped row never
		// re-applies a gap that belongs to the block transition alone.
		gap := pendingBlockGap
		pendingBlockGap = 0
		for {
			nextY := y + rowHeight + gap
			gap = 0
			// footnoteReserved shrinks the *current page's* own bottom
			// bound for every frame on it alike (not just the frame/column
			// a footnote happened to be discovered in) -- a real footnote
			// area conventionally spans the page's full width below every
			// column, so once any footnote's own room has been reserved
			// anywhere on this page, every column's remaining rows on it
			// should stop earlier to leave room for it, not just the one
			// column that triggered the reservation.
			limit := frames[frameIdx].Y + frames[frameIdx].H - footnoteReserved[pageOf(slot)]
			if nextY > limit {
				if frameIdx+1 < len(frames) {
					frameIdx++
				} else {
					slot++
					frames = framesFor(pageOf(slot), colOf(slot))
					frameIdx = 0
				}
				// Landing at a fresh frame/column/page's own top is
				// never owed extra space above it, the same reasoning
				// startRow's own unconditional discard uses. The
				// baseline itself still needs FrameTopBaseline, not
				// frames[frameIdx].Y directly (task #159) -- rowHeight
				// here is already this row's own (the caller updates it
				// before calling advanceRow), so a tall row (an image)
				// lands with its own top flush against the fresh
				// frame's top instead of extending above it.
				nextY = FrameTopBaseline(frames[frameIdx].Y, rowHeight)
			}
			y = nextY
			if spans := rowIntervalsHere(y); len(spans) > 0 {
				intervals = spans
				break
			}
		}
		iv = 0
		x, line = intervals[0][0], line+1
		firstLineIndentPending = false
		openRow()
	}

	// advanceColumn is ColumnBreak's own forced jump (task #136):
	// unlike advanceRow, which only moves past the current frame once
	// a row genuinely doesn't fit, this unconditionally advances
	// straight to the next column -- skipping any remaining frames
	// still linked within the current column's own chain (Design
	// mode's stacked frames, task #37/#40's own phase 2), since "go to
	// the next column" means exactly that, not "keep filling this
	// column's own linked frames until they run out too." slot++
	// naturally wraps to the next page once the last column of the
	// current row is exhausted (pageOf/colOf's own division/modulo),
	// the sensible fallback in a single-column region. A fresh frame/
	// column/page's own top is never owed extra space above it, the
	// same reasoning startRow's own unconditional discard uses --
	// task #159's FrameTopBaseline keeps a tall row's own box flush
	// against that top rather than extending above it.
	advanceColumn := func() {
		slot++
		frames = framesFor(pageOf(slot), colOf(slot))
		frameIdx = 0
		y, line = FrameTopBaseline(frames[frameIdx].Y, rowHeight), line+1
		startRow(y)
		openRow()
	}
	startRow(y)
	openRow()

	if isFloatLine(0) {
		// A document that *starts* with a floating image: anchor it at
		// the very top of the first frame's content band.
		registerFloat(0, RowBoxTop(y, LineHeight))
	}

	if kindOf(0) == BlockTableCell {
		// A document that *starts* with a table (InsertTable's own
		// "convert an empty paragraph in place" branch does exactly
		// this for a brand new document's only block): block 0 must be
		// that table's very first cell (TableRow == TableCol == 0,
		// since it's the lowest index any block of the table could
		// have) -- the same row-start handling the '\n' branch below
		// gives every later row's own first cell.
		if start, rows, tblCols, ok := d.TableBoundsAt(0); ok && d.TableGeometryOK(start, rows, tblCols) {
			tableRowHeights = d.TableRowHeightsAt(ctx, start, rows, tblCols, frames[frameIdx].X, frames[frameIdx].W, lineMaxSizes)
			lastTableStart = start
			rowHeight = tableRowHeights[0]
			cellX, cellW := TableCellRect(d.Blocks[0], frames[frameIdx].X, frames[frameIdx].W)
			intervals = [][2]float64{{cellX, cellX + cellW}}
			x = cellX
			iv = 0
			tableRowY = y
			inTableCell = true
			cellLeft = cellX
			cellWidth = cellW
			maxSize := 0.0
			if 0 < len(lineMaxSizes) {
				maxSize = lineMaxSizes[0]
			}
			cellLineHeight = RowHeightForLine(d.StyleForBlock(0), maxSize)
			// The unconditional openRow() just above (before this block
			// even ran) captured rowLeft/rowWidth with inTableCell still
			// false -- see reopenTableCellRow's own doc comment.
			reopenTableCellRow()
		}
	}

	for i := 0; i < n; i++ {
		ch := d.RuneAt(i)
		if ch == '\n' {
			cx, cy := x, y
			closeRow()
			if p, ok := floatCharPos[logicalLine]; ok {
				// A float line's own '\n' sits at the image rect's
				// top-left, not wherever the surrounding flow happens to
				// be -- clicking the floating image places the cursor on
				// the image's line.
				cx, cy = p[0], p[1]
			}
			lay.Chars[i] = CharLayout{X: cx, Y: cy, Line: line, Page: pageOf(slot), Column: colOf(slot)}
			// Captured before logicalLine++ -- SpaceAfter belongs to the
			// block flow is *leaving*, not the one it's entering.
			outgoingSpaceAfter := d.StyleForBlock(logicalLine).SpaceAfter
			logicalLine++
			incoming := d.StyleForBlock(logicalLine)
			ind = IndentFor(kindOf(logicalLine), incoming, d.Blocks[logicalLine].Level)
			indR = incoming.IndentRight
			firstLineExtra = incoming.FirstLineIndent
			firstLineIndentPending = true
			// += , not =: a floating image's own line (below) commits no
			// row and so never consumes this, which would otherwise lose
			// outgoingSpaceAfter the moment a float sits directly between
			// two ordinary paragraphs.
			pendingBlockGap += outgoingSpaceAfter + incoming.SpaceBefore
			// The frame in effect *here* sizes an image line -- a region
			// transition or advanceRow below can still move the row into
			// a different-width frame, in which case the height is a
			// close approximation from the previous frame's width, not
			// re-derived; acceptable for a transition row, documented
			// rather than special-cased.
			rowHeight = rowHeightAtLine(logicalLine, frames[frameIdx].W-ind-indR)

			inTableCell = false
			if kindOf(logicalLine) == BlockTableCell {
				// A table cell needs none of the column-region-transition/
				// float logic below -- see BlockTableCell's own doc
				// comment (blocks.go). Its own word-wrap is handled by the
				// per-character overflow check further down (inTableCell)
				// and by cellNewline for an explicit soft break, not here.
				b := d.Blocks[logicalLine]
				start, rows, tblCols, ok := d.TableBoundsAt(logicalLine)
				if ok && d.TableGeometryOK(start, rows, tblCols) {
					if start != lastTableStart {
						tableRowHeights = d.TableRowHeightsAt(ctx, start, rows, tblCols, frames[frameIdx].X, frames[frameIdx].W, lineMaxSizes)
						lastTableStart = start
					}
					if b.TableMergeOwner != "" {
						// Covered by a merge elsewhere in this table (see
						// BlockMeta's own doc comment on TableMergeOwner) --
						// no independent content (MergeTableCells always
						// clears a covered cell to empty text), so no visual
						// row of its own: layout defers entirely to the
						// owner cell, which claims this cell's own grid
						// position via TableCellRect's span-aware width and
						// TableRowHeightsAt's row-span height redistribution.
						// The row's own first cell still reserves the row's
						// shared outer-flow height either way, though --
						// every row a row-spanning owner covers still
						// consumes real page space, even though only the
						// owner is actually drawn.
						if b.TableCol == 0 {
							rowHeight = tableRowHeights[b.TableRow]
							advanceRow()
							tableRowY = y
						}
						lay.Chars[i] = CharLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
						firstLineIndentPending = false
						continue
					}
					if b.TableCol == 0 {
						// The row's own first cell reserves the row's
						// shared height in the outer flow -- the same
						// frame-overflow/pagination check every other
						// block transition gets, just sized from the whole
						// row's own tallest *wrapped* cell (TableRowHeightsAt's
						// own wrap pre-pass) rather than this one cell alone.
						rowHeight = tableRowHeights[b.TableRow]
						advanceRow()
						tableRowY = y
					} else {
						// A later cell in the same row: no additional
						// vertical space to reserve, just a fresh visual
						// row (so HitTest's own Y-then-X tie-break --
						// layout.go's own doc comment -- can tell
						// this cell apart from its row-mates sharing the
						// same Y) at the row's already-reserved Y.
						line++
						y = tableRowY
						openRow()
					}
					cellX, cellW := TableCellRect(b, frames[frameIdx].X, frames[frameIdx].W)
					intervals = [][2]float64{{cellX, cellX + cellW}}
					x = cellX
					iv = 0
					inTableCell = true
					cellLeft = cellX
					cellWidth = cellW
					maxSize := 0.0
					if logicalLine < len(lineMaxSizes) {
						maxSize = lineMaxSizes[logicalLine]
					}
					cellLineHeight = RowHeightForLine(d.StyleForBlock(logicalLine), maxSize)
					// The advanceRow()/openRow() call just above (whichever
					// branch ran) captured rowLeft/rowWidth before this
					// cell's own geometry was known -- see
					// reopenTableCellRow's own doc comment.
					reopenTableCellRow()
					firstLineIndentPending = false
					continue
				}
			}

			newCols, newGap, newWidths := colsAt(logicalLine), gapAt(logicalLine), widthsAt(logicalLine)
			if newCols != cols || newGap != gap || !ColumnWidthsEqual(newWidths, widths) {
				// The upcoming block's own column count, gap, or width
				// ratios differs from the region we've been flowing
				// through -- reflowing to a different column grid needs a
				// fresh row, which normally advanceRow already gives every
				// block transition. But if the current column isn't
				// column 0, column 0's own X-band on this page is already
				// packed solid all the way to the page's bottom (that's
				// the only way flow ever reaches a later column), so
				// there's no safe room left on this page for the new
				// grid's own column 0 without overlapping it -- the new
				// region has to start on a fresh page instead. If we're
				// still within column 0's own band, though, it's safe to
				// keep going right where that band's content left off,
				// same page: the two regions occupy the same X range in
				// sequence, never at once.
				page, col := pageOf(slot), colOf(slot)
				cols, gap, widths = newCols, newGap, newWidths
				if col != 0 {
					page++
					slot = page * cols
					// The new region owns this fresh page from its very
					// top -- nothing above it to protect, so no page needs
					// framesFor's region-top clip.
					regionStartPage = -1
					frames = framesFor(page, 0)
					frameIdx = 0
					// Another "fresh page top" landing (task #159) --
					// rowHeight was already recomputed for logicalLine
					// just above, so FrameTopBaseline keeps a tall row
					// (an image starting a new column-count region)
					// flush against this page's own top instead of
					// extending above it.
					y, line = FrameTopBaseline(frames[0].Y, rowHeight), line+1
					startRow(y)
					openRow()
					continue
				}
				slot = page * cols
				// The new region starts partway down this page: its first
				// row will land at y+rowHeight (advanceRow below), and
				// every column of the new grid -- crucially the later ones,
				// whose default frames span the whole page -- must start
				// there rather than at the page's own top, where the
				// previous region's rows already are.
				regionStartPage, regionTop = page, y+rowHeight
				frames = framesFor(page, 0)
				frameIdx = 0
				// y intentionally left as-is: still within column 0's own
				// frame chain, continuing right where its content left
				// off (see this branch's own reasoning above) -- only X/
				// width may actually change (a default-geometry column's
				// width depends on how many columns share the page; an
				// explicit Design-mode override's shape doesn't depend on
				// cols at all).
				startRow(y)
			}

			if isFloatLine(logicalLine) {
				// A floating image contributes no row of its own: anchor
				// its exclusion rect right below the current row's box
				// and continue without advancing -- the next line's own
				// handling advances the flow as if the float's line
				// weren't in it at all, and its rows then wrap around
				// the exclusion just registered.
				registerFloat(logicalLine, y+(LineHeight-FontSize))
				continue
			}

			advanceRow()
			continue
		}
		if ch == SoftLineBreak {
			// A soft break (Shift+Enter) forces a new visual row without
			// starting a new logical line/block -- unlike '\n' above,
			// logicalLine/ind/rowHeight stay put, since it's still the
			// same BlockMeta. Inside a table cell this must stay within
			// that cell (cellNewline), never advanceRow's outer-flow
			// pagination -- see cellNewline's own doc comment.
			lay.Chars[i] = CharLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
			closeRow()
			if inTableCell {
				cellNewline()
			} else {
				advanceRow()
			}
			continue
		}
		if ch == ColumnBreak {
			// A column break (Ctrl/Cmd+Shift+Enter, task #136) forces an
			// unconditional jump to the next column -- unlike
			// SoftLineBreak just above, which only wraps within whatever
			// room is left in the current one. Same "no new logical
			// line/block" footing as SoftLineBreak otherwise.
			lay.Chars[i] = CharLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
			closeRow()
			advanceColumn()
			continue
		}
		if i == nextForcedBreak {
			// A hyphenation decision below already committed to
			// breaking exactly here, reserving room for the "-" glyph
			// this records -- honored even if ch alone would still fit
			// the row, since that's the whole point of choosing a
			// linguistically valid point ahead of wherever pixels
			// alone would otherwise cut the word. Same inTableCell
			// distinction as SoftLineBreak above.
			lay.Hyphens = append(lay.Hyphens, HyphenMark{X: x, Y: y})
			closeRow()
			if inTableCell {
				cellNewline()
			} else {
				advanceRow()
			}
			nextForcedBreak = -1
		}
		if nextForcedBreak < 0 && d.FmtAt(i).Hyphenatable && IsHyphenWordChar(ch) &&
			(i == 0 || !IsHyphenWordChar(d.RuneAt(i-1))) {
			// Starting a brand-new word: look ahead to its own end
			// (never crosses '\n'/SoftLineBreak, both handled by their
			// own branches above and neither a word char) and, only if
			// it's long enough to possibly have a valid Leftmin/
			// Rightmin=2 break point at all, measure it whole against
			// this row's remaining width -- exactly once per word, not
			// once per character, and never for a word that fits fine
			// as-is.
			wordEnd := i + 1
			for wordEnd < n && IsHyphenWordChar(d.RuneAt(wordEnd)) {
				wordEnd++
			}
			if wordEnd-i >= 5 {
				ctx.SetFont(FontFor(kindOf(logicalLine), d.EffectiveStyle(logicalLine, i), d.FmtAt(i)))
				word := d.TextRange(i, wordEnd)
				runeWidths := make([]float64, 0, wordEnd-i)
				fullWidth := 0.0
				for _, r := range word {
					rw := ctx.MeasureTextWidth(string(r))
					runeWidths = append(runeWidths, rw)
					fullWidth += rw
				}
				if x+fullWidth > intervals[iv][1] && x > intervals[iv][0] {
					hyphenWidth := ctx.MeasureTextWidth("-")
					positions := HyphenatePositions(word)
					if offset, ok := HyphenationBreak(runeWidths, positions, intervals[iv][1]-x, hyphenWidth); ok {
						nextForcedBreak = i + offset
					}
				}
			}
		}
		ctx.SetFont(FontFor(kindOf(logicalLine), d.EffectiveStyle(logicalLine, i), d.FmtAt(i)))
		// A FootnoteMark measures/draws as its own ordinal number, not
		// the (otherwise typically tofu-glyph) private-use rune itself
		// -- see footnote.go's own package doc comment. The character's
		// own CharFormat.Superscript (set once by AddFootnote) already
		// gets FontFor's existing 0.65x shrink for free, so this needs
		// no font logic of its own beyond substituting what string gets
		// measured.
		measureText := string(ch)
		if ch == FootnoteMark {
			if num, ok := footnoteNumbers[d.FmtAt(i).FootnoteID]; ok {
				measureText = strconv.Itoa(num)
			}
		}
		w := ctx.MeasureTextWidth(measureText)
		if ch == FootnoteMark {
			// Reserve this footnote's own wrapped note-text height against
			// whichever page it just landed on -- exactly once (this
			// character occurs exactly once per footnote), measured
			// against the current frame's own width (the page's full
			// content width in the common single-column case this
			// reservation mechanism is scoped to -- see footnoteReserved's
			// own doc comment above). Leaves ctx's own font in
			// FootnoteBodyFont's state, harmless: every subsequent
			// character sets its own font fresh before measuring.
			if text, ok := d.FootnoteText(d.FmtAt(i).FootnoteID); ok {
				ctx.SetFont(FootnoteBodyFont())
				lines := WrapPlainText(ctx, text, frames[frameIdx].W)
				footnoteReserved[pageOf(slot)] += float64(len(lines)) * FootnoteLineHeight
			}
		}
		if x+w > intervals[iv][1] && x > intervals[iv][0] {
			// Overflowing the current span: move to the row's next span
			// (the other side of a float, say) before giving up on the
			// row entirely -- the single-char-wider-than-the-span guard
			// (x still at the span's start) places it anyway, exactly as
			// the pre-interval flow did against its one right edge. A
			// table cell only ever has the one span (its own column
			// width, never split by a float -- floats are BlockImage-only
			// and can't appear inside a cell's own logical line), so this
			// is always cellNewline for it, checked first.
			if inTableCell {
				closeRow()
				cellNewline()
			} else if iv+1 < len(intervals) {
				iv++
				x = intervals[iv][0]
			} else {
				closeRow()
				advanceRow()
			}
		}
		lay.Chars[i] = CharLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
		x += w
	}
	lay.Chars[n] = CharLayout{X: x, Y: y, Line: line, Page: pageOf(slot), Column: colOf(slot)}
	closeRow()
	lay.Lines = line + 1
	lay.Pages = pageOf(slot) + 1
	alignmentByLine := make([]string, len(d.Blocks))
	for li := range d.Blocks {
		alignmentByLine[li] = NormalizeAlignment(d.StyleForBlock(li).Alignment)
	}
	ApplyRowAlignment(lay.Chars, []rune(d.String()), rowLogicalLine, alignmentByLine, rowLeft, rowContentRight, rowWidth)
	return lay
}
