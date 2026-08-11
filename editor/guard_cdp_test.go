//go:build cdp

package editor

// guard_cdp_test.go is the chromedp port of e2e/verify_guard.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestGuardEndToEndCDP mirrors verify_guard.ts: the Link/Insert Table
// panels' own capture-at-open behavior (a non-modal panel stays open
// while the canvas underneath is still clickable, so committing it
// must act on the selection/cursor live when it *opened*, not
// wherever the cursor has since drifted to), and the
// tryBeginAsync/endAsync re-entrancy guard itself (firing the same
// action twice back-to-back must produce exactly one duplicate, not
// two).
func TestGuardEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// clickTopRow/clickBottomRow click deep into the canvas's own top
	// or bottom edge rather than a hardcoded row Y offset -- a
	// document this short (two plain-paragraph rows) has no scroll of
	// its own, so a click clamps to the nearest real row exactly the
	// way clicking above/below any real content always does in this
	// app, without needing to guess this build's own exact
	// topMargin/line-height pixel math (verify_layout.ts's own
	// "Y = topMargin + rowIndex*lineHeight = 96, 118, ..." convention
	// turned out not to transfer directly here -- confirmed by
	// tracing actual cursor/sel state per click Y, off by enough to
	// land the "row 0" click in row 1 instead).
	clickTopRow := func() { clickCanvasCDP(t, ed, b.X+10, b.Y+10) }
	clickBottomRow := func() { clickCanvasCDP(t, ed, b.X+10, b.Y+b.H-20) }

	// --- Link panel: openLinkPanel captures the selection live when
	// it opens; commitLinkPanel must restore that onto the document
	// before calling InsertLink, not use whatever the cursor has
	// since moved to by clicking elsewhere on the still-clickable
	// canvas underneath. ---
	clickTopRow()
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Hello\nfoo")

	// Select all of "Hello" (row 0).
	clickTopRow()
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End, input.ModifierShift)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID), chromedp.WaitVisible(`#link-panel:not(.hidden)`)); err != nil {
		t.Fatalf("opening the Link panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#link-label") == "Hello",
		"openLinkPanel should prefill the label from the live selection, got %q", inputValueCDP(t, ed, "#link-label"))

	// Click into "foo" (row 1) -- the panel is non-modal, so this must
	// both move the live cursor AND leave the panel open.
	clickBottomRow()
	checkCDP(t, !hasClassCDP(t, ed, "link-panel", "hidden"),
		"clicking the canvas underneath a non-modal panel should not close it")

	setInputValueCDP(t, ed, "#link-href", "https://example.com/original")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Link: %v", err)
	}

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Hello\nfoo",
		"InsertLink should replace the originally-selected \"Hello\" with itself (same text), not insert a second copy wherever the cursor had drifted to, got text=%q", field(state, "text"))

	// selHref is only populated with an actual (non-collapsed)
	// selection -- re-select each word rather than just collapsing
	// the cursor into it.
	clickTopRow()
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHref") == "https://example.com/original",
		"\"Hello\" (where the panel was opened) should carry the new link, got selHref=%q", field(state, "selHref"))

	clickBottomRow()
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHref") == "",
		"\"foo\" (where the cursor drifted to while the panel sat open) should carry no link, got selHref=%q", field(state, "selHref"))

	// --- Insert Table panel: same capture-at-open contract, proven
	// here via block order rather than exact cursor offset. ---
	clickTopRow()
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "MARK1\nMARK2")

	clickTopRow() // MARK1's row
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-table", chromedp.ByID), chromedp.WaitVisible(`#table-panel:not(.hidden)`)); err != nil {
		t.Fatalf("opening the Insert Table panel: %v", err)
	}

	clickBottomRow() // MARK2's row -- panel stays open
	checkCDP(t, !hasClassCDP(t, ed, "table-panel", "hidden"),
		"clicking the canvas underneath a non-modal panel should not close it")

	setInputValueCDP(t, ed, "#table-rows", "1")
	setInputValueCDP(t, ed, "#table-cols", "1")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#table-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Table: %v", err)
	}

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph,tableCell,paragraph,paragraph",
		"Insert Table should land relative to the cursor captured when the panel opened (MARK1's own line), got blocks=%s", field(state, "blocks"))

	// --- tryBeginAsync/endAsync: firing duplicateDocument twice
	// back-to-back must only duplicate once. Needs the IndexedDB
	// backend, not this suite's default LocalStorage -- see
	// verify_guard.ts's own doc comment for why LocalStorage's
	// synchronous Save leaves no real window for two calls to
	// overlap, while IndexedDB's genuinely suspending Save does.
	configJS := `localStorage.setItem('opendocs-editor-config', JSON.stringify({storageBackend: 'indexeddb'}))`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(configJS, nil)); err != nil {
		t.Fatalf("seeding the IndexedDB storage backend config: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Reload()); err != nil {
		t.Fatalf("reloading the page: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible("#editor-canvas", chromedp.ByID), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting for the editor canvas after reload: %v", err)
	}

	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Guard test doc")
	time.Sleep(1700 * time.Millisecond) // autosave debounce, so the doc manager lists it

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-open", chromedp.ByID),
		chromedp.WaitVisible(".docmanager-card"),
	); err != nil {
		t.Fatalf("opening File > Open: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 1, "expected 1 listed document before duplicating, got %d", countCDP(t, ed, ".docmanager-card"))

	clickBoxCDP(t, ed, boundingBoxCDP(t, ed, ".docmanager-card"), chromedp.Button("right"))
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`//*[@id="docmanager-contextmenu"]//button[contains(text(),"Duplicate")]`)); err != nil {
		t.Fatalf("waiting for the card's own context menu: %v", err)
	}
	// Fires the still-attached button's own click listener twice in
	// the same JS turn, bypassing the fact that a real second UI click
	// is impossible once the menu closes on the first -- the same "two
	// overlapping calls queued up before the first async op lands"
	// shape a truly fast double-click would produce.
	dblClickJS := `(() => {
		const btns = Array.from(document.querySelectorAll('#docmanager-contextmenu button'));
		const dup = btns.find(b => b.textContent && b.textContent.includes('Duplicate'));
		dup.click();
		dup.click();
	})()`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(dblClickJS, nil)); err != nil {
		t.Fatalf("double-clicking Duplicate: %v", err)
	}
	time.Sleep(time.Second) // let both the guarded (no-op) and the real Save settle
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 2,
		"two back-to-back Duplicate clicks should still only produce 1 duplicate (2 documents total), got %d", countCDP(t, ed, ".docmanager-card"))

	// The guard must release once that first duplicate's own Save
	// completed -- a later, genuinely separate Duplicate still works.
	clickBoxCDP(t, ed, boundingBoxCDP(t, ed, ".docmanager-card"), chromedp.Button("right"))
	if err := chromedp.Run(ed.ctx,
		chromedp.WaitVisible(`//*[@id="docmanager-contextmenu"]//button[contains(text(),"Duplicate")]`),
		chromedp.Click(`//*[@id="docmanager-contextmenu"]//button[contains(text(),"Duplicate")]`),
	); err != nil {
		t.Fatalf("clicking Duplicate a second, genuinely separate time: %v", err)
	}
	waitForCountCDP(t, ed, ".docmanager-card", 3, 5*time.Second)
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 3,
		"the guard should release after the first duplicate finished, allowing a later one, got %d", countCDP(t, ed, ".docmanager-card"))

	reportCDP(t, ed)
}
