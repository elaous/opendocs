//go:build cdp

package editor

// grammarcheck_cdp_test.go is the chromedp port of
// e2e/verify_grammarcheck.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestGrammarCheckEndToEndCDP mirrors verify_grammarcheck.ts:
// #doc-state's own grammarRanges field flags a repeated word, extra
// spaces, and a missing capital after a sentence-ending period; the
// canvas context menu's own single "Fix: ..." item applies the right
// replacement for each; the Settings panel's own "Grammar check"
// checkbox round-trips and actually gates the squiggle; and View mode
// hides the Fix item like every other mutating context-menu action.
func TestGrammarCheckEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	cursorPos := func() (x, y float64) {
		state := docStateCDP(t, ed)
		cx, _ := strconv.Atoi(field(state, "cursorX"))
		cy, _ := strconv.Atoi(field(state, "cursorY"))
		return b.X + float64(cx), b.Y + float64(cy) + 5
	}
	openContextMenu := func(rightClickAt func() (float64, float64)) {
		x, y := rightClickAt()
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the canvas: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking menu item %q: %v", label, err)
		}
	}

	// --- Flagging: repeated word, extra spaces, missing
	// capitalization. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "I saw the the dog.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarCheckEnabled") == "true", "grammar checking should default to on")
	checkCDP(t, field(state, "grammarRanges") == "9-13", `expected " the" (indices 9-13) flagged as repeated, got grammarRanges=%s`, field(state, "grammarRanges"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello  world")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarRanges") == "5-7", "expected the double space (indices 5-7) flagged, got grammarRanges=%s", field(state, "grammarRanges"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Hello world. this is wrong.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarRanges") == "13-14", `expected "t" (index 13) flagged for capitalization, got grammarRanges=%s`, field(state, "grammarRanges"))

	// --- Context menu: a single "Fix: ..." item, applying the exact
	// replacement grammar.go's own rule computed. ---
	pressKey(t, ed, kb.Home)
	for range 14 {
		pressKey(t, ed, kb.ArrowRight) // land inside "this"
	}
	openContextMenu(cursorPos)
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Fix: Sentence should start with a capital letter") {
			found = true
		}
	}
	checkCDP(t, found, "expected the capitalization Fix item, got %v", items)

	clickMenuItem("Fix: Sentence should start with a capital letter")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after applying the fix: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Hello world. This is wrong.", `Fix should capitalize "this", got %q`, field(state, "text"))
	checkCDP(t, field(state, "grammarRanges") == "", "no more issues after applying the fix, got grammarRanges=%s", field(state, "grammarRanges"))

	// Repeated-word Fix deletes the duplicate rather than replacing it
	// with anything.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a big big dog")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	pressKey(t, ed, kb.Home)
	for range 7 {
		pressKey(t, ed, kb.ArrowRight) // land inside the second "big"
	}
	openContextMenu(cursorPos)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Fix: Repeated word") {
			found = true
		}
	}
	checkCDP(t, found, "expected the repeated-word Fix item, got %v", items)
	clickMenuItem("Fix: Repeated word")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after applying the fix: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "a big dog", "Fix should remove the repeated word, got %q", field(state, "text"))

	// --- View mode: the Fix item mutates, so it's hidden. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "the the dog")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("enabling View mode: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for range 5 {
		pressKey(t, ed, kb.ArrowRight)
	}
	openContextMenu(cursorPos)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Fix:") {
			found = true
		}
	}
	checkCDP(t, !found, "View mode should hide the grammar Fix item, got %v", items)
	// A raw coordinate click at (5,5), not a node-centered
	// chromedp.Click: the backdrop is position:fixed/inset:0 (the
	// whole viewport), and the context menu itself renders on top of
	// it with a higher z-index -- clicking the backdrop's own computed
	// center can land on the menu instead (which does nothing, since
	// the menu isn't listening there). (5,5) mirrors
	// verify_grammarcheck.ts's own deliberate choice of the one corner
	// guaranteed never covered by the menu, whatever its own
	// size/position.
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
		t.Fatalf("closing the context menu: %v", err)
	}
	// chromedp.Poll, not WaitNotVisible: closeCanvasContextMenu
	// (canvascontextmenu.go) clears its own root container's
	// InnerHTML entirely on close -- the menu/backdrop are fully
	// removed from the DOM, not just hidden -- so a selector-based
	// wait like WaitNotVisible(".canvas-contextmenu") ends up
	// searching for a selector matching zero nodes, which never
	// resolves (the same "selector stops matching entirely" hang
	// templates_cdp_test.go's own doc comment already documents for
	// WaitNotVisible, hit here in its "element removed outright"
	// form rather than that one's "class-toggled hidden" form).
	var menuClosed bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.querySelector('.canvas-contextmenu') === null`,
		&menuClosed, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the context menu to close: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("disabling View mode: %v", err)
	}

	// --- Settings panel: "Grammar check" checkbox round-trips and
	// actually gates grammarRanges. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "the the dog")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarRanges") != "", "sanity check: the repeated word should be flagged before disabling")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	var enabledInitially bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.getElementById('settings-grammar-check-enabled').checked`, &enabledInitially)); err != nil {
		t.Fatalf("reading the checkbox: %v", err)
	}
	checkCDP(t, enabledInitially, "Grammar check should default to checked in the Settings panel")
	setCheckboxCDP(t, ed, "#settings-grammar-check-enabled", false)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarCheckEnabled") == "false", "unchecking Grammar check in Settings should turn it off")
	checkCDP(t, field(state, "grammarRanges") == "", "grammarRanges should be empty once disabled, got %s", field(state, "grammarRanges"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	var enabledAfterDisable bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.getElementById('settings-grammar-check-enabled').checked`, &enabledAfterDisable)); err != nil {
		t.Fatalf("reading the checkbox: %v", err)
	}
	checkCDP(t, !enabledAfterDisable, "reopening Settings should show the persisted unchecked state")
	setCheckboxCDP(t, ed, "#settings-grammar-check-enabled", true)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "grammarCheckEnabled") == "true", "re-checking Grammar check in Settings should turn it back on")
	checkCDP(t, field(state, "grammarRanges") != "", "the repeated word should be flagged again once re-enabled")

	reportCDP(t, ed)
}
