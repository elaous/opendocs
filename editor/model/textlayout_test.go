package model

import "testing"

// fixedWidthMeasurer is a fake TextMeasurer for testing
// LayoutDocument without a real canvas: every character measures
// charWidth wide regardless of font -- SetFont is a no-op, just
// recorded so a test can confirm LayoutDocument actually calls it
// (the real font metrics come from there in a genuine backend, but
// this fake doesn't need to vary width by font to prove the layout
// algorithm itself is portable and correct).
type fixedWidthMeasurer struct {
	charWidth float64
	fontCalls int
	lastFont  string
}

func (m *fixedWidthMeasurer) SetFont(font string) {
	m.fontCalls++
	m.lastFont = font
}

func (m *fixedWidthMeasurer) MeasureTextWidth(text string) float64 {
	return float64(len([]rune(text))) * m.charWidth
}

// TestLayoutDocumentPlacesFirstCharacterAtTheContentOrigin proves
// LayoutDocument -- moved here from editor/layout.go in task #107's
// Phase 16 specifically so it's callable without a real wasm Canvas2D
// -- genuinely runs against a portable TextMeasurer, not just that it
// compiles: a fresh document's very first character lands at the
// page's own top-left content origin (EffectiveMarginLeft/Top), on
// page 0.
func TestLayoutDocumentPlacesFirstCharacterAtTheContentOrigin(t *testing.T) {
	d := NewDocumentWithReplica("layout-test")
	d.Insert("Hi")

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	if m.fontCalls == 0 {
		t.Fatal("LayoutDocument never called SetFont -- it should measure every character's real font")
	}
	if len(lay.Chars) != d.Len()+1 {
		t.Fatalf("len(lay.Chars) = %d, want %d (one per character plus the trailing caret position)", len(lay.Chars), d.Len()+1)
	}

	first := lay.Chars[0]
	wantX, wantY := d.EffectiveMarginLeft(), d.EffectiveMarginTop()
	if first.Page != 0 {
		t.Fatalf("first character's Page = %d, want 0", first.Page)
	}
	if first.X != wantX {
		t.Fatalf("first character's X = %v, want the page's own left margin %v", first.X, wantX)
	}
	// The document's very first row is an ordinary text row (rh <=
	// LineHeight), the case FrameTopBaseline returns frameY unchanged
	// for (task #159) -- so the baseline itself, not just its row box,
	// should land exactly on the page's own top margin.
	if first.Y != wantY {
		t.Fatalf("first character's Y (baseline) = %v, want the page's own top margin %v", first.Y, wantY)
	}

	second := lay.Chars[1]
	if second.X <= first.X {
		t.Fatalf("second character's X = %v, want strictly greater than the first's %v (fixedWidthMeasurer reports non-zero width)", second.X, first.X)
	}
}

// TestLayoutDocumentWrapsOntoANewRowWhenTextOverflowsTheColumn proves
// the real word-wrap logic runs against a portable TextMeasurer: text
// wide enough to overflow the page's own content width lands on more
// than one visual Line.
func TestLayoutDocumentWrapsOntoANewRowWhenTextOverflowsTheColumn(t *testing.T) {
	d := NewDocumentWithReplica("layout-wrap-test")
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()

	// A single unbroken run of "word " repeated enough times to exceed
	// contentWidth at 10px/char (fixedWidthMeasurer below) -- wide
	// enough to force at least one wrap regardless of the page's own
	// real dimensions.
	charsToOverflow := int(contentWidth/10) + 20
	text := ""
	for len(text) < charsToOverflow {
		text += "word "
	}
	d.Insert(text)

	lay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, d)
	if lay.Lines < 2 {
		t.Fatalf("Lines = %d, want at least 2 (the inserted text should have wrapped onto a new row)", lay.Lines)
	}
}

