//go:build cdp

package editor

// keybindings_cdp_test.go is the chromedp port of
// e2e/verify_keybindings.ts -- see cdptestkit_test.go's own doc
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

// TestKeybindingsEndToEndCDP mirrors verify_keybindings.ts: the
// Shortcuts panel's Commands section shows each command's real
// current binding, a "Change" button actually captures the next
// keydown as a new binding (verified both by the panel's own
// displayed text and by the *old* key no longer firing while the
// *new* one does), a conflicting combination is rejected rather than
// silently double-bound, Escape cancels an in-progress capture, Reset
// to Defaults restores every command at once, and a rebind survives a
// reload.
func TestKeybindingsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")

	ed := launchEditorCDP(t, port, "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, "a", input.ModifierCtrl)

	// --- The panel shows Bold's own real default binding. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-shortcuts", chromedp.ByID),
		chromedp.WaitVisible(`#shortcuts-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Shortcuts panel: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#keybinding-bold-value") == "Ctrl+B", "Bold should show its own default binding Ctrl+B")

	// --- Rebinding Bold to Ctrl+M takes effect. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#keybinding-bold-change", chromedp.ByID),
		chromedp.WaitVisible(`#keybinding-recording-hint:not(.hidden)`),
	); err != nil {
		t.Fatalf("starting the Bold rebind capture: %v", err)
	}
	pressKey(t, ed, "m", input.ModifierCtrl)
	checkCDP(t, textContentCDP(t, ed, "#keybinding-bold-value") == "Ctrl+M", "Bold should show its own newly-recorded binding Ctrl+M")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#shortcuts-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Shortcuts panel: %v", err)
	}
	refocusCDP(t, ed)

	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), "Bold starts unpressed before exercising the new binding")
	pressKey(t, ed, "b", input.ModifierCtrl)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), "the old Ctrl+B binding should no longer toggle Bold")
	pressKey(t, ed, "m", input.ModifierCtrl)
	checkCDP(t, hasClassCDP(t, ed, "toolbar-bold", "active"), "the newly-recorded Ctrl+M should toggle Bold")
	pressKey(t, ed, "m", input.ModifierCtrl)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), "Ctrl+M toggles Bold back off too")

	// --- Trying to rebind Italic to the same Ctrl+M is rejected. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-shortcuts", chromedp.ByID),
		chromedp.WaitVisible(`#shortcuts-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Shortcuts panel: %v", err)
	}
	italicBefore := textContentCDP(t, ed, "#keybinding-italic-value")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#keybinding-italic-change", chromedp.ByID)); err != nil {
		t.Fatalf("starting the Italic rebind capture: %v", err)
	}
	pressKey(t, ed, "m", input.ModifierCtrl)
	hint := textContentCDP(t, ed, "#keybinding-recording-hint")
	checkCDP(t, strings.Contains(hint, "Bold"), "expected the conflict hint to name Bold, got: %s", hint)
	checkCDP(t, textContentCDP(t, ed, "#keybinding-italic-value") == italicBefore,
		"Italic should keep its own prior binding after a rejected conflicting capture")

	// --- Escape cancels the still-in-progress capture from above. ---
	pressKey(t, ed, kb.Escape)
	if err := chromedp.Run(ed.ctx, chromedp.WaitNotVisible("#keybinding-recording-hint", chromedp.ByID)); err != nil {
		t.Fatalf("waiting for the recording hint to hide after Escape: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#keybinding-italic-value") == italicBefore, "Italic should be untouched after Escape cancels the capture")

	// --- Reset to Defaults restores Bold's own original Ctrl+B. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#keybindings-reset", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Reset to Defaults: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#keybinding-bold-value") == "Ctrl+B", "Reset to Defaults should restore Bold to Ctrl+B")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#shortcuts-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Shortcuts panel: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, "b", input.ModifierCtrl)
	checkCDP(t, hasClassCDP(t, ed, "toolbar-bold", "active"), "Ctrl+B should toggle Bold again after Reset to Defaults")
	pressKey(t, ed, "b", input.ModifierCtrl)

	// --- A rebind survives a reload. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-shortcuts", chromedp.ByID),
		chromedp.WaitVisible(`#shortcuts-panel:not(.hidden)`),
		chromedp.Click("#keybinding-bold-change", chromedp.ByID),
		chromedp.WaitVisible(`#keybinding-recording-hint:not(.hidden)`),
	); err != nil {
		t.Fatalf("starting the second Bold rebind capture: %v", err)
	}
	pressKey(t, ed, "m", input.ModifierCtrl)
	checkCDP(t, textContentCDP(t, ed, "#keybinding-bold-value") == "Ctrl+M", "Bold should show Ctrl+M right after this second rebind, before reloading")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#shortcuts-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Shortcuts panel: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Reload(), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("reloading the page: %v", err)
	}
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-shortcuts", chromedp.ByID),
		chromedp.WaitVisible(`#shortcuts-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Shortcuts panel after reload: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#keybinding-bold-value") == "Ctrl+M", "Bold should still show Ctrl+M after a reload")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#keybindings-reset", chromedp.ByID),
		chromedp.Click("#shortcuts-close", chromedp.ByID),
	); err != nil {
		t.Fatalf("resetting and closing at the end: %v", err)
	}

	reportCDP(t, ed)
}
