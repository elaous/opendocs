//go:build cdp

package editor

// share_cdp_test.go is the chromedp port of e2e/verify_share.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/chromedp"
)

// TestShareEndToEndCDP mirrors verify_share.ts: with the default
// LocalStorage backend, Share explains why there's no link instead of
// showing one that would just 404; once switched to a Remote backend,
// it produces a real link (View only by default, live-updating as the
// mode picker changes), Copy Link puts it on the system clipboard and
// shows a confirmation hint; and a ?doc=&share=view link forces View
// mode on load while an ordinary load starts back in Edit mode.
func TestShareEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")

	ed := launchEditorCDP(t, port, "")
	if err := chromedp.Run(ed.ctx, browser.SetPermission(
		&browser.PermissionDescriptor{Name: "clipboard-read"}, browser.PermissionSettingGranted,
	).WithOrigin(fmt.Sprintf("http://localhost:%s", port))); err != nil {
		t.Fatalf("granting clipboard-read: %v", err)
	}
	if err := chromedp.Run(ed.ctx, browser.SetPermission(
		&browser.PermissionDescriptor{Name: "clipboard-write"}, browser.PermissionSettingGranted,
	).WithOrigin(fmt.Sprintf("http://localhost:%s", port))); err != nil {
		t.Fatalf("granting clipboard-write: %v", err)
	}

	// --- With the default LocalStorage backend, Share explains why
	// there's no link instead of showing one that would just 404. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-share", chromedp.ByID),
		chromedp.Sleep(150*time.Millisecond),
	); err != nil {
		t.Fatalf("opening the Share panel: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#share-panel"), "expected the Share panel to open")
	checkCDP(t, isVisibleCDP(t, ed, "#share-unavailable"), "expected the no-remote-server explanation with the default LocalStorage backend")
	checkCDP(t, !isVisibleCDP(t, ed, "#share-available"), "expected the mode picker/link hidden with the default LocalStorage backend")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#share-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Share panel: %v", err)
	}

	// --- Switch to a Remote backend -- now Share produces a real link. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
	setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://docs.example.com")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-share", chromedp.ByID),
		chromedp.Sleep(150*time.Millisecond),
	); err != nil {
		t.Fatalf("reopening the Share panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#share-unavailable"), "expected the no-remote-server explanation gone once a Remote server is configured")
	checkCDP(t, isVisibleCDP(t, ed, "#share-available"), "expected the mode picker/link visible once a Remote server is configured")

	// --- View only is the default mode, and the link reflects it. ---
	mode := inputValueCDP(t, ed, "#share-mode")
	checkCDP(t, mode == "view", "expected View only as the default share mode, got %q", mode)
	link := inputValueCDP(t, ed, "#share-link")
	checkCDP(t, strings.Contains(link, "share=view"), "expected the link to carry share=view by default, got %q", link)
	checkCDP(t, strings.Contains(link, "server=https%3A%2F%2Fdocs.example.com"), "expected the link to carry the configured server, got %q", link)
	checkCDP(t, strings.Contains(link, "doc=default"), "expected the link to carry the current document's own id, got %q", link)

	// --- Switching to "Can edit" updates the link live, no separate
	// Generate step. ---
	selectOptionCDP(t, ed, "#share-mode", "edit")
	link = inputValueCDP(t, ed, "#share-link")
	checkCDP(t, strings.Contains(link, "share=edit"), "expected the link to update to share=edit, got %q", link)

	// --- Copy Link puts the current link on the system clipboard and
	// shows a confirmation hint. ---
	checkCDP(t, !isVisibleCDP(t, ed, "#share-copied-hint"), "expected the copied hint hidden before Copy Link is clicked")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#share-copy", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Copy Link: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#share-copied-hint"), "expected the copied hint to appear immediately after Copy Link")

	// The actual clipboard write happens in its own goroutine, so poll
	// for it rather than assuming it landed synchronously.
	clipJS := `navigator.clipboard.readText()`
	var clip string
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(clipJS, &clip, awaitPromise)); err != nil {
			t.Fatalf("reading the clipboard: %v", err)
		}
		if clip == link || time.Now().After(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	checkCDP(t, clip == link, "expected the clipboard to hold the shown link, got %q", clip)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#share-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Share panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#share-panel"), "expected the Share panel closed")

	// Reset back to the default so this script leaves no state behind.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings to reset: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "localstorage")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("resetting Settings: %v", err)
	}

	reportCDP(t, ed)

	// --- Opening a ?doc=&share=view link forces View mode on load,
	// regardless of whatever Edit/View state a previous instance had. ---
	{
		ed2 := launchEditorCDP(t, port, "?doc=shared123&share=view")
		viewBtnClass := attrCDP(t, ed2, "#toolbar-viewmode", "class")
		checkCDP(t, strings.Contains(viewBtnClass, "active"),
			"expected a ?share=view link to force View mode on load, got #toolbar-viewmode class=%q", viewBtnClass)
		reportCDP(t, ed2)
	}

	// --- A plain reload (no share params) starts back in Edit mode. ---
	{
		ed3 := launchEditorCDP(t, port, "")
		viewBtnClass := attrCDP(t, ed3, "#toolbar-viewmode", "class")
		checkCDP(t, !strings.Contains(viewBtnClass, "active"),
			"expected an ordinary load (no share params) to start in Edit mode, got #toolbar-viewmode class=%q", viewBtnClass)
		reportCDP(t, ed3)
	}
}
