package model

import "testing"

// assertBlocksInvariant fails t unless len(d.Blocks) matches
// len(d.logicalLines()) -- every table test re-checks this after its
// own operation, the same way images_test.go's own tests do, since a
// table's row/column splicing is exactly the kind of buffer surgery
// that invariant exists to catch a mistake in.
func assertBlocksInvariant(t *testing.T, d *Document) {
	t.Helper()
	if got, want := len(d.Blocks), len(d.LogicalLines()); got != want {
		t.Fatalf("len(d.Blocks) = %d, len(d.logicalLines()) = %d, want equal", got, want)
	}
}

// cellText returns the text of the table cell at (row, col) within the
// table starting at block index start with the given column count --
// a test helper for reading a specific cell's own content back.
func cellText(d *Document, start, cols, row, col int) string {
	li := start + row*cols + col
	lines := d.LogicalLines()
	l := lines[li]
	return d.TextRange(l.Start, l.End)
}

// setCellText moves the cursor to (row, col) of the table starting at
// block index 0 and types text into it -- a test helper for setting up
// multi-cell content before exercising a row/column mutation.
func setCellText(t *testing.T, d *Document, row, col int, text string) {
	t.Helper()
	start, _, cols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatalf("block 0 is not a table cell")
	}
	li := start + row*cols + col
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos
	d.Insert(text)
}

func TestInsertTableConvertsAnEmptyParagraphInPlace(t *testing.T) {
	d := newDocument() // one empty paragraph block
	d.InsertTable(2, 3)

	if got, want := len(d.Blocks), 2*3+1; got != want { // 6 cells + trailing paragraph
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	for i := 0; i < 6; i++ {
		if d.Blocks[i].Kind != BlockTableCell {
			t.Fatalf("d.Blocks[%d].Kind = %v, want BlockTableCell", i, d.Blocks[i].Kind)
		}
	}
	if d.Blocks[6].Kind != BlockParagraph {
		t.Fatalf("trailing block Kind = %v, want BlockParagraph", d.Blocks[6].Kind)
	}
	// Row-major coordinates: cell 0=(0,0), 1=(0,1), 2=(0,2), 3=(1,0), ...
	want := []struct{ row, col int }{{0, 0}, {0, 1}, {0, 2}, {1, 0}, {1, 1}, {1, 2}}
	for i, w := range want {
		b := d.Blocks[i]
		if b.TableRow != w.row || b.TableCol != w.col || b.TableRows != 2 || b.TableCols != 3 {
			t.Fatalf("d.Blocks[%d] = row=%d col=%d rows=%d cols=%d, want row=%d col=%d rows=2 cols=3",
				i, b.TableRow, b.TableCol, b.TableRows, b.TableCols, w.row, w.col)
		}
	}
	if len(d.Blocks[0].TableColWidths) != 3 {
		t.Fatalf("TableColWidths length = %d, want 3", len(d.Blocks[0].TableColWidths))
	}
	// Cursor lands in the table's own first cell.
	if d.Cursor != 0 || d.Anchor != 0 {
		t.Fatalf("cursor after InsertTable = %d/%d, want 0/0 (the table's own first cell)", d.Cursor, d.Anchor)
	}
	assertBlocksInvariant(t, d)
}

func TestInsertTableSplitsANonEmptyLine(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // between "hello" and " world"
	d.InsertTable(1, 2)

	// blocks: 0="hello" (BlockParagraph, unchanged), 1,2=table cells, 3=" world" (BlockParagraph)
	if got, want := len(d.Blocks), 4; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if d.Blocks[0].Kind != BlockParagraph || d.Blocks[3].Kind != BlockParagraph {
		t.Fatalf("surrounding blocks should stay BlockParagraph, got %v / %v", d.Blocks[0].Kind, d.Blocks[3].Kind)
	}
	if d.Blocks[1].Kind != BlockTableCell || d.Blocks[2].Kind != BlockTableCell {
		t.Fatalf("middle blocks should be BlockTableCell, got %v / %v", d.Blocks[1].Kind, d.Blocks[2].Kind)
	}
	lines := d.LogicalLines()
	if got := d.TextRange(lines[0].Start, lines[0].End); got != "hello" {
		t.Fatalf("first block text = %q, want %q", got, "hello")
	}
	if got := d.TextRange(lines[3].Start, lines[3].End); got != " world" {
		t.Fatalf("last block text = %q, want %q", got, " world")
	}
	assertBlocksInvariant(t, d)
}

func TestInsertTableClampsRowsAndCols(t *testing.T) {
	d := newDocument()
	d.InsertTable(0, -5)
	if got, want := len(d.Blocks), 1+1; got != want { // 1x1 clamped, +1 trailing paragraph
		t.Fatalf("len(d.Blocks) = %d, want %d (rows/cols should clamp to at least 1)", got, want)
	}

	d2 := newDocument()
	d2.InsertTable(10000, 10000)
	if got, want := len(d2.Blocks), maxTableRows*maxTableCols+1; got != want {
		t.Fatalf("len(d2.Blocks) = %d, want %d (rows/cols should clamp to the max)", got, want)
	}
}

func TestInsertTableRowBeforeAndAfter(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 1, "a1") // row0 col1
	setCellText(t, d, 1, 0, "b0") // row1 col0

	// Cursor still in (0,0). Insert a row above -> a1/b0 both shift down a row.
	d.Cursor, d.Anchor = 0, 0
	d.InsertTableRow(true)
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 3*2+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 2, 0, 0); got != "" {
		t.Fatalf("new row 0 col 0 = %q, want empty", got)
	}
	if got := cellText(d, 0, 2, 1, 1); got != "a1" {
		t.Fatalf("a1 should now be at row 1 col 1, got %q", got)
	}
	if got := cellText(d, 0, 2, 2, 0); got != "b0" {
		t.Fatalf("b0 should now be at row 2 col 0, got %q", got)
	}

	// Insert a row after row 2 (the last row, where b0 lives).
	d.Cursor, d.Anchor = d.LogicalLines()[0+2*2].Start, d.LogicalLines()[0+2*2].Start
	d.InsertTableRow(false)
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 4*2+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 2, 2, 0); got != "b0" {
		t.Fatalf("b0 should still be at row 2 col 0, got %q", got)
	}
	if got := cellText(d, 0, 2, 3, 0); got != "" {
		t.Fatalf("new last row col 0 = %q, want empty", got)
	}
}

