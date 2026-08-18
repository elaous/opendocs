//go:build cdp

package editor

// tables_cdp_test.go is the chromedp port of e2e/verify_tables.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestTablesEndToEndCDP mirrors verify_tables.ts: the Insert Table
// dialog, typing into cells with Tab/Shift+Tab navigating between
// them (including Tab from the last cell appending a fresh row),
// Enter inside a cell staying within that cell, Backspace at a cell's
// own start being a no-op, the canvas context menu's own table
// submenu (Insert/Delete Row/Column, Delete Table, Table Color), and
// View mode hiding that submenu entirely.
func TestTablesEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	insertTable := func(rows, cols string) {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-table", chromedp.ByID), chromedp.WaitVisible(`#table-panel:not(.hidden)`)); err != nil {
			t.Fatalf("opening Insert Table: %v", err)
		}
		setInputValueCDP(t, ed, "#table-rows", rows)
		setInputValueCDP(t, ed, "#table-cols", cols)
		if err := chromedp.Run(ed.ctx, chromedp.Click("#table-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking Insert: %v", err)
		}
	}
	rightClickCell := func() {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+30, b.Y+20, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the table cell: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking menu item %q: %v", label, err)
		}
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)

	// --- Insert Table: the toolbar button opens #table-panel. ---
	insertTable("2", "3")
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph",
		"Insert Table should add 2x3=6 table cells plus a trailing paragraph, got blocks=%s", field(state, "blocks"))

	// --- Tab moves forward through cells row-major; Shift+Tab moves
	// backward; Enter inside a cell inserts a soft break instead of
	// splitting the table's own block structure. ---
	typeTextCDP(t, ed, "a1")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "b1")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "c1")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "a2")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "x")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph",
		"Enter inside a cell must not add/remove blocks, got blocks=%s", field(state, "blocks"))
	checkCDP(t, strings.Contains(field(state, "text"), "a1") && strings.Contains(field(state, "text"), "b1") && strings.Contains(field(state, "text"), "c1"),
		"expected the first row's own typed text, got %q", field(state, "text"))

	pressKey(t, ed, kb.Tab, input.ModifierShift)
	typeTextCDP(t, ed, "B")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Shift+Tab: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, strings.Contains(field(state, "text"), "Bc1"),
		`Shift+Tab should have moved back to cell (0,2) ("c1"), got %q`, field(state, "text"))

	// --- Tab from the table's very last cell appends a fresh row and
	// moves into it. ---
	pressKey(t, ed, kb.Tab) // (0,2) -> (1,0)
	pressKey(t, ed, kb.Tab) // (1,0) -> (1,1)
	pressKey(t, ed, kb.Tab) // (1,1) -> (1,2), the table's last cell
	pressKey(t, ed, kb.Tab) // last cell -> appends row 2, lands in (2,0)
	typeTextCDP(t, ed, "z")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing z: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph",
		"Tab from the last cell should append a fresh row (3x3=9 cells now), got blocks=%s", field(state, "blocks"))
	checkCDP(t, strings.Contains(field(state, "text"), "z"),
		"expected \"z\" typed into the freshly appended row's first cell, got %q", field(state, "text"))

	// --- Backspace at a cell's own start must not merge it into the
	// previous cell. ---
	beforeBlocks := field(state, "blocks")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.Backspace)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Backspace: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == beforeBlocks,
		"Backspace at a cell's own start should be a no-op, got blocks=%s (was %s)", field(state, "blocks"), beforeBlocks)

	// --- The canvas context menu offers the table submenu when the
	// click lands on a cell. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	insertTable("2", "2")
	typeTextCDP(t, ed, "A1")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "B1")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "A2")
	pressKey(t, ed, kb.Tab)
	typeTextCDP(t, ed, "B2")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing all four cells: %v", err)
	}

	rightClickCell()
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	wantAll := []string{"Insert Row Above", "Insert Row Below", "Insert Column Left", "Insert Column Right", "Delete Row", "Delete Column", "Delete Table"}
	hasAll := true
	for _, want := range wantAll {
		found := false
		for _, i := range items {
			if strings.Contains(i, want) {
				found = true
			}
		}
		if !found {
			hasAll = false
		}
	}
	checkCDP(t, hasAll, "expected the table submenu's full action set, got %v", items)

	clickMenuItem("Insert Row Above")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph",
		"Insert Row Above should grow the table to 3x2=6 cells, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "\n\nA1\nB1\nA2\nB2\n",
		"Insert Row Above should add a blank 2-cell row before the existing content, got %q", field(state, "text"))

	rightClickCell()
	clickMenuItem("Delete Column")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,paragraph",
		"Delete Column should shrink the table to 3x1=3 cells, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "\nB1\nB2\n",
		"Delete Column should remove column A, leaving column B, got %q", field(state, "text"))

	rightClickCell()
	clickMenuItem("Delete Table")
	state = docStateCDP(t, ed)
	checkCDP(t, !strings.Contains(field(state, "blocks"), "tableCell"),
		"Delete Table should remove every table cell, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "",
		"Delete Table should leave the document empty (it was the table's only content), got %q", field(state, "text"))

	// --- Task #153: the table context menu's own Table Color submenu
	// applies one of a small fixed set of built-in color schemes to
	// the whole table at once, not just the clicked cell. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	insertTable("2", "2")

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableScheme") == "", "a freshly-inserted table should start on the Default scheme, got tableScheme=%s", field(state, "tableScheme"))

	rightClickCell()
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	wantSchemes := []string{"Table Color: Default", "Table Color: Banded Rows", "Table Color: Bordered"}
	hasAll = true
	for _, want := range wantSchemes {
		found := false
		for _, i := range items {
			if strings.Contains(i, want) {
				found = true
			}
		}
		if !found {
			hasAll = false
		}
	}
	checkCDP(t, hasAll, "expected the Table Color submenu's own three built-in presets, got %v", items)

	clickMenuItem("Table Color: Banded Rows")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableScheme") == "banded", "Table Color: Banded Rows should set tableScheme=banded, got %s", field(state, "tableScheme"))

	// Applies to the *whole* table, not just the cell that was
	// clicked: Tab to a different cell and confirm it reports the
	// same scheme.
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Tab)
	pressKey(t, ed, kb.Tab)
	pressKey(t, ed, kb.Tab) // now on the table's 4th cell
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableScheme") == "banded", "every cell should share one table-wide scheme, got tableScheme=%s on a different cell", field(state, "tableScheme"))

	rightClickCell()
	clickMenuItem("Table Color: Default")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableScheme") == "", "Table Color: Default should clear tableScheme back to \"\", got %s", field(state, "tableScheme"))

	// --- View mode hides the table submenu's mutating actions
	// entirely, the same posture the image submenu takes. ---
	insertTable("1", "1")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("entering View mode: %v", err)
	}
	rightClickCell()
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Delete Table") {
			found = true
		}
	}
	checkCDP(t, !found, "View mode should hide the table submenu entirely, not just disable it")
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
		t.Fatalf("closing the context menu via the backdrop: %v", err)
	}
	waitForConditionCDP(t, ed, `document.querySelector('.canvas-contextmenu') === null`, 5*time.Second)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("leaving View mode: %v", err)
	}

	reportCDP(t, ed)
}

