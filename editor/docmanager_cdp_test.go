//go:build cdp

package editor

// docmanager_cdp_test.go is the chromedp port of e2e/verify_docmanager.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// cardHasClassCDP reports whether the .docmanager-card whose own
// .docmanager-title includes title carries CSS class cls.
func cardHasClassCDP(t *testing.T, ed *cdpEditor, title, cls string) bool {
	t.Helper()
	var has bool
	js := fmt.Sprintf(`(() => {
		const cards = Array.from(document.querySelectorAll('.docmanager-card'));
		const card = cards.find(c => (c.querySelector('.docmanager-title')?.textContent || '').includes(%q));
		return !!card && card.classList.contains(%q);
	})()`, title, cls)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &has)); err != nil {
		t.Fatalf("cardHasClassCDP(%q, %q): %v", title, cls, err)
	}
	return has
}

// cardPreviewTextCDP reads the .docmanager-preview textContent inside
// the .docmanager-card whose own .docmanager-title includes title.
func cardPreviewTextCDP(t *testing.T, ed *cdpEditor, title string) string {
	t.Helper()
	var s string
	js := fmt.Sprintf(`(() => {
		const cards = Array.from(document.querySelectorAll('.docmanager-card'));
		const card = cards.find(c => (c.querySelector('.docmanager-title')?.textContent || '').includes(%q));
		return card ? (card.querySelector('.docmanager-preview')?.textContent || '') : '';
	})()`, title)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &s)); err != nil {
		t.Fatalf("cardPreviewTextCDP(%q): %v", title, err)
	}
	return s
}