func TestInsertTableColumnBeforeAndAfter(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "a0")
	setCellText(t, d, 0, 1, "a1")
	setCellText(t, d, 1, 0, "b0")
	setCellText(t, d, 1, 1, "b1")

	li := d.LineOf(0) // cell (0,0)
	d.Cursor, d.Anchor = 0, 0
	_ = li
	d.InsertTableColumn(true) // insert before column 0
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 2*3+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 3, 0, 0); got != "" {
		t.Fatalf("new col 0 row 0 = %q, want empty", got)
	}
	if got := cellText(d, 0, 3, 0, 1); got != "a0" {
		t.Fatalf("a0 should now be at col 1, got %q", got)
	}
	if got := cellText(d, 0, 3, 0, 2); got != "a1" {
		t.Fatalf("a1 should now be at col 2, got %q", got)
	}
	if got := cellText(d, 0, 3, 1, 1); got != "b0" {
		t.Fatalf("b0 should now be at row1 col1, got %q", got)
	}

	// Insert a column after the last column (col 2, where a1/b1 -- wait b1 -- live).
	lastCellLi := 0 + 0*3 + 2 // row0 col2
	pos := d.LogicalLines()[lastCellLi].Start
	d.Cursor, d.Anchor = pos, pos
	d.InsertTableColumn(false)
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 2*4+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 4, 0, 2); got != "a1" {
		t.Fatalf("a1 should still be at col 2, got %q", got)
	}
	if got := cellText(d, 0, 4, 0, 3); got != "" {
		t.Fatalf("new last col row0 = %q, want empty", got)
	}
}

func TestDeleteTableRow(t *testing.T) {
	d := newDocument()
	d.InsertTable(3, 2)
	setCellText(t, d, 1, 0, "keep-me")

	li := 0 + 0*2 // row 0
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos
	d.DeleteTableRow()
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 2*2+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 2, 0, 0); got != "keep-me" {
		t.Fatalf("row that had keep-me should now be row 0, got %q", got)
	}
}

func TestDeleteTableRowLastRowDeletesTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	d.Cursor, d.Anchor = 0, 0
	d.DeleteTableRow()
	assertBlocksInvariant(t, d)
	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(d.Blocks) = %d, want 1 (table fully removed, one trailing paragraph)", got)
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("remaining block Kind = %v, want BlockParagraph", d.Blocks[0].Kind)
	}
}

func TestDeleteTableColumn(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 3)
	setCellText(t, d, 0, 2, "keep-me")

	pos := d.LogicalLines()[0].Start // (0,0)
	d.Cursor, d.Anchor = pos, pos
	d.DeleteTableColumn()
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 2*2+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := cellText(d, 0, 2, 0, 1); got != "keep-me" {
		t.Fatalf("column that had keep-me should now be col 1, got %q", got)
	}
}

func TestDeleteTableColumnLastColumnDeletesTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 1)
	d.Cursor, d.Anchor = 0, 0
	d.DeleteTableColumn()
	assertBlocksInvariant(t, d)
	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(d.Blocks) = %d, want 1 (table fully removed)", got)
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("remaining block Kind = %v, want BlockParagraph", d.Blocks[0].Kind)
	}
}

func TestDeleteTableBlock(t *testing.T) {
	d := newTestDoc("before")
	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.InsertTable(2, 2)
	// InsertTable already leaves the cursor in the table's own first
	// cell -- no need to (and, since "before" occupies positions
	// [0,6), definitely should not) move it back to 0.

	li := d.LineOf(d.Cursor)
	start, _, _, ok := d.TableBoundsAt(li)
	if !ok {
		t.Fatalf("cursor should be inside the table's first cell")
	}
	_ = start
	d.DeleteTableBlock()
	assertBlocksInvariant(t, d)
	for _, b := range d.Blocks {
		if b.Kind == BlockTableCell {
			t.Fatalf("no block should remain BlockTableCell after deleteTableBlock, got Blocks=%+v", d.Blocks)
		}
	}
}

func TestDeleteTableBlockWholeDocument(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	// Remove the trailing paragraph so the table really is the whole document.
	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.Backspace() // merges the empty trailing paragraph away... but that's guarded now (table boundary)
	// The guard blocks merging across a table boundary, so the trailing
	// paragraph survives; delete via its own line-select instead: since
	// deleteTableBlock has its own "whole document" fallback, exercise it
	// directly against a document that's *only* a table.
	d2 := newDocument()
	d2.InsertTable(1, 1)
	// InsertTable always leaves a trailing paragraph, so simulate a
	// table-only document by dropping it directly.
	d2.Blocks = d2.Blocks[:1]
	d2.buf.DeleteAt(d2.LogicalLines()[0].End, d2.buf.Len()-d2.LogicalLines()[0].End)
	d2.Cursor, d2.Anchor = 0, 0

	d2.DeleteTableBlock()
	assertBlocksInvariant(t, d2)
	if got := len(d2.Blocks); got != 1 {
		t.Fatalf("len(d2.Blocks) = %d, want 1", got)
	}
	if d2.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("remaining block Kind = %v, want BlockParagraph", d2.Blocks[0].Kind)
	}
	if d2.Len() != 0 {
		t.Fatalf("document text = %q, want empty", d2.String())
	}
}

