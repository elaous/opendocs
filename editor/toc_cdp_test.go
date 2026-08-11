//go:build cdp

package editor

// toc_cdp_test.go is the chromedp port of e2e/verify_toc.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestTocEndToEndCDP mirrors verify_toc.ts: File > Insert Table of
// Contents formats the document's own heading structure plus each
// heading's real page number into a static block of text; a custom
// style's own Outline level (Style Editor) drives the outline panel
// and TOC the same way a built-in heading style does, and un-setting
// it removes the paragraph from both again; and the canvas context
// menu's own Mark for Index… (a real browser prompt, prefilled with
// the selection) plus File > Insert Index produce an alphabetized
// "term  page" line.
func TestTocEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	openFileMenu := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-file-btn", chromedp.ByID)); err != nil {
			t.Fatalf("opening the File menu: %v", err)
		}
	}

	// --- Insert Table of Contents: two headings produce a 2-line TOC. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "# Chapter One")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "Some intro text.")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "## Chapter Two")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "More text.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "heading1,paragraph,heading2,paragraph",
		"expected two headings and their own following paragraphs, got blocks=%s", field(state, "blocks"))

	openFileMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#file-menu-toc", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Table of Contents: %v", err)
	}

	state = docStateCDP(t, ed)
	text := field(state, "text")
	checkCDP(t, strings.Contains(text, "Chapter One"), "expected the inserted TOC to include the Level-1 heading's own text, got %q", text)
	checkCDP(t, strings.Contains(text, "  Chapter Two"), "expected the inserted TOC's Level-2 line to be indented 2 spaces, got %q", text)
	checkCDP(t, regexp.MustCompile(`Chapter One[ .]*1(\n|$)`).MatchString(text), `expected "Chapter One"'s own TOC line to end in leader dots and page 1, got %q`, text)
	checkCDP(t, regexp.MustCompile(` {2}Chapter Two[ .]*1(\n|$)`).MatchString(text), `expected "Chapter Two"'s own TOC line to end in leader dots and page 1, got %q`, text)

	// --- A custom style's own Outline level drives the outline panel
	// and TOC just like a built-in heading style does. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Custom Section Paragraph")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-styleeditor", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Style Editor: %v", err)
	}
	ed.setNextDialog(true, "Custom Section")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-new", chromedp.ByID)); err != nil {
		t.Fatalf("clicking New Style: %v", err)
	}
	styleEditorName := textContentCDP(t, ed, "#style-editor-name")
	checkCDP(t, styleEditorName == "Custom Section", `New Style prompt created and loaded "Custom Section", got: %s`, styleEditorName)
	checkCDP(t, inputValueCDP(t, ed, "#style-editor-outlinelevel") == "0", "a freshly created style starts with Outline level None (0)")
	selectOptionCDP(t, ed, "#style-editor-outlinelevel", "2")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#style-editor-save", chromedp.ByID),
		chromedp.Click("#style-editor-close", chromedp.ByID),
	); err != nil {
		t.Fatalf("saving and closing the Style Editor: %v", err)
	}

	selectOptionCDP(t, ed, "#toolbar-style", "Custom Section")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockStyleName") == "Custom Section", "the new custom style is applied to the paragraph, got blockStyleName=%s", field(state, "blockStyleName"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-outline", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Outline panel: %v", err)
	}
	outlineCount := countCDP(t, ed, ".outline-item")
	checkCDP(t, outlineCount == 1, "expected the outline to list the Custom-Section-styled paragraph, got %d entries", outlineCount)
	outlineText := nthTextContentCDP(t, ed, ".outline-item", 0)
	checkCDP(t, outlineText == "Custom Section Paragraph", "the outline entry is the styled paragraph's own text, got %s", outlineText)
	var hasLevel2Class bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(
		`document.querySelectorAll('.outline-item')[0].classList.contains('outline-level-2')`, &hasLevel2Class)); err != nil {
		t.Fatalf("checking the outline entry's own CSS class: %v", err)
	}
	checkCDP(t, hasLevel2Class, "the entry carries the level-2 CSS class, matching the style's own Outline level")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#outline-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Outline panel: %v", err)
	}

	openFileMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#file-menu-toc", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Table of Contents: %v", err)
	}
	state = docStateCDP(t, ed)
	customStyleTocText := field(state, "text")
	checkCDP(t, regexp.MustCompile(` {2}Custom Section Paragraph[ .]*1(\n|$)`).MatchString(customStyleTocText),
		"expected a level-2-indented TOC line for the custom-styled paragraph, got %q", customStyleTocText)

	// --- Removing the style's own Outline level (back to None) removes
	// the paragraph from both the outline panel and a freshly
	// regenerated TOC. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Custom Section Paragraph")
	selectOptionCDP(t, ed, "#toolbar-style", "Custom Section")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after applying the style: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-styleeditor", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the Style Editor: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click(`//div[@id="style-editor-list"]//div[contains(@class,"style-editor-item") and text()="Custom Section"]`)); err != nil {
		t.Fatalf("selecting the Custom Section style: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#style-editor-outlinelevel") == "2", "reopening the style editor shows the Outline level just saved")
	selectOptionCDP(t, ed, "#style-editor-outlinelevel", "0")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#style-editor-save", chromedp.ByID),
		chromedp.Click("#style-editor-close", chromedp.ByID),
	); err != nil {
		t.Fatalf("saving and closing the Style Editor: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-outline", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the Outline panel: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".outline-empty") == 1, "clearing the style's own Outline level removes its paragraph from the outline, leaving the empty state")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#outline-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Outline panel: %v", err)
	}

	openFileMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#file-menu-toc", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Table of Contents: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Custom Section Paragraph",
		"expected Insert Table of Contents to be a no-op once the only heading-styled paragraph lost its Outline level, got %q", field(state, "text"))

	// --- Mark for Index…/Insert Index. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "gojiberry is a Go framework.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}

	pressKey(t, ed, kb.Home)
	for range len("gojiberry") {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, strings.HasPrefix(field(state, "text"), "gojiberry"), `set up: the document should start with "gojiberry"`)

	ed.setNextDialog(true, "gojiberry")
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+20, b.Y+10, chromedp.Button("right"))); err != nil {
		t.Fatalf("right-clicking the canvas: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
		t.Fatalf("waiting for the context menu: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click(`//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"Mark for Index")]`)); err != nil {
		t.Fatalf("clicking Mark for Index…: %v", err)
	}
	checkCDP(t, ed.lastDialogDefaultValue() == "gojiberry", `Mark for Index's own prompt should be prefilled with the current selection, got default %q`, ed.lastDialogDefaultValue())
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after marking for index: %v", err)
	}

	openFileMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#file-menu-index", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert Index: %v", err)
	}
	state = docStateCDP(t, ed)
	indexText := field(state, "text")
	checkCDP(t, regexp.MustCompile(`gojiberry {2}1`).MatchString(indexText), `expected the inserted index to include "gojiberry  1", got %q`, indexText)

	reportCDP(t, ed)
}