// TestTableMergeSplitEndToEndCDP drives cell merge/split end to end
// through the real UI: dragging across a rectangular range of cells,
// the context menu's own Merge Cells action (only offered once a real
// drag range is settled), and Split Cell undoing it. Column x
// coordinates (150/400/600) are derived from this app's own default
// page geometry (816px Letter width, 96px margins, contentWidth=624
// -- see model.PageDimensions/EffectiveMarginLeft): a 1x3 table's own
// 3 equal columns are exactly 208px each, so column 0 spans
// document-local x=[96,304), column 1 x=[304,512), column 2
// x=[512,720) -- interior points x=150/400/600 land safely inside
// each. The row's own y coordinate (20) is empirically probed, not
// derived the same way: HitTest's always-snap-to-closest behavior
// (see pointerNearChar's own doc comment, canvasgeom.go) means a
// naive "row 0 must span roughly [marginTop, marginTop+lineHeight)"
// assumption is wrong -- a throwaway coordinate sweep against this
// exact 1x3 table found row 0 actually resolves for any y up to ~88
// and snaps to the trailing paragraph below the table from y=90
// onward, well short of the 96px top margin a naive calculation would
// predict. canvasLocal (canvasgeom.go) maps viewport (b.X+dx, b.Y+dy)
// to document-local (dx, dy) exactly at the default zoom=1 this test
// never changes. Deliberately a single row (not a 2-row table):
// clicking into any row but the first is a real, separately confirmed
// pre-existing HitTest gap (unrelated to cell merge/split -- see
// docs/ROADMAP.md's own entry), so this test only exercises a
// same-row, multi-column drag to stay clear of it.
func TestTableMergeSplitEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	insertTable := func(rows, cols string) {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-table", chromedp.ByID), chromedp.WaitVisible(`#table-panel:not(.hidden)`)); err != nil {
			t.Fatalf("opening Insert Table: %v", err)
		}
		setInputValueCDP(t, ed, "#table-rows", rows)
		setInputValueCDP(t, ed, "#table-cols", cols)
		if err := chromedp.Run(ed.ctx, chromedp.Click("#table-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking Insert: %v", err)
		}
	}
	openMenuAt := func(x, y float64) {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking at (%v, %v): %v", x, y, err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking menu item %q: %v", label, err)
		}
	}
	closeMenu := func() {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
			t.Fatalf("closing the context menu via the backdrop: %v", err)
		}
		waitForConditionCDP(t, ed, `document.querySelector('.canvas-contextmenu') === null`, 5*time.Second)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	insertTable("1", "3")

	// --- A plain click with no drag has nothing to merge. ---
	openMenuAt(b.X+150, b.Y+20)
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Merge Cells") {
			found = true
		}
	}
	checkCDP(t, !found, "expected no Merge Cells item without an actual drag, got items=%v", items)
	closeMenu()

	// --- Drag from cell (0,0) to cell (0,1) -- columns 0-1 of the
	// table's own single row -- then merge, leaving column 2 alone. ---
	dragSelectCDP(t, ed, b.X+150, b.Y+20, b.X+400, b.Y+20)
	openMenuAt(b.X+150, b.Y+20)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Merge Cells") {
			found = true
		}
	}
	checkCDP(t, found, "expected Merge Cells to appear after a real 2-column drag, got items=%v", items)
	clickMenuItem("Merge Cells")

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,tableCell,paragraph",
		"merging must not add or remove blocks, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "tableColSpan") == "2", "expected the owner's own tableColSpan=2, got %s", field(state, "tableColSpan"))
	checkCDP(t, field(state, "tableRowSpan") == "1", "expected the owner's own tableRowSpan=1 (never row-merged), got %s", field(state, "tableRowSpan"))

	// --- Column 2, never touched by the merge, must still be its own
	// ordinary, independently reachable cell. ---
	openMenuAt(b.X+600, b.Y+20)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Split Cell") {
			found = true
		}
	}
	checkCDP(t, !found, "expected no Split Cell on the untouched third column, got items=%v", items)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableColSpan") == "1", "expected column 2's own tableColSpan=1 (untouched by the merge), got %s", field(state, "tableColSpan"))
	closeMenu()

	// --- Split Cell undoes it: back to 3 independent, unmerged cells. ---
	openMenuAt(b.X+150, b.Y+20)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Split Cell") {
			found = true
		}
	}
	checkCDP(t, found, "expected Split Cell to appear on a merged cell, got items=%v", items)
	clickMenuItem("Split Cell")

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableColSpan") == "1", "expected tableColSpan back to 1 after Split Cell, got %s", field(state, "tableColSpan"))
	checkCDP(t, field(state, "tableRowSpan") == "1", "expected tableRowSpan back to 1 after Split Cell, got %s", field(state, "tableRowSpan"))

	openMenuAt(b.X+150, b.Y+20)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Split Cell") {
			found = true
		}
	}
	checkCDP(t, !found, "expected Split Cell to disappear again on an ordinary, unmerged cell, got items=%v", items)
	closeMenu()

	reportCDP(t, ed)
}

