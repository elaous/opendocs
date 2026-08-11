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
