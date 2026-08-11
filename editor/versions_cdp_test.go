//go:build cdp

package editor

// versions_cdp_test.go is the chromedp port of e2e/verify_versions.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestVersionsEndToEndCDP mirrors verify_versions.ts: "Save Version
// Now" really persists a snapshot of the document's current text, the
// panel lists every saved version newest first with its own label (or
// "Unlabeled" when the prompt was left blank/cancelled), Restore
// really replaces the live document's own text, Delete really removes
// one from the list, and the periodic autosave timer (task #226)
// saves automatically -- but only when the document actually changed
// since the last snapshot.
func TestVersionsEndToEndCDP(t *testing.T) {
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
	typeTextCDP(t, ed, "First version text")

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-versions", chromedp.ByID),
		chromedp.WaitVisible(`#version-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening File > Version History: %v", err)
	}

	// Nothing saved yet. Polled (a fresh Runtime.Evaluate each
	// attempt), not WaitVisible followed by a separate TextContent
	// call: the panel briefly shows its own "Loading…" placeholder
	// before the real empty-state message replaces it, and a plain
	// TextContent call landing in that window would either read the
	// wrong text or -- worse -- hit a stale NodeID ("No node with
	// given id found (-32000)") if the replacement happens between
	// resolving the node and reading it. Poll for the real message
	// substring directly rather than merely "some text", so a
	// still-loading placeholder can't satisfy it early.
	var emptyMsg string
	js := `(() => { const t = document.querySelector('.version-empty')?.textContent || ''; return t.includes('No versions saved') ? t : ''; })()`
	if err := chromedp.Run(ed.ctx, chromedp.Poll(js, &emptyMsg, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("waiting for the empty-state message: %v", err)
	}
	checkCDP(t, strings.Contains(emptyMsg, "No versions saved"), "an empty version history should say so, not show a blank list, got %q", emptyMsg)

	// Save Version Now, labeled.
	ed.setNextDialog(true, "Draft one")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#version-save-now", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Save Version Now: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".version-item")); err != nil {
		t.Fatalf("waiting for the first saved version: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".version-item") == 1, "expected 1 saved version, got %d", countCDP(t, ed, ".version-item"))
	checkCDP(t, nthTextContentCDP(t, ed, ".version-item-label", 0) == "Draft one",
		"the saved version should show the label entered in the prompt, got %q", nthTextContentCDP(t, ed, ".version-item-label", 0))

	// Edit the document, then save a second, unlabeled version (a
	// cancelled/blank prompt still saves).
	if err := chromedp.Run(ed.ctx, chromedp.Click("#version-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Version panel: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, "a", input.ModifierCtrl)
	typeTextCDP(t, ed, "Second version text")

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-versions", chromedp.ByID),
		chromedp.WaitVisible(`#version-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening File > Version History: %v", err)
	}
	ed.setNextDialog(false, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#version-save-now", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Save Version Now (unlabeled): %v", err)
	}
	waitForCountCDP(t, ed, ".version-item", 2, 5*time.Second)
	checkCDP(t, countCDP(t, ed, ".version-item") == 2, "expected 2 saved versions, got %d", countCDP(t, ed, ".version-item"))
	// Newest first: the just-saved, unlabeled version is item 0.
	checkCDP(t, nthTextContentCDP(t, ed, ".version-item-label", 0) == "Unlabeled",
		`a cancelled/blank label prompt should still save, shown as "Unlabeled", got %q`, nthTextContentCDP(t, ed, ".version-item-label", 0))
	checkCDP(t, nthTextContentCDP(t, ed, ".version-item-label", 1) == "Draft one",
		"the earlier labeled version should still be listed, one row down, got %q", nthTextContentCDP(t, ed, ".version-item-label", 1))

	// Restore the older ("Draft one") version -- after confirming the
	// browser dialog restoreVersion raises -- and check the live
	// document's own text really reverted.
	ed.setNextDialog(true, "")
	clickButtonWithTextCDP(t, ed, ".version-item", 1, "Restore")
	// Polled by class, not chromedp.WaitNotVisible("#version-panel:not(.hidden)"):
	// once .hidden is added, that compound selector matches zero
	// nodes rather than one now-hidden node, and WaitNotVisible hangs
	// forever waiting for a node it can never find (the same
	// zero-nodes-vs-hidden-node trap documented on
	// cdptestkit_test.go's own closeCanvasContextMenu-adjacent
	// helpers).
	waitForConditionCDP(t, ed, `document.getElementById('version-panel').classList.contains('hidden')`, 5*time.Second)
	time.Sleep(300 * time.Millisecond)
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "First version text",
		"expected the restored document's own text, got text=%q", field(state, "text"))

	// Delete the now-current-again "Draft one" version.
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-versions", chromedp.ByID),
		chromedp.WaitVisible(`#version-panel:not(.hidden)`),
		chromedp.WaitVisible(".version-item"),
	); err != nil {
		t.Fatalf("reopening File > Version History before delete: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".version-item") == 2, "expected both versions still listed before delete, got %d", countCDP(t, ed, ".version-item"))
	ed.setNextDialog(true, "")
	clickButtonWithTextCDP(t, ed, ".version-item", 1, "Delete")
	waitForCountCDP(t, ed, ".version-item", 1, 5*time.Second)
	checkCDP(t, countCDP(t, ed, ".version-item") == 1, "expected 1 saved version after delete, got %d", countCDP(t, ed, ".version-item"))
	checkCDP(t, nthTextContentCDP(t, ed, ".version-item-label", 0) == "Unlabeled",
		"the remaining version after delete should be the one that was not deleted, got %q", nthTextContentCDP(t, ed, ".version-item-label", 0))

	reportCDP(t, ed)

	// --- Task #226's own periodic autosave: a version gets saved
	// automatically on a timer, not only via the manual "Save Version
	// Now" button, but only when the document actually changed since
	// the last snapshot. A fresh editor instance with
	// ?versionAutosaveMs= drives the real periodic code path on a
	// short interval instead of production's 10-minute default.
	const periodicIntervalMs = 4000
	periodic := launchEditorCDP(t, newFileServerCDP(t, "."), "?versionAutosaveMs=4000")
	pb := canvasBoxCDP(t, periodic)
	clickCanvasCDP(t, periodic, pb.X+10, pb.Y+10)
	clearDocCDP(t, periodic, pb)
	typeTextCDP(t, periodic, "content worth snapshotting")

	if err := chromedp.Run(periodic.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-versions", chromedp.ByID),
		chromedp.WaitVisible(`#version-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening File > Version History on the periodic instance: %v", err)
	}
	waitForCountCDP(t, periodic, ".version-item", 1, periodicIntervalMs*time.Millisecond+4*time.Second)
	checkCDP(t, countCDP(t, periodic, ".version-item") == 1,
		"expected the periodic timer to save exactly 1 version once, got %d", countCDP(t, periodic, ".version-item"))
	checkCDP(t, nthTextContentCDP(t, periodic, ".version-item-label", 0) == "Autosaved",
		`the periodic version should be labeled "Autosaved", distinguishing it from a manually-saved one, got %q`,
		nthTextContentCDP(t, periodic, ".version-item-label", 0))

	// No further edits happened -- waiting out several more ticks
	// should not add a second, identical "Autosaved" version.
	time.Sleep(periodicIntervalMs*time.Millisecond*3 + time.Second)
	checkCDP(t, countCDP(t, periodic, ".version-item") == 1,
		"expected no duplicate version from an unedited document, got %d", countCDP(t, periodic, ".version-item"))

	// Edit again, close the panel (so the next tick's own "only
	// refresh an open panel" branch is exercised too, not just the
	// always-open case above), then confirm a second periodic version
	// lands once it's reopened.
	if err := chromedp.Run(periodic.ctx, chromedp.Click("#version-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Version panel on the periodic instance: %v", err)
	}
	clickCanvasCDP(t, periodic, pb.X+10, pb.Y+10)
	pressKey(t, periodic, kb.End)
	typeTextCDP(t, periodic, " -- edited again")
	time.Sleep(periodicIntervalMs*time.Millisecond + time.Second)
	if err := chromedp.Run(periodic.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-versions", chromedp.ByID),
		chromedp.WaitVisible(`#version-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening File > Version History on the periodic instance: %v", err)
	}
	waitForCountCDP(t, periodic, ".version-item", 2, periodicIntervalMs*time.Millisecond+4*time.Second)
	checkCDP(t, countCDP(t, periodic, ".version-item") == 2,
		"expected a second periodic version after a further edit, got %d", countCDP(t, periodic, ".version-item"))

	reportCDP(t, periodic)
}
