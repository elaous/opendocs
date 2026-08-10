package editor

// margins_cdp_test.go is the chromedp port of e2e/verify_margins.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// regionHasInkCDP scans a small canvas-local rectangle centered on
// (x, y) for any non-white pixel -- the chromedp port of
// verify_margins.ts's own regionHasInk, used wherever a canvas-
// rendered guide/stroke needs checking with no DOM element of its own
// to query.
func regionHasInkCDP(t *testing.T, ed *cdpEditor, x, y float64) bool {
	t.Helper()
	var hasInk bool
	js := fmt.Sprintf(`(() => {
		const canvas = document.getElementById('editor-canvas');
		const w = 10, h = 200;
		const d = canvas.getContext('2d').getImageData(%f - w / 2, %f - h / 2, w, h).data;
		for (let i = 0; i < d.length; i += 4) {
			if (d[i] !== 255 || d[i + 1] !== 255 || d[i + 2] !== 255) return true;
		}
		return false;
	})()`, x, y)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &hasInk)); err != nil {
		t.Fatalf("regionHasInkCDP(%v, %v): %v", x, y, err)
	}
	return hasInk
}

// TestMarginsEndToEndCDP mirrors verify_margins.ts: the margins panel's
// four inch fields round-trip through the document correctly (read
// back via #doc-state's own resolved px values), reopening the panel
// shows the saved values (not stale ones), and a real margin change
// actually moves the View Margins guide rectangle.
func TestMarginsEndToEndCDP(t *testing.T) {
	t.Parallel()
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

	// --- Defaults: a fresh document's own resolved margins are
	// exactly 1in (96px) on every side, and the panel shows that real
	// value. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-margins", chromedp.ByID),
		chromedp.WaitVisible(`#margins-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Margins panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#margins-left") == "1", "a fresh document should show its own real 1in left margin, not blank")
	checkCDP(t, inputValueCDP(t, ed, "#margins-top") == "1", "a fresh document should show its own real 1in top margin, not blank")
	checkCDP(t, inputValueCDP(t, ed, "#margins-right") == "1", "a fresh document should show its own real 1in right margin, not blank")
	checkCDP(t, inputValueCDP(t, ed, "#margins-bottom") == "1", "a fresh document should show its own real 1in bottom margin, not blank")

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "marginLeft") == "96", "expected marginLeft=96, got %s", field(state, "marginLeft"))

	// --- Setting narrower/wider margins and saving applies them. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.SetValue("#margins-left", "0.5", chromedp.ByID),
		chromedp.SetValue("#margins-top", "0.75", chromedp.ByID),
		chromedp.SetValue("#margins-right", "1.5", chromedp.ByID),
		chromedp.SetValue("#margins-bottom", "1.25", chromedp.ByID),
		chromedp.Click("#margins-save", chromedp.ByID),
		chromedp.WaitNotVisible("#margins-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("setting and saving margins: %v", err)
	}

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "marginLeft") == "48", "expected marginLeft=48 (0.5in), got %s", field(state, "marginLeft"))
	checkCDP(t, field(state, "marginTop") == "72", "expected marginTop=72 (0.75in), got %s", field(state, "marginTop"))
	checkCDP(t, field(state, "marginRight") == "144", "expected marginRight=144 (1.5in), got %s", field(state, "marginRight"))
	checkCDP(t, field(state, "marginBottom") == "120", "expected marginBottom=120 (1.25in), got %s", field(state, "marginBottom"))

	// --- Reopening the panel shows the saved values, not stale ones. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-margins", chromedp.ByID),
		chromedp.WaitVisible(`#margins-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Margins panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#margins-left") == "0.5", "reopening should show the saved left margin")
	checkCDP(t, inputValueCDP(t, ed, "#margins-top") == "0.75", "reopening should show the saved top margin")
	checkCDP(t, inputValueCDP(t, ed, "#margins-right") == "1.5", "reopening should show the saved right margin")
	checkCDP(t, inputValueCDP(t, ed, "#margins-bottom") == "1.25", "reopening should show the saved bottom margin")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#margins-close", chromedp.ByID),
		chromedp.WaitNotVisible("#margins-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("closing the Margins panel: %v", err)
	}

	// --- The View Margins guide actually moves to the new, narrower
	// left margin (48px) -- not still drawn at the old 96px default. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-view-margins", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("enabling View Margins: %v", err)
	}
	checkCDP(t, regionHasInkCDP(t, ed, 48, 200), "expected the View Margins guide at the new 48px left margin")
	checkCDP(t, !regionHasInkCDP(t, ed, 96, 200), "expected no guide left over at the old 96px default left margin")

	reportCDP(t, ed)
}
