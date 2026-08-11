//go:build cdp

package editor

// templates_cdp_test.go is the chromedp port of e2e/verify_templates.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestTemplatesEndToEndCDP mirrors verify_templates.ts: opens File >
// New from Template…, confirms all four built-in templates are
// listed, picks "Meeting Notes" via its own card's "Use Template"
// button, and confirms the new document starts with the right
// heading/bullet structure with the cursor reset to the top.
func TestTemplatesEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-templates", chromedp.ByID),
		chromedp.WaitVisible(`#templates-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Templates panel: %v", err)
	}

	n := countCDP(t, ed, "#templates-list .template-item")
	checkCDP(t, n == 4, "expected 4 built-in templates, got %d", n)
	labels := allTextContentsCDP(t, ed, "#templates-list .template-item-label")
	for _, want := range []string{"Meeting Notes", "Resume", "Business Letter", "Project Report"} {
		checkCDP(t, slices.Contains(labels, want), "expected %q among template names, got %v", want, labels)
	}

	// Picking "Meeting Notes" starts a brand new document pre-filled
	// with its own heading/bullet structure and closes the panel.
	//
	// WaitNotVisible on the plain #templates-panel selector, not the
	// compound "#templates-panel:not(.hidden)" the opening wait above
	// uses: once .hidden gets added back, that compound selector stops
	// matching *any* node at all, and chromedp's own node search (a
	// fresh query every retry) never has a node to check visibility
	// against in the first place -- the retry loop just spins forever
	// waiting for a node that will never (re)appear, since the very
	// state change being waited for is what stops the selector from
	// matching. Found by watching this hang for real rather than
	// assuming the "not(.hidden)" pattern that works fine for
	// WaitVisible (waiting for something to *start* matching) carries
	// over symmetrically to WaitNotVisible (waiting for something to
	// *stop* matching) -- it doesn't. The plain #templates-panel
	// selector always matches (the element is never removed from the
	// DOM, only display:none via the class), so WaitNotVisible has a
	// real node to keep checking.
	const useTemplateXPath = `//div[contains(@class,"template-item")][.//*[contains(@class,"template-item-label") and text()="Meeting Notes"]]//button[contains(text(),"Use Template")]`
	if err := chromedp.Run(ed.ctx,
		chromedp.Click(useTemplateXPath),
		chromedp.WaitNotVisible("#templates-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("picking the Meeting Notes template: %v", err)
	}

	state := docStateCDP(t, ed)
	text := field(state, "text")
	checkCDP(t, strings.HasPrefix(text, "Meeting Notes"), `expected the new document to start with "Meeting Notes", got %q`, text)
	checkCDP(t, strings.Contains(text, "Agenda"), `expected "Agenda" in the templated text, got %q`, text)
	checkCDP(t, strings.Contains(text, "Action Items"), `expected "Action Items" in the templated text, got %q`, text)
	checkCDP(t, field(state, "cursor") == "0", "expected the cursor reset to the top of the new document, got cursor=%s", field(state, "cursor"))

	blocks := strings.Split(field(state, "blocks"), ",")
	checkCDP(t, len(blocks) > 3 && blocks[0] == "heading1", `expected the first block to be heading1 ("Meeting Notes"), got %v`, blocks)
	checkCDP(t, len(blocks) > 3 && blocks[2] == "heading2", `expected the third block to be heading2 ("Agenda"), got %v`, blocks)
	checkCDP(t, len(blocks) > 3 && blocks[3] == "bullet", "expected the fourth block to be a bullet item, got %v", blocks)

	reportCDP(t, ed)
}
