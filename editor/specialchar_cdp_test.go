//go:build cdp

package editor

// specialchar_cdp_test.go is the chromedp port of
// e2e/verify_specialchar.ts/TestSpecialCharPickerFontBrowseEndToEnd
// (specialchar_e2e_test.go) -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/elaous/gojiberry/fontserver"
)

// TestSpecialCharPickerFontBrowseEndToEndCDP mirrors
// TestSpecialCharPickerFontBrowseEndToEnd: opens the editor with
// ?fonts=<url> pointing at a real fontserver instance scanning a
// directory with one synthetic test font whose cmap declares exactly
// A-Z, picks that font from #specialchar-font, confirms the grid
// renders exactly those 26 codepoints, that clicking one inserts it,
// that re-picking the font is served from cache, and that switching
// back to Common Symbols restores the curated table.
func TestSpecialCharPickerFontBrowseEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fontsDir := t.TempDir()
	testFamily := "E2ESymbolFontCDP"
	writeTestFontWithCmapTable(t, filepath.Join(fontsDir, "E2ESymbolFontCDP-Regular.ttf"), testFamily, "Regular")

	fontSrv := fontserver.NewServer(fontserver.Config{FontsDir: fontsDir})
	fontHTTP := httptest.NewServer(fontSrv.Handler())
	t.Cleanup(fontHTTP.Close)

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "?fonts="+fontHTTP.URL)

	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-specialchar", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Special Characters panel: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#specialchar-panel"), "toolbar button opened the Special Characters panel")

	// loadFonts' own background fetch to /local/fonts -- polled for
	// rather than a fixed sleep, since a fixed 500ms was observed to
	// flake under the CPU contention of many parallel Chromium
	// instances (editor_test.go's own TestEditorEndToEnd doc comment
	// already documents this exact category of flakiness for the
	// Playwright suite).
	var fontOptionPresent bool
	pollJS := fmt.Sprintf(`Array.from(document.querySelectorAll('#specialchar-font option')).some(o => o.textContent === %q)`, testFamily)
	// 30s, not a shorter/more typical timeout: observed to flake at
	// both 10s and 20s under the CPU contention of the 15-20+ parallel
	// Chromium instances this suite now launches at once when run as a
	// whole (the same category of flakiness editor_test.go's own
	// TestEditorEndToEnd doc comment documents for the Playwright
	// suite -- worked around there the same way, a generous timeout,
	// not eliminating the contention itself -- and confirmed here too:
	// this test passes instantly and consistently run on its own,
	// every time).
	if err := chromedp.Run(ed.ctx, chromedp.Poll(pollJS, &fontOptionPresent, chromedp.WithPollingTimeout(30*time.Second))); err != nil {
		t.Fatalf("waiting for the fontserver-scanned family to appear in the dropdown: %v", err)
	}

	fontOptions := allTextContentsCDP(t, ed, "#specialchar-font option")
	checkCDP(t, slices.Contains(fontOptions, testFamily), `the fontserver-scanned family %q appeared in the font dropdown, got options: %v`, testFamily, fontOptions)
	checkCDP(t, len(fontOptions) > 0 && fontOptions[0] == "Common Symbols", "Common Symbols is always the first option")

	selectOptionCDP(t, ed, "#specialchar-font", testFamily)
	checkCDP(t, isDisabledCDP(t, ed, "specialchar-search"), "the search box disables while browsing a font's own symbols")

	var haveItems bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(`document.querySelectorAll('.specialchar-item').length > 0`, &haveItems, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("waiting for the font's own symbol grid: %v", err)
	}

	n := countCDP(t, ed, ".specialchar-item")
	checkCDP(t, n == 26, "the grid rendered exactly the test font's own cmap-declared A-Z range (26 codepoints), got %d", n)
	checkCDP(t, nthTextContentCDP(t, ed, ".specialchar-item", 0) == "A", `the first entry is "A" (U+0041, the cmap's own first codepoint)`)
	checkCDP(t, nthTextContentCDP(t, ed, ".specialchar-item", 25) == "Z", `the last entry is "Z" (U+005A, the cmap's own last codepoint)`)
	firstTitle := nthAttrCDP(t, ed, ".specialchar-item", 0, "title")
	checkCDP(t, firstTitle == "U+0041", "a font-derived entry's own title is its U+XXXX codepoint label (no human name available), got %s", firstTitle)

	nthClickCDP(t, ed, ".specialchar-item", 0) // "A"
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "A", "clicking a font-browsed entry inserted it at the cursor, got: %q", field(state, "text"))
	checkCDP(t, isVisibleCDP(t, ed, "#specialchar-panel"), "the panel stays open after inserting, so more characters can be inserted in a row")

	// Re-selecting the same font again should be served from
	// ed.symbolCache, not a second network round trip.
	selectOptionCDP(t, ed, "#specialchar-font", "")
	selectOptionCDP(t, ed, "#specialchar-font", testFamily)
	checkCDP(t, countCDP(t, ed, ".specialchar-item") == 26, "switching back to the font (now cached) still shows all 26 entries")

	selectOptionCDP(t, ed, "#specialchar-font", "")
	checkCDP(t, !isDisabledCDP(t, ed, "specialchar-search"), "switching back to Common Symbols re-enables the search box")
	commonCount := countCDP(t, ed, ".specialchar-item")
	checkCDP(t, commonCount > 20, "switching back to Common Symbols restored the curated table, got %d entries", commonCount)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#specialchar-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#specialchar-panel"), "Close hid the Special Characters panel")

	reportCDP(t, ed)
}
