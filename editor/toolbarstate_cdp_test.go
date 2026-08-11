//go:build cdp

package editor

// toolbarstate_cdp_test.go is the chromedp port of
// e2e/verify_toolbar_state.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"context"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// pickFontCDP opens the font-family picker, searches for name, and
// clicks the exact-matching item -- the chromedp counterpart of
// testkit.ts's own pickFont.
func pickFontCDP(t *testing.T, ed *cdpEditor, name string) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID)); err != nil {
		t.Fatalf("opening the font picker: %v", err)
	}
	setInputValueCDP(t, ed, "#font-picker-search", name)
	xpath := `//div[@id="font-picker-list"]//div[contains(@class,"font-picker-item")][text()="` + name + `"]`
	if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
		t.Fatalf("clicking the font picker item %q: %v", name, err)
	}
}

// dragSelectCDP presses at (x0,y0), moves to (x1,y1), and releases --
// the chromedp counterpart of a Playwright mouse.move/down/move/up
// drag-select sequence.
func dragSelectCDP(t *testing.T, ed *cdpEditor, x0, y0, x1, y1 float64) {
	t.Helper()
	if err := chromedp.Run(ed.ctx,
		chromedp.MouseEvent(input.MouseMoved, x0, y0),
		chromedp.MouseEvent(input.MousePressed, x0, y0, chromedp.Button("left")),
		chromedp.MouseEvent(input.MouseMoved, x1, y1),
		chromedp.MouseEvent(input.MouseReleased, x1, y1, chromedp.Button("left")),
	); err != nil {
		t.Fatalf("dragSelectCDP: %v", err)
	}
}

// clickExactTextCDP clicks the first descendant of sel whose own
// textContent exactly equals text -- the chromedp counterpart of
// Playwright's :text-is() pseudo-selector.
func clickExactTextCDP(t *testing.T, ed *cdpEditor, sel, text string) {
	t.Helper()
	js := `(() => {
		const btn = Array.from(document.querySelectorAll(` + backtickQuote(sel) + `)).find(b => b.textContent === ` + backtickQuote(text) + `);
		if (!btn) throw new Error('no element matching ' + ` + backtickQuote(sel) + ` + ' with exact text ' + ` + backtickQuote(text) + `);
		btn.click();
	})()`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
		t.Fatalf("clickExactTextCDP(%q, %q): %v", sel, text, err)
	}
}

// backtickQuote renders s as a double-quoted JS string literal (Go's
// %q already escapes exactly the way a JS string literal needs).
func backtickQuote(s string) string {
	return strconv.Quote(s)
}

