//go:build cdp

package editor

// a11y_cdp_test.go is the chromedp port of e2e/verify_a11y.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestA11yEndToEndCDP mirrors verify_a11y.ts: the toolbar/hidden-input
// static ARIA markup, #a11y-live announcing the current block's own
// text live as typing happens and a "N characters selected: ..."
// summary once a selection exists, and #a11y-document-text (task
// #179) holding the whole document's own text as a real, navigable
// accessible surface, decoupled from #a11y-live's own per-line
// announcements.
func TestA11yEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// --- Static markup. ---
	checkCDP(t, attrCDP(t, ed, "#toolbar", "role") == "toolbar", `the toolbar should carry role="toolbar"`)
	checkCDP(t, attrCDP(t, ed, "#toolbar", "aria-label") != "", "the toolbar should carry a real aria-label")
	checkCDP(t, attrCDP(t, ed, "#editor-hidden-input", "role") == "textbox", `the hidden capture input should carry role="textbox"`)
	checkCDP(t, attrCDP(t, ed, "#editor-hidden-input", "aria-label") != "", "the hidden capture input should carry a real aria-label")
	checkCDP(t, attrCDP(t, ed, "#toolbar-undo", "aria-label") != "", "an icon-only toolbar button should carry aria-label, not just title")

	// --- #a11y-live is a real aria-live region. ---
	checkCDP(t, attrCDP(t, ed, "#a11y-live", "aria-live") == "polite", `#a11y-live should carry aria-live="polite"`)

	// --- #a11y-document-text (task #179) is a real, named landmark,
	// but carries no aria-live -- it's meant to be browsed, not
	// announced. ---
	checkCDP(t, attrCDP(t, ed, "#a11y-document-text", "role") == "region", `#a11y-document-text should carry role="region"`)
	checkCDP(t, attrCDP(t, ed, "#a11y-document-text", "aria-label") != "", "#a11y-document-text should carry a real aria-label")
	var hasAriaLive bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(
		`document.getElementById('a11y-document-text').hasAttribute('aria-live')`, &hasAriaLive)); err != nil {
		t.Fatalf("checking for aria-live on #a11y-document-text: %v", err)
	}
	checkCDP(t, !hasAriaLive, "#a11y-document-text should NOT carry aria-live -- it's meant to be browsed, not announced")

	// --- Typing announces the current block's own text, live. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	waitA11yLive(t, ed, "hello world")
	checkCDP(t, textContentCDP(t, ed, "#a11y-live") == "hello world", "expected #a11y-live to announce the typed line")

	// --- A second, separate line announces just that line's own text
	// once the cursor is on it, not the whole document. ---
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "second line")
	waitA11yLive(t, ed, "second line")
	checkCDP(t, textContentCDP(t, ed, "#a11y-live") == "second line", "expected #a11y-live to announce just the current line")

	// --- Unlike #a11y-live (just the current line above),
	// #a11y-document-text holds the whole document's own text. ---
	var docTextReady bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('a11y-document-text')?.textContent === 'hello world\nsecond line'`,
		&docTextReady, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for #a11y-document-text to hold the full document: %v", err)
	}
	docText := textContentCDP(t, ed, "#a11y-document-text")
	checkCDP(t, docText == "hello world\nsecond line", "expected #a11y-document-text to hold the full document text, got %q", docText)

	// --- Selecting text announces a length summary, not the raw text
	// alone. ---
	pressKey(t, ed, kb.Home)
	for range len("second") {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	waitA11yLive(t, ed, "6 characters selected: second")
	checkCDP(t, textContentCDP(t, ed, "#a11y-live") == "6 characters selected: second",
		"expected #a11y-live to announce the selection's own length summary")

	// --- Selecting text (no text actually changed) leaves
	// #a11y-document-text untouched. ---
	docText = textContentCDP(t, ed, "#a11y-document-text")
	checkCDP(t, docText == "hello world\nsecond line", "expected #a11y-document-text to stay unchanged by a pure selection, got %q", docText)

	// --- Collapsing the selection back (Home) returns to announcing
	// the plain line text. ---
	pressKey(t, ed, kb.Home)
	waitA11yLive(t, ed, "second line")
	checkCDP(t, textContentCDP(t, ed, "#a11y-live") == "second line",
		"expected #a11y-live to go back to announcing the plain line after the selection collapsed")

	reportCDP(t, ed)
}

// waitA11yLive polls #a11y-live's own textContent until it equals
// want, or fails the test after 5s.
func waitA11yLive(t *testing.T, ed *cdpEditor, want string) {
	t.Helper()
	var ready bool
	js := fmt.Sprintf(`document.getElementById('a11y-live')?.textContent === %q`, want)
	if err := chromedp.Run(ed.ctx, chromedp.Poll(js, &ready, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("waiting for #a11y-live to announce %q: %v", want, err)
	}
}
