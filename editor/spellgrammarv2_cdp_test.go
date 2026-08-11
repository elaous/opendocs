//go:build cdp

package editor

// spellgrammarv2_cdp_test.go is the chromedp port of
// e2e/verify_spellgrammarv2.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestSpellGrammarV2EndToEndCDP mirrors verify_spellgrammarv2.ts:
// automatic language detection when switching into a saved
// differently-languaged document via the document manager, the
// dedicated Spelling & Grammar panel (filter tabs/click-to-jump/inline
// Fix), the inline hover tooltip, and Tab-to-fix.
func TestSpellGrammarV2EndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	openDocManager := func() {
		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-open", chromedp.ByID),
		); err != nil {
			t.Fatalf("opening the Document Manager: %v", err)
		}
	}
	docCardXPath := func(text string) string {
		return `//div[contains(@class,"docmanager-card")][.//*[contains(@class,"docmanager-title") and contains(text(),"` + text + `")]]`
	}

	// --- Language detection. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "El perro corre por el parque y la gente que lo ve se sorprende con su velocidad, una historia que se cuenta para todos.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(1700*time.Millisecond)); err != nil {
		t.Fatalf("waiting for the autosave debounce: %v", err)
	}

	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document card: %v", err)
	}
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#docmanager-new", chromedp.ByID),
		chromedp.WaitNotVisible("#docmanager-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("switching to a fresh document: %v", err)
	}

	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document card: %v", err)
	}
	ed.setNextDialog(true, "")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click(docCardXPath("El perro")),
		chromedp.WaitNotVisible("#docmanager-panel", chromedp.ByID),
		chromedp.Sleep(200*time.Millisecond),
	); err != nil {
		t.Fatalf("opening the Spanish document: %v", err)
	}
	dialogMessage := ed.lastDialogMessage()
	checkCDP(t, strings.Contains(dialogMessage, "Spanish"), "expected a language-mismatch prompt mentioning Spanish, got %q", dialogMessage)

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-language", chromedp.ByID),
		chromedp.WaitVisible(`#language-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Language panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#settings-spellcheck-language") == "es",
		"accepting the language-mismatch prompt should switch the spell-check language to Spanish")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#language-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Language panel: %v", err)
	}

	// Switch back to English for the rest of this test.
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-language", chromedp.ByID),
	); err != nil {
		t.Fatalf("reopening the Language panel: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-spellcheck-language", "en")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-spellcheck-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving the Language panel: %v", err)
	}

	// --- Dedicated Spelling & Grammar panel. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "This is a wrold with the the repeated word.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-spellgrammar", chromedp.ByID),
		chromedp.WaitVisible(`#spellgrammar-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Spelling & Grammar panel: %v", err)
	}
	itemCount := countCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, itemCount == 2, "expected 2 flagged issues (1 spelling, 1 grammar), got %d", itemCount)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#spellgrammar-filter-spelling", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the Spelling filter: %v", err)
	}
	itemCount = countCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, itemCount == 1, "Spelling filter should narrow to just the misspelled word, got %d", itemCount)
	firstText := textContentCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, strings.Contains(firstText, "wrold"), `expected the spelling entry to mention "wrold", got %s`, firstText)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#spellgrammar-filter-grammar", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the Grammar filter: %v", err)
	}
	itemCount = countCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, itemCount == 1, "Grammar filter should narrow to just the repeated word, got %d", itemCount)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#spellgrammar-filter-all", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the All filter: %v", err)
	}
	itemCount = countCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, itemCount == 2, "All filter should restore both entries, got %d", itemCount)

	// Fix the grammar issue via its own inline Fix button.
	if err := chromedp.Run(ed.ctx, chromedp.Click(
		`//div[@id="spellgrammar-list"]//div[contains(@class,"comment-item") and contains(.,"Repeated word")]//button`)); err != nil {
		t.Fatalf("clicking the grammar Fix button: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after fixing the grammar issue: %v", err)
	}
	itemCount = countCDP(t, ed, "#spellgrammar-list .comment-item")
	checkCDP(t, itemCount == 1, "fixing the grammar issue should leave just the spelling one, got %d", itemCount)
	state := docStateCDP(t, ed)
	checkCDP(t, !strings.Contains(field(state, "text"), "the the"), `expected the repeated "the the" to be fixed, got %q`, field(state, "text"))

	// Fix the remaining spelling issue too.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#spellgrammar-list .comment-item button")); err != nil {
		t.Fatalf("clicking the spelling Fix button: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after fixing the spelling issue: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, ".outline-empty"), "the panel should show its own empty state once every issue is fixed")
	state = docStateCDP(t, ed)
	checkCDP(t, strings.Contains(field(state, "text"), "wold"),
		`expected "wrold" to have been corrected to its top suggestion "wold", got %q`, field(state, "text"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#spellgrammar-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Spelling & Grammar panel: %v", err)
	}

	// --- Click-to-jump. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "A wrold of typos.")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-spellgrammar", chromedp.ByID),
		chromedp.WaitVisible(`#spellgrammar-panel:not(.hidden)`),
		chromedp.Click("#spellgrammar-list .comment-text"),
		chromedp.WaitNotVisible("#spellgrammar-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("clicking the flagged entry's own text: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "2", "clicking the entry should move the cursor to the flagged word's own start (index 2), got cursor=%s", field(state, "cursor"))

	// --- Inline hover tooltip. Re-fetch the canvas box: task #222's
	// own fix made this hover tooltip require real proximity to the
	// actual flagged word, and the canvas's own on-page position can
	// genuinely shift after this many panel-opening/closing scenarios. ---
	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "wrold")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+100, b.Y+100)); err != nil {
		t.Fatalf("moving the mouse onto the flagged word: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#spellgrammar-preview:not(.hidden)`)); err != nil {
		t.Fatalf("waiting for the hover tooltip: %v", err)
	}
	previewText := textContentCDP(t, ed, "#spellgrammar-preview")
	checkCDP(t, strings.Contains(previewText, "wold"), `the hover tooltip should suggest "wold" for "wrold", got %q`, previewText)
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+600, b.Y+600)); err != nil {
		t.Fatalf("moving the mouse away: %v", err)
	}
	var previewHidden bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('spellgrammar-preview').classList.contains('hidden')`,
		&previewHidden, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the hover tooltip to hide: %v", err)
	}

	// --- Tab-to-fix. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "wrold")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight)
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab-to-fix: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "wold", `Tab should have fixed "wrold" to its top suggestion "wold", got %q`, field(state, "text"))

	reportCDP(t, ed)
}