// TestDocManagerEndToEndCDP mirrors verify_docmanager.ts: the panel
// lists the currently-open document, "New Document" starts a real
// blank document that becomes the new current one, clicking a card
// opens it, a right-click's own context menu Duplicate adds a real
// copy, that same menu's Delete really removes one, the search box
// filters the grid by title, and the sort control reorders it.
func TestDocManagerEndToEndCDP(t *testing.T) {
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
			t.Fatalf("opening File > Open: %v", err)
		}
	}
	clickCard := func(title string) {
		cardBox := boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", title)
		if cardBox == nil {
			t.Fatalf("no docmanager-card found with title %q", title)
		}
		clickBoxCDP(t, ed, cardBox)
	}
	// openCardMenu right-clicks the card whose title includes title and
	// waits for its own context menu to render into
	// #docmanager-contextmenu (openDocManagerMenu rebuilds that
	// container fresh each time, so waiting for the Duplicate button
	// specifically confirms this card's own menu, not a stale one from
	// a previous right-click).
	openCardMenu := func(title string) {
		cardBox := boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", title)
		if cardBox == nil {
			t.Fatalf("no docmanager-card found with title %q", title)
		}
		clickBoxCDP(t, ed, cardBox, chromedp.Button("right"))
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`//*[@id="docmanager-contextmenu"]//button[contains(text(),"Duplicate")]`)); err != nil {
			t.Fatalf("waiting for %q's own context menu: %v", title, err)
		}
	}
	clickDocMenuItem := func(label string) {
		xpath := `//*[@id="docmanager-contextmenu"]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking document context menu item %q: %v", label, err)
		}
	}
	cardTitles := func() []string { return allTextContentsCDP(t, ed, ".docmanager-title") }

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Original document")
	// Autosave is debounced (defaultAutosaveDelayMs = 1500ms) -- wait
	// for it to actually flush to storage before the manager panel
	// lists it.
	time.Sleep(1700 * time.Millisecond)

	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document manager's own cards: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 1, "expected 1 listed document before New Document, got %d", countCDP(t, ed, ".docmanager-card"))
	checkCDP(t, cardHasClassCDP(t, ed, "Original document", "docmanager-current"), "the only document should be marked current")
	checkCDP(t, strings.Contains(cardPreviewTextCDP(t, ed, "Original document"), "Original document"),
		"the card preview should show a snippet of the document's own text")

	// A right-click on the current document's own card still offers a
	// context menu -- close it again via the backdrop without acting,
	// so it doesn't affect the assertions below.
	openCardMenu("Original document")
	if err := chromedp.Run(ed.ctx, chromedp.Click(".docmanager-contextmenu-backdrop", chromedp.ByQuery)); err != nil {
		t.Fatalf("closing the card context menu via the backdrop: %v", err)
	}
	waitForCountCDP(t, ed, "#docmanager-contextmenu button", 0, 5*time.Second)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-new", chromedp.ByID)); err != nil {
		t.Fatalf("clicking New Document: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('docmanager-panel').classList.contains('hidden')`, 5*time.Second)
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "", "new document should start blank, got text=%q", field(state, "text"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	typeTextCDP(t, ed, "Second document")
	time.Sleep(1700 * time.Millisecond)

	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document manager's own cards: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 2, "expected 2 listed documents, got %d", countCDP(t, ed, ".docmanager-card"))
	checkCDP(t, cardHasClassCDP(t, ed, "Second document", "docmanager-current"), "the new document should be marked current")

	// Search filters the grid by title, live, and clearing it restores
	// the full list.
	setInputValueCDP(t, ed, "#docmanager-search", "Original")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Original document") != nil,
		`search "Original" should keep the matching card`)
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Second document") == nil,
		`search "Original" should hide the non-matching card`)

	setInputValueCDP(t, ed, "#docmanager-search", "zzz-no-match")
	// Poll for the real message substring directly (see
	// versions_cdp_test.go's own doc comment on the identical
	// pattern): a transient placeholder or a stale NodeID from a
	// plain WaitVisible+TextContent pair could otherwise pass or crash
	// this check before the real "no matches" message settles.
	var emptyMsg string
	js := `(() => { const t = document.querySelector('.docmanager-empty')?.textContent || ''; return t.includes('No documents match') ? t : ''; })()`
	if err := chromedp.Run(ed.ctx, chromedp.Poll(js, &emptyMsg, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("waiting for the no-matches message: %v", err)
	}
	checkCDP(t, strings.Contains(emptyMsg, "No documents match"),
		`a query with no matches should show a "no matches" message, not an empty grid, got %q`, emptyMsg)

	setInputValueCDP(t, ed, "#docmanager-search", "")
	waitForCountCDP(t, ed, ".docmanager-card", 2, 5*time.Second)

	// Sort by Name orders the grid alphabetically by title.
	selectOptionCDP(t, ed, "#docmanager-sort", "name")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(200*time.Millisecond)); err != nil {
		t.Fatalf("waiting after sorting by Name: %v", err)
	}
	titles := cardTitles()
	checkCDP(t, len(titles) == 2 && titles[0] == "Original document" && titles[1] == "Second document",
		"sort by Name should order alphabetically, got %v", titles)

	// Sort by Last modified still renders every document (LocalStorage,
	// this suite's default backend, tracks no real timestamp, so the
	// exact order isn't asserted here, just that switching back
	// doesn't drop or duplicate a card).
	selectOptionCDP(t, ed, "#docmanager-sort", "modified")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(200*time.Millisecond)); err != nil {
		t.Fatalf("waiting after sorting by Last modified: %v", err)
	}
	titles = cardTitles()
	hasOriginal, hasSecond := false, false
	for _, ti := range titles {
		if ti == "Original document" {
			hasOriginal = true
		}
		if ti == "Second document" {
			hasSecond = true
		}
	}
	checkCDP(t, len(titles) == 2 && hasOriginal && hasSecond,
		"sort by Last modified should still show both documents, got %v", titles)

	// Clicking a non-current card opens it directly -- its own text
	// really comes back, not just #doc-state going blank/erroring.
	clickCard("Original document")
	waitForConditionCDP(t, ed, `document.getElementById('docmanager-panel').classList.contains('hidden')`, 5*time.Second)
	time.Sleep(300 * time.Millisecond)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Original document",
		"expected to be back on the original document, got text=%q", field(state, "text"))

	// Duplicate (from the context menu) adds a real, independent copy.
	openDocManager()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".docmanager-card")); err != nil {
		t.Fatalf("waiting for the document manager's own cards: %v", err)
	}
	openCardMenu("Original document")
	clickDocMenuItem("Duplicate")
	waitForCountCDP(t, ed, ".docmanager-card", 3, 5*time.Second)
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 3, "expected 3 listed documents after Duplicate, got %d", countCDP(t, ed, ".docmanager-card"))
	checkCDP(t, countCDP(t, ed, "#docmanager-contextmenu button") == 0,
		"the context menu should close itself after an action, not stay open")

	// Delete moves the second document to the trash (no confirmation
	// dialog -- that's a reversible move now, see trash_cdp_test.go for
	// the trash view itself) -- it drops out of this normal view
	// immediately, the same as if it were really gone.
	openCardMenu("Second document")
	clickDocMenuItem("Delete")
	waitForCountCDP(t, ed, ".docmanager-card", 2, 5*time.Second)
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 2, "expected 2 listed documents after Delete, got %d", countCDP(t, ed, ".docmanager-card"))
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Second document") == nil,
		"the deleted document should no longer be listed in the normal view")

	reportCDP(t, ed)
}