// assertUniformTableScheme fails t unless every one of a table's own
// cells (starting at block index start, rows*cols of them) carries
// exactly want as its own TableScheme.
func assertUniformTableScheme(t *testing.T, d *Document, start, rows, cols int, want string) {
	t.Helper()
	for i := start; i < start+rows*cols; i++ {
		if got := d.Blocks[i].TableScheme; got != want {
			t.Fatalf("Blocks[%d].TableScheme = %q, want %q (every cell in a table should share one scheme)", i, got, want)
		}
	}
}

func TestSetTableSchemeAppliesToEveryCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 3)
	d.Cursor, d.Anchor = 0, 0

	d.SetTableScheme(TableSchemeBanded)
	assertUniformTableScheme(t, d, 0, 2, 3, TableSchemeBanded)
}

func TestSetTableSchemeIsANoOpOutsideATable(t *testing.T) {
	d := newTestDoc("not a table")
	d.Cursor, d.Anchor = 0, 0

	d.SetTableScheme(TableSchemeBanded) // should not panic or touch anything
	if d.Blocks[0].Kind == BlockTableCell {
		t.Fatal("a plain paragraph should not have become a table cell")
	}
}

func TestTableSchemeSurvivesInsertRowAboveTheFirstRow(t *testing.T) {
	// Inserting a row *before* row 0 places a fresh, zero-valued cell
	// at the table's own start index -- retagTable's own doc comment
	// explains why the scheme must be captured before that insert, not
	// re-read from Blocks[start] afterward.
	d := newDocument()
	d.InsertTable(2, 2)
	d.Cursor, d.Anchor = 0, 0
	d.SetTableScheme(TableSchemeBanded)

	d.Cursor, d.Anchor = 0, 0 // back on row 0
	d.InsertTableRow(true)    // insert above
	assertBlocksInvariant(t, d)

	start, rows, cols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatal("block 0 should still be a table cell")
	}
	assertUniformTableScheme(t, d, start, rows, cols, TableSchemeBanded)
}

func TestTableSchemeSurvivesInsertColumnBeforeTheFirstColumn(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	d.Cursor, d.Anchor = 0, 0
	d.SetTableScheme(TableSchemeBordered)

	d.Cursor, d.Anchor = 0, 0 // (0,0)
	d.InsertTableColumn(true) // insert before column 0
	assertBlocksInvariant(t, d)

	start, rows, cols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatal("block 0 should still be a table cell")
	}
	assertUniformTableScheme(t, d, start, rows, cols, TableSchemeBordered)
}

func TestTableSchemeSurvivesDeleteRowAndColumn(t *testing.T) {
	d := newDocument()
	d.InsertTable(3, 3)
	d.Cursor, d.Anchor = 0, 0
	d.SetTableScheme(TableSchemeBanded)

	d.Cursor, d.Anchor = 0, 0
	d.DeleteTableRow()
	assertBlocksInvariant(t, d)
	start, rows, cols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatal("block 0 should still be a table cell")
	}
	assertUniformTableScheme(t, d, start, rows, cols, TableSchemeBanded)

	d.Cursor, d.Anchor = 0, 0
	d.DeleteTableColumn()
	assertBlocksInvariant(t, d)
	start, rows, cols, ok = d.TableBoundsAt(0)
	if !ok {
		t.Fatal("block 0 should still be a table cell")
	}
	assertUniformTableScheme(t, d, start, rows, cols, TableSchemeBanded)
}

func TestTableCellColorsDefaultMatchesTheOriginalFixedLook(t *testing.T) {
	// TableSchemeDefault (every table's own zero-value) must reproduce
	// the exact colors every table cell drew with before this task, so
	// a document saved before the feature existed renders unchanged.
	fill, border := TableCellColors(TableSchemeDefault, 0)
	if fill != "rgb(249, 250, 251)" || border != "rgb(209, 213, 219)" {
		t.Fatalf("default header-row colors = %q/%q, changed from the original fixed look", fill, border)
	}
	fill, border = TableCellColors(TableSchemeDefault, 3)
	if fill != "rgb(249, 250, 251)" || border != "rgb(209, 213, 219)" {
		t.Fatalf("default data-row colors = %q/%q, changed from the original fixed look", fill, border)
	}
}

func TestTableCellColorsBandedAlternatesAndMarksTheHeader(t *testing.T) {
	headerFill, _ := TableCellColors(TableSchemeBanded, 0)
	row1Fill, _ := TableCellColors(TableSchemeBanded, 1)
	row2Fill, _ := TableCellColors(TableSchemeBanded, 2)
	if headerFill == row1Fill {
		t.Fatal("the header row should look distinct from a data row")
	}
	if row1Fill == row2Fill {
		t.Fatal("adjacent data rows should alternate fill under a banded scheme")
	}
}

func TestTableCellColorsBorderedHasNoFill(t *testing.T) {
	for _, row := range []int{0, 1, 2} {
		fill, border := TableCellColors(TableSchemeBordered, row)
		if fill != "" {
			t.Fatalf("row %d fill = %q, want no fill at all under TableSchemeBordered", row, fill)
		}
		if border == "" {
			t.Fatalf("row %d should still have a visible border under TableSchemeBordered", row)
		}
	}
}