// TestLayoutDocumentSecondColumnRespectsPageTopMargin covers task
// #213's own reported repro ("two-column layout ignores the top
// margin where text starts in the second column"): a document that's
// two columns from its very first block, with enough text to overflow
// column 0 into column 1 across several pages. Investigated and not
// reproducible as a code defect: framesFor's own regionStartPage clip
// (frames.go's ClampFrameChainTop) only ever engages for a column-
// count *transition* that starts partway down a page -- a document
// that's two columns from block 0 never triggers one at all (colsAt(0)
// already matches, so the '\n' branch's own newCols != cols check never
// fires), so both columns' own defaultFrame.Y already bakes in
// PageTop(page)+EffectiveMarginTop() identically, on every page. This
// test pins that down as a real regression guard, not just a one-off
// investigation note (see docs/ROADMAP.md's own task #213 entry for the
// separate, same-page-transition scenario that looks superficially
// similar but is correct InDesign-style behavior, not a bug).
func TestLayoutDocumentSecondColumnRespectsPageTopMargin(t *testing.T) {
	d := NewDocumentWithReplica("layout-column-margin-test")
	d.Insert("x")
	d.Cursor, d.Anchor = 0, 0
	d.SetColumnCount(2)
	d.Cursor, d.Anchor = 0, 0
	text := ""
	for i := 0; i < 20000; i++ {
		text += "w"
	}
	d.Insert(text)

	lay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, d)
	if lay.Pages < 2 {
		t.Fatalf("Pages = %d, want at least 2 (need to check more than just page 0)", lay.Pages)
	}

	firstYByPageCol := map[[2]int]float64{}
	for _, c := range lay.Chars {
		key := [2]int{c.Page, c.Column}
		if _, ok := firstYByPageCol[key]; !ok {
			firstYByPageCol[key] = c.Y
		}
	}
	for page := 0; page < lay.Pages; page++ {
		want := d.PageTop(page) + d.EffectiveMarginTop()
		for col := 0; col < 2; col++ {
			y, ok := firstYByPageCol[[2]int{page, col}]
			if !ok {
				continue // this page's second column never got reached
			}
			if y != want {
				t.Errorf("page %d column %d's first row Y = %v, want %v (the page's own top margin, same as column 0)", page, col, y, want)
			}
		}
	}
}

// TestLayoutDocumentAppliesColumnCountToASelectionForEveryCount covers
// task #214's own reported repro ("applying a column-count of 3 or 4
// to a selection doesn't affect it"): document_test.go's own
// TestSetColumnCountWithSelectionIsBounded already proves
// SetColumnCount(3) writes the right BlockMeta.ColumnCount markers for
// a bounded selection, but never drives the result through
// LayoutDocument itself -- this does, for n = 2, 3, and 4 alike (2 is
// the case every existing e2e/verify_columns.ts check already
// exercises and is known to work; 3 and 4 are what the report singles
// out as broken). Investigated and not reproducible as a code defect:
// SetColumnCount, ColumnCountsByLine, and LayoutDocument's own column-
// region-transition handling never special-case the column count
// value itself, only whether it changed -- this test confirms text
// selected into a bounded region actually reaches every one of
// columns 0..n-1 for all three counts, with no differential treatment
// found between the reportedly-working case (2) and the reportedly-
// broken ones (3, 4). Left open in docs/ROADMAP.md's own task #214
// entry pending a fresh, more specific repro (e.g. an actual
// #doc-state dump confirming whether the BlockMeta marker itself gets
// written, versus the change simply being hard to see against a short
// selection with too little text to visibly wrap across 3-4 columns).
func TestLayoutDocumentAppliesColumnCountToASelectionForEveryCount(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		d := NewDocumentWithReplica("column-count-selection-test")
		d.Insert("intro\n")
		introEnd := d.Len()
		text := ""
		for i := 0; i < 3000; i++ {
			text += "w"
		}
		d.Insert(text)

		d.Anchor, d.Cursor = introEnd, d.Len()
		d.SetColumnCount(n)

		if got := d.Blocks[1].ColumnCount; got != n {
			t.Fatalf("n=%d: Blocks[1].ColumnCount = %d, want %d (the selected block)", n, got, n)
		}

		lay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, d)
		maxCol := 0
		for _, c := range lay.Chars[introEnd:] {
			if c.Column > maxCol {
				maxCol = c.Column
			}
		}
		if maxCol != n-1 {
			t.Errorf("n=%d: text never reached column %d (max column seen was %d) -- the selected block's column count wasn't applied", n, n-1, maxCol)
		}
	}
}

