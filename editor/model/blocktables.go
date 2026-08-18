// blocktables.go holds blocks.go's own BlockTableCell table operations
// (insert/retag/bounds/row+column insert+delete/whole-table delete/
// scheme/Tab navigation) -- split out of blocks.go alongside
// blockshortcuts.go/blockcolumns.go/blockformat.go/blockimages.go.
package model

import "strings"

// maxTableRows/maxTableCols bound InsertTable's own rows/cols
// arguments -- generous enough for any real document, small enough
// that a typo'd huge number (or a hostile sync peer) can't blow up
// layout/rendering with an absurd cell count.
const (
	maxTableRows = 100
	maxTableCols = 20
)

// equalColWidths returns cols fractions (summing to 1, the last one
// absorbing any rounding remainder) -- InsertTable/InsertTableColumn's
// own default column layout, an even split of the table's frame
// width. TableColWidths' own doc comment on BlockMeta has the rest of
// the shape.
func equalColWidths(cols int) []float64 {
	widths := make([]float64, cols)
	if cols <= 0 {
		return widths
	}
	each := 1.0 / float64(cols)
	sum := 0.0
	for c := 0; c < cols-1; c++ {
		widths[c] = each
		sum += each
	}
	widths[cols-1] = 1 - sum
	return widths
}

// retagTable relabels rows*cols consecutive lines starting at start as
// one table's cells, row-major: TableRow/TableCol from position,
// TableRows/TableCols/TableColWidths/TableScheme shared across all of
// them. Used after any structural change to a table (row/column
// insert or delete) to bring every cell's own bookkeeping back in sync
// in one pass, rather than trying to patch just the cells a given
// change actually touched -- simpler, and cheap enough (a table's own
// cell count, bounded by maxTableRows*maxTableCols) to always just
// redo the whole table. scheme must be read by the caller *before*
// any buffer mutation that could place a freshly-inserted (so far
// zero-valued) cell at start -- see InsertTableRow/InsertTableColumn's
// own doc comments for why they capture it up front instead of
// re-reading d.Blocks[start] here.
//
// Also clears every cell's own TableColSpan/TableRowSpan/
// TableMergeOwner: a structural row/column insert or delete shifts
// exactly which grid position every cell after the change sits at, so
// any merge's own row/col-span rectangle (recorded against the *old*
// positions) can no longer be trusted to still describe a coherent
// rectangle afterward. Un-merging everything on any structural change
// is a deliberate v1 simplification -- reconciling a merge against an
// inserted/deleted row or column correctly (growing/shrinking the span,
// or splitting a merge a deleted row/column cut through) is real
// complexity a caller can sidestep by re-merging afterward if still
// wanted, the same "disclosed, not silently accepted" scope cut this
// package takes elsewhere (e.g. sync.go's own CRDT gap).
func (d *Document) retagTable(start, rows, cols int, widths []float64, scheme string) {
	if len(widths) != cols {
		widths = equalColWidths(cols)
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			li := start + r*cols + c
			d.Blocks[li].Kind = BlockTableCell
			d.Blocks[li].TableRow = r
			d.Blocks[li].TableCol = c
			d.Blocks[li].TableRows = rows
			d.Blocks[li].TableCols = cols
			d.Blocks[li].TableColWidths = widths
			d.Blocks[li].TableScheme = scheme
			d.Blocks[li].TableColSpan = 0
			d.Blocks[li].TableRowSpan = 0
			d.Blocks[li].TableMergeOwner = ""
		}
	}
}

// TableBoundsAt reports the table li belongs to, as the index of its
// first cell (row 0, col 0) plus its own Rows/Cols -- O(1), computed
// directly from li's own TableRow/TableCol rather than scanning for
// the table's edges, since every cell already carries its own
// position within the whole grid. ok is false when li isn't a table
// cell at all.
func (d *Document) TableBoundsAt(li int) (start, rows, cols int, ok bool) {
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockTableCell {
		return 0, 0, 0, false
	}
	b := d.Blocks[li]
	start = li - (b.TableRow*b.TableCols + b.TableCol)
	return start, b.TableRows, b.TableCols, true
}