func TestTableSchemeOptionsIncludesEveryBuiltinScheme(t *testing.T) {
	want := map[string]bool{TableSchemeDefault: false, TableSchemeBanded: false, TableSchemeBordered: false}
	for _, opt := range TableSchemeOptions {
		if _, ok := want[opt.Scheme]; !ok {
			t.Fatalf("unexpected scheme %q in TableSchemeOptions", opt.Scheme)
		}
		want[opt.Scheme] = true
		if opt.Label == "" {
			t.Fatalf("scheme %q has no label", opt.Scheme)
		}
	}
	for scheme, seen := range want {
		if !seen {
			t.Fatalf("TableSchemeOptions is missing scheme %q", scheme)
		}
	}
}

func TestTableTabMovesForwardAndWraps(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	d.Cursor, d.Anchor = 0, 0 // (0,0)

	if !d.TableTab(false) {
		t.Fatalf("tableTab should report true inside a table")
	}
	if got := d.Blocks[d.LineOf(d.Cursor)]; got.TableRow != 0 || got.TableCol != 1 {
		t.Fatalf("after one Tab, cell = row%d col%d, want row0 col1", got.TableRow, got.TableCol)
	}

	d.TableTab(false) // -> (1,0)
	if got := d.Blocks[d.LineOf(d.Cursor)]; got.TableRow != 1 || got.TableCol != 0 {
		t.Fatalf("after two Tabs, cell = row%d col%d, want row1 col0", got.TableRow, got.TableCol)
	}
}

func TestTableTabBackward(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	li := 0 + 1*2 + 0 // (1,0)
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos

	if !d.TableTab(true) {
		t.Fatalf("tableTab(true) should report true inside a table")
	}
	if got := d.Blocks[d.LineOf(d.Cursor)]; got.TableRow != 0 || got.TableCol != 1 {
		t.Fatalf("after Shift+Tab from (1,0), cell = row%d col%d, want row0 col1", got.TableRow, got.TableCol)
	}
}

func TestTableTabFromLastCellAppendsRow(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	li := 0 + 0*2 + 1 // (0,1), the last cell
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos

	d.TableTab(false)
	assertBlocksInvariant(t, d)
	start, rows, cols, ok := d.TableBoundsAt(d.LineOf(d.Cursor))
	if !ok {
		t.Fatalf("cursor should have landed in a table cell")
	}
	if rows != 2 || cols != 2 {
		t.Fatalf("table shape after Tab-from-last-cell = %dx%d, want 2x2 (a row was appended)", rows, cols)
	}
	b := d.Blocks[d.LineOf(d.Cursor)]
	if b.TableRow != 1 || b.TableCol != 0 {
		t.Fatalf("cursor cell = row%d col%d, want row1 col0 (the new row's first cell)", b.TableRow, b.TableCol)
	}
	_ = start
}

func TestTableTabReturnsFalseOutsideTable(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 2, 2
	if d.TableTab(false) {
		t.Fatalf("tableTab should report false outside a table")
	}
}

// TestTableTabSkipsCoveredCellsForwardAndBackward proves a merge counts
// as one stop for Tab/Shift+Tab -- a cell it covers is never
// independently reachable, the same convention a spreadsheet or Word
// table's own Tab already takes.
func TestTableTabSkipsCoveredCellsForwardAndBackward(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 3)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 0, 1) // owner (0,0) covers (0,1) too

	d.Cursor, d.Anchor = 0, 0 // owner
	if !d.TableTab(false) {
		t.Fatalf("tableTab should report true inside a table")
	}
	if got := d.Blocks[d.LineOf(d.Cursor)]; got.TableRow != 0 || got.TableCol != 2 {
		t.Fatalf("forward Tab from the owner landed at row%d col%d, want row0 col2 (skipping the covered cell entirely)", got.TableRow, got.TableCol)
	}

	if !d.TableTab(true) {
		t.Fatalf("tableTab(true) should report true inside a table")
	}
	if got := d.Blocks[d.LineOf(d.Cursor)]; got.TableRow != 0 || got.TableCol != 0 {
		t.Fatalf("backward Tab from cell (0,2) landed at row%d col%d, want row0 col0 (the owner, skipping the covered cell)", got.TableRow, got.TableCol)
	}
}

// TestTableTabFromCoveredLastCellsAppendsRow proves skipping several
// consecutive covered cells can still run off the table's own last
// cell mid-stride and correctly append a fresh row, not just when the
// very last cell itself happens to be an ordinary one.
func TestTableTabFromCoveredLastCellsAppendsRow(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 3)
	start, _, _, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 1, 0, 2) // owner (0,1) covers (0,2), the table's own last cell

	li := start + 1 // the owner, (0,1)
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos

	d.TableTab(false)
	assertBlocksInvariant(t, d)
	newStart, rows, newCols, ok := d.TableBoundsAt(d.LineOf(d.Cursor))
	if !ok {
		t.Fatalf("cursor should have landed in a table cell")
	}
	if rows != 2 || newCols != 3 {
		t.Fatalf("table shape after Tab = %dx%d, want 2x3 (a row was appended)", rows, newCols)
	}
	b := d.Blocks[d.LineOf(d.Cursor)]
	if b.TableRow != 1 || b.TableCol != 0 {
		t.Fatalf("cursor cell = row%d col%d, want row1 col0 (the new row's first cell)", b.TableRow, b.TableCol)
	}
	_ = newStart
}

func TestNewlineSmartInsertsSoftBreakInTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	d.Cursor, d.Anchor = 0, 0
	d.Insert("ab")
	d.Cursor, d.Anchor = 1, 1
	d.NewlineSmart()
	assertBlocksInvariant(t, d)
	if got, want := len(d.Blocks), 1+1; got != want { // still just the one cell + trailing paragraph
		t.Fatalf("len(d.Blocks) = %d, want %d (Enter in a cell must not create a new block)", got, want)
	}
	if got, want := d.String(), "a"+string(SoftLineBreak)+"b\n"; got != want {
		t.Fatalf("cell text = %q, want %q (a soft break, not a hard newline)", got, want)
	}
}