// TestLineStartLineEndFindTheWrappedLineBoundary proves LineStart/
// LineEnd (task #107's own Phase 21, promoted from what used to be
// main.gox's own unexported lineStart/lineEnd so native's
// interact.go could reuse them for Home/End) against a real
// word-wrapped layout, not a single-line document -- the whole reason
// these two functions exist at all is to find a *visual* line's own
// boundary, which only a wrapped document actually exercises. Derives
// the expected start/end independently by scanning lay.Chars for the
// first/last character sharing the target's own Line, rather than
// hardcoding indices that would silently drift if the wrap-width
// arithmetic here ever changed.
func TestLineStartLineEndFindTheWrappedLineBoundary(t *testing.T) {
	d := NewDocumentWithReplica("linestart-lineend-test")
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()
	charsToOverflow := int(contentWidth/10) + 20
	text := ""
	for len(text) < charsToOverflow {
		text += "word "
	}
	d.Insert(text)

	lay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, d)
	if lay.Lines < 2 {
		t.Fatalf("Lines = %d, want at least 2 (need a real wrap to test a *visual* line boundary)", lay.Lines)
	}

	// The first character on the second visual line, and some
	// character strictly after it on that same line -- both must
	// resolve to the identical start/end.
	lineStart, target := -1, -1
	targetLine := lay.Chars[0].Line
	for i, cl := range lay.Chars {
		if cl.Line != lay.Chars[0].Line {
			targetLine = cl.Line
			lineStart = i
			break
		}
	}
	if lineStart == -1 {
		t.Fatal("never found a character on a second Line -- lay.Lines said there should be one")
	}
	wantEnd := lineStart
	for i := lineStart; i < len(lay.Chars) && lay.Chars[i].Line == targetLine; i++ {
		wantEnd = i
		target = i
	}
	if target == lineStart {
		t.Fatal("the target line has only one character -- need at least two to distinguish LineStart from a middle index")
	}

	if got := LineStart(lay, target); got != lineStart {
		t.Fatalf("LineStart(lay, %d) = %d, want %d (the first character on Line %d)", target, got, lineStart, targetLine)
	}
	if got := LineEnd(lay, target); got != wantEnd {
		t.Fatalf("LineEnd(lay, %d) = %d, want %d (the last character on Line %d)", target, got, wantEnd, targetLine)
	}
	// LineStart/LineEnd called *at* the boundary itself should be
	// idempotent -- the start of the line is already its own start.
	if got := LineStart(lay, lineStart); got != lineStart {
		t.Fatalf("LineStart(lay, %d) (already at the line's own start) = %d, want %d", lineStart, got, lineStart)
	}
	if got := LineEnd(lay, wantEnd); got != wantEnd {
		t.Fatalf("LineEnd(lay, %d) (already at the line's own end) = %d, want %d", wantEnd, got, wantEnd)
	}
}