// deleteBlockLines removes count consecutive logical lines starting at
// index li (their own text, plus one adjacent '\n' to merge the gap
// away cleanly) -- the same buffer-splice shape deleteImageBlock uses
// for a single line (see its own doc comment for why this can't go
// through deleteRange), generalized to a contiguous run so
// DeleteTableRow/DeleteTableColumn/deleteTableBlock can remove several
// lines in one splice. Callers must ensure li+count doesn't consume
// every remaining block (leaving zero blocks is an invariant nothing
// in this file allows -- deleteTableBlock's own "whole document" case
// handles that separately, the same way deleteImageBlock's does).
func (d *Document) deleteBlockLines(li, count int) {
	lines := d.LogicalLines()
	first, last := lines[li], lines[li+count-1]
	var lo, hi int
	if li+count < len(lines) {
		lo, hi = first.Start, last.End+1
	} else {
		lo, hi = first.Start-1, last.End
	}
	d.buf.DeleteAt(lo, hi-lo)
	d.Blocks = append(d.Blocks[:li], d.Blocks[li+count:]...)
}

// InsertTable inserts a rows x cols table at the primary cursor, every
// cell starting empty with an even column-width split (equalColWidths)
// -- the toolbar's own Insert Table action. Follows InsertImage's own
// two-branch shape exactly (see its doc comment): an empty paragraph
// under the cursor converts its own line into the table's first cell
// in place, otherwise the current line splits around the table. Either
// way, rows*cols new empty lines land immediately after the insertion
// point, tagged as cells by retagTable, with one more trailing
// paragraph line after the table (where the cursor would continue
// typing below it) -- except the cursor itself lands in the table's
// own first cell instead, so filling it in can start immediately.
// Collapses multi-cursor state first, same reasoning as every other
// single-line structural operation here.
func (d *Document) InsertTable(rows, cols int) {
	rows = Clamp(rows, 1, maxTableRows)
	cols = Clamp(cols, 1, maxTableCols)
	d.CollapseCursors()
	n := rows * cols
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	var start int
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		start = li
		d.Insert(strings.Repeat("\n", n))
	} else {
		start = li + 1
		d.Insert("\n" + strings.Repeat("\n", n))
	}
	d.retagTable(start, rows, cols, nil, TableSchemeDefault)
	startPos := d.LogicalLines()[start].Start
	d.Cursor, d.Anchor = startPos, startPos
}

// InsertTableRow inserts one new blank row into the table the primary
// cursor's cell belongs to -- above that cell's own row if before,
// otherwise below it -- and re-tags the whole table (retagTable) to
// match its new (rows+1)*cols shape. A no-op when the cursor isn't in
// a table cell at all. The toolbar/context menu's own Insert Row
// Above/Below actions, and tableTab's own "Tab from the last cell
// appends a row" fallback.
func (d *Document) InsertTableRow(before bool) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	insertRow := d.Blocks[li].TableRow
	if !before {
		insertRow++
	}
	widths := d.Blocks[start].TableColWidths
	// Captured now, before Insert below can place a fresh (so far
	// zero-valued) cell at index start itself -- inserting a row
	// *above* the first row does exactly that, and retagTable's own
	// doc comment explains why re-reading d.Blocks[start].TableScheme
	// after the mutation would be wrong in that case.
	scheme := d.Blocks[start].TableScheme
	lines := d.LogicalLines()
	targetLi := start + insertRow*cols
	pos := d.buf.Len()
	if targetLi < len(lines) {
		pos = lines[targetLi].Start
	}
	d.Cursor, d.Anchor = pos, pos
	d.Insert(strings.Repeat("\n", cols))
	d.retagTable(start, rows+1, cols, widths, scheme)
}