func TestBackspaceNoOpAtTableCellStart(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 0, "x")
	// Cursor at the very start of cell (0,1): backspace must not merge
	// it into cell (0,0).
	pos := d.LogicalLines()[1].Start
	d.Cursor, d.Anchor = pos, pos
	before := len(d.Blocks)
	d.Backspace()
	assertBlocksInvariant(t, d)
	if got := len(d.Blocks); got != before {
		t.Fatalf("len(d.Blocks) changed from %d to %d; backspace at a cell's own start must be a no-op", before, got)
	}
	if got := cellText(d, 0, 2, 0, 0); got != "x" {
		t.Fatalf("cell (0,0) text = %q, want unchanged %q", got, "x")
	}
}

func TestDeleteNoOpAtTableCellEnd(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 1, "y")
	// Cursor at the very end of cell (0,0): delete must not merge it
	// with cell (0,1).
	pos := d.LogicalLines()[0].End
	d.Cursor, d.Anchor = pos, pos
	before := len(d.Blocks)
	d.Delete()
	assertBlocksInvariant(t, d)
	if got := len(d.Blocks); got != before {
		t.Fatalf("len(d.Blocks) changed from %d to %d; delete at a cell's own end must be a no-op", before, got)
	}
	if got := cellText(d, 0, 2, 0, 1); got != "y" {
		t.Fatalf("cell (0,1) text = %q, want unchanged %q", got, "y")
	}
}

func TestTryMarkdownShortcutSkippedInTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	d.Cursor, d.Anchor = 0, 0
	d.Insert("#")
	d.Cursor, d.Anchor = 1, 1
	if d.TryMarkdownShortcut(' ') {
		t.Fatalf("tryMarkdownShortcut should report false (no conversion) inside a table cell")
	}
	if d.Blocks[0].Kind != BlockTableCell {
		t.Fatalf("cell Kind = %v, want unchanged BlockTableCell", d.Blocks[0].Kind)
	}
}

func TestToggleListKindNoOpInTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	d.Cursor, d.Anchor = 0, 0
	d.ToggleListKind(BlockBulletItem)
	if d.Blocks[0].Kind != BlockTableCell {
		t.Fatalf("cell Kind = %v, want unchanged BlockTableCell", d.Blocks[0].Kind)
	}
}

func TestMoveLineUpDownNoOpAcrossTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	before := append([]BlockMeta{}, d.Blocks...)

	pos := d.LogicalLines()[1].Start
	d.Cursor, d.Anchor = pos, pos
	d.MoveLineUp()
	assertBlocksInvariant(t, d)
	for i := range before {
		if d.Blocks[i].Kind != before[i].Kind {
			t.Fatalf("moveLineUp changed Blocks[%d].Kind from %v to %v; should be a no-op across a table cell", i, before[i].Kind, d.Blocks[i].Kind)
		}
	}

	d.MoveLineDown()
	assertBlocksInvariant(t, d)
	for i := range before {
		if d.Blocks[i].Kind != before[i].Kind {
			t.Fatalf("moveLineDown changed Blocks[%d].Kind from %v to %v; should be a no-op across a table cell", i, before[i].Kind, d.Blocks[i].Kind)
		}
	}
}

func TestDuplicateLineNoOpInTableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	before := len(d.Blocks)
	d.Cursor, d.Anchor = 0, 0
	d.DuplicateLine()
	assertBlocksInvariant(t, d)
	if got := len(d.Blocks); got != before {
		t.Fatalf("len(d.Blocks) changed from %d to %d; duplicateLine should be a no-op on a table cell", before, got)
	}
}

// TestTableSeparatorCols covers tableSeparatorCols' own shape-only
// validation (task #162's table auto-conversion).
func TestTableSeparatorCols(t *testing.T) {
	cases := []struct {
		s        string
		wantCols int
		wantOK   bool
	}{
		{"|---|---|", 2, true},
		{"|-|", 1, true},
		{"|:---|---:|:---:|", 3, true},
		{"| --- | --- |", 2, true},
		{"Name | Age", 0, false}, // missing outer pipes
		{"|---||---|", 0, false}, // an empty cell
		{"|abc|---|", 0, false},  // a real header row, not a separator
		{"|:|", 0, false},        // a lone colon, no dashes
	}
	for _, tc := range cases {
		cols, ok := tableSeparatorCols(tc.s)
		if ok != tc.wantOK || (ok && cols != tc.wantCols) {
			t.Fatalf("tableSeparatorCols(%q) = (%d, %v), want (%d, %v)", tc.s, cols, ok, tc.wantCols, tc.wantOK)
		}
	}
}