// TestToolbarStateEndToEndCDP mirrors verify_toolbar_state.ts: the
// toolbar reflecting live selection/cursor formatting state, autosave,
// the word/character/page count readout, paragraph spacing, the
// Settings panel (theme/autosave interval/default page size/storage
// backend, including a real IndexedDB round trip), the scripting/
// Plugins panel (a real sandboxed Worker), undo/redo, and Find &
// Replace.
func TestToolbarStateEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	isDarkThemeActive := func() bool {
		var dark bool
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.body.classList.contains('dark')`, &dark)); err != nil {
			t.Fatalf("checking dark theme: %v", err)
		}
		return dark
	}

	// --- Toolbar reflects live selection/cursor formatting state. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}

	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), "Bold starts unpressed on a plain selection")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold: %v", err)
	}
	refocusCDP(t, ed)
	checkCDP(t, hasClassCDP(t, ed, "toolbar-bold", "active"), "Bold shows pressed once the whole selection is bold")
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-italic", "active"), "Italic stays unpressed -- only Bold was toggled")

	pressKey(t, ed, kb.End, input.ModifierShift)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), "Bold un-presses over a mixed (partially bold) selection")

	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-bold", "active"), "no-selection cursor right after bold text shows Bold pressed")
	pressKey(t, ed, kb.End)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-bold", "active"), `no-selection cursor after non-bold "world" shows Bold unpressed`)

	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("opening Insert Link: %v", err)
	}
	setInputValueCDP(t, ed, "#link-href", "https://example.com")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert Link: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // re-select "hello"
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-link", "active"), "Link shows pressed once applied to the whole selection")
	pressKey(t, ed, kb.End, input.ModifierShift)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-link", "active"), "Link un-presses over a mixed selection")

	// Font size picker.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "big small")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "big"
	}
	selectOptionCDP(t, ed, "#toolbar-fontsize", "24")
	refocusCDP(t, ed)
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-fontsize") == "24", "Size picker reflects the just-applied uniform size")
	pressKey(t, ed, kb.End, input.ModifierShift) // extend across "big small" -- mixed size
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-fontsize") == "", "Size picker blanks over a selection spanning two different sizes")

	// Paragraph Style picker, block-scoped.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "first\nsecond")
	pressKey(t, ed, kb.Home) // start of "second" (still on that block)
	selectOptionCDP(t, ed, "#toolbar-style", "Heading 1")
	refocusCDP(t, ed)
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-style") == "Heading 1", "Style picker reflects the just-applied style on the cursor's own block")
	pressKey(t, ed, "a", input.ModifierCtrl)
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-style") == "", "Style picker blanks when the selection spans blocks with different resolved styles (Heading 1 vs Normal)")

	// Line spacing picker.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "para one")
	pressKey(t, ed, kb.Home)
	selectOptionCDP(t, ed, "#toolbar-lineheight", "2")
	refocusCDP(t, ed)
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-lineheight") == "2", "Line spacing picker reflects the just-applied uniform value")

	// Font family button: icon-only, active family shows in title.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "lora mono")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "lora"
	}
	pickFontCDP(t, ed, "Lora")
	refocusCDP(t, ed)
	checkCDP(t, attrCDP(t, ed, "#toolbar-fontfamily-btn", "title") == "Font family: Lora", "Font button title reflects the just-applied uniform family")
	pressKey(t, ed, kb.End, input.ModifierShift) // extend across "lora mono" -- only "lora" is Lora
	checkCDP(t, attrCDP(t, ed, "#toolbar-fontfamily-btn", "title") == "Font family", "Font button title resets to the default over a mixed-family selection")

	// --- Autosave. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	waitForConditionCDP(t, ed, `document.querySelector('#save-status').textContent === 'Saved'`, 4*time.Second)
	checkCDP(t, textContentCDP(t, ed, "#save-status") == "Saved", `save status is "Saved" once any earlier debounce has settled`)

	typeTextCDP(t, ed, "autosave me")
	checkCDP(t, textContentCDP(t, ed, "#save-status") == "Saving…", `typing immediately shows "Saving…" (the debounce timer just (re)started)`)
	waitForConditionCDP(t, ed, `document.querySelector('#save-status').textContent === 'Saved'`, 4*time.Second)

	if err := chromedp.Run(ed.ctx, chromedp.Reload()); err != nil {
		t.Fatalf("reloading: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible("#editor-canvas", chromedp.ByID), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting after reload: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "autosave me", "reloading after the debounce settled restored the typed content from LocalStorage, got: %q", field(state, "text"))
	checkCDP(t, textContentCDP(t, ed, "#save-status") == "Saved", "a freshly reloaded document has nothing pending, save status is \"Saved\"")

	// --- Word/character/page count. ---
	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	refocusCDP(t, ed)
	typeTextCDP(t, ed, "the quick brown fox")
	checkCDP(t, textContentCDP(t, ed, "#wc-count") == "4 words, 19 characters, 1 pages", "the whole-document count reflects the just-typed text, got %s", textContentCDP(t, ed, "#wc-count"))

	pressKey(t, ed, kb.ArrowLeft, input.ModifierCtrl, input.ModifierShift)
	checkCDP(t, textContentCDP(t, ed, "#wc-count") == "selection: 1 words, 3 characters", "selecting just \"fox\" switches the readout to a selection-only count, got %s", textContentCDP(t, ed, "#wc-count"))

	pressKey(t, ed, kb.End)
	checkCDP(t, textContentCDP(t, ed, "#wc-count") == "4 words, 19 characters, 1 pages", "collapsing the selection (End) reverts to the whole-document count, got %s", textContentCDP(t, ed, "#wc-count"))

	// --- Paragraph spacing: space-before and first-line indent. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "first\nsecond")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spaceBefore") == "0", "no space-before override yet, got spaceBefore=%s", field(state, "spaceBefore"))
	yBeforeSpacing, _ := strconv.Atoi(field(state, "cursorY"))

	selectOptionCDP(t, ed, "#toolbar-spacebefore", "16")
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spaceBefore") == "16", "the Space Before picker set the override on the cursor's own block, got spaceBefore=%s", field(state, "spaceBefore"))
	yAfterSpacing, _ := strconv.Atoi(field(state, "cursorY"))
	checkCDP(t, yAfterSpacing-yBeforeSpacing == 16, `"second" moved down by exactly its own new space-before value, got delta=%d`, yAfterSpacing-yBeforeSpacing)

	selectOptionCDP(t, ed, "#toolbar-spacebefore", "0")
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spaceBefore") == "0", `the picker's "Space before" placeholder entry cleared the override, got spaceBefore=%s`, field(state, "spaceBefore"))
	yNow, _ := strconv.Atoi(field(state, "cursorY"))
	checkCDP(t, yNow == yBeforeSpacing, `clearing the override moved "second" back to its original row`)

	// First-line indent.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, strings.Repeat("lorem ", 30))
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "firstLineIndent") == "0", "no first-line-indent override yet, got firstLineIndent=%s", field(state, "firstLineIndent"))

	clickCanvasCDP(t, ed, b.X+150, b.Y+100) // somewhere on the paragraph's own first visual row
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	row0X, _ := strconv.Atoi(field(state, "cursorX"))
	row0Y, _ := strconv.Atoi(field(state, "cursorY"))
	pressKey(t, ed, kb.ArrowDown)
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	row1X, _ := strconv.Atoi(field(state, "cursorX"))
	row1Y, _ := strconv.Atoi(field(state, "cursorY"))
	checkCDP(t, row1Y > row0Y, "the repeated-word paragraph actually wrapped onto a second visual row, got row0Y=%d row1Y=%d", row0Y, row1Y)
	checkCDP(t, row0X == row1X, "both visual rows start at the same X with no first-line-indent override, got row0X=%d row1X=%d", row0X, row1X)

	selectOptionCDP(t, ed, "#toolbar-firstlineindent", "24")
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "firstLineIndent") == "24", "the First-Line Indent picker set the override, got firstLineIndent=%s", field(state, "firstLineIndent"))

	clickCanvasCDP(t, ed, b.X+150, b.Y+100)
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	row0XIndented, _ := strconv.Atoi(field(state, "cursorX"))
	pressKey(t, ed, kb.ArrowDown)
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	row1XIndented, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, row0XIndented-row0X == 24, "only the first visual row shifted right by exactly the new first-line-indent, got delta=%d", row0XIndented-row0X)
	checkCDP(t, row1XIndented == row1X, "the second visual row is unaffected by first-line-indent, got row1XIndented=%d want %d", row1XIndented, row1X)

	selectOptionCDP(t, ed, "#toolbar-firstlineindent", "0")
	refocusCDP(t, ed)

	// SpaceAfter via a fresh named style.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "first\nsecond")
	state = docStateCDP(t, ed)
	ySpaceAfterBaseline, _ := strconv.Atoi(field(state, "cursorY"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-styleeditor", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Style Editor: %v", err)
	}
	ed.setNextDialog(true, "Spaced Style")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-new", chromedp.ByID)); err != nil {
		t.Fatalf("clicking New Style: %v", err)
	}
	setInputValueCDP(t, ed, "#style-editor-spaceafter", "20")
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#style-editor-save", chromedp.ByID),
		chromedp.Click("#style-editor-close", chromedp.ByID),
	); err != nil {
		t.Fatalf("saving/closing the Style Editor: %v", err)
	}

	refocusCDP(t, ed)
	pressKey(t, ed, kb.ArrowUp) // from the end of "second" into "first"
	selectOptionCDP(t, ed, "#toolbar-style", "Spaced Style")
	refocusCDP(t, ed)
	pressKey(t, ed, kb.ArrowDown)
	pressKey(t, ed, kb.End) // back to the end of "second"
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockStyleName") == "", `"second" itself never got the new style (its raw StyleName is still unset), got blockStyleName=%s`, field(state, "blockStyleName"))
	ySpaceAfterApplied, _ := strconv.Atoi(field(state, "cursorY"))
	checkCDP(t, ySpaceAfterApplied-ySpaceAfterBaseline == 20, `"second" moved down by exactly "first"'s new SpaceAfter (a Style field, not a BlockMeta override), got delta=%d`, ySpaceAfterApplied-ySpaceAfterBaseline)

	// --- Settings panel: theme, autosave interval, default page size. ---
	checkCDP(t, !isDarkThemeActive(), "the app starts in the light theme, got dark=%v", isDarkThemeActive())

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	checkCDP(t, !checkboxCheckedCDP(t, ed, "settings-theme-dark"), "the Dark theme checkbox starts unchecked, matching the light-theme default")
	checkCDP(t, inputValueCDP(t, ed, "#settings-autosave-seconds") == "1.5", "the autosave-interval field reflects the 1.5s default, got %s", inputValueCDP(t, ed, "#settings-autosave-seconds"))
	checkCDP(t, inputValueCDP(t, ed, "#settings-default-pagesize") == "letter", "the default-page-size field reflects the Letter default")
	checkCDP(t, inputValueCDP(t, ed, "#settings-default-bullet") == "•", "the default-bullet-symbol field reflects the • default")
	checkCDP(t, inputValueCDP(t, ed, "#settings-translate-backend-url") == "", "the translate backend URL field starts empty (no backend configured out of the box)")
	checkCDP(t, inputValueCDP(t, ed, "#settings-translate-target-lang") == "EN-US", "the translate target language field reflects the English (US) default")
	checkCDP(t, !checkboxCheckedCDP(t, ed, "settings-strip-image-metadata"), "Strip image metadata starts unchecked -- opt-in")

	setCheckboxCDP(t, ed, "#settings-theme-dark", true)
	setInputValueCDP(t, ed, "#settings-autosave-seconds", "0.5")
	selectOptionCDP(t, ed, "#settings-default-pagesize", "a4")
	setInputValueCDP(t, ed, "#settings-default-bullet", "-")
	setInputValueCDP(t, ed, "#settings-translate-backend-url", "https://translate.example.com")
	selectOptionCDP(t, ed, "#settings-translate-target-lang", "FR")
	setCheckboxCDP(t, ed, "#settings-strip-image-metadata", true)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Save on Settings: %v", err)
	}
	checkCDP(t, isDarkThemeActive(), "Save applied the dark theme immediately, got dark=%v", isDarkThemeActive())

	refocusCDP(t, ed)
	typeTextCDP(t, ed, "x")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(900*time.Millisecond)); err != nil {
		t.Fatalf("waiting for the new autosave interval to settle: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#save-status") == "Saved", "the new 0.5s autosave interval already settled well under the old 1.5s default, got %s", textContentCDP(t, ed, "#save-status"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	checkCDP(t, checkboxCheckedCDP(t, ed, "settings-theme-dark"), "reopening Settings shows the just-saved Dark theme checked")
	checkCDP(t, inputValueCDP(t, ed, "#settings-autosave-seconds") == "0.5", "reopening Settings shows the just-saved 0.5s autosave interval")
	checkCDP(t, inputValueCDP(t, ed, "#settings-default-pagesize") == "a4", "reopening Settings shows the just-saved A4 default page size")
	checkCDP(t, inputValueCDP(t, ed, "#settings-default-bullet") == "-", "reopening Settings shows the just-saved custom bullet symbol")
	checkCDP(t, inputValueCDP(t, ed, "#settings-translate-backend-url") == "https://translate.example.com", "reopening Settings shows the just-saved translate backend URL")
	checkCDP(t, inputValueCDP(t, ed, "#settings-translate-target-lang") == "FR", "reopening Settings shows the just-saved translate target language")
	checkCDP(t, checkboxCheckedCDP(t, ed, "settings-strip-image-metadata"), "reopening Settings shows the just-saved Strip image metadata checked")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing Settings: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "settings-panel", "hidden"), "Close hid the settings panel")

	initJS := `localStorage.removeItem('opendocs-editor-doc')`
	// An init script (runs once on the *next* navigation), not a plain
	// Evaluate before Reload: reloading fires the app's own
	// beforeunload handler first (the autosave safety net), which
	// unconditionally re-flushes the *current* document right back
	// into this same key -- a plain evaluate immediately before reload
	// would just get overwritten by that flush moments later. The init
	// script instead runs on the *new* page, after the old page's own
	// beforeunload has already landed but before the new page's own
	// loadDocument reads the key.
	if err := chromedp.Run(ed.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(initJS).Do(ctx)
		return err
	})); err != nil {
		t.Fatalf("arming the clear-doc-key init script: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Reload()); err != nil {
		t.Fatalf("reloading: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible("#editor-canvas", chromedp.ByID), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting after reload: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageSize") == "a4", "a brand new document (no saved content) picked up the configured A4 default, got pageSize=%s", field(state, "pageSize"))
	checkCDP(t, isDarkThemeActive(), "the dark theme setting also survived the reload, got dark=%v", isDarkThemeActive())

	// --- Settings panel: storage backend picker. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#settings-storage-backend") == "localstorage", "the storage backend field starts on LocalStorage, the default")
	checkCDP(t, inputValueCDP(t, ed, "#settings-storage-remote-url") == "", "the remote server URL field starts empty")

	selectOptionCDP(t, ed, "#settings-storage-backend", "indexeddb")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "stored in indexeddb")
	waitForConditionCDP(t, ed, `document.getElementById('save-status').textContent === 'Saved'`, 5*time.Second)

	idbJS := `new Promise((resolve) => {
		const req = indexedDB.open('opendocs', 1);
		req.onsuccess = () => {
			const tx = req.result.transaction(['documents'], 'readonly');
			const getReq = tx.objectStore('documents').get('default');
			getReq.onsuccess = () => resolve(!!getReq.result && getReq.result.data.includes('stored in indexeddb'));
			getReq.onerror = () => resolve(false);
		};
		req.onerror = () => resolve(false);
	})`
	var idbHasDoc bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(idbJS, &idbHasDoc, awaitPromise)); err != nil {
		t.Fatalf("checking IndexedDB: %v", err)
	}
	checkCDP(t, idbHasDoc, "the document actually landed in a real IndexedDB database (documents object store), not just LocalStorage")

	if err := chromedp.Run(ed.ctx, chromedp.Reload()); err != nil {
		t.Fatalf("reloading: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible("#editor-canvas", chromedp.ByID), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting after reload: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, strings.Contains(field(state, "text"), "stored in indexeddb"), "reloading with IndexedDB as the configured backend restored the typed content from IndexedDB, got: %q", field(state, "text"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "localstorage")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#settings-storage-backend") == "localstorage", "storage backend reset back to LocalStorage for cleanliness")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	setCheckboxCDP(t, ed, "#settings-theme-dark", false)
	setInputValueCDP(t, ed, "#settings-autosave-seconds", "1.5")
	selectOptionCDP(t, ed, "#settings-default-pagesize", "letter")
	setInputValueCDP(t, ed, "#settings-default-bullet", "•")
	setInputValueCDP(t, ed, "#settings-translate-backend-url", "")
	selectOptionCDP(t, ed, "#settings-translate-target-lang", "EN-US")
	setCheckboxCDP(t, ed, "#settings-strip-image-metadata", false)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	checkCDP(t, !isDarkThemeActive(), "settings reset back to the light theme for cleanliness")

	// --- Plugins: a sandboxed Worker running plain JS. ---
	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "start hi hi")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-plugins", chromedp.ByID)); err != nil {
		t.Fatalf("opening Plugins: %v", err)
	}
	pluginSrc := `
OpenDocs.registerCommand('sandboxCheck', 'Check Sandbox');
self.sandboxCheck = async function () {
  OpenDocs.log('sandbox: window=' + (typeof window !== 'undefined') + ' document=' + (typeof document !== 'undefined'));
};

OpenDocs.registerCommand('greet', 'Insert Greeting');
self.greet = async function () {
  await OpenDocs.insertText(' greeting');
};

OpenDocs.registerCommand('shout', 'Replace hi with hey');
self.shout = async function () {
  const n = await OpenDocs.findReplace('hi', 'hey');
  OpenDocs.log('replaced ' + n);
};

OpenDocs.registerCommand('badKind', 'Try an invalid format kind');
self.badKind = async function () {
  try {
    await OpenDocs.toggleFormat('not-a-real-kind');
  } catch (e) {
    OpenDocs.log('caught: ' + e.message);
  }
};
`
	setInputValueCDP(t, ed, "#plugins-source", pluginSrc)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-load", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Load: %v", err)
	}
	waitForConditionCDP(t, ed, `document.querySelector('#plugins-log').textContent.includes('plugin loaded')`, 10*time.Second)

	allLabels := allTextContentsCDP(t, ed, "#plugins-commands button")
	var commandLabels []string
	for _, l := range allLabels {
		if strings.HasPrefix(l, "Run: ") {
			commandLabels = append(commandLabels, l)
		}
	}
	sort.Strings(commandLabels)
	wantLabels := []string{"Run: Check Sandbox", "Run: Insert Greeting", "Run: Replace hi with hey", "Run: Try an invalid format kind"}
	sort.Strings(wantLabels)
	checkCDP(t, strings.Join(commandLabels, "|") == strings.Join(wantLabels, "|"), "all four registered commands appeared as Run buttons, got: %v", commandLabels)

	clickExactTextCDP(t, ed, "#plugins-commands button", "Run: Check Sandbox")
	waitForConditionCDP(t, ed, `document.querySelector('#plugins-log').textContent.includes('sandbox:')`, 10*time.Second)
	log := textContentCDP(t, ed, "#plugins-log")
	checkCDP(t, strings.Contains(log, "window=false") && strings.Contains(log, "document=false"), "the plugin's own Worker has no window/document at all (real isolation, not just an unused API), got log: %s", log)

	clickExactTextCDP(t, ed, "#plugins-commands button", "Run: Insert Greeting")
	waitForConditionCDP(t, ed, `(() => { const m = document.querySelector('#doc-state').textContent.match(/^text=([\s\S]*) cursor=/); return !!m && m[1] === 'start hi hi greeting'; })()`, 10*time.Second)

	clickExactTextCDP(t, ed, "#plugins-commands button", "Run: Replace hi with hey")
	waitForConditionCDP(t, ed, `document.querySelector('#plugins-log').textContent.includes('replaced 2')`, 10*time.Second)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "start hey hey greeting", "the plugin's findReplace call replaced both \"hi\" occurrences through the real API round trip, got: %q", field(state, "text"))

	clickExactTextCDP(t, ed, "#plugins-commands button", "Run: Try an invalid format kind")
	waitForConditionCDP(t, ed, `document.querySelector('#plugins-log').textContent.includes('caught:')`, 10*time.Second)
	log = textContentCDP(t, ed, "#plugins-log")
	checkCDP(t, strings.Contains(log, "caught: toggleFormat: unknown kind"), "an invalid kind argument came back as a rejected Promise (apiError), not a silent no-op or a host-side crash, got log: %s", log)

	clickButtonWithTextCDP(t, ed, ".plugin-group", 0, "Unload")
	checkCDP(t, countCDP(t, ed, "#plugins-commands button") == 0, "Unload cleared every registered command (and its own group) from the panel")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing Plugins: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "plugins-panel", "hidden"), "Close hid the Plugins panel")

	// --- Undo/redo. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	refocusCDP(t, ed)
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-redo"), "Redo starts disabled -- nothing has been undone yet anywhere in this run")

	if err := chromedp.Run(ed.ctx, chromedp.Sleep(900*time.Millisecond)); err != nil {
		t.Fatalf("waiting past the coalesce window: %v", err)
	}
	typeTextCDP(t, ed, "hello")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-undo"), "Undo is enabled once a real edit has happened")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello", `sanity: typing "hello" landed in the document`)

	pressKey(t, ed, "z", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "", "undo reverted the whole fast-typed \"hello\" burst in one step (coalesced), not one character at a time, got: %q", field(state, "text"))
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-redo"), "Redo is enabled immediately after an undo")

	pressKey(t, ed, "z", input.ModifierCtrl, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello", "redo restored \"hello\", got: %q", field(state, "text"))

	if err := chromedp.Run(ed.ctx, chromedp.Sleep(900*time.Millisecond)); err != nil {
		t.Fatalf("waiting past the coalesce window: %v", err)
	}
	dragSelectCDP(t, ed, b.X+100, b.Y+100, b.X+130, b.Y+100)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold: %v", err)
	}
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "sanity: the drag-selected text is now bold")

	pressKey(t, ed, "z", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello", "undoing the Bold toggle left the text itself untouched, got: %q", field(state, "text"))
	checkCDP(t, field(state, "selBold") == "false", "undo reverted just the Bold toggle, its own separate group from the earlier typing")

	pressKey(t, ed, "z", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "", "a second undo reverted the earlier typing group too (back to right after clearDoc), got: %q", field(state, "text"))
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-redo"), "Redo is available with two undos' worth of history to restore")

	if err := chromedp.Run(ed.ctx, chromedp.Sleep(900*time.Millisecond)); err != nil {
		t.Fatalf("waiting past the coalesce window: %v", err)
	}
	typeTextCDP(t, ed, "fresh")
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-redo"), "typing after an undo discarded the redo history, matching undomodel.go's own record() behavior")

	// --- Find & Replace. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	refocusCDP(t, ed)
	typeTextCDP(t, ed, "foo bar Foo baz")

	pressKey(t, ed, "f", input.ModifierCtrl)
	checkCDP(t, isVisibleCDP(t, ed, "#find-panel"), "Ctrl+F opened the find panel")
	setInputValueCDP(t, ed, "#find-query", "foo")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/2", "case-insensitive search for \"foo\" found both occurrences (the lowercase \"foo\" and the capitalized \"Foo\"), landed on the first, got %s", textContentCDP(t, ed, "#find-count"))

	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-3", "the first match (\"foo\" at the very start) is selected, got sel=%s", field(state, "sel"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-next", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Next: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "2/2", "Next advanced to the second match, got %s", textContentCDP(t, ed, "#find-count"))
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "8-11", "the second match (\"Foo\" before \"baz\") is now selected, got sel=%s", field(state, "sel"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-next", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Next: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/2", "Next wraps back around to the first match after the last, got %s", textContentCDP(t, ed, "#find-count"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-prev", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Prev: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "2/2", "Prev wraps back around to the last match from the first, got %s", textContentCDP(t, ed, "#find-count"))

	checkCDP(t, !hasClassCDP(t, ed, "find-match-case", "active"), "Match Case starts un-pressed")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-match-case", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Match Case: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "find-match-case", "active"), "clicking Match Case shows it pressed")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/1", "enabling match-case narrows down to just the lowercase \"foo\" (excluding \"Foo\"), got %s", textContentCDP(t, ed, "#find-count"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-match-case", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Match Case: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "find-match-case", "active"), "clicking Match Case again un-presses it")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-whole-word", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Whole Word: %v", err)
	}
	setInputValueCDP(t, ed, "#find-query", "ba")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "0/0", "whole-word search for \"ba\" matches neither \"bar\" nor \"baz\", got %s", textContentCDP(t, ed, "#find-count"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-whole-word", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Whole Word: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Focus("#find-query", chromedp.ByID)); err != nil {
		t.Fatalf("focusing the find query: %v", err)
	}
	pressKey(t, ed, "c", input.ModifierAlt)
	checkCDP(t, hasClassCDP(t, ed, "find-match-case", "active"), "Alt+C toggled Match Case on")
	pressKey(t, ed, "c", input.ModifierAlt)
	checkCDP(t, !hasClassCDP(t, ed, "find-match-case", "active"), "Alt+C toggled Match Case back off")

	setInputValueCDP(t, ed, "#find-query", "ba")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-whole-word", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Whole Word: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "find-whole-word", "active"), "Whole Word is pressed before Regex is enabled")
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#find-query", chromedp.ByID)); err != nil {
		t.Fatalf("focusing the find query: %v", err)
	}
	pressKey(t, ed, "r", input.ModifierAlt)
	checkCDP(t, hasClassCDP(t, ed, "find-regex", "active"), "Alt+R toggled Regex mode on")
	checkCDP(t, !hasClassCDP(t, ed, "find-whole-word", "active"), "enabling Regex un-pressed Whole Word")
	checkCDP(t, isDisabledCDP(t, ed, "find-whole-word"), "enabling Regex disabled the Whole Word button")

	setInputValueCDP(t, ed, "#find-query", "ba[rz]")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "2/2", "the regex ba[rz] matched both \"bar\" and \"baz\", got %s", textContentCDP(t, ed, "#find-count"))

	setInputValueCDP(t, ed, "#find-query", "(unclosed")
	checkCDP(t, textContentCDP(t, ed, "#find-error") != "", "an invalid regex pattern shows a compile error in #find-error")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "--", "an invalid regex pattern shows -- in place of a match count")

	pressKey(t, ed, "r", input.ModifierAlt)
	checkCDP(t, !hasClassCDP(t, ed, "find-regex", "active"), "Alt+R toggled Regex mode back off")
	checkCDP(t, !isDisabledCDP(t, ed, "find-whole-word"), "disabling Regex re-enabled the Whole Word button")
	checkCDP(t, textContentCDP(t, ed, "#find-error") == "", "leaving regex mode cleared the error message")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	setInputValueCDP(t, ed, "#find-query", "foo")

	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 8; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	pressKey(t, ed, kb.End, input.ModifierShift)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-scope-selection", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Find in Selection: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "find-scope-selection", "active"), "clicking Find in Selection shows it pressed (a selection existed to capture)")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/1", "Find in Selection narrowed the search to just the selected range, got %s", textContentCDP(t, ed, "#find-count"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-scope-selection", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Find in Selection: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "find-scope-selection", "active"), "clicking Find in Selection again turns it back off")
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/2", "turning Find in Selection back off restores the whole-document search, got %s", textContentCDP(t, ed, "#find-count"))

	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-scope-selection", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Find in Selection with no selection: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "find-scope-selection", "active"), "Find in Selection stays un-pressed with no selection to capture")

	setInputValueCDP(t, ed, "#find-replacement", "qux")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-replace-one", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Replace: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "qux bar Foo baz", "Replace replaced only the current (first) match, got: %q", field(state, "text"))
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "1/1", "one \"foo\" match remains after replacing the other, got %s", textContentCDP(t, ed, "#find-count"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#find-replace-all", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Replace All: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "qux bar qux baz", "Replace All replaced every remaining case-insensitive match, got: %q", field(state, "text"))
	checkCDP(t, textContentCDP(t, ed, "#find-count") == "0/0", "no matches remain after Replace All, got %s", textContentCDP(t, ed, "#find-count"))

	if err := chromedp.Run(ed.ctx, chromedp.Focus("#find-query", chromedp.ByID)); err != nil {
		t.Fatalf("focusing the find query: %v", err)
	}
	pressKey(t, ed, kb.Escape)
	checkCDP(t, hasClassCDP(t, ed, "find-panel", "hidden"), "Escape (with the find query focused) closed the panel")

	reportCDP(t, ed)
}
