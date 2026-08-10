package editor

// fontpicker_cdp_test.go is the chromedp port of
// e2e/verify_fontpicker.ts/TestFontPickerEndToEnd -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/elaous/gojiberry/fontserver"
)

// TestFontPickerEndToEndCDP mirrors TestFontPickerEndToEnd
// (fontpicker_e2e_test.go) exactly in scenario, driven by chromedp
// instead of Playwright/bun: opens the editor with ?fonts=<url>
// pointing at a real gojiberry/fontserver instance scanning a
// directory with one synthetic test font, confirms the scanned
// family's name shows up once the picker's search narrows to it, that
// its own injected @font-face is referenced by the item's computed
// font-family, and that clicking it applies that family to the
// current selection (read back via #doc-state's own selFontFamily).
func TestFontPickerEndToEndCDP(t *testing.T) {
	t.Parallel()
	requireChromiumCDP(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fontsDir := t.TempDir()
	testFamily := "E2ETestSansCDP"
	writeMinimalTestFont(t, filepath.Join(fontsDir, "E2ETestSansCDP-Regular.ttf"), testFamily, "Regular")

	filePort := newFileServerCDP(t, ".")

	fontSrv := fontserver.NewServer(fontserver.Config{FontsDir: fontsDir})
	fontHTTP := httptest.NewServer(fontSrv.Handler())
	t.Cleanup(fontHTTP.Close)

	ed := launchEditorCDP(t, filePort, "?fonts="+fontHTTP.URL)

	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
	typeTextCDP(t, ed, "pick me")
	pressKey(t, ed, "a", input.ModifierCtrl)

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID),
		chromedp.SetValue("#font-picker-search", testFamily, chromedp.ByID),
		chromedp.KeyEvent(" "), chromedp.KeyEvent(kb.Backspace), // fire the search box's own input listener, see pickFontCDP's own comment
	); err != nil {
		t.Fatalf("opening/searching font picker: %v", err)
	}

	// loadFonts' own background fetch to /local/fonts -- polled for
	// rather than a fixed sleep before searching, since a fixed 500ms
	// was observed to flake under the CPU contention of many parallel
	// Chromium instances (editor_test.go's own TestEditorEndToEnd doc
	// comment already documents this exact category of flakiness for
	// the Playwright suite).
	itemXPath := `//div[@id="font-picker-list"]//div[contains(@class,"font-picker-item") and text()="` + testFamily + `"]`
	var itemCount int
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.evaluate('`+itemXPath+`', document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`,
		&itemCount, chromedp.WithPollingTimeout(10*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the fontserver-scanned family to appear in the picker: %v", err)
	}
	checkCDP(t, itemCount == 1, `the fontserver-scanned family %q appeared in the picker after searching for it, got %d matches`, testFamily, itemCount)

	var itemFontFamily string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(
		`getComputedStyle(document.evaluate('`+itemXPath+`', document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue).fontFamily`,
		&itemFontFamily)); err != nil {
		t.Fatalf("reading font picker item's computed style: %v", err)
	}
	checkCDP(t, strings.Contains(itemFontFamily, testFamily), "the picker item's own CSS font-family references %q (its injected @font-face), got: %s", testFamily, itemFontFamily)

	if err := chromedp.Run(ed.ctx, chromedp.Click(itemXPath)); err != nil {
		t.Fatalf("clicking font picker item: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "selFontFamily") == testFamily,
		"clicking the fontserver family applied it to the selection, got selFontFamily=%s", field(state, "selFontFamily"))

	reportCDP(t, ed)
}
