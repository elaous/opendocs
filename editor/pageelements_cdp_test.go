//go:build cdp

package editor

// pageelements_cdp_test.go is the chromedp port of
// e2e/verify_pageelements.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strconv"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// TestPageElementsEndToEndCDP mirrors verify_pageelements.ts: the
// page-elements panel's own fields (header/footer text, page number
// position/format) round-trip through the document correctly, and a
// configured header/footer/page-number actually paints -- read back
// as real canvas pixels via regionHasInkCDP, since a canvas-rendered
// page furniture element has no DOM text of its own to query.
func TestPageElementsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	resetScrollCDP(t, ed, b)

	// US Letter (816x1056) page geometry -- layoutmodel.go's own
	// pageSizePresets/leftMargin/pageMarginRight.
	const pageW, pageH, margin = 816.0, 1056.0, 96.0
	const headerX, headerY = pageW / 2, 50.0
	const footerX = pageW / 2
	const pageNumX = pageW - margin

	// --- Defaults: no page elements configured yet. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-pageelements", chromedp.ByID),
		chromedp.WaitVisible(`#pageelements-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Page Elements panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-position") == "", "a fresh document should start with page numbers Off")
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-format") == "n", `a fresh document should start with the plain "1, 2, 3…" format`)
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-header") == "", "a fresh document should start with no header text")
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-footer") == "", "a fresh document should start with no footer text")
	checkCDP(t, !regionHasInkCDP(t, ed, 120, 20, headerX, headerY), "expected a plain white page with no header configured")

	// --- Setting header/footer/page-number and saving applies them. ---
	setInputValueCDP(t, ed, "#pageelements-header", "Header {page}")
	setInputValueCDP(t, ed, "#pageelements-footer", "Footer {page}")
	selectOptionCDP(t, ed, "#pageelements-position", "bottom-right")
	selectOptionCDP(t, ed, "#pageelements-format", "n-of-total")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#pageelements-save", chromedp.ByID),
		chromedp.WaitNotVisible("#pageelements-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("saving page elements: %v", err)
	}
	checkCDP(t, regionHasInkCDP(t, ed, 120, 20, headerX, headerY), "expected the header to paint at the top of the page")

	// --- Reopening the panel shows the saved values, not stale ones. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-pageelements", chromedp.ByID),
		chromedp.WaitVisible(`#pageelements-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Page Elements panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-position") == "bottom-right", "reopening should show the saved page number position")
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-format") == "n-of-total", "reopening should show the saved page number format")
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-header") == "Header {page}", "reopening should show the saved header text")
	checkCDP(t, inputValueCDP(t, ed, "#pageelements-footer") == "Footer {page}", "reopening should show the saved footer text")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#pageelements-close", chromedp.ByID),
		chromedp.WaitNotVisible("#pageelements-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("closing the Page Elements panel: %v", err)
	}

	// --- The footer and page number (both near the page's own bottom
	// edge) need scrolling into view first -- the canvas's own backing
	// store only covers the visible viewport, not the whole 1056px-tall
	// page. Scroll down, then read ed.scrollY back from #doc-state to
	// compute exactly where the page's own bottom edge now lands in
	// canvas-local coordinates. ---
	scrollDown := func() float64 {
		x, y := b.X+b.W/2, b.Y+b.H/2
		evt := input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaX(0).WithDeltaY(900)
		if err := chromedp.Run(ed.ctx, evt, chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("scrolling down: %v", err)
		}
		state := docStateCDP(t, ed)
		scrollY, err := strconv.ParseFloat(field(state, "scrollY"), 64)
		if err != nil {
			t.Fatalf("parsing scrollY: %v", err)
		}
		return scrollY
	}
	scrollY := scrollDown()
	footerY := pageH - 50 - scrollY

	checkCDP(t, regionHasInkCDP(t, ed, 120, 20, footerX, footerY), "expected the footer to paint at the bottom of the page")
	checkCDP(t, regionHasInkCDP(t, ed, 120, 20, pageNumX, footerY), "expected the page number to paint at the bottom-right of the page")

	// --- Turning page numbers back Off removes it, without touching
	// the header/footer. ---
	resetScrollCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-pageelements", chromedp.ByID),
		chromedp.WaitVisible(`#pageelements-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Page Elements panel: %v", err)
	}
	selectOptionCDP(t, ed, "#pageelements-position", "")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#pageelements-save", chromedp.ByID),
		chromedp.WaitNotVisible("#pageelements-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("saving with page numbers off: %v", err)
	}
	checkCDP(t, regionHasInkCDP(t, ed, 120, 20, headerX, headerY), "clearing the page number should not have cleared the header")

	scrollY2 := scrollDown()
	footerY2 := pageH - 50 - scrollY2
	checkCDP(t, !regionHasInkCDP(t, ed, 120, 20, pageNumX, footerY2), "expected the page number gone after switching it Off")

	reportCDP(t, ed)
}