// TestLayoutDocumentReservesRoomForAFootnoteAndPushesLaterRowsOnward
// is task #84's own footnote-layout regression guard: the real
// layout-engine surgery pageelements.go's own doc comment flagged as
// the reason footnotes were deferred in the first place. Builds two
// otherwise-identical documents -- one long single paragraph, wrapped
// across several pages under a fixed-width measurer -- differing only
// in whether a footnote with a long note (guaranteed several wrapped
// lines) was added near the very start. If footnoteReserved's own
// per-page shrink (textlayout.go's advanceRow) actually works, the
// footnoted document needs strictly more pages: some row that fit on
// an early page in the baseline no longer fits once that page's own
// bottom bound shrank to leave room for the footnote's own note text.
func TestLayoutDocumentReservesRoomForAFootnoteAndPushesLaterRowsOnward(t *testing.T) {
	longParagraph := func() string {
		text := ""
		for i := 0; i < 4000; i++ {
			text += "word "
		}
		return text
	}

	baseline := NewDocumentWithReplica("footnote-layout-baseline")
	baseline.Insert(longParagraph())
	baseLay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, baseline)
	if baseLay.Pages < 2 {
		t.Fatalf("baseline Pages = %d, want at least 2 (need real page breaks to observe a shift)", baseLay.Pages)
	}

	withFootnote := NewDocumentWithReplica("footnote-layout-with-footnote")
	withFootnote.Insert(longParagraph())
	withFootnote.ResetCursorTo(0)
	// Deliberately huge (~1000 words, well over 100 wrapped lines) --
	// large enough that the reserved height on page 0 alone exceeds a
	// full page's own content height, so the resulting page-count
	// increase can't be absorbed by whatever slack the baseline
	// document's own last page happens to have.
	longNote := ""
	for i := 0; i < 1000; i++ {
		longNote += "note "
	}
	withFootnote.AddFootnote(longNote)
	footLay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, withFootnote)

	if footLay.Pages <= baseLay.Pages {
		t.Fatalf("Pages with a footnote = %d, want strictly more than the baseline's %d (the footnote's own reserved height should have pushed at least one row onto a later page)", footLay.Pages, baseLay.Pages)
	}
}

// TestTableCellWrapLineCountWrapsAtCellWidth pins down
// TableCellWrapLineCount's own character-by-character overflow rule
// (matching LayoutDocument's default, non-hyphenated paragraph wrap --
// see that function's own doc comment) against a fixedWidthMeasurer,
// where the exact wrap point is fully predictable: 10 digits at 10px
// each against a 55px cell wrap after the 5th (50 <= 55, the 6th would
// be 60 > 55), landing on exactly 2 lines.
func TestTableCellWrapLineCountWrapsAtCellWidth(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	setCellText(t, d, 0, 0, "1234567890")

	m := &fixedWidthMeasurer{charWidth: 10}
	if got := d.TableCellWrapLineCount(m, 0, 55); got != 2 {
		t.Fatalf("TableCellWrapLineCount = %d, want 2", got)
	}
}

// TestTableCellWrapLineCountFitsOnOneLine mirrors the wrapping case
// above with a cell wide enough that the same text never overflows.
func TestTableCellWrapLineCountFitsOnOneLine(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	setCellText(t, d, 0, 0, "1234567890")

	m := &fixedWidthMeasurer{charWidth: 10}
	if got := d.TableCellWrapLineCount(m, 0, 1000); got != 1 {
		t.Fatalf("TableCellWrapLineCount = %d, want 1 (cell is wide enough that nothing should wrap)", got)
	}
}

// TestTableCellWrapLineCountEmptyCellIsOneLine: a table row is never
// zero-height, even for a cell with no text at all.
func TestTableCellWrapLineCountEmptyCellIsOneLine(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)

	m := &fixedWidthMeasurer{charWidth: 10}
	if got := d.TableCellWrapLineCount(m, 0, 1000); got != 1 {
		t.Fatalf("TableCellWrapLineCount = %d, want 1 for an empty cell", got)
	}
}

// TestTableCellWrapLineCountCountsExplicitSoftBreak proves a manual
// soft break (Shift+Enter, NewlineSmart's own doc comment on why
// that's what Enter inside a cell inserts) forces an extra line the
// same way it does in an ordinary paragraph, even when the cell is far
// wider than anything that would wrap on its own.
func TestTableCellWrapLineCountCountsExplicitSoftBreak(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	setCellText(t, d, 0, 0, "ab")
	d.Cursor, d.Anchor = 1, 1
	d.NewlineSmart()

	m := &fixedWidthMeasurer{charWidth: 10}
	if got := d.TableCellWrapLineCount(m, 0, 1000); got != 2 {
		t.Fatalf("TableCellWrapLineCount = %d, want 2 (one explicit soft break)", got)
	}
}