// InsertTableColumn inserts one new blank cell into every row of the
// table the primary cursor's cell belongs to, at that cell's own
// column if before, otherwise the next one -- growing the table to
// rows*(cols+1) cells, then re-tagging it with a fresh even column-
// width split (whatever custom widths were set are simplest to reset
// here rather than try to preserve proportionally around a newly
// inserted column). A no-op when the cursor isn't in a table cell.
// Rows are processed from the last to the first so that a not-yet-
// processed (lower-index, earlier-in-the-buffer) row's own position
// is never disturbed by a later row's insertion -- the same descending
// order forEachCursorDescending uses, and for the same reason.
func (d *Document) InsertTableColumn(before bool) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	insertCol := d.Blocks[li].TableCol
	if !before {
		insertCol++
	}
	// Captured now, before the loop below can place a fresh (so far
	// zero-valued) cell at index start itself -- inserting a column
	// before column 0 does exactly that on its own last (row 0)
	// iteration -- see retagTable's own doc comment.
	scheme := d.Blocks[start].TableScheme
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		targetLi := rowStart + insertCol
		lines := d.LogicalLines()
		pos := d.buf.Len()
		if targetLi < len(lines) {
			pos = lines[targetLi].Start
		}
		d.Cursor, d.Anchor = pos, pos
		d.Insert("\n")
	}
	d.retagTable(start, rows, cols+1, nil, scheme)
}

// DeleteTableRow removes the row the primary cursor's cell is on from
// its table, re-tagging what remains to the new rows-1*cols shape --
// the toolbar/context menu's own Delete Row action, a no-op when the
// cursor isn't in a table cell. Deleting a table's only remaining row
// deletes the whole table instead (deleteTableBlock), the same "can't
// shrink to zero rows and still be a table" reasoning DeleteTableColumn
// applies to columns.
func (d *Document) DeleteTableRow() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	if rows <= 1 {
		d.DeleteTableBlock()
		return
	}
	row := d.Blocks[li].TableRow
	rowStart := start + row*cols
	d.deleteBlockLines(rowStart, cols)
	widths := d.Blocks[start].TableColWidths
	scheme := d.Blocks[start].TableScheme
	d.retagTable(start, rows-1, cols, widths, scheme)
	lines := d.LogicalLines()
	targetLi := Clamp(rowStart, start, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// DeleteTableColumn removes the column the primary cursor's cell is on
// from its table (one cell out of every row), re-tagging what remains
// to the new rows*(cols-1) shape with a fresh even column-width split
// -- the toolbar/context menu's own Delete Column action, a no-op when
// the cursor isn't in a table cell. Deleting a table's only remaining
// column deletes the whole table instead (deleteTableBlock). Rows are
// processed last-to-first, the same reasoning as InsertTableColumn.
func (d *Document) DeleteTableColumn() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	if cols <= 1 {
		d.DeleteTableBlock()
		return
	}
	col := d.Blocks[li].TableCol
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		d.deleteBlockLines(rowStart+col, 1)
	}
	// Safe to read after the deletions above (unlike the insert-side
	// functions): deleting only ever removes cells, so whatever
	// remains at index start is still one of the table's own
	// pre-existing cells, never a freshly fabricated zero-valued one.
	scheme := d.Blocks[start].TableScheme
	d.retagTable(start, rows, cols-1, nil, scheme)
	lines := d.LogicalLines()
	targetLi := Clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// DeleteTableBlock removes the whole table the primary cursor's cell
