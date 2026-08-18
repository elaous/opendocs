//go:build js && wasm

package editor

// tableCellDragState tracks an in-progress (or just-settled) click-drag
// across a table's own cells -- selecting a rectangular range the way a
// spreadsheet does, mousedown to mouseup (wire.go), as the anchor for
// MergeTableCells (canvascontextmenu.go's own "Merge Cells" action).
// tableStart is the table's own first-block index (TableBoundsAt's own
// start), captured so a drag can never be mistaken for one in a
// different table sharing the same row/col numbers; start/cur Row/Col
// are the drag's own two corners, in whichever order the drag actually
// ran (normalized by tableDragRange/tableCellInDragRange below).
// Unlike dragFrame (cleared on MouseUp), this persists after the mouse
// button is released so the context menu can still read the settled
// range -- cleared only by the next MouseDown that doesn't land in the
// same table, or Escape.
type tableCellDragState struct {
	tableStart         int
	startRow, startCol int
	curRow, curCol     int
}

// tableDragRange normalizes ed.tableCellDrag into an inclusive
// [row0,col0]..[row1,col1] rectangle for the table starting at
// tableStart -- ok is false when there's no active/settled drag for
// that table at all, or it never grew past a single cell (an ordinary
// click that was never dragged has nothing to merge). Used by
// canvascontextmenu.go to decide whether "Merge Cells" applies and
// what range to pass MergeTableCells.
func (ed *editor) tableDragRange(tableStart int) (row0, col0, row1, col1 int, ok bool) {
	d := ed.tableCellDrag
	if d == nil || d.tableStart != tableStart {
		return 0, 0, 0, 0, false
	}
	row0, row1 = d.startRow, d.curRow
	if row0 > row1 {
		row0, row1 = row1, row0
	}
	col0, col1 = d.startCol, d.curCol
	if col0 > col1 {
		col0, col1 = col1, col0
	}
	if row0 == row1 && col0 == col1 {
		return 0, 0, 0, 0, false
	}
	return row0, col0, row1, col1, true
}

// tableCellInDragRange reports whether (row, col) of the table starting
// at tableStart falls within the in-progress or settled drag range --
// used by drawBlockDecorations's own highlight overlay to paint every
// cell the range currently covers. Unlike tableDragRange, this reports
// true even for a single-cell "range" that hasn't grown into a real
// multi-cell one yet: an in-progress drag should visibly track the
// pointer from the very first cell touched, the same way a spreadsheet
// highlights its own active cell before a drag extends the selection
// any further.
func (ed *editor) tableCellInDragRange(tableStart, row, col int) bool {
	d := ed.tableCellDrag
	if d == nil || d.tableStart != tableStart {
		return false
	}
	row0, row1 := d.startRow, d.curRow
	if row0 > row1 {
		row0, row1 = row1, row0
	}
	col0, col1 := d.startCol, d.curCol
	if col0 > col1 {
		col0, col1 = col1, col0
	}
	return row >= row0 && row <= row1 && col >= col0 && col <= col1
}