// TestTablePipeRowCells covers tablePipeRowCells' own cell-splitting
// (task #162's table auto-conversion).
func TestTablePipeRowCells(t *testing.T) {
	cells, ok := tablePipeRowCells("| Name | Age |")
	if !ok {
		t.Fatal("expected a well-formed pipe row to parse")
	}
	if want := []string{"Name", "Age"}; !stringSlicesEqual(cells, want) {
		t.Fatalf("tablePipeRowCells(...) = %v, want %v", cells, want)
	}
	if _, ok := tablePipeRowCells("Name | Age"); ok {
		t.Fatal("expected a row missing outer pipes to not parse")
	}
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestTryTableShortcutConvertsHeaderAndSeparatorIntoATable covers task
// #162's own table half: the Enter that completes a separator row
// right after a header row converts both into a real one-row table,
// dropping the pipe/dash syntax and leaving a fresh trailing paragraph
// to keep typing on below it.
func TestTryTableShortcutConvertsHeaderAndSeparatorIntoATable(t *testing.T) {
	d := newDocument()
	d.Insert("| Name | Age |")
	d.NewlineSmart()
	d.Insert("|---|---|")

	d.NewlineSmart()
	assertBlocksInvariant(t, d)

	if got, want := len(d.Blocks), 3; got != want { // 2 cells + 1 trailing paragraph
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if got := d.Blocks[0].Kind; got != BlockTableCell {
		t.Fatalf("Blocks[0].Kind = %v, want BlockTableCell", got)
	}
	if got := d.Blocks[1].Kind; got != BlockTableCell {
		t.Fatalf("Blocks[1].Kind = %v, want BlockTableCell", got)
	}
	if got := d.Blocks[2].Kind; got != BlockParagraph {
		t.Fatalf("Blocks[2].Kind = %v, want BlockParagraph (the trailing line)", got)
	}
	if got, want := d.Blocks[0].TableRows, 1; got != want {
		t.Fatalf("Blocks[0].TableRows = %d, want %d", got, want)
	}
	if got, want := d.Blocks[0].TableCols, 2; got != want {
		t.Fatalf("Blocks[0].TableCols = %d, want %d", got, want)
	}
	if got, want := d.String(), "Name\nAge\n"; got != want {
		t.Fatalf("d.String() = %q, want %q (pipe/dash syntax dropped, each header cell's own text copied in)", got, want)
	}
	trailingStart := d.LogicalLines()[2].Start
	if d.Cursor != trailingStart || d.Anchor != trailingStart {
		t.Fatalf("cursor = %d/%d, want %d/%d (the fresh trailing paragraph)", d.Cursor, d.Anchor, trailingStart, trailingStart)
	}
}

func TestTryTableShortcutConvertsAThreeColumnTable(t *testing.T) {
	d := newDocument()
	d.Insert("| A | B | C |")
	d.NewlineSmart()
	d.Insert("|---|---|---|")

	if fired := d.TryTableShortcut(); !fired {
		t.Fatal("expected the table shortcut to fire")
	}
	assertBlocksInvariant(t, d)
	if got, want := d.String(), "A\nB\nC\n"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	if got, want := d.Blocks[1].TableCol, 1; got != want {
		t.Fatalf("Blocks[1].TableCol = %d, want %d", got, want)
	}
}

func TestTryTableShortcutDoesNotFireWithoutAMatchingHeaderRow(t *testing.T) {
	d := newDocument()
	text := "just some text\n|---|---|"
	d.Insert("just some text")
	d.NewlineSmart()
	d.Insert("|---|---|")

	if fired := d.TryTableShortcut(); fired {
		t.Fatal("expected no conversion without a matching pipe-row header above the separator")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryTableShortcutDoesNotFireOnColumnCountMismatch(t *testing.T) {
	d := newDocument()
	text := "| A | B |\n|---|---|---|"
	d.Insert("| A | B |")
	d.NewlineSmart()
	d.Insert("|---|---|---|") // 3 columns, header only has 2

	if fired := d.TryTableShortcut(); fired {
		t.Fatal("expected no conversion when the separator's column count doesn't match the header's")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryTableShortcutDoesNotFireForAnOrdinaryLine(t *testing.T) {
	d := newDocument()
	text := "line one\nline two"
	d.Insert("line one")
	d.NewlineSmart()
	d.Insert("line two")

	if fired := d.TryTableShortcut(); fired {
		t.Fatal("expected an ordinary second line to not fire the table shortcut")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryTableShortcutDoesNotFireMidDocument(t *testing.T) {
	// Only fires completing the document's own last line (see
	// TryTableShortcut's own doc comment) -- not with more content
	// already sitting after the cursor.
	d := newDocument()
	d.Insert("| A | B |")
	d.NewlineSmart()
	d.Insert("|---|---|")
	d.Insert("\nmore content below")
	d.Cursor, d.Anchor = len("| A | B |\n|---|---|"), len("| A | B |\n|---|---|")

	if fired := d.TryTableShortcut(); fired {
		t.Fatal("expected no conversion when the separator row isn't the document's own last line")
	}
}

func TestTryTableShortcutViaNewlineSmartLeavesOrdinaryEnterUntouched(t *testing.T) {
	// NewlineSmart's own normal behavior must survive completely
	// unaffected whenever TryTableShortcut doesn't fire.
	d := newDocument()
	d.Insert("hello")
	d.NewlineSmart()
	d.Insert("world")

	if got, want := d.String(), "hello\nworld"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), 2; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
}

func TestEffectiveTableSpanDefaultsUnsetToOne(t *testing.T) {
	if got := EffectiveTableSpan(0); got != 1 {
		t.Fatalf("EffectiveTableSpan(0) = %d, want 1", got)
	}
	if got := EffectiveTableSpan(-3); got != 1 {
		t.Fatalf("EffectiveTableSpan(-3) = %d, want 1 (a corrupt negative value shouldn't propagate)", got)
	}
	if got := EffectiveTableSpan(3); got != 3 {
		t.Fatalf("EffectiveTableSpan(3) = %d, want 3", got)
	}
}

// TestMergeTableCellsCombinesContentAndSetsSpan is MergeTableCells' own
// happy path: merging a 2x2 range folds every covered cell's own text
// into the top-left owner (one original cell's content per line, empty
// cells skipped), sets the owner's own span, marks the other three
// cells covered, and leaves the whole table's own block count and
// row-major invariant untouched (no blocks added or removed -- a merge
// is bookkeeping, not buffer surgery of the table's own shape).
func TestMergeTableCellsCombinesContentAndSetsSpan(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "a")
	setCellText(t, d, 0, 1, "b")
	setCellText(t, d, 1, 0, "") // deliberately empty, must be skipped
	setCellText(t, d, 1, 1, "d")

	start, _, cols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatalf("block 0 is not a table cell")
	}
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 1, 1)
	assertBlocksInvariant(t, d)

	if got, want := len(d.Blocks), 4+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d (a merge must not add or remove blocks)", got, want)
	}
	owner := d.Blocks[start]
	if got, want := owner.TableColSpan, 2; got != want {
		t.Fatalf("owner TableColSpan = %d, want %d", got, want)
	}
	if got, want := owner.TableRowSpan, 2; got != want {
		t.Fatalf("owner TableRowSpan = %d, want %d", got, want)
	}
	wantText := "a" + string(SoftLineBreak) + "b" + string(SoftLineBreak) + "d"
	if got := cellText(d, start, cols, 0, 0); got != wantText {
		t.Fatalf("owner cell text = %q, want %q", got, wantText)
	}
	for _, rc := range [][2]int{{0, 1}, {1, 0}, {1, 1}} {
		li := start + rc[0]*cols + rc[1]
		if got := d.Blocks[li].TableMergeOwner; got != owner.ID {
			t.Errorf("cell (%d,%d) TableMergeOwner = %q, want owner's own ID %q", rc[0], rc[1], got, owner.ID)
		}
		if got := cellText(d, start, cols, rc[0], rc[1]); got != "" {
			t.Errorf("covered cell (%d,%d) text = %q, want empty (folded into the owner)", rc[0], rc[1], got)
		}
	}
}

// TestMergeTableCellsNoopOutsideTable/SingleCell/OverlappingMerge cover
// MergeTableCells' own three no-op guards.
func TestMergeTableCellsNoopOutsideTable(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 2, 2
	before := len(d.Blocks)
	d.MergeTableCells(0, 0, 1, 1)
	if got := len(d.Blocks); got != before {
		t.Fatalf("expected no change outside a table, len(d.Blocks) went from %d to %d", before, got)
	}
}

func TestMergeTableCellsNoopForASingleCellRange(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "a")
	start, _, cols, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start

	d.MergeTableCells(0, 0, 0, 0)

	if got := d.Blocks[start].TableColSpan; EffectiveTableSpan(got) != 1 {
		t.Fatalf("expected no merge for a single-cell range, TableColSpan = %d", got)
	}
	if got := cellText(d, start, cols, 0, 0); got != "a" {
		t.Fatalf("expected cell (0,0)'s own text untouched, got %q", got)
	}
}

func TestMergeTableCellsNoopAcrossAnExistingMerge(t *testing.T) {
	d := newDocument()
	d.InsertTable(3, 2)
	start, _, cols, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 1, 0) // merge cells (0,0) and (1,0)

	// A second merge whose own range overlaps the first must be
	// refused outright, not silently reshape or corrupt it.
	d.MergeTableCells(1, 0, 2, 1)

	owner := d.Blocks[start]
	if got, want := owner.TableRowSpan, 2; EffectiveTableSpan(got) != want {
		t.Fatalf("expected the first merge's own span to survive untouched, TableRowSpan = %d, want %d", got, want)
	}
	if got := d.Blocks[start+2*cols].TableMergeOwner; got != "" {
		t.Fatalf("expected cell (2,0) to remain unmerged, TableMergeOwner = %q", got)
	}
}

// TestSplitTableCellRestoresIndependentCells covers Split from both a
// merge's own owner and one of the cells it covers -- either must
// fully restore the range to ordinary, independent cells.
func TestSplitTableCellRestoresIndependentCells(t *testing.T) {
	for _, from := range []struct {
		name     string
		row, col int
	}{
		{"from the owner", 0, 0},
		{"from a covered cell", 1, 1},
	} {
		t.Run(from.name, func(t *testing.T) {
			d := newDocument()
			d.InsertTable(2, 2)
			start, _, cols, _ := d.TableBoundsAt(0)
			d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
			d.MergeTableCells(0, 0, 1, 1)

			li := start + from.row*cols + from.col
			pos := d.LogicalLines()[li].Start
			d.Cursor, d.Anchor = pos, pos
			d.SplitTableCell()
			assertBlocksInvariant(t, d)

			for r := 0; r < 2; r++ {
				for c := 0; c < 2; c++ {
					b := d.Blocks[start+r*cols+c]
					if EffectiveTableSpan(b.TableColSpan) != 1 || EffectiveTableSpan(b.TableRowSpan) != 1 {
						t.Errorf("cell (%d,%d): span = (%d,%d), want (1,1) after split", r, c, b.TableColSpan, b.TableRowSpan)
					}
					if b.TableMergeOwner != "" {
						t.Errorf("cell (%d,%d): TableMergeOwner = %q, want empty after split", r, c, b.TableMergeOwner)
					}
				}
			}
		})
	}
}

func TestSplitTableCellNoopOnAnOrdinaryCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "a")
	start, _, cols, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start

	d.SplitTableCell()

	if got := cellText(d, start, cols, 0, 0); got != "a" {
		t.Fatalf("expected an ordinary cell's own text untouched by a no-op split, got %q", got)
	}
}