// belongs to -- the context menu's own Delete Table action, a no-op
// when the cursor isn't in a table cell. A table that's the document's
// only content collapses to one empty paragraph instead of leaving
// zero blocks, the same fallback resetBlockIfEmptyDoc/deleteImageBlock
// both take for the same reason.
func (d *Document) DeleteTableBlock() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	n := rows * cols
	if len(d.Blocks) <= n {
		d.buf.DeleteAt(0, d.buf.Len())
		d.Blocks = []BlockMeta{{ID: d.nextBlockID(), Kind: BlockParagraph}}
		d.Cursor, d.Anchor = 0, 0
		return
	}
	d.deleteBlockLines(start, n)
	lines := d.LogicalLines()
	targetLi := Clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// SetTableScheme sets the color scheme (task #153, see tablescheme.go)
// of the whole table the primary cursor's cell belongs to -- the
// context menu's own Table Color submenu, a no-op when the cursor
// isn't in a table cell. Unlike InsertTableRow/Column, this never
// mutates the buffer at all (no cell is inserted, deleted, or moved),
// so there's no fresh-zero-valued-cell hazard to worry about here --
// every cell in [start, start+rows*cols) is already a real, existing
// table cell.
func (d *Document) SetTableScheme(scheme string) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	for i := start; i < start+rows*cols; i++ {
		d.Blocks[i].TableScheme = scheme
	}
}

// tableCellOwnerLi resolves li to the line index that should actually
// receive a per-cell mutation: li itself for an ordinary or owner
// cell, or (mirroring SplitTableCell's own lookup) the owner's own
// line index when li is a covered cell -- a covered cell is never
// independently rendered (drawBlockDecorations skips it, deferring to
// its owner), so a color set directly on it would silently have no
// visible effect. ok is false when li isn't a table cell at all, or
// (a covered cell whose owner ID has gone stale, which retagTable's
// own unconditional clear-on-structural-change should make
// unreachable in practice) the owner can't be found.
func (d *Document) tableCellOwnerLi(li int) (ownerLi int, ok bool) {
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return 0, false
	}
	b := d.Blocks[li]
	if b.TableMergeOwner == "" {
		return li, true
	}
	for i := start; i < start+rows*cols; i++ {
		if d.Blocks[i].ID == b.TableMergeOwner {
			return i, true
		}
	}
	return 0, false
}

// SetTableCellBackground sets the primary cursor's own table cell's
// manual background override (see BlockMeta.TableCellBackground's own
// doc comment for the CellColorInherit/CellColorNone/preset-key
// three-way meaning) -- the context menu's own Cell Background
// submenu, scoped to just this one cell rather than SetTableScheme's
// whole-table reach. A no-op when the cursor isn't in a table cell.
func (d *Document) SetTableCellBackground(color string) {
	d.CollapseCursors()
	li, ok := d.tableCellOwnerLi(d.LineOf(d.Cursor))
	if !ok {
		return
	}
	d.Blocks[li].TableCellBackground = color
}

// SetTableCellBorderColor is SetTableCellBackground's own border
// counterpart, setting TableCellBorderColor instead.
func (d *Document) SetTableCellBorderColor(color string) {
	d.CollapseCursors()
	li, ok := d.tableCellOwnerLi(d.LineOf(d.Cursor))
	if !ok {
		return
	}
	d.Blocks[li].TableCellBorderColor = color
}

