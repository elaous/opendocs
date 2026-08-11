//go:build cdp

package editor

// tags_cdp_test.go is the chromedp port of e2e/verify_tags.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestTagsEndToEndCDP mirrors verify_tags.ts: the toolbar's Tag button
// tags every block the current selection spans, the canvas context
// menu's own "Clear Tag" item removes it, and the document manager's
// own per-document tags (Edit Tags… context menu item, tag chips on
// each card, and the tag filter dropdown) work end to end.
func TestTagsEndToEndCDP(t *testing.T) {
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
		cx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
		cy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
		return b.X + cx - 5, b.Y + cy - 5
	}
	rightClickCanvas := func(x, y float64) {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the canvas: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickCanvasMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking canvas context menu item %q: %v", label, err)
		}
	}
	closeCanvasMenuAtCorner := func() {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
			t.Fatalf("closing the context menu: %v", err)
		}
		waitForConditionCDP(t, ed, `document.querySelector('.canvas-contextmenu') === null`, 5*time.Second)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)

	// --- No tag on a fresh block. ---
	typeTextCDP(t, ed, "Intro paragraph")
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "", "expected no block tag yet, got %q", field(state, "blockTag"))

	// --- Toolbar Tag button, prefilled empty, sets a tag. ---
	ed.setNextDialog(true, "Chapter1")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-tag", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the Tag toolbar button: %v", err)
	}
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "Chapter1", "expected blockTag=Chapter1, got %s", field(state, "blockTag"))

	// --- Re-opening the prompt is prefilled with the current tag, and
	// dismissing it (Cancel) leaves the tag unchanged -- not cleared. ---
	ed.setNextDialog(false, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-tag", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("re-clicking the Tag toolbar button: %v", err)
	}
	refocusCDP(t, ed)
	checkCDP(t, ed.lastDialogDefaultValue() == "Chapter1", `expected the prompt prefilled with "Chapter1", got %q`, ed.lastDialogDefaultValue())
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "Chapter1", "Cancel should not clear an existing tag")

	// --- The canvas context menu's own "Clear Tag" item removes it. ---
	cx, cy := cursorPos()
	rightClickCanvas(cx, cy)
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Clear Tag") {
			found = true
		}
	}
	checkCDP(t, found, "expected \"Clear Tag\" on a right-click over a tagged paragraph, got %v", items)
	clickCanvasMenuItem("Clear Tag")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Clear Tag: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "", "expected the tag cleared, got %s", field(state, "blockTag"))

	// --- A right-click on an untagged paragraph offers no Clear Tag. ---
	rightClickCanvas(cx, cy)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Clear Tag") {
			found = true
		}
	}
	checkCDP(t, !found, "an untagged paragraph should not offer Clear Tag")
	closeCanvasMenuAtCorner()

	// --- Tagging a selection spanning two blocks tags both. ---
	refocusCDP(t, ed)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
	typeTextCDP(t, ed, "First\nSecond")
	pressKey(t, ed, kb.ArrowUp)                        // end of "First" (clamped)
	pressKey(t, ed, kb.ArrowLeft)                      // "Fi|rst"
	pressKey(t, ed, kb.ArrowLeft)                      // "F|irst"
	pressKey(t, ed, kb.ArrowDown, input.ModifierShift) // extends into "Se|cond"
	ed.setNextDialog(true, "Span")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-tag", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("tagging the two-block selection: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowUp) // block 0 ("First")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "Span", "expected block 0's own tag Span, got %s", field(state, "blockTag"))
	pressKey(t, ed, kb.ArrowDown) // block 1 ("Second")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockTag") == "Span", "expected block 1's own tag Span, got %s", field(state, "blockTag"))

	// --- View mode hides the Tag toolbar button's effect and the
	// Clear Tag context menu item. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("entering View mode: %v", err)
	}
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-tag"), "View mode should disable the Tag toolbar button")
	state = docStateCDP(t, ed)
	vx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	vy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickCanvas(b.X+vx+5, b.Y+vy-5)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found = false
	for _, i := range items {
		if strings.Contains(i, "Clear Tag") {
			found = true
		}
	}
	checkCDP(t, !found, "View mode should hide Clear Tag entirely")
	closeCanvasMenuAtCorner()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("leaving View mode: %v", err)
	}

	// --- Document tags: a fresh document starts untagged. ---
	refocusCDP(t, ed)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
	typeTextCDP(t, ed, "Tagged Doc")
	time.Sleep(1700 * time.Millisecond) // autosave debounce

	openDocManager := func() {
		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-open", chromedp.ByID),
		); err != nil {
			t.Fatalf("opening File > Open: %v", err)
		}
	}
	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document manager's own cards: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".docmanager-tag") == 0, "a fresh document should have no tag chips yet")

	// --- Edit Tags… (right-click card) sets the document's own tags,
	// which then render as chips. ---
	rightClickCard := func(title string) {
		cardBox := boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", title)
		if cardBox == nil {
			t.Fatalf("no docmanager-card found with title %q", title)
		}
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(cardBox.X+cardBox.W/2, cardBox.Y+cardBox.H/2, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the %q card: %v", title, err)
		}
	}
	clickEditTags := func() {
		xpath := `//*[@id="docmanager-contextmenu"]//button[contains(text(),"Edit Tags")]`
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(xpath), chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking Edit Tags…: %v", err)
		}
	}

	rightClickCard("Tagged Doc")
	ed.setNextDialog(true, "Work, Draft")
	clickEditTags()
	waitForConditionCDP(t, ed, `document.querySelectorAll('.docmanager-tag').length >= 2`, 5*time.Second)
	chipTexts := allTextContentsCDP(t, ed, ".docmanager-tag")
	hasWork, hasDraft := false, false
	for _, c := range chipTexts {
		if c == "Work" {
			hasWork = true
		}
		if c == "Draft" {
			hasDraft = true
		}
	}
	checkCDP(t, hasWork && hasDraft, "expected Work/Draft chips, got %v", chipTexts)

	// --- Cancelling a re-opened Edit Tags… prompt leaves tags
	// unchanged -- same Cancel-is-a-no-op posture the block Tag prompt
	// takes. ---
	rightClickCard("Tagged Doc")
	ed.setNextDialog(false, "")
	clickEditTags()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after cancelling Edit Tags…: %v", err)
	}
	checkCDP(t, ed.lastDialogDefaultValue() == "Work, Draft", `expected the prompt prefilled with "Work, Draft", got %q`, ed.lastDialogDefaultValue())
	checkCDP(t, countCDP(t, ed, ".docmanager-tag") == 2, "Cancel should not clear the document's own tags")

	// --- The tag filter dropdown offers every tag in use, and narrows
	// the grid to just matching documents. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-new", chromedp.ByID)); err != nil { // an untagged second document
		t.Fatalf("clicking New Document: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('docmanager-panel').classList.contains('hidden')`, 5*time.Second)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	typeTextCDP(t, ed, "Untagged Doc")
	time.Sleep(1700 * time.Millisecond)
	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document manager's own cards: %v", err)
	}

	filterOptions := allTextContentsCDP(t, ed, "#docmanager-tag-filter option")
	hasWork, hasDraft = false, false
	for _, o := range filterOptions {
		if o == "Work" {
			hasWork = true
		}
		if o == "Draft" {
			hasDraft = true
		}
	}
	checkCDP(t, hasWork && hasDraft, "expected Work/Draft in the tag filter, got %v", filterOptions)

	selectOptionCDP(t, ed, "#docmanager-tag-filter", "Work")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	visibleBox := boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Tagged Doc")
	checkCDP(t, visibleBox != nil, "filtering by Work should still show the tagged document")
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 1, "filtering by Work should hide the untagged document")

	selectOptionCDP(t, ed, "#docmanager-tag-filter", "")
	waitForCountCDP(t, ed, ".docmanager-card", 2, 5*time.Second)

	reportCDP(t, ed)
}