// TestTableRowHeightsAtUsesTallestWrappedCellInRow proves
// TableRowHeightsAt's own wrap pre-pass (task: table cell word-wrap)
// sizes a row from whichever cell needs the most *wrapped* lines, not
// just whichever cell has the biggest font -- cell (0,0) wraps to 2
// lines at this table's own 55px-wide columns, cell (0,1) fits on 1,
// so the row's height must be exactly 2 plain text lines tall.
func TestTableRowHeightsAtUsesTallestWrappedCellInRow(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2) // equalColWidths(2): each column is half the frame
	setCellText(t, d, 0, 0, "1234567890")
	setCellText(t, d, 0, 1, "x")

	m := &fixedWidthMeasurer{charWidth: 10}
	lineMaxSizes := d.MaxFontSizeByLine()
	// frameW=110 makes each of the 2 equal columns 55px wide, the exact
	// width TestTableCellWrapLineCountWrapsAtCellWidth already pins to a
	// 2-line wrap for "1234567890".
	heights := d.TableRowHeightsAt(m, 0, 1, 2, 0, 110, lineMaxSizes)
	if len(heights) != 1 {
		t.Fatalf("len(heights) = %d, want 1", len(heights))
	}
	want := RowHeightForLine(NormalStyle(), 0) * 2
	if heights[0] != want {
		t.Fatalf("heights[0] = %v, want %v (2x a plain text line, from cell (0,0)'s own 2-line wrap)", heights[0], want)
	}
}

// TestLayoutDocumentWrapsTextWithinTableCell is the full-stack
// integration proof: a single-cell, single-column table whose own text
// overflows its cell's width lays that text onto more than one visual
// row, and the block *after* the table (InsertTable's own trailing
// paragraph) lands far enough below the table's first row to prove the
// row's reserved height actually grew to fit the wrap, rather than the
// pre-fix behavior of a fixed one-line-tall row regardless of content.
func TestLayoutDocumentWrapsTextWithinTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	// Long enough to overflow a single-column table's own cell width
	// (a large fraction of the whole page's content width) many times
	// over at 10px/char, regardless of the page's real dimensions.
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()
	charsToOverflow := int(contentWidth/10) + 50
	text := ""
	for len(text) < charsToOverflow {
		text += "cell "
	}
	setCellText(t, d, 0, 0, text)

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	cellLines := d.LogicalLines()
	cellRange := cellLines[0]
	firstY := lay.Chars[cellRange.Start].Y
	sawWrap := false
	for i := cellRange.Start; i < cellRange.End; i++ {
		if lay.Chars[i].Y != firstY {
			sawWrap = true
			break
		}
	}
	if !sawWrap {
		t.Fatal("every character in the overflowing cell shares the same Y -- it never wrapped within the cell")
	}

	// Block 1 is InsertTable's own trailing paragraph, right after the
	// table's one cell -- its own first character's Y must be well past
	// a single ordinary text row below the cell's first line, proving
	// the row's reserved height (TableRowHeightsAt) grew to fit the
	// wrap rather than staying pinned to one line.
	trailingStart := cellLines[1].Start
	trailingY := lay.Chars[trailingStart].Y
	if trailingY < firstY+2*LineHeight {
		t.Fatalf("trailing paragraph's Y = %v, want at least %v (firstY + 2*LineHeight) -- the row after a wrapped cell must reserve room for every wrapped line, not just one", trailingY, firstY+2*LineHeight)
	}
}

// TestLayoutDocumentRightAlignsTableCellWithinItsOwnColumn proves
// ApplyRowAlignment resolves a table cell's own alignment against that
// cell's own column width, not the whole table frame -- before this,
// openRow's own rowWidth (frame right edge minus the cell's own left
// edge) spanned every column after this one too, so a right-aligned
// cell's short content shifted out past its own column into (or past)
// its row-mates. Right alignment (not center) makes the gap
// unambiguous: shifting by the *whole* wrong-and-too-wide extra, not
// just half of it, so even a modest table frame overshoots cell (0,0)'s
// own right edge by a wide margin under the old formula, not just a
// few pixels a narrower test could accidentally still pass by luck.
func TestLayoutDocumentRightAlignsTableCellWithinItsOwnColumn(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 0, "x")
	d.Blocks[0].Alignment = AlignRight

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	frameX := d.EffectiveMarginLeft()
	frameW := d.ColumnContentWidth(1, DefaultColumnGap)
	cellLeft, cellWidth := TableCellRect(d.Blocks[0], frameX, frameW)

	got := lay.Chars[0].X
	if got <= cellLeft || got >= cellLeft+cellWidth {
		t.Fatalf("right-aligned cell (0,0)'s own character landed at X=%v, want strictly within its own column [%v, %v) -- it shifted out past its own cell", got, cellLeft, cellLeft+cellWidth)
	}
}