func TestSetTableCellBackgroundAppliesOnlyToTheOneCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, cols, _ := d.TableBoundsAt(0)
	li := start + 0*cols + 1 // cell (0,1)
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos

	d.SetTableCellBackground(CellColorBlue)

	if got := d.Blocks[li].TableCellBackground; got != CellColorBlue {
		t.Fatalf("cell (0,1) TableCellBackground = %q, want %q", got, CellColorBlue)
	}
	for r := 0; r < 2; r++ {
		for c := 0; c < 2; c++ {
			if r == 0 && c == 1 {
				continue
			}
			if got := d.Blocks[start+r*cols+c].TableCellBackground; got != CellColorInherit {
				t.Errorf("cell (%d,%d) TableCellBackground = %q, want untouched (%q)", r, c, got, CellColorInherit)
			}
		}
	}
}

func TestSetTableCellBackgroundIsANoOpOutsideATable(t *testing.T) {
	d := newTestDoc("not a table")
	d.Cursor, d.Anchor = 2, 2

	d.SetTableCellBackground(CellColorRed) // should not panic or touch anything
	if d.Blocks[0].Kind == BlockTableCell {
		t.Fatal("a plain paragraph should not have become a table cell")
	}
}

func TestSetTableCellBorderColorAppliesOnlyToTheOneCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, cols, _ := d.TableBoundsAt(0)
	li := start + 1*cols + 0 // cell (1,0)
	pos := d.LogicalLines()[li].Start
	d.Cursor, d.Anchor = pos, pos

	d.SetTableCellBorderColor(CellColorGreen)

	if got := d.Blocks[li].TableCellBorderColor; got != CellColorGreen {
		t.Fatalf("cell (1,0) TableCellBorderColor = %q, want %q", got, CellColorGreen)
	}
	if got := d.Blocks[start].TableCellBorderColor; got != CellColorInherit {
		t.Errorf("cell (0,0) TableCellBorderColor = %q, want untouched (%q)", got, CellColorInherit)
	}
}

