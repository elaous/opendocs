//go:build cdp

package editor

// canvascontextmenu_cdp_test.go is the chromedp port of
// e2e/verify_canvascontextmenu.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// tinyPNGCDP returns the raw bytes of a solid-color w x h PNG, written
// out via the browser's own <canvas> toDataURL -- the chromedp
// counterpart of verify_canvascontextmenu.ts's own inline
// page.evaluate(() => canvas.toDataURL(...)) helper, needed twice here
// (the inserted image, then its Replace Image… replacement) so it's
// factored out rather than duplicated.
func tinyPNGCDP(t *testing.T, ed *cdpEditor, w, h int, color string) []byte {
	t.Helper()
	var b64 string
	js := fmt.Sprintf(`(() => {
		const c = document.createElement('canvas');
		c.width = %d; c.height = %d;
		const g = c.getContext('2d');
		g.fillStyle = %q; g.fillRect(0, 0, %d, %d);
		return c.toDataURL('image/png').split(',')[1];
	})()`, w, h, color, w, h)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &b64)); err != nil {
		t.Fatalf("tinyPNGCDP: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("tinyPNGCDP: decoding: %v", err)
	}
	return raw
}

// TestCanvasContextMenuEndToEndCDP mirrors verify_canvascontextmenu.ts:
// the canvas's own right-click context menu -- a right-click inside an
// existing selection keeps it while one outside collapses it there
// instead, the text menu's own actions (Bold, Add Cursors to Line
// Ends, Select All Occurrences, Select All, Add/Open Link,
// Copy/Cut/Paste/Paste as text/Copy as Markdown, Define/Search/
// Translate including a real configured-backend round trip, Clear,
// pasting a URL over a selection turning it into a link), the image
// menu's own actions (Float/Wrap/Rotate/Crop/Reset Crop/Edit
// Caption…/Clear Caption/Download Image/Replace Image…/Delete Image),
// the spell checker's own suggestions plus Add to Dictionary, and task
// #133's Edit/View mode toggle narrowing both the toolbar and the
// context menu's own item set.
func TestCanvasContextMenuEndToEndCDP(t *testing.T) {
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

	rightClickMenu := func(x, y float64) {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the canvas: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	menuItems := func() []string {
		return allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	}
	// clickMenuItem clicks the context menu button whose own *visible*
	// label (its textContent with the leading aria-hidden icon-ligature
	// span stripped out first) exactly equals label -- the chromedp
	// counterpart of testkit.ts's own menuItem(), which matches by
	// accessible name with exact: true (the icon span's aria-hidden text
	// never contributes to a button's accessible name at all). A plain
	// substring match on the raw textContent (as several earlier ports'
	// own clickCanvasMenuItem do) isn't safe for this menu specifically:
	// it has several labels that are substrings of others in the same
	// list ("Copy" / "Copy Formatting" / "Copy as Markdown", "Clear" /
	// "Clear Formatting" / "Clear Caption", "Select All" / "Select All
	// Occurrences", "Paste" / "Paste as text") -- found for real when a
	// substring-based click on "Copy" landed on "Copy Formatting"
	// instead (it sits earlier in the DOM), leaving the clipboard empty.
	clickMenuItem := func(label string) {
		js := `(() => {
			const btns = Array.from(document.querySelectorAll('.canvas-contextmenu button'));
			const btn = btns.find(b => {
				const clone = b.cloneNode(true);
				clone.querySelectorAll('[aria-hidden="true"]').forEach(n => n.remove());
				return clone.textContent.trim() === ` + backtickQuote(label) + `;
			});
			if (!btn) throw new Error('no context menu button with exact label ' + ` + backtickQuote(label) + `);
			btn.click();
		})()`
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking canvas context menu item %q: %v", label, err)
		}
	}
	closeMenu := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click(".canvas-contextmenu-backdrop", chromedp.ByQuery), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("closing the context menu: %v", err)
		}
		waitForConditionCDP(t, ed, `document.querySelectorAll('.canvas-contextmenu button').length === 0`, 5*time.Second)
	}
	cursorPos := func() (float64, float64) {
		state := docStateCDP(t, ed)
		cx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
		cy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
		return b.X + cx, b.Y + cy + 5
	}

	// --- Right-click inside a selection keeps it; the text menu's
	// actions act on it. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-5", `expected "hello" selected before right-click, got sel=%s`, field(state, "sel"))

	rightClickMenu(b.X+30, b.Y+20)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-5", `right-clicking inside the selection should keep it, got sel=%s`, field(state, "sel"))
	items := menuItems()
	hasItem := func(items []string, substr string) bool {
		for _, i := range items {
			if strings.Contains(i, substr) {
				return true
			}
		}
		return false
	}
	checkCDP(t, hasItem(items, "Bold") && hasItem(items, "Select All") && hasItem(items, "Add Link"),
		`expected the text menu's own items, got %v`, items)
	checkCDP(t, !hasItem(items, "Open Link"), "no link under the cursor, so Open Link should not be offered")
	checkCDP(t, !hasItem(items, "Float:"), "a text click should not offer the image menu")

	clickMenuItem("Bold")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", `Bold from the context menu should apply to the (still-live) selection, got selBold=%s`, field(state, "selBold"))
	checkCDP(t, countCDP(t, ed, ".canvas-contextmenu button") == 0, "the menu should close itself after an action")

	// --- "Add Cursors to Line Ends": only offered with a real
	// selection, and collapses to one cursor at the line's own end. ---
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // re-select "hello"
	}
	rightClickMenu(b.X+30, b.Y+20)
	items = menuItems()
	checkCDP(t, hasItem(items, "Add Cursors to Line Ends"), `expected the Add Cursors to Line Ends item with a real selection, got %v`, items)
	clickMenuItem("Add Cursors to Line Ends")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "11-11", `the context menu item collapsed to one cursor at "hello world"'s own line end, got cursors=%s`, field(state, "cursors"))

	rightClickMenu(b.X+30, b.Y+20)
	items = menuItems()
	checkCDP(t, !hasItem(items, "Add Cursors to Line Ends"), `expected no Add Cursors to Line Ends item with no selection, got %v`, items)
	closeMenu()

	// --- "Select All Occurrences". ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "cat dog cat")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // first "cat"
	}
	rightClickMenu(b.X+30, b.Y+20)
	items = menuItems()
	checkCDP(t, hasItem(items, "Select All Occurrences"), `expected the Select All Occurrences item with a real selection, got %v`, items)
	clickMenuItem("Select All Occurrences")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11", `the context menu item selected both "cat"s, got cursors=%s`, field(state, "cursors"))

	// --- Right-click outside the selection collapses it there instead. ---
	rightClickMenu(b.X+250, b.Y+20)
	state = docStateCDP(t, ed)
	sel := field(state, "sel")
	parts := strings.SplitN(sel, "-", 2)
	lo, _ := strconv.Atoi(parts[0])
	hi, _ := strconv.Atoi(parts[1])
	checkCDP(t, lo == hi, `right-clicking outside the old selection should collapse it to a plain cursor, got sel=%s`, sel)
	checkCDP(t, lo > 5, `the collapsed cursor should land near the click (past "hello"), got sel=%s`, sel)
	closeMenu()

	// --- Select All from the context menu. ---
	rightClickMenu(b.X+250, b.Y+20)
	clickMenuItem("Select All")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == fmt.Sprintf("0-%d", len(field(state, "text"))),
		`Select All from the context menu should select the whole document, got sel=%s text=%q`, field(state, "sel"), field(state, "text"))

	// --- Add Link: opens the same Insert Link dialog the toolbar
	// button does. ---
	rightClickMenu(b.X+10, b.Y+10)
	clickMenuItem("Add Link")
	checkCDP(t, isVisibleCDP(t, ed, "#link-panel"), "Add Link from the context menu should open the Insert Link dialog")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-cancel", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Cancel on the link panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#link-panel"), "Cancel closed the dialog without inserting anything")

	// --- Open Link: shows up only over an actual link, and really
	// opens the href (window.open stubbed, matching print_cdp_test.go's
	// own pattern -- headless Chromium shouldn't try to spawn a real
	// popup tab). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the link toolbar button: %v", err)
	}
	setInputValueCDP(t, ed, "#link-href", "https://example.com/hello")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert on the link panel: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('link-panel').classList.contains('hidden')`, 5*time.Second)

	stubOpenJS := `window.__openedURL = null; window.open = (url) => { window.__openedURL = String(url); return null; };`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stubOpenJS, nil)); err != nil {
		t.Fatalf("stubbing window.open: %v", err)
	}
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight) // land inside "hello"
	}
	linkX, linkY := cursorPos()
	rightClickMenu(linkX, linkY)
	items = menuItems()
	checkCDP(t, hasItem(items, "Open Link"), `expected Open Link over a link, got %v`, items)
	clickMenuItem("Open Link")
	var openedURL string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__openedURL || ''`, &openedURL)); err != nil {
		t.Fatalf("reading window.__openedURL: %v", err)
	}
	checkCDP(t, openedURL == "https://example.com/hello", `Open Link should have opened the link's own href, got %s`, openedURL)

	rightClickMenu(b.X+250, b.Y+20) // past "world", off the link
	items = menuItems()
	checkCDP(t, !hasItem(items, "Open Link"), `expected no Open Link off the link, got %v`, items)
	closeMenu()

	// --- Image menu: Float/Wrap/Rotate/Crop/Reset Crop/Edit Caption…/
	// Clear Caption/Download Image/Replace Image…/Delete Image. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	pngBytes := tinyPNGCDP(t, ed, 100, 80, "blue")
	pngPath := filepath.Join(t.TempDir(), "x.png")
	if err := os.WriteFile(pngPath, pngBytes, 0o644); err != nil {
		t.Fatalf("writing the fixture PNG: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#image-file-input", []string{pngPath}, chromedp.ByID)); err != nil {
		t.Fatalf("setting the image fixture on #image-file-input: %v", err)
	}
	waitForConditionCDP(t, ed, `/blocks=image/.test(document.getElementById('doc-state').textContent || '')`, 5*time.Second)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "image,paragraph", `expected an image block plus the fresh paragraph after it, got blocks=%s`, field(state, "blocks"))

	rightClickMenu(b.X+20, b.Y+20) // onto the image's own line
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "image,paragraph", "right-clicking the image should not itself change the document")
	items = menuItems()
	wantImageItems := []string{
		"Download Image",
		"Float: None", "Float: Left", "Float: Center", "Float: Right", "Wrap: Box", "Wrap: Contour",
		"Rotate 90°",
		"Crop Top +", "Crop Top -", "Crop Right +", "Crop Right -", "Crop Bottom +", "Crop Bottom -", "Crop Left +", "Crop Left -",
		"Replace Image…", "Edit Caption…", "Delete Image",
	}
	okOrder := len(items) == len(wantImageItems)
	if okOrder {
		for i, w := range wantImageItems {
			if !strings.Contains(items[i], w) {
				okOrder = false
				break
			}
		}
	}
	checkCDP(t, okOrder, `expected the image-only menu (in order), got %v`, items)
	checkCDP(t, !hasItem(items, "Reset Crop"), "Reset Crop should not show up before any crop is applied")

	clickMenuItem("Float: Center")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageFloat") == "center", `Float: Center from the context menu should stick, got imageFloat=%s`, field(state, "imageFloat"))

	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Wrap: Contour")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageWrap") == "contour", `Wrap: Contour from the context menu should stick, got imageWrap=%s`, field(state, "imageWrap"))

	// --- Rotate: cycles 0 -> 90 -> 180 -> 270 -> 0. ---
	for _, want := range []int{90, 180, 270, 0} {
		rightClickMenu(b.X+20, b.Y+20)
		clickMenuItem("Rotate 90°")
		state = docStateCDP(t, ed)
		checkCDP(t, field(state, "imageRotation") == strconv.Itoa(want), `Rotate 90° should cycle to %d, got imageRotation=%s`, want, field(state, "imageRotation"))
	}

	// --- Crop: each +/- click steps one edge by the fixed 5% step, and
	// Reset Crop only shows up once some crop is applied. ---
	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Crop Top +")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageClipTop") == "0.05", `Crop Top + should step imageClipTop to 0.05, got %s`, field(state, "imageClipTop"))

	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, hasItem(items, "Reset Crop"), `expected Reset Crop to show up once a crop is applied, got %v`, items)
	clickMenuItem("Crop Left +")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageClipLeft") == "0.05", `Crop Left + should step imageClipLeft to 0.05, got %s`, field(state, "imageClipLeft"))

	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Crop Top -")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageClipTop") == "0", `Crop Top - should step imageClipTop back to 0, got %s`, field(state, "imageClipTop"))

	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Reset Crop")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageClipTop") == "0" && field(state, "imageClipRight") == "0" &&
		field(state, "imageClipBottom") == "0" && field(state, "imageClipLeft") == "0",
		`Reset Crop should clear all four edges, got top=%s right=%s bottom=%s left=%s`,
		field(state, "imageClipTop"), field(state, "imageClipRight"), field(state, "imageClipBottom"), field(state, "imageClipLeft"))

	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, !hasItem(items, "Reset Crop"), "Reset Crop should disappear again once back at zero crop")
	closeMenu()

	// --- Edit Caption… / Clear Caption: a native prompt() dialog,
	// handled via setNextDialog the same way toolbarstate_cdp_test.go's
	// own rename-via-prompt step does. ---
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageCaption") == "", `a freshly-inserted image should start with no caption, got imageCaption=%s`, field(state, "imageCaption"))

	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, !hasItem(items, "Clear Caption"), "Clear Caption should not show up before any caption is set")
	ed.setNextDialog(true, "A blue rectangle")
	clickMenuItem("Edit Caption…")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageCaption") == "A blue rectangle", `Edit Caption… should stick, got imageCaption=%s`, field(state, "imageCaption"))

	// A cancelled (or blanked) prompt is a no-op, not a clear.
	ed.setNextDialog(false, "")
	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Edit Caption…")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageCaption") == "A blue rectangle", `a cancelled Edit Caption… prompt should leave the caption untouched, got imageCaption=%s`, field(state, "imageCaption"))

	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, hasItem(items, "Clear Caption"), `expected Clear Caption to show up once a caption is set, got %v`, items)
	clickMenuItem("Clear Caption")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageCaption") == "", `Clear Caption should remove the caption, got imageCaption=%s`, field(state, "imageCaption"))

	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, !hasItem(items, "Clear Caption"), "Clear Caption should disappear again once the caption is empty")
	closeMenu()

	// --- Download Image / Replace Image…: Download Image is a real
	// browser download (enableDownloadsCDP/awaitDownloadCDP, the same
	// pattern export_cdp_test.go uses); Replace Image… itself opens
	// image-replace-file-input via a plain click(), exercised directly
	// via chromedp.SetUploadFiles rather than actually clicking the menu
	// item, the same shortcut the image-insert setup above already
	// takes with #image-file-input. ---
	enableDownloadsCDP(t, ed)
	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Download Image")
	dl := awaitDownloadCDP(t, ed, 5*time.Second)
	checkCDP(t, dl.SuggestedFilename == "image.png", `Download Image suggestedFilename = %s, want image.png`, dl.SuggestedFilename)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "image,paragraph", "Download Image should not itself change the document")

	replacementBytes := tinyPNGCDP(t, ed, 40, 20, "lime")
	replacementPath := filepath.Join(t.TempDir(), "edited.png")
	if err := os.WriteFile(replacementPath, replacementBytes, 0o644); err != nil {
		t.Fatalf("writing the replacement fixture PNG: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#image-replace-file-input", []string{replacementPath}, chromedp.ByID)); err != nil {
		t.Fatalf("setting the replacement fixture on #image-replace-file-input: %v", err)
	}
	waitForConditionCDP(t, ed, `(() => { const s = document.getElementById('doc-state').textContent || ''; return /imageFloat=center/.test(s) && /imageWrap=contour/.test(s); })()`, 5*time.Second)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "image,paragraph", `Replace Image… should keep the same block shape, got blocks=%s`, field(state, "blocks"))
	checkCDP(t, field(state, "imageFloat") == "center" && field(state, "imageWrap") == "contour" && field(state, "imageRotation") == "0",
		`Replace Image… should keep float/wrap/rotation, got imageFloat=%s imageWrap=%s imageRotation=%s`,
		field(state, "imageFloat"), field(state, "imageWrap"), field(state, "imageRotation"))

	rightClickMenu(b.X+20, b.Y+20)
	clickMenuItem("Delete Image")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph", `Delete Image should remove the image's own block and keep the paragraph after it, got blocks=%s`, field(state, "blocks"))
	checkCDP(t, field(state, "text") == "", `the surviving paragraph should be empty, got text=%q`, field(state, "text"))

	// --- View-mode split: Download Image (read-only) stays offered in
	// View mode, while every mutating image action is hidden. ---
	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#image-file-input", []string{pngPath}, chromedp.ByID)); err != nil {
		t.Fatalf("setting the image fixture on #image-file-input (2nd time): %v", err)
	}
	waitForConditionCDP(t, ed, `/blocks=image/.test(document.getElementById('doc-state').textContent || '')`, 5*time.Second)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching to View mode: %v", err)
	}
	refocusCDP(t, ed)
	rightClickMenu(b.X+20, b.Y+20)
	items = menuItems()
	checkCDP(t, len(items) == 1 && strings.Contains(items[0], "Download Image"), `View mode's own image menu should offer only Download Image, got %v`, items)
	closeMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching back to Edit mode: %v", err)
	}
	refocusCDP(t, ed)

	// --- Edit/View mode toggle: View mode disables every mutating
	// toolbar control and narrows the context menu's own item set;
	// typing itself is a no-op. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "view mode text")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching to View mode: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-viewmode", "active"), "the View mode toggle button should show active once switched on")
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-bold"), "Bold should be disabled in View mode")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-find"), "Find is view-safe and should stay enabled in View mode")

	refocusCDP(t, ed)
	typeTextCDP(t, ed, "SHOULD_NOT_APPEAR")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing in View mode: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, !strings.Contains(field(state, "text"), "SHOULD_NOT_APPEAR"), "typing in View mode should be a no-op")

	pressKey(t, ed, kb.Home)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "view"
	}
	rightClickMenu(b.X+30, b.Y+20)
	items = menuItems()
	checkCDP(t, hasItem(items, "Copy") && hasItem(items, "Select All") && hasItem(items, "Define") &&
		hasItem(items, "Search") && hasItem(items, "Add Link") && hasItem(items, "Clear"),
		`expected View mode's own always-available items, got %v`, items)
	checkCDP(t, !hasItem(items, "Bold") && !hasItem(items, "Cut") && !hasItem(items, "Paste") && !hasItem(items, "Translate"),
		`View mode should hide every Edit-only item, got %v`, items)
	closeMenu()

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching back to Edit mode: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-viewmode", "active"), "the View mode toggle button should drop active once switched back to Edit mode")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-bold"), "Bold should be re-enabled back in Edit mode")

	// --- Copy/Cut/Paste/Paste as text/Copy as Markdown: the real
	// system clipboard, granted the same way share_cdp_test.go's own
	// Copy Link coverage does. ---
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
	// readClipboardUntil polls the clipboard until it equals want or 5s
	// elapses -- copySelection/copySelectionAsMarkdown/cutSelection all
	// write to the clipboard from their own goroutine (clipboard.go's own
	// doc comment), so reading right after the triggering click risks a
	// real race, the same one share_cdp_test.go's own Copy Link coverage
	// already has to poll around.
	readClipboardUntil := func(want string) string {
		var clip string
		deadline := time.Now().Add(5 * time.Second)
		for {
			if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`navigator.clipboard.readText()`, &clip, awaitPromise)); err != nil {
				t.Fatalf("reading the clipboard: %v", err)
			}
			if clip == want || time.Now().After(deadline) {
				return clip
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	writeClipboard := func(s string) {
		js := fmt.Sprintf(`navigator.clipboard.writeText(%q)`, s)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil, awaitPromise)); err != nil {
			t.Fatalf("writing the clipboard: %v", err)
		}
	}

	refocusCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Copy")
	clip := readClipboardUntil("hello")
	checkCDP(t, clip == "hello", `Copy should put the selection's own text on the clipboard, got %q`, clip)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello world", "Copy should not itself change the document")

	// --- Copy as Markdown: the same selection, but formatted. ---
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello" again
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("toggling Bold on: %v", err)
	}
	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Copy as Markdown")
	clip = readClipboardUntil("**hello**\n")
	checkCDP(t, clip == "**hello**\n", `Copy as Markdown should preserve the selection's own Bold formatting, got %q`, clip)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello world", "Copy as Markdown should not itself change the document")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("toggling Bold back off: %v", err)
	}

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Cut")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == " world", `Cut should delete the selection after copying it, got %q`, field(state, "text"))
	clip = readClipboardUntil("hello")
	checkCDP(t, clip == "hello", `Cut should have copied "hello" to the clipboard, got %q`, clip)

	writeClipboard("pasted")
	pressKey(t, ed, kb.Home)
	rightClickMenu(b.X+10, b.Y+10)
	// "Paste" is a substring of "Paste as text"'s own label too, so this
	// needs an exact match to stay unambiguous between the two.
	clickMenuItem("Paste")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "pasted world", `Paste should insert the clipboard text at the cursor, got %q`, field(state, "text"))

	writeClipboard("!")
	pressKey(t, ed, kb.End)
	rightClickMenu(b.X+250, b.Y+20)
	clickMenuItem("Paste as text")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "pasted world!", `Paste as text should still insert the clipboard text, got %q`, field(state, "text"))

	// --- Define/Search/Translate: all three open a new tab via
	// openLinkURL -- window.open stubbed like Open Link's own coverage
	// above. ---
	stubOpensJS := `window.__opens = []; window.open = (...args) => { window.__opens.push(args); return null; };`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stubOpensJS, nil)); err != nil {
		t.Fatalf("stubbing window.open (opens array): %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "serendipity")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 11; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}

	opensLen := func() int {
		var n int
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__opens.length`, &n)); err != nil {
			t.Fatalf("reading window.__opens.length: %v", err)
		}
		return n
	}
	opensArg0 := func(idx int) string {
		var s string
		js := fmt.Sprintf(`String(window.__opens[%d][0])`, idx)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &s)); err != nil {
			t.Fatalf("reading window.__opens[%d][0]: %v", idx, err)
		}
		return s
	}

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Define")
	checkCDP(t, opensLen() == 1 && strings.Contains(opensArg0(0), "define:serendipity"),
		`Define should open a define: search for the selection, got opens[0]=%q`, opensArg0(0))

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Search")
	checkCDP(t, opensLen() == 2 && strings.Contains(opensArg0(1), "q=serendipity"),
		`Search should open a web search for the selection, got opens[1]=%q`, opensArg0(1))

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Translate")
	checkCDP(t, opensLen() == 3 && strings.Contains(opensArg0(2), "translate.google.com"),
		`Translate should open Google Translate for the selection, got opens[2]=%q`, opensArg0(2))

	// --- Clear: deletes the selection, same as Cut but without
	// touching the clipboard. ---
	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Clear")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "", `Clear should delete the selection, got %q`, field(state, "text"))

	// --- Translate with a real backend configured: replaces the
	// selection with the backend's own response in place, mocked via
	// routeFuncCDP (no real DeepL key/network in this sandbox). ---
	var translateMu sync.Mutex
	var translatePostData []string
	translateCalls := routeFuncCDP(t, ed, "*faketranslateserver.test/translate*", func(method, url, postData string) (routeResponseCDP, bool) {
		translateMu.Lock()
		translatePostData = append(translatePostData, postData)
		translateMu.Unlock()
		return routeResponseCDP{
			Status:      200,
			ContentType: "application/json",
			Body:        `{"translatedText":"bonjour le monde","detectedSourceLanguage":"EN"}`,
		}, true
	})

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-translate-backend-url", "https://faketranslateserver.test")
	selectOptionCDP(t, ed, "#settings-translate-target-lang", "FR")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	refocusCDP(t, ed)

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 11; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}

	rightClickMenu(b.X+30, b.Y+20)
	clickMenuItem("Translate")
	waitForConditionCDP(t, ed, `(() => { const s = document.getElementById('doc-state').textContent || ''; return /text=bonjour le monde/.test(s); })()`, 15*time.Second)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "bonjour le monde", `Translate with a configured backend should replace the selection with the translated text, got %q`, field(state, "text"))
	translateMu.Lock()
	gotTranslateRequests := append([]string(nil), translatePostData...)
	translateMu.Unlock()
	checkCDP(t, translateCalls.Load() == 1, `expected exactly one /translate request, got %d`, translateCalls.Load())
	checkCDP(t, len(gotTranslateRequests) == 1 && strings.Contains(gotTranslateRequests[0], `"text":"hello world"`) && strings.Contains(gotTranslateRequests[0], `"targetLang":"FR"`),
		`expected exactly one /translate request for "hello world" targeting FR, got %v`, gotTranslateRequests)
	checkCDP(t, opensLen() == 3, "a configured backend should replace the selection in place, not also open a Google Translate tab")

	// Reset the backend URL back to unconfigured so it doesn't leak
	// into any other test file sharing this same browser profile.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-translate-backend-url", "")
	selectOptionCDP(t, ed, "#settings-translate-target-lang", "EN-US")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings (reset): %v", err)
	}
	refocusCDP(t, ed)

	// --- Pasting a URL over a selection (Ctrl/Cmd+V) inserts a link
	// instead of replacing the selection with the raw URL text. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "click here")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 10; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "click here"
	}
	writeClipboard("https://example.com/")
	pressKey(t, ed, "v", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Ctrl+V: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "click here", "pasting a URL over a selection keeps the selection's own text as the link label")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selStyleName") == "Link" && field(state, "selHref") == "https://example.com/",
		`expected the pasted URL applied as a link over the selection, got selStyleName=%s selHref=%s`, field(state, "selStyleName"), field(state, "selHref"))

	// A text-only paste (not a URL) is left completely alone.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "before ")
	writeClipboard("after")
	pressKey(t, ed, "v", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Ctrl+V (text-only): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "before after", `an ordinary text paste should still work normally, got %q`, field(state, "text"))

	// --- Spell checker: a misspelled word gets flagged (spellRanges),
	// the context menu offers suggestions to replace it plus "Add to
	// Dictionary", and applying either clears the flag. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a qwikkkzzz word")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spellCheckEnabled") == "true", "spell checking should default to on")
	checkCDP(t, field(state, "spellRanges") == "2-11", `expected "qwikkkzzz" (indices 2-11) flagged as misspelled, got spellRanges=%s`, field(state, "spellRanges"))

	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight) // land inside "qwikkkzzz"
	}
	spellX, spellY := cursorPos()
	rightClickMenu(spellX, spellY)
	items = menuItems()
	checkCDP(t, hasItem(items, "Add to Dictionary"), `expected Add to Dictionary over a misspelled word, got %v`, items)

	clickMenuItem("Add to Dictionary")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spellRanges") == "", `Add to Dictionary should clear the flag immediately, got spellRanges=%s`, field(state, "spellRanges"))
	checkCDP(t, field(state, "text") == "a qwikkkzzz word", "Add to Dictionary should not itself change the document text")

	// A real typo has a known-good suggestion among the menu's items,
	// and clicking it replaces the misspelled word in place.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "the wrold is big")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spellRanges") == "4-9", `expected "wrold" (indices 4-9) flagged, got spellRanges=%s`, field(state, "spellRanges"))

	pressKey(t, ed, kb.Home)
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight) // land inside "wrold"
	}
	wrX, wrY := cursorPos()
	rightClickMenu(wrX, wrY)
	items = menuItems()
	checkCDP(t, hasItem(items, "world"), `expected "world" among the suggestions for "wrold", got %v`, items)

	clickMenuItem("world")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "the world is big", `clicking the "world" suggestion should replace "wrold", got %q`, field(state, "text"))
	checkCDP(t, field(state, "spellRanges") == "", `no more misspelled words after applying the suggestion, got spellRanges=%s`, field(state, "spellRanges"))

	// In View mode, suggestions are hidden (they'd mutate the document)
	// but Add to Dictionary still shows (it only touches config).
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "zzxxqqbaddd word")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching to View mode: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	vmX, vmY := cursorPos()
	rightClickMenu(vmX, vmY)
	items = menuItems()
	checkCDP(t, hasItem(items, "Add to Dictionary"), `expected Add to Dictionary to still show in View mode, got %v`, items)
	closeMenu()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching back to Edit mode: %v", err)
	}

	reportCDP(t, ed)
}