// TestTableCellRectClaimsEveryColumnASpanCovers proves a merge owner's
// own rect widens to the sum of every column its TableColSpan covers,
// not just its own single starting column.
func TestTableCellRectClaimsEveryColumnASpanCovers(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 3) // 3 equal columns
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 0, 1) // merge columns 0 and 1

	frameX, frameW := 0.0, 300.0
	_, singleW := TableCellRect(BlockMeta{TableCol: 0, TableCols: 3}, frameX, frameW)
	x, w := TableCellRect(d.Blocks[start], frameX, frameW)

	if got, want := x, 0.0; got != want {
		t.Fatalf("owner's own X = %v, want %v", got, want)
	}
	if got, want := w, singleW*2; got != want {
		t.Fatalf("owner's own width = %v, want %v (2x an ordinary single column's own width %v)", got, want, singleW)
	}
}

// TestTableRowHeightsAtSkipsCoveredCells proves a covered cell (part of
// a merge, not its own owner) never forces a row taller on its own
// account -- its own text is always empty by construction
// (MergeTableCells), but even if it somehow weren't, coverage alone
// must exclude it.
func TestTableRowHeightsAtSkipsCoveredCells(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 0, 1)
	// Directly inject long text into the now-covered cell (0,1) --
	// something no real command would ever do (MergeTableCells always
	// clears a covered cell to empty text), specifically so this test
	// actually discriminates: if TableRowHeightsAt's own skip weren't
	// applied, this cell's own 25 characters would wrap several times
	// over at a 55px column and force heights[0] well past one plain
	// line, proving the skip is driven by TableMergeOwner alone, not
	// merely by "a covered cell happens to always be empty in practice."
	covered := d.LogicalLines()[start+1]
	d.ReplaceRange(covered.Start, covered.End, "1234567890123456789012345")

	m := &fixedWidthMeasurer{charWidth: 10}
	lineMaxSizes := d.MaxFontSizeByLine()
	heights := d.TableRowHeightsAt(m, start, 1, 2, 0, 110, lineMaxSizes)

	want := RowHeightForLine(NormalStyle(), 0)
	if heights[0] != want {
		t.Fatalf("heights[0] = %v, want %v (one plain line -- the covered cell's own stray text must still be ignored)", heights[0], want)
	}
}

// TestTableRowHeightsAtDistributesRowSpanShortfallToLastRow proves a
// row-spanning owner's own tall content grows the *last* row it spans
// (not the row it starts at) when the rows it spans don't already sum
// to enough height on their own.
func TestTableRowHeightsAtDistributesRowSpanShortfallToLastRow(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 1, 0)                        // merge (0,0) and (1,0): a 2-row-tall owner in column 0
	setCellText(t, d, 0, 0, "1234567890123456789012345") // 25 chars, wraps at a narrow width

	m := &fixedWidthMeasurer{charWidth: 10}
	lineMaxSizes := d.MaxFontSizeByLine()
	// frameW=110 -> 2 equal 55px columns, matching
	// TestTableCellWrapLineCountWrapsAtCellWidth's own math (5 chars per
	// line at 10px/char against a 55px cell): 25 chars wraps to 5 lines.
	heights := d.TableRowHeightsAt(m, start, 2, 2, 0, 110, lineMaxSizes)

	oneLine := RowHeightForLine(NormalStyle(), 0)
	if got, want := heights[0], oneLine; got != want {
		t.Fatalf("heights[0] = %v, want %v (the spanning owner must not force the row it *starts* at any taller)", got, want)
	}
	wantTotal := oneLine * 5 // 5 wrapped lines
	if got, want := heights[0]+heights[1], wantTotal; got != want {
		t.Fatalf("heights[0]+heights[1] = %v, want %v (the shortfall must land on the last spanned row)", got, want)
	}
}