// TableTab moves the primary cursor to the next (or, backward, the
// previous) cell of the table it's currently in -- Tab/Shift+Tab's
// effect inside a table, wrapping a row's last cell to the next row's
// first (or the previous row's last, going backward). Tab from the
// table's very last cell appends a fresh row (InsertTableRow) and
// moves into its own first cell -- the same convention spreadsheets
// and Word/Google Docs tables use, so filling in a table can stay on
// the keyboard the whole way through without pre-sizing it first.
// Reports whether the cursor was in a table cell at all: false is the
// signal callers (main.gox's Tab handler) use to fall through to this
// app's other Tab behaviors (spell-check autocomplete, bullet indent).
//
// A cell a merge covers (TableMergeOwner set) is skipped over entirely
// while stepping -- a merge counts as one stop (its own owner), the
// same convention a spreadsheet or Word table's own Tab already takes:
// a covered cell was never independently reachable to begin with (see
// BlockMeta's own doc comment on TableMergeOwner), only visually part
// of its owner. Re-checked fresh on every step (not just once up
// front), since skipping several consecutive covered cells can run off
// the table's own last cell mid-stride, not just on the first step --
// that still appends a fresh row exactly as an ordinary last-cell Tab
// would, whose own first cell is never covered (retagTable clears
// merge state table-wide on any structural change).
func (d *Document) TableTab(backward bool) bool {
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return false
	}
	d.CollapseCursors()
	idx := li - start
	for {
		if backward {
			if idx == 0 {
				break // nowhere further back -- cell (0,0) can never be covered
			}
			idx--
		} else if idx+1 >= rows*cols {
			d.InsertTableRow(false)
			idx = rows * cols
			break
		} else {
			idx++
		}
		if d.Blocks[start+idx].TableMergeOwner == "" {
			break
		}
	}
	lines := d.LogicalLines()
	target := start + idx
	if target >= 0 && target < len(lines) {
		pos := lines[target].Start
		d.Cursor, d.Anchor = pos, pos
	}
	return true
}

// EffectiveTableSpan returns span if positive, else 1 -- the same
// "0/unset degrades to a sane default" footing EffectiveColumnGap
// (blocks.go) already establishes elsewhere, so every ordinary,
// never-merged cell's own zero-valued TableColSpan/TableRowSpan means
// exactly what it should: occupies exactly one column/row.
func EffectiveTableSpan(span int) int {
	if span <= 0 {
		return 1
	}
	return span
}

// MergeTableCells merges every cell within the rectangular range
// [row0,col0]..[row1,col1] (inclusive, either corner order accepted --
// normalized below) of the table the primary cursor's cell belongs to
// into one cell: the range's own top-left cell becomes the surviving
// "owner" (TableColSpan/TableRowSpan set to the range's own
// width/height), and every other cell in the range is marked covered
// (TableMergeOwner set to the owner's own ID) -- see BlockMeta's own
// doc comment on these three fields for what layout/rendering/
// navigation do with them afterward. Every covered cell's own text is
// appended to the owner's own text first (SoftLineBreak-joined, empty
// cells skipped), one original cell's content per line -- the same
// "each cell's content becomes its own line" convention Word's own
// Merge Cells uses, needing no new block-model concept beyond the soft
// break every table cell (NewlineSmart) already supports -- then
// cleared to empty. A no-op if the cursor isn't in a table cell, the
// range collapses to a single cell (nothing to merge), or the range
// touches a cell that's already part of a *different* merge (an owner
// or covered cell of its own) -- resolving overlapping merges
// correctly is real complexity a caller can sidestep entirely by
// splitting the conflicting merge first (SplitTableCell); silently
// doing something plausible-looking here would risk a corrupted grid
// far worse than a no-op.
func (d *Document) MergeTableCells(row0, col0, row1, col1 int) {
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	if row0 > row1 {
		row0, row1 = row1, row0
	}
	if col0 > col1 {
		col0, col1 = col1, col0
	}
	row0, row1 = Clamp(row0, 0, rows-1), Clamp(row1, 0, rows-1)
	col0, col1 = Clamp(col0, 0, cols-1), Clamp(col1, 0, cols-1)
	if row0 == row1 && col0 == col1 {
		return
	}
	for r := row0; r <= row1; r++ {
		for c := col0; c <= col1; c++ {
			b := d.Blocks[start+r*cols+c]
			if b.TableMergeOwner != "" || EffectiveTableSpan(b.TableColSpan) > 1 || EffectiveTableSpan(b.TableRowSpan) > 1 {
				return
			}
		}
	}

	d.CollapseCursors()
	ownerLi := start + row0*cols + col0
	ownerID := d.Blocks[ownerLi].ID

	// Read every cell's own current text before mutating anything --
	// the ReplaceRange calls below shift buffer positions as they go,
	// so every cell's own [Start,End) has to come from one snapshot
	// taken while the buffer still matches this range's own row/col
	// math, not re-fetched mid-loop.
	lines := d.LogicalLines()
	var parts []string
	if s := d.TextRange(lines[ownerLi].Start, lines[ownerLi].End); s != "" {
		parts = append(parts, s)
	}
	for r := row0; r <= row1; r++ {
		for c := col0; c <= col1; c++ {
			cli := start + r*cols + c
			if cli == ownerLi {
				continue
			}
			if s := d.TextRange(lines[cli].Start, lines[cli].End); s != "" {
				parts = append(parts, s)
			}
		}
	}
	merged := strings.Join(parts, string(SoftLineBreak))

	// Rewrite every cell in the range from highest buffer position to
	// lowest (the owner, at the range's own top-left, always last) so
	// each ReplaceRange call only ever touches positions at or above
	// its own target -- never invalidating a not-yet-processed cell's
	// still-lower position captured in lines above.
	for r := row1; r >= row0; r-- {
		for c := col1; c >= col0; c-- {
			cli := start + r*cols + c
			l := lines[cli]
			if cli == ownerLi {
				d.ReplaceRange(l.Start, l.End, merged)
			} else {
				d.ReplaceRange(l.Start, l.End, "")
			}
		}
	}

	d.Blocks[ownerLi].TableColSpan = col1 - col0 + 1
	d.Blocks[ownerLi].TableRowSpan = row1 - row0 + 1
	for r := row0; r <= row1; r++ {
		for c := col0; c <= col1; c++ {
			cli := start + r*cols + c
			if cli == ownerLi {
				continue
			}
			d.Blocks[cli].TableMergeOwner = ownerID
		}
	}
}

