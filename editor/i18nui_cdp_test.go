//go:build cdp

package editor

// i18nui_cdp_test.go is the chromedp port of e2e/verify_i18n_ui.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestI18nUIEndToEndCDP mirrors verify_i18n_ui.ts: switching the
// Settings panel's UI language to Spanish immediately changes real,
// rendered toolbar/File-menu text (no reload needed), the icon
// alongside a translated File-menu label survives the swap, the
// choice persists across a reload, and switching back to English
// restores the exact original text.
func TestI18nUIEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")
	ed := launchEditorCDP(t, port, "")

	boldTitle := func() string { return attrCDP(t, ed, "#toolbar-bold", "title") }
	newDocLabel := func() string { return textContentCDP(t, ed, "#file-menu-new-label") }
	titleOptionLabel := func() string { return textContentCDP(t, ed, `#toolbar-style option[value="Title"]`) }

	checkCDP(t, boldTitle() == "Bold (Ctrl/Cmd+B)", "expected the English tooltip before any language change, got %q", boldTitle())

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#settings-ui-language") == "", `the UI language field starts on English ("")`)
	selectOptionCDP(t, ed, "#settings-ui-language", "es")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	spanishBoldTitle := boldTitle()
	checkCDP(t, spanishBoldTitle != "" && spanishBoldTitle != "Bold (Ctrl/Cmd+B)",
		"expected a real, different Spanish tooltip immediately after Save, got %q", spanishBoldTitle)
	checkCDP(t, attrCDP(t, ed, "#toolbar-bold", "aria-label") == spanishBoldTitle, "aria-label was updated alongside title, not left stale")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-file-btn", chromedp.ByID)); err != nil {
		t.Fatalf("opening the File menu: %v", err)
	}
	spanishNewDocLabel := newDocLabel()
	checkCDP(t, spanishNewDocLabel != "" && spanishNewDocLabel != "New Document",
		"expected a real, different Spanish File menu label, got %q", spanishNewDocLabel)
	iconCount := countCDP(t, ed, "#file-menu-new .material-symbols-outlined")
	checkCDP(t, iconCount == 1, "expected the file menu item's own icon span to survive the label translation, found %d", iconCount)
	titleOption := titleOptionLabel()
	checkCDP(t, titleOption != "" && titleOption != "Title",
		`expected the Paragraph style dropdown's own "Title" option to translate too, got %q`, titleOption)
	pressKey(t, ed, kb.Escape)

	// --- Persists across a reload, loaded from LocalStorage at boot
	// the same way every other Settings field already does. ---
	if err := chromedp.Run(ed.ctx, chromedp.Reload(), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("reloading: %v", err)
	}
	checkCDP(t, boldTitle() == spanishBoldTitle, "expected the Spanish tooltip to survive a reload, got %q", boldTitle())

	// --- Switching back to English restores the exact original text,
	// not just "whatever happens to be there." ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#settings-ui-language") == "es", "the field reflects the just-reloaded Spanish choice")
	selectOptionCDP(t, ed, "#settings-ui-language", "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings back to English: %v", err)
	}
	checkCDP(t, boldTitle() == "Bold (Ctrl/Cmd+B)", "expected switching back to English to restore the exact original tooltip, got %q", boldTitle())
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-file-btn", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the File menu: %v", err)
	}
	checkCDP(t, newDocLabel() == "New Document", "expected switching back to English to restore the exact original File menu label, got %q", newDocLabel())

	reportCDP(t, ed)
}
