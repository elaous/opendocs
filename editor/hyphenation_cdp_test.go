//go:build cdp

package editor

// hyphenation_cdp_test.go is the chromedp port of
// e2e/verify_hyphenation.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestHyphenationEndToEndCDP mirrors verify_hyphenation.ts: on-request,
// selection-scoped hyphenation (CharFormat.Hyphenatable) -- #doc-state's
// own hyphens field confirms a long word narrowed into a tight column
// only gets a hyphenated break once its own text has been marked via
// the canvas context menu's "Hyphenate" action, never automatically
// and never for text that was never selected when it was invoked;
// toggling again turns it back off; marking is scoped to exactly the
// selected range, not the whole document; no selection means no
// Hyphenate item at all; and the Settings panel no longer carries a
// Hyphenation toggle.
func TestHyphenationEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	const longWords = "some text internationalization and more internationalization words extraordinary communication"

	// selectRange selects [lo, hi) of the current (single-block, no
	// hard line breaks) document from scratch -- see
	// verify_hyphenation.ts's own doc comment for why ArrowUp x20 then
	// Home is how this app reaches true position 0 with no dedicated
	// "go to document start" binding. Also records the selection's own
	// *start* position in canvas-local coordinates (selectionStartX/Y,
	// read before the Shift+ArrowRight run below moves the cursor to
	// the selection's end) for rightClickAtCursor to use: the cursor
	// itself sits at the selection's end once this returns, which for
	// a selection ending right at a wrapped-row boundary can be just
	// past the row's own highlighted pixels -- a real click there
	// landed outside the selection and silently collapsed it (caught
	// by the context menu coming back without Hyphenate at all,
	// canvascontextmenu.go's own item gating it on
	// ed.doc.HasSelection()). A point at the selection's own start is
	// never at risk of that: it's always the very first pixel of
	// highlighted text, not a wrap boundary.
	var selectionStartX, selectionStartY float64
	selectRange := func(lo, hi int) {
		refocusCDP(t, ed)
		for range 20 {
			pressKey(t, ed, kb.ArrowUp)
		}
		pressKey(t, ed, kb.Home)
		for range lo {
			pressKey(t, ed, kb.ArrowRight)
		}
		startState := docStateCDP(t, ed)
		selectionStartX, _ = strconv.ParseFloat(field(startState, "cursorX"), 64)
		selectionStartY, _ = strconv.ParseFloat(field(startState, "cursorY"), 64)
		for range hi - lo {
			pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
		}
		state := docStateCDP(t, ed)
		want := strconv.Itoa(lo) + "-" + strconv.Itoa(hi)
		checkCDP(t, field(state, "sel") == want, "selectRange(%d, %d) should select [%d, %d), got sel=%s", lo, hi, lo, hi, field(state, "sel"))
	}
	selectChars := func(count int) { selectRange(0, count) }

	// rightClickAtCursor right-clicks the canvas at the most recent
	// selectRange's own recorded start position -- see selectRange's
	// own doc comment for why the start, not the current (end) cursor
	// position, is the reliable point to click.
	rightClickAtCursor := func() {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+selectionStartX+2, b.Y+selectionStartY+5, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking at the cursor: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickHyphenate := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click(`//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"Hyphenate")]`)); err != nil {
			t.Fatalf("clicking Hyphenate: %v", err)
		}
	}

	// --- Not always active. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, longWords)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-4", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("narrowing to 4 columns: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "hyphens") == "0", "expected no hyphenation with nothing marked Hyphenatable yet, got hyphens=%s", field(state, "hyphens"))

	// --- On request. ---
	selectChars(len(longWords))
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHyphenatable") == "false", "freshly-typed text should not start out Hyphenatable")

	rightClickAtCursor()
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Hyphenate") {
			found = true
		}
	}
	checkCDP(t, found, "expected a Hyphenate item with a real selection, got %v", items)
	clickHyphenate()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Hyphenate: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHyphenatable") == "true", "Hyphenate from the context menu should mark the (still-live) selection Hyphenatable")
	hyphenatedCount, _ := strconv.Atoi(field(state, "hyphens"))
	checkCDP(t, hyphenatedCount > 0, "expected at least one hyphenated break once the narrowed text was marked Hyphenatable, got hyphens=%s", field(state, "hyphens"))

	// --- Toggling again turns it back off. ---
	rightClickAtCursor()
	clickHyphenate()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after toggling Hyphenate off: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "hyphens") == "0", "expected hyphens back to 0 after toggling Hyphenate back off, got hyphens=%s", field(state, "hyphens"))

	// --- Scoped to selected text. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, longWords+" "+longWords)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-4", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("narrowing to 4 columns: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "hyphens") == "0", "expected no hyphenation before marking anything, got hyphens=%s", field(state, "hyphens"))

	selectChars(len(longWords))
	rightClickAtCursor()
	clickHyphenate()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Hyphenate: %v", err)
	}
	state = docStateCDP(t, ed)
	firstHalfOnly, _ := strconv.Atoi(field(state, "hyphens"))
	checkCDP(t, firstHalfOnly > 0, "expected the marked first half to hyphenate, got hyphens=%s", field(state, "hyphens"))

	selectRange(len(longWords)+1, len(longWords)*2+1)
	rightClickAtCursor()
	clickHyphenate()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Hyphenate: %v", err)
	}
	state = docStateCDP(t, ed)
	wholeDocument, _ := strconv.Atoi(field(state, "hyphens"))
	checkCDP(t, wholeDocument > firstHalfOnly, "expected marking the second copy too to add more hyphenated breaks (had %d, now %d)", firstHalfOnly, wholeDocument)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-1", chromedp.ByID)); err != nil {
		t.Fatalf("resetting to 1 column: %v", err)
	}

	// --- No selection: the context menu offers no Hyphenate item. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "short")
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+250, b.Y+20, chromedp.Button("right"))); err != nil {
		t.Fatalf("right-clicking with no selection: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
		t.Fatalf("waiting for the context menu: %v", err)
	}
	noSelItems := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	foundHyphenate := false
	for _, i := range noSelItems {
		if strings.Contains(i, "Hyphenate") {
			foundHyphenate = true
		}
	}
	checkCDP(t, !foundHyphenate, "expected no Hyphenate item with no selection, got %v", noSelItems)
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
		t.Fatalf("closing the context menu: %v", err)
	}
	var menuClosed bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.querySelector('.canvas-contextmenu') === null`,
		&menuClosed, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the context menu to close: %v", err)
	}

	// --- Settings panel no longer carries a Hyphenation toggle. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	checkCDP(t, countCDP(t, ed, "#settings-hyphenation-enabled") == 0, "the Settings panel should no longer have a Hyphenation checkbox")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing Settings: %v", err)
	}

	reportCDP(t, ed)
}