// TestLayoutDocumentColumnMergedCellUsesTheFullMergedWidth is the
// full-stack proof for TableCellRect's own column-span math: text in a
// 2-column-wide merged owner must wrap at the *merged* width, not the
// width either original column alone would have given it.
func TestLayoutDocumentColumnMergedCellUsesTheFullMergedWidth(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 0, 1)

	// Derived from the page's own real content width, not a hardcoded
	// pixel guess (a fixed short string can pass even pre-fix if the
	// page's own default column happens to already be wide enough --
	// exactly what a first draft of this test did): just over one
	// ordinary (unmerged) column's own character capacity, comfortably
	// under the merged, double-wide cell's own capacity -- so this text
	// wraps under the old single-column width but must not under the
	// new merged one.
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()
	singleColWidth := contentWidth / 2
	charCount := int(singleColWidth/10) + 5
	text := ""
	for i := 0; i < charCount; i++ {
		text += "1"
	}
	setCellText(t, d, 0, 0, text)

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	firstY := lay.Chars[0].Y
	cellLines := d.LogicalLines()
	for i := cellLines[0].Start; i < cellLines[0].End; i++ {
		if lay.Chars[i].Y != firstY {
			t.Fatalf("character %d landed on a different Y (%v, want %v) -- the merged cell wrapped even though its own merged width should have fit everything on one line", i, lay.Chars[i].Y, firstY)
		}
	}
}

// TestLayoutDocumentRowMergedCellReservesCombinedHeightWithNoExtraLine
// is the full-stack proof for TableRowHeightsAt's own row-span
// redistribution and the main loop's own covered-cell skip: a
// 2-row-tall merged owner needing several wrapped lines pushes the
// trailing paragraph after the table down by the *combined* height of
// both rows it spans, and the covered cell it leaves behind in the
// same column contributes no extra visual Line of its own (Lines
// tracks only the owner's own wrapped rows plus the row-mate's single
// row, not a phantom row for the cell it covers).
func TestLayoutDocumentRowMergedCellReservesCombinedHeightWithNoExtraLine(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 1, 0) // column 0, both rows

	// Long enough to overflow a 2-column table's own cell width (a
	// fraction of the whole page's content width) several times over at
	// 10px/char, regardless of the page's real dimensions -- the same
	// "derive from real geometry, don't hardcode pixels" approach
	// TestLayoutDocumentWrapsTextWithinTableCell already takes.
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()
	charsToOverflow := int(contentWidth/2/10) + 50
	text := ""
	for len(text) < charsToOverflow {
		text += "cell "
	}
	setCellText(t, d, 0, 0, text)

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	lines := d.LogicalLines()
	frameX := d.EffectiveMarginLeft()
	frameW := d.ColumnContentWidth(1, DefaultColumnGap)
	_, cellW := TableCellRect(d.Blocks[start], frameX, frameW)
	wantWrapLines := d.TableCellWrapLineCount(m, start, cellW)
	if wantWrapLines < 2 {
		t.Fatalf("test setup didn't actually force a wrap (wantWrapLines=%d) -- charsToOverflow too small for this page's own geometry", wantWrapLines)
	}

	// Block indices: 0=owner(0,0), 1=(0,1), 2=covered(1,0), 3=(1,1), 4=trailing paragraph.
	firstY := lay.Chars[lines[0].Start].Y
	trailingY := lay.Chars[lines[4].Start].Y
	oneLine := RowHeightForLine(NormalStyle(), 0)
	if want := firstY + oneLine*float64(wantWrapLines); trailingY != want {
		t.Fatalf("trailing paragraph's Y = %v, want %v (firstY + %d wrapped line heights)", trailingY, want, wantWrapLines)
	}
}