// SplitTableCell undoes MergeTableCells for the merge the primary
// cursor's cell belongs to -- either as the surviving owner or one of
// the cells it covers, so Split works from anywhere within a merged
// cell's own visual extent, matching where a user would actually click
// to select it (rendering draws the owner's box across the whole
// merged extent -- see main.gox's own table-drawing step). Resets the
// owner's own TableColSpan/TableRowSpan back to 1 and every covered
// cell's own TableMergeOwner back to "", restoring the dense grid's
// ordinary independent-cell shape. Every covered cell's own text stays
// empty -- whatever it held before the merge was already folded into
// the owner's own text (MergeTableCells) and isn't separately
// recoverable here without undo. A no-op if the cursor isn't in a
// table cell, or that cell is neither an owner nor covered by one.
func (d *Document) SplitTableCell() {
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	b := d.Blocks[li]
	ownerLi := li
	if b.TableMergeOwner != "" {
		found := false
		for i := start; i < start+rows*cols; i++ {
			if d.Blocks[i].ID == b.TableMergeOwner {
				ownerLi = i
				found = true
				break
			}
		}
		if !found {
			return
		}
	} else if EffectiveTableSpan(b.TableColSpan) <= 1 && EffectiveTableSpan(b.TableRowSpan) <= 1 {
		return
	}

	owner := d.Blocks[ownerLi]
	ownerRow, ownerCol := owner.TableRow, owner.TableCol
	rowSpan, colSpan := EffectiveTableSpan(owner.TableRowSpan), EffectiveTableSpan(owner.TableColSpan)
	d.Blocks[ownerLi].TableColSpan = 1
	d.Blocks[ownerLi].TableRowSpan = 1
	for r := ownerRow; r < ownerRow+rowSpan; r++ {
		for c := ownerCol; c < ownerCol+colSpan; c++ {
			i := start + r*cols + c
			if i == ownerLi {
				continue
			}
			d.Blocks[i].TableMergeOwner = ""
		}
	}

	d.CollapseCursors()
	lines := d.LogicalLines()
	pos := lines[ownerLi].Start
	d.Cursor, d.Anchor = pos, pos
}
