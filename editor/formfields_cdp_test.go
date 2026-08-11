//go:build cdp

package editor

// formfields_cdp_test.go is the chromedp port of e2e/verify_formfields.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strconv"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// canvasCursorStyleCDP reads #editor-canvas's own inline style.cursor
// -- the chromedp counterpart of verify_formfields.ts's own
// canvasCursor().
func canvasCursorStyleCDP(t *testing.T, ed *cdpEditor) string {
	t.Helper()
	var s string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.getElementById('editor-canvas').style.cursor`, &s)); err != nil {
		t.Fatalf("canvasCursorStyleCDP: %v", err)
	}
	return s
}

// TestFormFieldsEndToEndCDP mirrors verify_formfields.ts: the Insert
// Form Field dialog really inserts a BlockFormField with the
// properties entered (and shows/hides the right property group per
// type), and fill mode really lets a click on an already-inserted
// field set its value -- a prompt for text/number, an immediate
// toggle for checkbox, an immediate cycle for select.
func TestFormFieldsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	openFormFieldPanel := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-formfield", chromedp.ByID), chromedp.WaitVisible(`#formfield-panel:not(.hidden)`)); err != nil {
			t.Fatalf("opening the Insert Form Field panel: %v", err)
		}
	}
	// toCursorOntoField: InsertFormField (and a fill-mode click) leave
	// the cursor on the paragraph right after the field -- one
	// ArrowUp lands it back on the field's own line.
	toCursorOntoField := func() { pressKey(t, ed, kb.ArrowUp) }

	// --- Insert dialog: property-group visibility follows the type
	// <select>, and Insert really applies every property entered. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	openFormFieldPanel()
	checkCDP(t, isVisibleCDP(t, ed, "#formfield-group-text"), "the text property group should be visible by default (type starts on Text)")
	checkCDP(t, !isVisibleCDP(t, ed, "#formfield-group-number"), "the number property group should be hidden while type is Text")
	checkCDP(t, !isVisibleCDP(t, ed, "#formfield-group-select"), "the select property group should be hidden while type is Text")

	selectOptionCDP(t, ed, "#formfield-type", "number")
	checkCDP(t, isVisibleCDP(t, ed, "#formfield-group-number"), "the number property group should show once type is Number")
	checkCDP(t, !isVisibleCDP(t, ed, "#formfield-group-text"), "the text property group should hide once type is Number")

	selectOptionCDP(t, ed, "#formfield-type", "select")
	checkCDP(t, isVisibleCDP(t, ed, "#formfield-group-select"), "the select property group should show once type is Select")
	checkCDP(t, !isVisibleCDP(t, ed, "#formfield-group-number"), "the number property group should hide once type is Select")

	selectOptionCDP(t, ed, "#formfield-type", "text")
	setInputValueCDP(t, ed, "#formfield-label", "Name")
	setInputValueCDP(t, ed, "#formfield-placeholder", "e.g. Jane Doe")
	setInputValueCDP(t, ed, "#formfield-maxlen", "5")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "formField,paragraph", "expected a formField block plus a trailing paragraph, got blocks=%s", field(state, "blocks"))

	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldType") == "text", "expected formFieldType=text, got %s", field(state, "formFieldType"))
	checkCDP(t, field(state, "formFieldValue") == "", "a freshly inserted field should have no value yet, got %q", field(state, "formFieldValue"))

	// A label left empty is rejected outright.
	openFormFieldPanel()
	setInputValueCDP(t, ed, "#formfield-label", "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert with an empty label: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "formField,paragraph", "an unlabeled Insert should be rejected, leaving the document unchanged")

	// --- Fill mode: checkbox toggles immediately on click, no dialog. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	openFormFieldPanel()
	selectOptionCDP(t, ed, "#formfield-type", "checkbox")
	setInputValueCDP(t, ed, "#formfield-label", "Subscribe")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)

	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldType") == "checkbox", "expected formFieldType=checkbox, got %s", field(state, "formFieldType"))
	checkCDP(t, field(state, "formFieldChecked") == "false", "a freshly inserted checkbox should start unchecked")

	// --- Task #229's own fix: with Fill Mode off, hovering a form
	// field shows a not-allowed cursor instead of silently doing
	// nothing. ---
	fieldX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	fieldY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	b = canvasBoxCDP(t, ed) // re-fetch: the canvas's own on-page position can drift after panels open/close
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+fieldX+5, b.Y+fieldY)); err != nil {
		t.Fatalf("hovering the field: %v", err)
	}
	checkCDP(t, canvasCursorStyleCDP(t, ed) == "not-allowed", "hovering a form field with Fill Mode off should show a not-allowed cursor")
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+300, b.Y+300)); err != nil {
		t.Fatalf("moving off the field: %v", err)
	}
	checkCDP(t, canvasCursorStyleCDP(t, ed) != "not-allowed", "moving off the field should clear the not-allowed cursor")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning on Fill Mode: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-form-fill-mode", "active"), "the Fill Mode button should show pressed once turned on")

	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+fieldX+5, b.Y+fieldY)); err != nil {
		t.Fatalf("re-hovering the field: %v", err)
	}
	checkCDP(t, canvasCursorStyleCDP(t, ed) != "not-allowed", "the not-allowed cursor should not show once Fill Mode is on -- the field is actually clickable now")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10) // the checkbox field, row 0
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldChecked") == "true", "a fill-mode click on a checkbox should toggle it checked")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldChecked") == "false", "a second fill-mode click should toggle the checkbox back off")

	// clearDoc's own initial click is an ordinary left-click too --
	// with fill mode still on and a form field still sitting at row 0,
	// that click would fill the field instead of placing the cursor
	// clearDoc's own Ctrl+A/Backspace assumes is there. So fill mode
	// comes off before every clearDoc below, and back on right after
	// each section's own Insert.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning off Fill Mode: %v", err)
	}

	// --- Fill mode: select cycles through its own options on each
	// click, wrapping back to the first after the last. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	openFormFieldPanel()
	selectOptionCDP(t, ed, "#formfield-type", "select")
	setInputValueCDP(t, ed, "#formfield-label", "Size")
	setInputValueCDP(t, ed, "#formfield-options", "S, M, L")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldType") == "select", "expected formFieldType=select, got %s", field(state, "formFieldType"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning on Fill Mode: %v", err)
	}

	for _, want := range []string{"S", "M", "L", "S"} {
		clickCanvasCDP(t, ed, b.X+10, b.Y+10)
		toCursorOntoField()
		state = docStateCDP(t, ed)
		checkCDP(t, field(state, "formFieldValue") == want, "expected the select field to cycle to %s, got %s", want, field(state, "formFieldValue"))
	}

	// --- Fill mode: text prompts for a value; a cancelled/blank
	// prompt leaves the prior value untouched. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning off Fill Mode: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	openFormFieldPanel()
	setInputValueCDP(t, ed, "#formfield-label", "Name")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldType") == "text", "expected formFieldType=text, got %s", field(state, "formFieldType"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning on Fill Mode: %v", err)
	}

	ed.setNextDialog(true, "Alice")
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldValue") == "Alice", "expected the text field's value to be set via the prompt, got %s", field(state, "formFieldValue"))

	ed.setNextDialog(false, "")
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldValue") == "Alice", "a cancelled prompt should leave the field's own prior value unchanged")

	// --- Fill mode: number clamps an out-of-range value to the
	// configured Min/Max rather than rejecting it. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning off Fill Mode: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	openFormFieldPanel()
	selectOptionCDP(t, ed, "#formfield-type", "number")
	setInputValueCDP(t, ed, "#formfield-label", "Age")
	setInputValueCDP(t, ed, "#formfield-min", "0")
	setInputValueCDP(t, ed, "#formfield-max", "120")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#formfield-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('formfield-panel').classList.contains('hidden')`, 5*time.Second)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldType") == "number", "expected formFieldType=number, got %s", field(state, "formFieldType"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning on Fill Mode: %v", err)
	}

	ed.setNextDialog(true, "999")
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	toCursorOntoField()
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "formFieldValue") == "120", "expected an out-of-range number to clamp to Max 120, got %s", field(state, "formFieldValue"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-form-fill-mode", chromedp.ByID)); err != nil {
		t.Fatalf("turning off Fill Mode: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-form-fill-mode", "active"), "the Fill Mode button should no longer show pressed once turned off")

	reportCDP(t, ed)
}