// TestSetTableCellBackgroundOnACoveredCellAppliesToItsOwner pins down
// tableCellOwnerLi's own resolution: a covered cell is never drawn on
// its own (drawBlockDecorations skips it, deferring to the owner), so
// setting a color while the cursor sits on one must land on the owner
// instead, or the change would have no visible effect at all.
func TestSetTableCellBackgroundOnACoveredCellAppliesToItsOwner(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, cols, _ := d.TableBoundsAt(0)
	ownerPos := d.LogicalLines()[start].Start
	d.Cursor, d.Anchor = ownerPos, ownerPos
	d.MergeTableCells(0, 0, 1, 1)

	coveredLi := start + 1*cols + 1 // (1,1), covered by the (0,0) owner
	coveredPos := d.LogicalLines()[coveredLi].Start
	d.Cursor, d.Anchor = coveredPos, coveredPos

	d.SetTableCellBackground(CellColorYellow)

	if got := d.Blocks[start].TableCellBackground; got != CellColorYellow {
		t.Fatalf("owner cell TableCellBackground = %q, want %q", got, CellColorYellow)
	}
	if got := d.Blocks[coveredLi].TableCellBackground; got != CellColorInherit {
		t.Errorf("covered cell TableCellBackground = %q, want untouched (%q)", got, CellColorInherit)
	}
}

func TestTableCellOverrideLayersOverTheTableScheme(t *testing.T) {
	schemeFill, schemeBorder := TableCellColors(TableSchemeBanded, 1)

	t.Run("inherit leaves the scheme's own colors untouched", func(t *testing.T) {
		meta := BlockMeta{TableCellBackground: CellColorInherit, TableCellBorderColor: CellColorInherit}
		fill, border := TableCellOverride(meta, schemeFill, schemeBorder)
		if fill != schemeFill || border != schemeBorder {
			t.Fatalf("got fill=%q border=%q, want the scheme's own fill=%q border=%q", fill, border, schemeFill, schemeBorder)
		}
	})

	t.Run("none blanks the scheme's own color", func(t *testing.T) {
		meta := BlockMeta{TableCellBackground: CellColorNone, TableCellBorderColor: CellColorNone}
		fill, border := TableCellOverride(meta, schemeFill, schemeBorder)
		if fill != "" || border != "" {
			t.Fatalf("got fill=%q border=%q, want both blanked to \"\"", fill, border)
		}
	})

	t.Run("a preset key substitutes its own color", func(t *testing.T) {
		meta := BlockMeta{TableCellBackground: CellColorRed, TableCellBorderColor: CellColorPurple}
		fill, border := TableCellOverride(meta, schemeFill, schemeBorder)
		wantFill, _ := cellColorCSS(CellColorRed)
		wantBorder, _ := cellColorCSS(CellColorPurple)
		if fill != wantFill || border != wantBorder {
			t.Fatalf("got fill=%q border=%q, want fill=%q border=%q", fill, border, wantFill, wantBorder)
		}
	})
}

// TestInsertTableRowClearsExistingMerge pins down retagTable's own
// "any structural change un-merges the whole table" simplification: a
// merge's own row/col-span rectangle is recorded against grid
// positions a row insert can shift, so it's cleared rather than risk a
// stale, now-incoherent span surviving the insert.
func TestInsertTableRowClearsExistingMerge(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	start, _, cols, _ := d.TableBoundsAt(0)
	d.Cursor, d.Anchor = d.LogicalLines()[start].Start, d.LogicalLines()[start].Start
	d.MergeTableCells(0, 0, 1, 1)

	d.InsertTableRow(false)
	assertBlocksInvariant(t, d)

	newStart, rows, newCols, ok := d.TableBoundsAt(0)
	if !ok {
		t.Fatalf("block 0 is no longer a table cell after InsertTableRow")
	}
	for i := newStart; i < newStart+rows*newCols; i++ {
		b := d.Blocks[i]
		if EffectiveTableSpan(b.TableColSpan) != 1 || EffectiveTableSpan(b.TableRowSpan) != 1 || b.TableMergeOwner != "" {
			t.Errorf("cell index %d still carries merge state after InsertTableRow: span=(%d,%d) owner=%q", i-newStart, b.TableColSpan, b.TableRowSpan, b.TableMergeOwner)
		}
	}
	_ = cols
}
