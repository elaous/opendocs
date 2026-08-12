//go:build cdp

package editor

// trash_cdp_test.go covers the soft-delete/trash system end to end:
// Delete moves a document to the trash instead of removing it, the
// trash view (docmanager-trash-toggle) lists only trashed documents
// with a red "Trashed" tag, a normal-view search still surfaces a
// trashed match (also tagged), Restore brings one back, and Delete
// Permanently/Empty Trash (both behind a real confirm.go dialog,
// unlike the now-instant soft Delete) remove one for good.
//
// Delete Permanently/Empty Trash's own confirm dialog is driven via
// setNextDialog, not an in-app #confirm-modal wait: confirmAction
// (confirm.go) tries a real window.confirm() first and only falls
// back to #confirm-modal if that call *panics* (the Electron-under-
// task-#175 case, where window.confirm() isn't implemented at all).
// Headless Chromium's own window.confirm() is fully functional --
// cdptestkit_test.go's own dialog listener answers it over CDP
// (defaulting to accept, the same as every other native dialog this
// suite drives) -- so it never panics here, and the in-app modal
// fallback is consequently never reachable; waiting on #confirm-modal
// instead of setNextDialog would hang forever.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestTrashEndToEndCDP(t *testing.T) {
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
			chromedp.WaitVisible(".docmanager-card"),
		); err != nil {
			t.Fatalf("opening File > Open: %v", err)
		}
	}
	openCardMenu := func(title string) {
		cardBox := boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", title)
		if cardBox == nil {
			t.Fatalf("no docmanager-card found with title %q", title)
		}
		clickBoxCDP(t, ed, cardBox, chromedp.Button("right"))
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#docmanager-contextmenu button`)); err != nil {
			t.Fatalf("waiting for %q's own context menu: %v", title, err)
		}
	}
	clickDocMenuItem := func(label string) {
		xpath := `//*[@id="docmanager-contextmenu"]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking document context menu item %q: %v", label, err)
		}
	}

	// --- Setup: two documents, "Doc A" then "Doc B" (current). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Doc A")
	time.Sleep(1700 * time.Millisecond)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-file-btn", chromedp.ByID), chromedp.Click("#file-menu-new", chromedp.ByID)); err != nil {
		t.Fatalf("File > New Document: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	typeTextCDP(t, ed, "Doc B")
	time.Sleep(1700 * time.Millisecond)

	openDocManager()
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 2, "expected 2 documents before any delete, got %d", countCDP(t, ed, ".docmanager-card"))

	// --- Delete (soft) "Doc A" (not the current document -- exercises
	// the storage.Load/mutate/Save path, not the live-doc one). No
	// confirm dialog: this step is reversible. ---
	openCardMenu("Doc A")
	clickDocMenuItem("Delete")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Doc A") == nil,
		"a soft-deleted document should disappear from the normal view")

	// --- A normal-view search still surfaces a trashed match, tagged. ---
	setInputValueCDP(t, ed, "#docmanager-search", "Doc A")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	checkCDP(t, cardHasClassCDP(t, ed, "Doc A", "docmanager-trashed"),
		"a trashed document surfaced by search should carry the docmanager-trashed class")
	setInputValueCDP(t, ed, "#docmanager-search", "")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)

	// --- The trash view lists only "Doc A", with New Document hidden
	// and Empty Trash shown. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-trash-toggle", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the trash toggle: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#docmanager-heading") == "Trash", `expected the panel heading to read "Trash"`)
	checkCDP(t, !isVisibleCDP(t, ed, "#docmanager-new"), "expected New Document hidden in the trash view")
	checkCDP(t, isVisibleCDP(t, ed, "#docmanager-empty-trash"), "expected Empty Trash visible in the trash view")
	checkCDP(t, countCDP(t, ed, ".docmanager-card") == 1, "expected 1 document in the trash, got %d", countCDP(t, ed, ".docmanager-card"))
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Doc A") != nil,
		"expected Doc A listed in the trash view")

	// --- A trashed card's own context menu offers Restore/Delete
	// Permanently, not Duplicate/Edit Tags/Delete. Restore brings it
	// back to the normal view, no confirm needed (reversible again). ---
	openCardMenu("Doc A")
	menuText := strings.Join(allTextContentsCDP(t, ed, "#docmanager-contextmenu button"), " | ")
	checkCDP(t, strings.Contains(menuText, "Restore") && strings.Contains(menuText, "Delete Permanently"),
		"expected a trashed card's menu to offer Restore/Delete Permanently, got %q", menuText)
	checkCDP(t, !strings.Contains(menuText, "Duplicate") && !strings.Contains(menuText, "Edit Tags"),
		"expected a trashed card's menu to NOT offer Duplicate/Edit Tags, got %q", menuText)
	clickDocMenuItem("Restore")
	waitForCountCDP(t, ed, ".docmanager-card", 0, 5*time.Second)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-trash-toggle", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the trash toggle back to the normal view: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#docmanager-heading") == "Documents", `expected the panel heading back to "Documents"`)
	waitForCountCDP(t, ed, ".docmanager-card", 2, 5*time.Second)
	checkCDP(t, boxOfCardWithTitleCDP(t, ed, ".docmanager-card", ".docmanager-title", "Doc A") != nil,
		"expected Doc A restored to the normal view")

	// --- Delete Permanently (behind a real confirm dialog, unlike the
	// soft Delete above) removes a trashed document for good. ---
	openCardMenu("Doc A")
	clickDocMenuItem("Delete")
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-trash-toggle", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the trash toggle: %v", err)
	}
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	openCardMenu("Doc A")
	ed.setNextDialog(true, "")
	clickDocMenuItem("Delete Permanently")
	waitForCountCDP(t, ed, ".docmanager-card", 0, 5*time.Second)
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#docmanager-list"), "Trash is empty"),
		`expected "Trash is empty" once the last trashed document is permanently deleted`)

	// --- Empty Trash bulk-deletes everything at once -- soft-delete
	// the current document ("Doc B", exercising deleteDocument's
	// id==ed.docID branch), then confirm the bulk permanent delete. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-trash-toggle", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the trash toggle back to the normal view: %v", err)
	}
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	openCardMenu("Doc B")
	clickDocMenuItem("Delete")
	waitForCountCDP(t, ed, ".docmanager-card", 0, 5*time.Second)
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#docmanager-list"), "No saved documents yet"),
		"expected the normal view empty once its only document is soft-deleted")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-trash-toggle", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the trash toggle: %v", err)
	}
	waitForCountCDP(t, ed, ".docmanager-card", 1, 5*time.Second)
	ed.setNextDialog(true, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#docmanager-empty-trash", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Empty Trash: %v", err)
	}
	waitForCountCDP(t, ed, ".docmanager-card", 0, 5*time.Second)
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#docmanager-list"), "Trash is empty"),
		"expected the trash empty after Empty Trash")

	reportCDP(t, ed)
}
