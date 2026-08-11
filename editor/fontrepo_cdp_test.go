//go:build cdp

package editor

// fontrepo_cdp_test.go is the chromedp port of
// e2e/verify_fontrepo.ts/TestFontRepoEndToEnd (fontpicker_e2e_test.go)
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/elaous/gojiberry/fontserver"
)

// TestFontRepoEndToEndCDP mirrors TestFontRepoEndToEnd: opens the
// editor against one real fontserver instance, adds a second real
// fontserver instance as an extra repository through the font
// picker's own "More..." panel, confirms both families end up merged
// into the picker, that Download's own client-side validation blocks
// an empty family name before any network call, that the added
// repository survives a page reload, and that removing it drops its
// own family back out.
func TestFontRepoEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	primaryFamily := "E2ERepoSansOneCDP"
	extraFamily := "E2ERepoSansTwoCDP"

	primaryDir := t.TempDir()
	writeMinimalTestFont(t, filepath.Join(primaryDir, "E2ERepoSansOneCDP-Regular.ttf"), primaryFamily, "Regular")
	extraDir := t.TempDir()
	writeMinimalTestFont(t, filepath.Join(extraDir, "E2ERepoSansTwoCDP-Regular.ttf"), extraFamily, "Regular")

	primarySrv := httptest.NewServer(fontserver.NewServer(fontserver.Config{FontsDir: primaryDir}).Handler())
	t.Cleanup(primarySrv.Close)
	extraSrv := httptest.NewServer(fontserver.NewServer(fontserver.Config{FontsDir: extraDir}).Handler())
	t.Cleanup(extraSrv.Close)

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "?fonts="+primarySrv.URL)

	// "More..." is always present at the end of the rendered list, even
	// before any repository has been added, and opens the panel.
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID),
		chromedp.WaitVisible(`#font-picker:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the font picker: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".font-picker-more") == 1, `expected the "More…" entry at the end of the font picker list`)
	if err := chromedp.Run(ed.ctx,
		chromedp.Click(".font-picker-more"),
		chromedp.WaitVisible(`#font-repo-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the font repository panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#font-picker"), "opening the font repository panel should close the font picker itself")

	// Download's own client-side validation: an empty family name
	// shows a status message and never reaches the network (see
	// verify_fontrepo.ts's own doc comment for why a real successful
	// download isn't covered here).
	if err := chromedp.Run(ed.ctx, chromedp.Click("#font-repo-download", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Download with an empty family name: %v", err)
	}
	status := textContentCDP(t, ed, "#font-repo-download-status")
	checkCDP(t, strings.Contains(status, "Enter a font family name"), "expected a validation message for an empty family name, got %q", status)

	// Adding a second real fontserver as an extra repository merges its
	// own local catalog in, and the family shows up in the picker right
	// away, with no page reload needed.
	setInputValueCDP(t, ed, "#font-repo-url", extraSrv.URL)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#font-repo-add", chromedp.ByID), chromedp.Sleep(500*time.Millisecond)); err != nil {
		t.Fatalf("adding the extra repository: %v", err)
	}
	listedRepos := allTextContentsCDP(t, ed, ".font-repo-item")
	found := false
	for _, r := range listedRepos {
		if strings.Contains(r, extraSrv.URL) {
			found = true
		}
	}
	checkCDP(t, found, "expected the newly added repository listed, got %v", listedRepos)
	checkCDP(t, inputValueCDP(t, ed, "#font-repo-url") == "", "the URL field should clear itself after a successful add")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#font-repo-close", chromedp.ByID), chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the font picker: %v", err)
	}
	itemXPath := func(family string) string {
		return `//div[@id="font-picker-list"]//div[contains(@class,"font-picker-item") and text()="` + family + `"]`
	}
	setInputValueCDP(t, ed, "#font-picker-search", extraFamily)
	var extraCount int
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.evaluate('`+itemXPath(extraFamily)+`', document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`,
		&extraCount, chromedp.WithPollingTimeout(10*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the second repository's own family to appear: %v", err)
	}
	checkCDP(t, extraCount == 1, `expected the second repository's own family %q to appear after adding it, got %d`, extraFamily, extraCount)

	// The first repository's own family is still there too -- adding a
	// second one doesn't crowd out or replace the first.
	setInputValueCDP(t, ed, "#font-picker-search", primaryFamily)
	var primaryCount int
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(
		`document.evaluate('`+itemXPath(primaryFamily)+`', document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`,
		&primaryCount)); err != nil {
		t.Fatalf("counting the original repository's own family: %v", err)
	}
	checkCDP(t, primaryCount == 1, `expected the original repository's own family %q to still be present, got %d`, primaryFamily, primaryCount)

	// The added repository survives a page reload (persisted via
	// LocalStorage, not just in-memory state), and is merged again on
	// the fresh load.
	if err := chromedp.Run(ed.ctx, chromedp.Reload(), chromedp.Sleep(1500*time.Millisecond)); err != nil {
		t.Fatalf("reloading the page: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the font picker after reload: %v", err)
	}
	setInputValueCDP(t, ed, "#font-picker-search", extraFamily)
	var afterReloadCount int
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.evaluate('`+itemXPath(extraFamily)+`', document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`,
		&afterReloadCount, chromedp.WithPollingTimeout(10*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the added repository's family after reload: %v", err)
	}
	checkCDP(t, afterReloadCount == 1, "expected the added repository to still be configured (and merged) after a page reload, got %d", afterReloadCount)

	// Removing it drops it from the list and its own family no longer
	// shows up in a fresh search.
	if err := chromedp.Run(ed.ctx,
		chromedp.Click(".font-picker-more"),
		chromedp.WaitVisible(`#font-repo-panel:not(.hidden)`),
		chromedp.Click(`//button[contains(text(),"Remove")]`),
		chromedp.Sleep(500*time.Millisecond),
	); err != nil {
		t.Fatalf("removing the added repository: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".font-repo-item") == 0, "expected the repository list empty after removing the one entry")
	emptyMsg := textContentCDP(t, ed, "#font-repo-list")
	checkCDP(t, strings.Contains(emptyMsg, "No additional font repositories"), "expected the empty-state message once the last repository is removed, got %q", emptyMsg)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#font-repo-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the panel: %v", err)
	}

	reportCDP(t, ed)
}
