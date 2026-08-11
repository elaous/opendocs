//go:build cdp

package editor

// snippets_cdp_test.go is the chromedp port of e2e/verify_snippets.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestSnippetsEndToEndCDP mirrors verify_snippets.ts: opens File >
// Insert Snippet…, confirms all 5 built-ins are listed grouped by
// category, that inserting "Block Quote" into a single empty
// paragraph reuses it in place (InsertSnippet's own empty-reuse
// branch), and that inserting "Dictionary Entry" mid-line splits the
// line, preserving the text on both sides as their own unchanged
// blocks (InsertSnippet's own split branch).
func TestSnippetsEndToEndCDP(t *testing.T) {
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

	// --- The panel lists all 5 built-ins, grouped by category. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-snippets", chromedp.ByID),
		chromedp.WaitVisible(`#snippets-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Snippets panel: %v", err)
	}

	n := countCDP(t, ed, "#snippets-list .template-item")
	checkCDP(t, n == 5, "expected 5 built-in snippets, got %d", n)
	labels := allTextContentsCDP(t, ed, "#snippets-list .template-item-label")
	for _, want := range []string{"Dictionary Entry", "Bibliography Entry (APA)", "Bibliography Entry (MLA)", "Reference / Footnote", "Block Quote"} {
		checkCDP(t, slices.Contains(labels, want), "expected %q among snippet names, got %v", want, labels)
	}

	categories := allTextContentsCDP(t, ed, "#snippets-list .snippet-category")
	for _, want := range []string{"Dictionary", "Bibliography", "Quote"} {
		checkCDP(t, slices.Contains(categories, want), "expected a %q category heading, got %v", want, categories)
	}

	// --- Inserting "Block Quote" into the document's own single empty
	// paragraph reuses it in place, leaving a trailing empty paragraph
	// behind (InsertSnippet's own empty-reuse branch). ---
	insertButtonXPath := func(label string) string {
		return `//div[contains(@class,"template-item")][.//*[contains(@class,"template-item-label") and text()="` + label + `"]]//button[contains(text(),"Insert")]`
	}
	if err := chromedp.Run(ed.ctx,
		chromedp.Click(insertButtonXPath("Block Quote")),
		chromedp.WaitNotVisible("#snippets-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("inserting Block Quote: %v", err)
	}

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "quote,paragraph,paragraph",
		"expected quote+attribution+trailing paragraph, got blocks=%s", field(state, "blocks"))
	quotedText := field(state, "text")
	checkCDP(t, strings.Contains(quotedText, "Quoted text goes here."), "expected the quote's own text, got %q", quotedText)
	checkCDP(t, strings.Contains(quotedText, "Attribution, Source"), "expected the attribution line, got %q", quotedText)

	// --- Splitting a non-empty line preserves the text on both sides
	// of the cursor as their own unchanged blocks (InsertSnippet's own
	// split branch). ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for range 5 {
		pressKey(t, ed, kb.ArrowRight)
	}

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-snippets", chromedp.ByID),
		chromedp.WaitVisible(`#snippets-panel:not(.hidden)`),
		chromedp.Click(insertButtonXPath("Dictionary Entry")),
		chromedp.WaitNotVisible("#snippets-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("inserting Dictionary Entry mid-line: %v", err)
	}

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph,paragraph,paragraph,paragraph",
		"expected hello + 2 snippet lines + world, got blocks=%s", field(state, "blocks"))
	splitText := field(state, "text")
	helloIdx := strings.Index(splitText, "hello")
	termIdx := strings.Index(splitText, "term (part of speech)")
	defIdx := strings.Index(splitText, "Definition goes here.")
	worldIdx := strings.Index(splitText, "world")
	checkCDP(t, helloIdx >= 0 && termIdx > helloIdx && defIdx > termIdx && worldIdx > defIdx,
		`expected "hello" ... snippet lines ... "world" in that order, got %q`, splitText)

	reportCDP(t, ed)
}