// TestTableCellStylingEndToEndCDP drives per-cell background/border
// styling end to end through the real UI: the context menu's own Cell
// Background/Cell Border submenus (one item per model.CellColorOptions
// entry), confirming a choice lands only on the clicked cell -- not
// the whole table, unlike Table Color -- and that "None" is offered
// and works too. Reuses TestTableMergeSplitEndToEndCDP's own 1x3-table/
// y=20 geometry (see that test's own doc comment for why those exact
// coordinates, not a naive margin-based guess, are correct here).
func TestTableCellStylingEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	insertTable := func(rows, cols string) {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-table", chromedp.ByID), chromedp.WaitVisible(`#table-panel:not(.hidden)`)); err != nil {
			t.Fatalf("opening Insert Table: %v", err)
		}
		setInputValueCDP(t, ed, "#table-rows", rows)
		setInputValueCDP(t, ed, "#table-cols", cols)
		if err := chromedp.Run(ed.ctx, chromedp.Click("#table-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking Insert: %v", err)
		}
	}
	openMenuAt := func(x, y float64) {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking at (%v, %v): %v", x, y, err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking menu item %q: %v", label, err)
		}
	}
	closeMenu := func() {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
			t.Fatalf("closing the context menu via the backdrop: %v", err)
		}
		waitForConditionCDP(t, ed, `document.querySelector('.canvas-contextmenu') === null`, 5*time.Second)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	insertTable("1", "3")

	// --- Cell Background/Cell Border offer every preset, "None"
	// included. ---
	openMenuAt(b.X+150, b.Y+20)
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	wantAll := []string{"Cell Background: None", "Cell Background: Gray", "Cell Background: Blue", "Cell Background: Green", "Cell Background: Yellow", "Cell Background: Red", "Cell Background: Purple",
		"Cell Border: None", "Cell Border: Gray", "Cell Border: Blue", "Cell Border: Green", "Cell Border: Yellow", "Cell Border: Red", "Cell Border: Purple"}
	hasAll := true
	for _, want := range wantAll {
		found := false
		for _, i := range items {
			if strings.Contains(i, want) {
				found = true
			}
		}
		if !found {
			hasAll = false
		}
	}
	checkCDP(t, hasAll, "expected every Cell Background/Cell Border preset, got %v", items)

	// --- Choosing Cell Background: Blue lands only on this cell. ---
	clickMenuItem("Cell Background: Blue")
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "tableCellBackground") == "blue", "expected tableCellBackground=blue on cell (0,0), got %s", field(state, "tableCellBackground"))
	checkCDP(t, field(state, "tableCellBorderColor") == "", "expected tableCellBorderColor untouched by a background-only change, got %s", field(state, "tableCellBorderColor"))

	openMenuAt(b.X+400, b.Y+20) // cell (0,1), never touched
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableCellBackground") == "", "expected cell (0,1)'s own tableCellBackground to stay untouched (\"\"), got %s", field(state, "tableCellBackground"))
	closeMenu()

	// --- Cell Border: Green, on the same cell (0,0), stacks with the
	// background chosen above rather than replacing it. ---
	openMenuAt(b.X+150, b.Y+20)
	clickMenuItem("Cell Border: Green")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableCellBackground") == "blue", "expected tableCellBackground to survive a border-only change, got %s", field(state, "tableCellBackground"))
	checkCDP(t, field(state, "tableCellBorderColor") == "green", "expected tableCellBorderColor=green on cell (0,0), got %s", field(state, "tableCellBorderColor"))

	// --- Cell Background: None explicitly clears it back off (distinct
	// from "" -- see BlockMeta.TableCellBackground's own doc comment). ---
	openMenuAt(b.X+150, b.Y+20)
	clickMenuItem("Cell Background: None")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "tableCellBackground") == "none", "expected tableCellBackground=none after choosing None, got %s", field(state, "tableCellBackground"))

	reportCDP(t, ed)
}
