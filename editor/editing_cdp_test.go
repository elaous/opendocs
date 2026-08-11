//go:build cdp

package editor

// editing_cdp_test.go is the chromedp port of e2e/verify_editing.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestEditingEndToEndCDP mirrors verify_editing.ts: regression basics,
// Markdown shortcuts (headings/lists/quote/code/formula/super-
// subscript/link/table), Enter continuing/exiting a list, multi-cursor
// (Alt+Click, Shift+Alt+I, Ctrl+D/Ctrl+Alt+L), character formatting
// (shortcuts, toolbar, color/highlight, Clear Formatting, Copy
// Formatting, case transforms), named styles + the style editor,
// paragraph formatting (line spacing/indent/alignment/right-indent),
// bullet list nesting + the Bullet List Editor, the special-character
// picker, Insert Link (+ Add Anchor + hover preview, internal and
// external), typography (font size/family), and multi-click
// word/sentence selection.
func TestEditingEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	var state string

	// --- Regression: click positions the cursor, typing inserts there. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "", "select-all + backspace clears the document")
	checkCDP(t, field(state, "blocks") == "paragraph", "a cleared document is a single paragraph block")

	typeTextCDP(t, ed, "hello")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello", "typing after a click inserts at the cursor")

	// --- Regression: drag-select + Bold toolbar button. ---
	dragSelectCDP(t, ed, b.X+100, b.Y+100, b.X+130, b.Y+100)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") != "0-0" && field(state, "sel") != "", "drag produced a non-empty selection, got sel=%s", field(state, "sel"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "clicking Bold toggled the dragged selection bold")
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)

	// --- Markdown shortcuts: headings. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "# Title")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Title", `"# " consumed itself, leaving just "Title", got: %q`, field(state, "text"))
	checkCDP(t, field(state, "blocks") == "heading1", `"# " converted the block to heading1, got blocks=%s`, field(state, "blocks"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "## Subtitle")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "heading2", `"## " converted the block to heading2, got blocks=%s`, field(state, "blocks"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "### Small heading")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "heading3", `"### " converted the block to heading3, got blocks=%s`, field(state, "blocks"))

	// --- Markdown shortcuts: lists. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "- first item")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "first item", `"- " consumed itself, got: %q`, field(state, "text"))
	checkCDP(t, field(state, "blocks") == "bullet", `"- " converted the block to a bullet item, got blocks=%s`, field(state, "blocks"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "* alt bullet")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "bullet", `"* " also converts to a bullet item, got blocks=%s`, field(state, "blocks"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "1. first")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "numbered", `"1. " converted the block to a numbered item, got blocks=%s`, field(state, "blocks"))

	// --- Enter continues a list item; Enter on an empty item exits it. ---
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "second")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "first\nsecond", "typed a second line after Enter, got: %q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "numbered,numbered", "Enter continued the numbered-item kind into the new line, got blocks=%s", field(state, "blocks"))

	pressKey(t, ed, kb.Enter) // now on a fresh, empty numbered item
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "numbered,numbered,numbered", `Enter on "second" (non-empty) added a third numbered item, got blocks=%s`, field(state, "blocks"))
	pressKey(t, ed, kb.Enter) // pressed again on the now-empty third item: should exit the list
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "numbered,numbered,paragraph", "Enter on an empty numbered item exited the list (reverted to paragraph), got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "first\nsecond\n", "exiting the list inserted no new line, got: %q", field(state, "text"))

	// --- Markdown shortcuts: quote and code. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "> a quote")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "quote", `"> " converted the block to a quote, got blocks=%s`, field(state, "blocks"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "```")
	typeTextCDP(t, ed, "const x = 1")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "const x = 1", "``` consumed itself, got: %q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "code", "``` converted the block to code, got blocks=%s", field(state, "blocks"))

	// --- Markdown shortcut: formula (task #99). ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "$$ ")
	typeTextCDP(t, ed, "E = mc^2")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "E = mc^2", `"$$ " consumed itself, got: %q`, field(state, "text"))
	checkCDP(t, field(state, "blocks") == "formula", `"$$ " converted the block to a formula, got blocks=%s`, field(state, "blocks"))

	// --- Insert Formula toolbar button converts the current
	// (non-empty) line in place, with no split and no trailing
	// paragraph added. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "x + y = z")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-formula", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert Formula: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "formula", "the Insert Formula button should convert the current line, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "x + y = z", "the Insert Formula button should leave the line's own text untouched, got: %q", field(state, "text"))

	// --- Regression: move/duplicate line carries its block kind along. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "# Heading")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "plain text")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "heading1,paragraph", "set up heading1 then paragraph, got blocks=%s", field(state, "blocks"))

	pressKey(t, ed, kb.ArrowUp, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "plain text\nHeading", "Alt+ArrowUp swapped the lines' text, got: %q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "paragraph,heading1", "Alt+ArrowUp moved the block kind along with its line, got blocks=%s", field(state, "blocks"))

	// --- Regression: word boundary + case transform. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight, input.ModifierCtrl, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-5", `Ctrl+Shift+ArrowRight selected exactly "hello" (0-5), got sel=%s`, field(state, "sel"))
	pressKey(t, ed, "u", input.ModifierCtrl, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "HELLO world", "Ctrl+Shift+U uppercased the selection, got: %q", field(state, "text"))

	// --- Regression: scrolling. ---
	clearDocCDP(t, ed, b)
	var longLines []string
	for i := 0; i < 60; i++ {
		longLines = append(longLines, fmt.Sprintf("line number %d", i))
	}
	typeTextCDP(t, ed, strings.Join(longLines, "\n"))
	state = docStateCDP(t, ed)
	scrollAfterTyping, _ := strconv.Atoi(field(state, "scrollY"))
	checkCDP(t, scrollAfterTyping > 0, "typing past the viewport auto-scrolled (scrollY=%d > 0)", scrollAfterTyping)
	resetScrollCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "scrollY") == "0", "wheel-scrolling far up clamps to scrollY=0, got %s", field(state, "scrollY"))

	// --- Multi-cursor: Alt+Click adds a cursor, typing fans out to all
	// of them, Escape collapses back to one. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "aaaaaaaaaa")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	state = docStateCDP(t, ed)
	checkCDP(t, len(strings.Split(field(state, "cursors"), ",")) == 1, "plain click leaves a single cursor, got cursors=%s", field(state, "cursors"))

	clickCanvasCDP(t, ed, b.X+140, b.Y+10, chromedp.ButtonModifiers(input.ModifierAlt)) // ~5 characters in from the 96px left margin
	state = docStateCDP(t, ed)
	checkCDP(t, len(strings.Split(field(state, "cursors"), ",")) == 2, "Alt+Click added a second cursor, got cursors=%s", field(state, "cursors"))

	lenBefore := len(field(state, "text"))
	typeTextCDP(t, ed, "X")
	state = docStateCDP(t, ed)
	text := field(state, "text")
	checkCDP(t, len(text) == lenBefore+2, `typing "X" inserted at both cursors, got: %q`, text)
	checkCDP(t, strings.Count(text, "X") == 2, "exactly two X characters were inserted, got: %q", text)
	checkCDP(t, field(state, "blocks") == "paragraph", "multi-cursor typing on plain text stays a single paragraph block, got blocks=%s", field(state, "blocks"))

	pressKey(t, ed, kb.Escape)
	state = docStateCDP(t, ed)
	checkCDP(t, len(strings.Split(field(state, "cursors"), ",")) == 1, "Escape collapsed back to a single cursor, got cursors=%s", field(state, "cursors"))

	lenBefore = len(field(state, "text"))
	typeTextCDP(t, ed, "Y")
	state = docStateCDP(t, ed)
	text = field(state, "text")
	checkCDP(t, len(text) == lenBefore+1, `typing "Y" after Escape inserted only once, got: %q`, text)
	checkCDP(t, strings.Count(text, "Y") == 1, "exactly one Y character was inserted, got: %q", text)

	// --- Keyboard shortcuts for Bold/Italic/Underline/Superscript. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "styled")
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, "b", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "Ctrl+B toggled Bold, got selBold=%s", field(state, "selBold"))
	pressKey(t, ed, "i", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selItalic") == "true", "Ctrl+I toggled Italic, got selItalic=%s", field(state, "selItalic"))
	pressKey(t, ed, "u", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selUnderline") == "true", "Ctrl+U toggled Underline, got selUnderline=%s", field(state, "selUnderline"))
	pressKey(t, ed, ".", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSuperscript") == "true", "Ctrl+. toggled Superscript, got selSuperscript=%s", field(state, "selSuperscript"))
	pressKey(t, ed, ",", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSubscript") == "true", "Ctrl+, toggled Subscript, got selSubscript=%s", field(state, "selSubscript"))
	checkCDP(t, field(state, "selSuperscript") == "false", "turning Subscript on cleared the pre-existing Superscript, got selSuperscript=%s", field(state, "selSuperscript"))

	// --- Task #163's own second half: x^2^/x_2_ Markdown typing
	// triggers for Superscript/Subscript. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "x^2^")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "x2", "both carets should be consumed, got text=%q", field(state, "text"))
	pressKey(t, ed, kb.ArrowLeft, input.ModifierShift) // select the just-converted "2"
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSuperscript") == "true", `the "2" between the carets should be Superscript, got selSuperscript=%s`, field(state, "selSuperscript"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "CO_2_")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "CO2", "both underscores should be consumed, got text=%q", field(state, "text"))
	pressKey(t, ed, kb.ArrowLeft, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSubscript") == "true", `the "2" between the underscores should be Subscript, got selSubscript=%s`, field(state, "selSubscript"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "10^23^")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "1023", "got text=%q", field(state, "text"))
	pressKey(t, ed, kb.ArrowLeft, input.ModifierShift)
	pressKey(t, ed, kb.ArrowLeft, input.ModifierShift) // select "23"
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSuperscript") == "true", `the whole "23" span should be Superscript, got selSuperscript=%s`, field(state, "selSuperscript"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "x^y")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "x^y", "a single caret should not trigger anything, got text=%q", field(state, "text"))

	// --- Task #162's own link half: "[label](url)" converts the
	// moment the closing ')' is typed. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "see [gojiberry](https://example.com) for more")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "see gojiberry for more", "brackets/parens/url should be consumed, got text=%q", field(state, "text"))
	pressKey(t, ed, kb.Home)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	for i := 0; i < 9; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selStyleName") == "Link", `the converted "gojiberry" label should carry the Link style, got selStyleName=%s`, field(state, "selStyleName"))
	checkCDP(t, field(state, "selHref") == "https://example.com", "the converted label should carry the typed href, got selHref=%s", field(state, "selHref"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "[label](not a url)")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "[label](not a url)", "a non-URL destination should not trigger anything, got text=%q", field(state, "text"))

	// --- Task #162's own table half: a separator row completes into a
	// real table. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "| Name | Age |")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "|---|---|")
	pressKey(t, ed, kb.Enter)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Name\nAge\n", "pipe/dash syntax should be dropped and each header cell's own text kept, got text=%q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "tableCell,tableCell,paragraph", "the header row should become 2 table cells plus a trailing paragraph, got blocks=%s", field(state, "blocks"))

	// --- Convert selection to multi-cursor (task #155): Shift+Alt+I. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "aa")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "bb")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "cc")
	pressKey(t, ed, kb.ArrowUp)
	pressKey(t, ed, kb.ArrowUp)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-6", `selected through "bb"'s own trailing newline, got sel=%s`, field(state, "sel"))

	pressKey(t, ed, "i", input.ModifierShift, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "2-2,5-5", `Shift+Alt+I placed one collapsed cursor at the end of "aa" (2) and "bb" (5), not "cc", got cursors=%s`, field(state, "cursors"))

	typeTextCDP(t, ed, ";")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "aa;\nbb;\ncc", "typing after Shift+Alt+I appended to both line ends at once, got: %q", field(state, "text"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	pressKey(t, ed, "i", input.ModifierShift, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "11-11", "a single-line selection collapses to one cursor at the line's own end, got cursors=%s", field(state, "cursors"))

	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	cursorsBefore := field(state, "cursors")
	pressKey(t, ed, "i", input.ModifierShift, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == cursorsBefore, "Shift+Alt+I with no selection is a no-op, got cursors=%s want %s", field(state, "cursors"), cursorsBefore)

	// --- Select All Occurrences / Add Selection to Next Occurrence
	// (task #156). ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "cat dog cat bird cat")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-3", `selected the first "cat", got sel=%s`, field(state, "sel"))

	pressKey(t, ed, "d", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11", `Ctrl+D added the next "cat" as a second cursor, got cursors=%s`, field(state, "cursors"))
	pressKey(t, ed, "d", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11,17-20", "a second Ctrl+D added the third \"cat\" too, got cursors=%s", field(state, "cursors"))
	pressKey(t, ed, "d", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11,17-20", `a third Ctrl+D is a no-op once every "cat" is already selected, got cursors=%s`, field(state, "cursors"))

	typeTextCDP(t, ed, "COW")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "COW dog COW bird COW", `typing after Ctrl+D replaced all three selected "cat"s at once, got: %q`, field(state, "text"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "cat dog cat bird cat")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	pressKey(t, ed, "l", input.ModifierCtrl, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11,17-20", `Ctrl+Alt+L selected every "cat" in the document at once, got cursors=%s`, field(state, "cursors"))

	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "cat dog cat")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight)
	pressKey(t, ed, "l", input.ModifierCtrl, input.ModifierAlt)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursors") == "0-3,8-11", "Ctrl+Alt+L with no selection bootstraps from the word under the cursor, got cursors=%s", field(state, "cursors"))

	// --- Toolbar buttons for the same, plus case transforms and list
	// toggles. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "toolbar test")
	pressKey(t, ed, "a", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-underline", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Underline: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selUnderline") == "true", "toolbar Underline button toggled it on, got selUnderline=%s", field(state, "selUnderline"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-superscript", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Superscript: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSuperscript") == "true", "toolbar Superscript button toggled it on, got selSuperscript=%s", field(state, "selSuperscript"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-subscript", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Subscript: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selSubscript") == "true", "toolbar Subscript button toggled it on, got selSubscript=%s", field(state, "selSubscript"))
	checkCDP(t, field(state, "selSuperscript") == "false", "toolbar Subscript button cleared the pre-existing Superscript, got selSuperscript=%s", field(state, "selSuperscript"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-strikethrough", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Strike: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selStrikethrough") == "true", "toolbar Strike button toggled it on, got selStrikethrough=%s", field(state, "selStrikethrough"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-strikethrough", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Strike (again): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selStrikethrough") == "false", "toolbar Strike button toggled it back off, got selStrikethrough=%s", field(state, "selStrikethrough"))

	// --- Text color / highlight: set-not-toggle pickers, cleared by
	// their own dedicated Clear buttons. ---
	setInputValueCDP(t, ed, "#toolbar-color", "#ff0000")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selColor") == "#ff0000", "the text color picker set #ff0000 on the selection, got selColor=%s", field(state, "selColor"))
	setInputValueCDP(t, ed, "#toolbar-highlight", "#fff59d")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHighlight") == "#fff59d", "the highlight picker set #fff59d on the selection, got selHighlight=%s", field(state, "selHighlight"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-color-clear", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the color Clear button: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selColor") == "", "the text color Clear button cleared the override, got selColor=%s", field(state, "selColor"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-highlight-clear", chromedp.ByID)); err != nil {
		t.Fatalf("clicking the highlight Clear button: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selHighlight") == "", "the highlight Clear button cleared the override, got selHighlight=%s", field(state, "selHighlight"))

	// --- Clear Formatting (task #111). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "clear me")
	pressKey(t, ed, "a", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-italic", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Italic: %v", err)
	}
	setInputValueCDP(t, ed, "#toolbar-color", "#ff0000")
	setInputValueCDP(t, ed, "#toolbar-highlight", "#fff59d")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true" && field(state, "selItalic") == "true" && field(state, "selColor") == "#ff0000" && field(state, "selHighlight") == "#fff59d",
		"the selection carries every override Clear Formatting is about to remove, got: %s", state)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-clearformat", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Clear Formatting: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "false" && field(state, "selItalic") == "false" && field(state, "selColor") == "" && field(state, "selHighlight") == "",
		"the toolbar Clear Formatting button reset Bold/Italic/Color/Highlight, got: %s", state)

	// Same, via the Ctrl+\ shortcut instead of the toolbar button.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, "a", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold (2): %v", err)
	}
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "Bold re-applied ahead of the keyboard-shortcut check, got selBold=%s", field(state, "selBold"))
	pressKey(t, ed, "\\", input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "false", `Ctrl+\ (Clear Formatting) reset Bold too, got selBold=%s`, field(state, "selBold"))

	// --- Copy Formatting (task #154). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "source "+strings.Repeat("x", 40))
	dragSelectCDP(t, ed, b.X+100, b.Y+100, b.X+150, b.Y+100) // roughly "source"
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bold", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bold on the copy-source selection: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "Bold applied to the copy-source selection, got selBold=%s", field(state, "selBold"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-copyformat", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Copy Formatting: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-copyformat", "active"), "Copy Formatting should show active once armed")

	dragSelectCDP(t, ed, b.X+300, b.Y+100, b.X+330, b.Y+100) // a plain stretch of "x"s, nowhere near "source"
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "the drag-selected target picked up the copied Bold formatting, got selBold=%s", field(state, "selBold"))
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-copyformat", "active"), "Copy Formatting should disarm itself (one-shot) right after painting")

	// The original copy-source selection is untouched by any of this.
	dragSelectCDP(t, ed, b.X+100, b.Y+100, b.X+150, b.Y+100)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selBold") == "true", "the original copy-source selection should still be bold, got selBold=%s", field(state, "selBold"))

	// Escape cancels an armed-but-not-yet-painted Copy Formatting.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-copyformat", chromedp.ByID)); err != nil {
		t.Fatalf("re-clicking Copy Formatting: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-copyformat", "active"), "Copy Formatting armed again ahead of the Escape check")
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Escape)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-copyformat", "active"), "Escape should disarm Copy Formatting")

	// Clicking the toolbar button again while already armed cancels it too.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-copyformat", chromedp.ByID)); err != nil {
		t.Fatalf("re-clicking Copy Formatting (3rd time): %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "toolbar-copyformat", "active"), "Copy Formatting armed a third time ahead of the click-to-cancel check")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-copyformat", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Copy Formatting to cancel: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-copyformat", "active"), "clicking Copy Formatting again while armed should cancel it")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a title HERE")
	pressKey(t, ed, "a", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-titlecase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Title Case: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "A Title Here", "toolbar Title Case button transformed the text, got: %q", field(state, "text"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "HELLO world. ANOTHER one.")
	pressKey(t, ed, "a", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-sentencecase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Sentence case: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "Hello world. Another one.", "toolbar Sentence case button transformed the text, got: %q", field(state, "text"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a list item")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bullet", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Bullet: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "bullet", "toolbar Bullet List button converted the block, got blocks=%s", field(state, "blocks"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bullet", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Bullet (again): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph", "toolbar Bullet List button toggled back to paragraph, got blocks=%s", field(state, "blocks"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-numbered", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Numbered: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "numbered", "toolbar Numbered List button converted the block, got blocks=%s", field(state, "blocks"))

	// --- Named styles. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a paragraph")
	selectOptionCDP(t, ed, "#toolbar-style", "Heading 2")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockStyleName") == "Heading 2", "style picker set the block's StyleName, got blockStyleName=%s", field(state, "blockStyleName"))
	checkCDP(t, field(state, "blocks") == "paragraph", "applying a named style must not change the block's structural Kind, got blocks=%s", field(state, "blocks"))

	selectOptionCDP(t, ed, "#toolbar-style", "Normal")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockStyleName") == "Normal", "style picker switched the block back to Normal, got blockStyleName=%s", field(state, "blockStyleName"))

	// --- Style editor: create a new named style, save it, apply it,
	// then delete it and confirm it's gone from the toolbar picker. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-styleeditor", chromedp.ByID)); err != nil {
		t.Fatalf("opening the style editor: %v", err)
	}
	ed.setNextDialog(true, "My Custom Style")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-new", chromedp.ByID)); err != nil {
		t.Fatalf("clicking New Style: %v", err)
	}
	styleEditorName := textContentCDP(t, ed, "#style-editor-name")
	checkCDP(t, styleEditorName == "My Custom Style", `New Style prompt created and loaded a style named "My Custom Style", got: %s`, styleEditorName)

	setCheckboxCDP(t, ed, "#style-editor-bold", true)
	setInputValueCDP(t, ed, "#style-editor-sizemult", "2")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-font-btn", chromedp.ByID)); err != nil {
		t.Fatalf("opening the style editor's own font picker: %v", err)
	}
	setInputValueCDP(t, ed, "#font-picker-search", "monospace")
	clickExactTextCDP(t, ed, "#font-picker-list .font-picker-item", "monospace")
	fontBtnLabel := textContentCDP(t, ed, "#style-editor-font-btn")
	checkCDP(t, fontBtnLabel == "monospace", "choosing a font through the style editor's own field (the shared font picker) updated its label, got: %s", fontBtnLabel)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-save", chromedp.ByID)); err != nil {
		t.Fatalf("clicking style editor Save: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-close", chromedp.ByID)); err != nil {
		t.Fatalf("clicking style editor Close: %v", err)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "styled paragraph")
	selectOptionCDP(t, ed, "#toolbar-style", "My Custom Style")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blockStyleName") == "My Custom Style", "the newly created custom style is choosable from the toolbar style picker, got blockStyleName=%s", field(state, "blockStyleName"))
	checkCDP(t, field(state, "styleFontFamily") == "monospace", "the style's own font (set via the style editor's font picker) reached layout, got styleFontFamily=%s", field(state, "styleFontFamily"))

	selectOptionCDP(t, ed, "#toolbar-style", "Normal")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-styleeditor", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the style editor: %v", err)
	}
	clickExactTextCDP(t, ed, "#style-editor-list .style-editor-item", "My Custom Style")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-delete", chromedp.ByID)); err != nil {
		t.Fatalf("clicking style editor Delete: %v", err)
	}
	remainingOptions := allTextContentsCDP(t, ed, "#toolbar-style option")
	checkCDP(t, !slices.Contains(remainingOptions, "My Custom Style"), "deleting the custom style removed it from the toolbar style picker, got options: %v", remainingOptions)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#style-editor-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the style editor: %v", err)
	}

	// --- Paragraph formatting applied directly to a selection. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "paragraph formatting")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "lineHeightMultiplier") == "1", "a Normal paragraph's resolved line-height multiplier is 1, got lineHeightMultiplier=%s", field(state, "lineHeightMultiplier"))
	checkCDP(t, field(state, "indentExtra") == "0", "a Normal paragraph's resolved indent is 0, got indentExtra=%s", field(state, "indentExtra"))

	selectOptionCDP(t, ed, "#toolbar-lineheight", "2")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "lineHeightMultiplier") == "2", "the Line Spacing picker set 2 directly on the block, with no named style involved, got lineHeightMultiplier=%s", field(state, "lineHeightMultiplier"))
	checkCDP(t, field(state, "blockStyleName") == "Normal", "setting line spacing directly didn't change the block's own StyleName, got blockStyleName=%s", field(state, "blockStyleName"))
	selectOptionCDP(t, ed, "#toolbar-lineheight", "0")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "lineHeightMultiplier") == "1", `the Line Spacing picker's "Line spacing" placeholder entry cleared the override back to the style's own 1, got lineHeightMultiplier=%s`, field(state, "lineHeightMultiplier"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indent-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Increase Indent: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentExtra") == "20", "one Increase Indent click set indentExtra to the 20px step, got indentExtra=%s", field(state, "indentExtra"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indent-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Increase Indent (2nd): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentExtra") == "40", "a second Increase Indent click compounds from the current effective value, got indentExtra=%s", field(state, "indentExtra"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indent-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Decrease Indent: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentExtra") == "20", "Decrease Indent steps back down, got indentExtra=%s", field(state, "indentExtra"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indent-decrease", chromedp.ByID), chromedp.Click("#toolbar-indent-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Decrease Indent (x2 more): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentExtra") == "0", "Decrease Indent clamps at 0 rather than going negative, got indentExtra=%s", field(state, "indentExtra"))

	// --- Text alignment. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hi")
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "alignment") == "left", "a paragraph starts left-aligned, got alignment=%s", field(state, "alignment"))
	checkCDP(t, hasClassCDP(t, ed, "toolbar-align-left", "active"), "the Align Left button shows pressed by default")
	leftX, _ := strconv.Atoi(field(state, "cursorX"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-align-center", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Align Center: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "alignment") == "center", "toolbar Align Center set the block alignment, got alignment=%s", field(state, "alignment"))
	checkCDP(t, hasClassCDP(t, ed, "toolbar-align-center", "active"), "the Align Center button shows pressed")
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-align-left", "active"), "the Align Left button un-presses once a different alignment is set")
	centerX, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, centerX > leftX, "centering a short line shifted its first character right, got cursorX=%d (was %d left-aligned)", centerX, leftX)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-align-right", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Align Right: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "alignment") == "right", "toolbar Align Right set the block alignment, got alignment=%s", field(state, "alignment"))
	checkCDP(t, hasClassCDP(t, ed, "toolbar-align-right", "active"), "the Align Right button shows pressed")
	rightX, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, rightX > centerX, "right-aligning shifted the line further right than centering did, got cursorX=%d (was %d centered)", rightX, centerX)

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-align-left", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Align Left: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "alignment") == "left", "toolbar Align Left restored left alignment, got alignment=%s", field(state, "alignment"))
	gotLeftAgain, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, gotLeftAgain == leftX, "switching back to left alignment restored the original position")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-align-justify", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Align Justify: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "alignment") == "justify", "toolbar Align Justify set the block alignment, got alignment=%s", field(state, "alignment"))
	checkCDP(t, hasClassCDP(t, ed, "toolbar-align-justify", "active"), "the Align Justify button shows pressed")
	gotJustify, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, gotJustify == leftX, "a paragraph's own only (and so last) row stays unstretched under justify, got cursorX=%s", field(state, "cursorX"))

	// --- Right indent. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hi")
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentRight") == "0", "a paragraph starts with no right indent, got indentRight=%s", field(state, "indentRight"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Increase Right Indent: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentRight") == "20", "one Increase Right Indent click set indentRight to the 20px step, got indentRight=%s", field(state, "indentRight"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Increase Right Indent (2nd): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentRight") == "40", "a second Increase Right Indent click compounds from the current effective value, got indentRight=%s", field(state, "indentRight"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Decrease Right Indent: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentRight") == "20", "Decrease Right Indent steps back down, got indentRight=%s", field(state, "indentRight"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-decrease", chromedp.ByID), chromedp.Click("#toolbar-indentright-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Decrease Right Indent (x2 more): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "indentRight") == "0", "Decrease Right Indent clamps at 0 rather than going negative, got indentRight=%s", field(state, "indentRight"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-align-right", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Align Right (2nd time): %v", err)
	}
	state = docStateCDP(t, ed)
	rightAlignedX, _ := strconv.Atoi(field(state, "cursorX"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Increase Right Indent (3rd): %v", err)
	}
	state = docStateCDP(t, ed)
	newRightX, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, newRightX == rightAlignedX-20, "increasing the right indent narrowed a right-aligned row's own available width by the same 20px step, got cursorX=%d (was %d)", newRightX, rightAlignedX)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-indentright-decrease", chromedp.ByID), chromedp.Click("#toolbar-align-left", chromedp.ByID)); err != nil {
		t.Fatalf("resetting indent/alignment: %v", err)
	}

	// --- Bullet list nesting: Tab/Shift+Tab. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "- item")
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "0", "a bullet item starts at nesting level 0, got bulletLevel=%s", field(state, "bulletLevel"))
	bulletLevel0X, _ := strconv.Atoi(field(state, "cursorX"))

	pressKey(t, ed, kb.Tab)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "1", "Tab nested the bullet item one level deeper, got bulletLevel=%s", field(state, "bulletLevel"))
	gotLevel1X, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, gotLevel1X == bulletLevel0X+20, "nesting one level deeper shifted the text start right by the per-level 20px step, got cursorX=%d (was %d)", gotLevel1X, bulletLevel0X)
	pressKey(t, ed, kb.Tab)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "2", "a second Tab compounds, got bulletLevel=%s", field(state, "bulletLevel"))
	pressKey(t, ed, kb.Tab, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "1", "Shift+Tab un-nests one level, got bulletLevel=%s", field(state, "bulletLevel"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bullet-increase", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar bullet Level increase: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "2", "toolbar Level -> increased the nesting level, got bulletLevel=%s", field(state, "bulletLevel"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bullet-decrease", chromedp.ByID), chromedp.Click("#toolbar-bullet-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar bullet Level decrease (x2): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "0", "two toolbar Level <- decreases returned to level 0, got bulletLevel=%s", field(state, "bulletLevel"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bullet-decrease", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar bullet Level decrease (once more): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "0", "Decrease clamps at 0 rather than going negative, got bulletLevel=%s", field(state, "bulletLevel"))

	pressKey(t, ed, kb.End)
	pressKey(t, ed, kb.Enter)
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "plain paragraph")
	pressKey(t, ed, kb.Tab)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "bulletLevel") == "0", "Tab on a plain paragraph is a no-op, got bulletLevel=%s", field(state, "bulletLevel"))

	// --- Bullet List Editor. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bulletlist", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Bullet List Editor: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-0") == "•", "level 1's field starts on the app-wide default bullet symbol")
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-1") == "◦", "level 2's field starts on the built-in hollow-bullet default")
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-2") == "▪", "level 3's field starts on the built-in square default")

	setInputValueCDP(t, ed, "#bulletlist-level-0", "1)")
	setInputValueCDP(t, ed, "#bulletlist-level-1", ">")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#bulletlist-save", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Bullet List Editor Save: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#bulletlist-panel"), "Save closed the Bullet List Editor")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-bulletlist", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the Bullet List Editor: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-0") == "1)", "reopening shows the just-saved level-1 symbol")
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-1") == ">", "reopening shows the just-saved level-2 symbol")
	checkCDP(t, inputValueCDP(t, ed, "#bulletlist-level-2") == "▪", "level 3 was never touched, still shows its own built-in default")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#bulletlist-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Bullet List Editor: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#bulletlist-panel"), "Close hid the Bullet List Editor")

	// --- Special Character/Symbol Picker. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "price: ")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-specialchar", chromedp.ByID)); err != nil {
		t.Fatalf("opening the Special Characters panel: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#specialchar-panel"), "toolbar button opened the Special Characters panel")
	specialCharCount := countCDP(t, ed, ".specialchar-item")
	checkCDP(t, specialCharCount > 20, "the panel starts showing its full curated table, got %d entries", specialCharCount)

	setInputValueCDP(t, ed, "#specialchar-search", "euro")
	checkCDP(t, countCDP(t, ed, ".specialchar-item") == 1, `searching "euro" narrows the grid to just the Euro sign entry`)
	if err := chromedp.Run(ed.ctx, chromedp.Click(".specialchar-item", chromedp.ByQuery)); err != nil {
		t.Fatalf("clicking the Euro sign entry: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "price: €", "clicking the Euro sign entry inserted it at the cursor, got: %q", field(state, "text"))
	checkCDP(t, isVisibleCDP(t, ed, "#specialchar-panel"), "the panel stays open after inserting, so more characters can be inserted in a row")

	setInputValueCDP(t, ed, "#specialchar-search", "ellipsis")
	if err := chromedp.Run(ed.ctx, chromedp.Click(".specialchar-item", chromedp.ByQuery)); err != nil {
		t.Fatalf("clicking the Ellipsis entry: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "price: €…", "a second insert (Ellipsis) appended after the first, got: %q", field(state, "text"))

	setInputValueCDP(t, ed, "#specialchar-search", "not-a-real-symbol-xyzzy")
	checkCDP(t, countCDP(t, ed, ".specialchar-empty") == 1, "a search with no matches shows the grid's own empty state")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#specialchar-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Special Characters panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#specialchar-panel"), "Close hid the Special Characters panel")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-specialchar", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the Special Characters panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#specialchar-search") == "", "reopening clears the previous search back to the full table")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#specialchar-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Special Characters panel (2nd): %v", err)
	}

	// --- Insert Link. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight, input.ModifierCtrl, input.ModifierShift) // selects "hello"
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Link: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#link-panel"), "toolbar Link button opened the Insert Link dialog")
	checkCDP(t, inputValueCDP(t, ed, "#link-label") == "hello", "the label field prefilled with the current selection's own text, got %s", inputValueCDP(t, ed, "#link-label"))
	setInputValueCDP(t, ed, "#link-href", "https://example.com")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert on the link panel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#link-panel"), "Insert closed the dialog")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello world", "inserting a link over an existing selection replaces it with the (unchanged) label text, got: %q", field(state, "text"))
	checkCDP(t, field(state, "cursor") == "5", "the cursor collapsed to right after the inserted label, got cursor=%s", field(state, "cursor"))
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // re-select "hello"
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selStyleName") == "Link", "the inserted text carries the Link character style, got selStyleName=%s", field(state, "selStyleName"))
	checkCDP(t, field(state, "selHref") == "https://example.com", "the inserted text carries the href entered in the dialog, got selHref=%s", field(state, "selHref"))

	pressKey(t, ed, kb.End)
	typeTextCDP(t, ed, " ")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("re-clicking toolbar Link: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#link-label") == "", "no selection means the label field starts empty")
	setInputValueCDP(t, ed, "#link-label", "a page")
	setInputValueCDP(t, ed, "#link-href", "https://example.com/page")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert on the link panel (2nd): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello world a page", "inserting a link at a collapsed cursor inserts new text rather than replacing anything, got: %q", field(state, "text"))

	// --- Add Anchor: select a word, use the context menu, then it's
	// pickable from the Insert Link dialog's own anchor dropdown. ---
	rightClickMenu := func(x, y float64) {
		if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(x, y, chromedp.Button("right"))); err != nil {
			t.Fatalf("right-clicking the canvas: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".canvas-contextmenu")); err != nil {
			t.Fatalf("waiting for the context menu: %v", err)
		}
	}
	clickCanvasMenuItem := func(label string) {
		xpath := `//div[contains(@class,"canvas-contextmenu")]//button[contains(text(),"` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking canvas context menu item %q: %v", label, err)
		}
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "some target text here")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight) // "some "
	}
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // selects "target"
	}
	state = docStateCDP(t, ed)
	anchorX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	anchorY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickMenu(b.X+anchorX, b.Y+anchorY+5)
	ctxItems := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	hasItem := func(items []string, substr string) bool {
		for _, i := range items {
			if strings.Contains(i, substr) {
				return true
			}
		}
		return false
	}
	checkCDP(t, hasItem(ctxItems, "Add Anchor"), `expected "Add Anchor" on a right-click with a real selection, got %v`, ctxItems)
	clickCanvasMenuItem("Add Anchor")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Link (anchor picker): %v", err)
	}
	anchorOptions := allTextContentsCDP(t, ed, "#link-anchor option")
	checkCDP(t, len(anchorOptions) == 2 && anchorOptions[1] == "target", `expected the anchor picker to list the placeholder plus the new "target" anchor, got %v`, anchorOptions)
	selectOptionByLabelCDP(t, ed, "#link-anchor", "target")
	hrefAfterPick := inputValueCDP(t, ed, "#link-href")
	checkCDP(t, strings.HasPrefix(hrefAfterPick, "anchor:"), "choosing an anchor filled the href field with an internal anchor href, got %s", hrefAfterPick)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-cancel", chromedp.ByID)); err != nil {
		t.Fatalf("clicking link Cancel: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#link-panel"), "Cancel closed the dialog without inserting anything")

	// --- Insert Link opens positioned near the current selection, not
	// centered. ---
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // re-select "target"
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Link (position check): %v", err)
	}
	linkPanelBox := boundingBoxCDP(t, ed, "#link-panel")
	var viewportW, viewportH float64
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.innerWidth`, &viewportW), chromedp.Evaluate(`window.innerHeight`, &viewportH)); err != nil {
		t.Fatalf("reading the viewport size: %v", err)
	}
	centeredX := linkPanelBox.X+linkPanelBox.W/2 > viewportW/2-5 && linkPanelBox.X+linkPanelBox.W/2 < viewportW/2+5
	centeredY := linkPanelBox.Y+linkPanelBox.H/2 > viewportH/2-5 && linkPanelBox.Y+linkPanelBox.H/2 < viewportH/2+5
	checkCDP(t, !centeredX || !centeredY, "Insert Link should open anchored near the selection, not centered on the viewport like Find/Table/Footnote")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-cancel", chromedp.ByID)); err != nil {
		t.Fatalf("clicking link Cancel (2nd): %v", err)
	}

	// --- Link preview on hover: external. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "before hoverLabel after")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 7; i++ {
		pressKey(t, ed, kb.ArrowRight) // collapse right before "hoverLabel"
	}
	for i := 0; i < 10; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // selects "hoverLabel"
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Link (hover setup): %v", err)
	}
	setInputValueCDP(t, ed, "#link-href", "https://example.com/hover")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Insert (hover setup): %v", err)
	}
	b = canvasBoxCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 10; i++ {
		pressKey(t, ed, kb.ArrowRight) // lands inside "hoverLabel"
	}
	state = docStateCDP(t, ed)
	hoverX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	hoverY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+hoverX, b.Y+hoverY+5)); err != nil {
		t.Fatalf("hovering over the link: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#link-preview"), "hovering over the link shows the preview tooltip")
	checkCDP(t, textContentCDP(t, ed, "#link-preview") == "https://example.com/hover", "the tooltip shows the link's own href, got %s", textContentCDP(t, ed, "#link-preview"))

	stubOpenJS := `window.__openedURL = null; window.open = (url) => { window.__openedURL = String(url); return null; };`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stubOpenJS, nil)); err != nil {
		t.Fatalf("stubbing window.open: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-preview", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the link preview: %v", err)
	}
	var openedURL string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__openedURL || ''`, &openedURL)); err != nil {
		t.Fatalf("reading window.__openedURL: %v", err)
	}
	checkCDP(t, openedURL == "https://example.com/hover", "clicking the preview should open its own href in a new tab, got %s", openedURL)
	checkCDP(t, !isVisibleCDP(t, ed, "#link-preview"), "clicking the preview hides it immediately")

	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+b.W-5, b.Y+b.H-5), chromedp.Sleep(400*time.Millisecond)); err != nil { // far corner, off any link
		t.Fatalf("moving off the link: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#link-preview"), "moving off the link hides the preview tooltip")

	// --- Link preview on hover: internal (anchor:) link. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "the target phrase itself, referenced later")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowRight)
	}
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "target"
	}
	state = docStateCDP(t, ed)
	tAnchorX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	tAnchorY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickMenu(b.X+tAnchorX, b.Y+tAnchorY+5)
	clickCanvasMenuItem("Add Anchor")
	refocusCDP(t, ed) // clicking the context-menu's own button stole focus from #editor-hidden-input

	pressKey(t, ed, kb.End)
	typeTextCDP(t, ed, " see here")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowLeft, input.ModifierShift) // selects "here" (backwards from the very end)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-link", chromedp.ByID)); err != nil {
		t.Fatalf("clicking toolbar Link (internal anchor): %v", err)
	}
	selectOptionByLabelCDP(t, ed, "#link-anchor", "target")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert (internal anchor): %v", err)
	}

	state = docStateCDP(t, ed)
	cursorBeforeJump := field(state, "cursor")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End)
	for i := 0; i < 2; i++ {
		pressKey(t, ed, kb.ArrowLeft) // solidly inside "here", not at its own start edge
	}
	state = docStateCDP(t, ed)
	hereX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	hereY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+hereX, b.Y+hereY+5)); err != nil {
		t.Fatalf("hovering over the internal link: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#link-preview"), "hovering over the internal link shows the preview tooltip")
	checkCDP(t, textContentCDP(t, ed, "#link-preview") == "target", `expected the internal link's own preview to show the anchored text "target", got %q`, textContentCDP(t, ed, "#link-preview"))
	checkCDP(t, hasClassCDP(t, ed, "link-preview", "link-preview-internal"), "expected the internal link's own preview to carry the link-preview-internal class")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#link-preview", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the internal link preview: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") != cursorBeforeJump, "expected clicking the internal preview to move the cursor to the anchor, cursor stayed at %s", cursorBeforeJump)
	checkCDP(t, field(state, "sel") == field(state, "cursor")+"-"+field(state, "cursor"), "expected the cursor to collapse (not select) at the anchor's own start")

	// --- Typography: per-character font size and family overrides. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "resize me please")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.ArrowRight, input.ModifierCtrl, input.ModifierShift) // selects "resize"
	selectOptionCDP(t, ed, "#toolbar-fontsize", "24")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selFontSize") == "24", "font-size picker set 24 on the selection, got selFontSize=%s", field(state, "selFontSize"))
	pickFontCDP(t, ed, "monospace")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selFontFamily") == "monospace", "font-family picker set monospace on the selection, got selFontFamily=%s", field(state, "selFontFamily"))

	// The font picker panel itself.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-fontfamily-btn", chromedp.ByID)); err != nil {
		t.Fatalf("reopening the font picker: %v", err)
	}
	setInputValueCDP(t, ed, "#font-picker-search", "Lora")
	visibleItems := countCDP(t, ed, "#font-picker-list .font-picker-item:not(.font-picker-more)")
	checkCDP(t, visibleItems == 1, `searching "Lora" narrowed the font picker to one matching item, got %d`, visibleItems)
	setInputValueCDP(t, ed, "#font-picker-search", "zzz-no-such-font")
	checkCDP(t, countCDP(t, ed, "#font-picker-list .font-picker-empty") == 1, `an unmatched search shows the "No matching fonts" empty state`)
	pressKey(t, ed, kb.Escape)
	checkCDP(t, hasClassCDP(t, ed, "font-picker", "hidden"), "Escape closed the font picker panel")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selFontFamily") == "monospace", "closing the picker via Escape left the prior monospace selection untouched, got selFontFamily=%s", field(state, "selFontFamily"))

	selectOptionCDP(t, ed, "#toolbar-fontsize", "0")
	pickFontCDP(t, ed, "")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "selFontSize") == "0" && field(state, "selFontFamily") == "", "the pickers' default entries cleared both overrides, got selFontSize=%s selFontFamily=%s", field(state, "selFontSize"), field(state, "selFontFamily"))

	// Row growth: 31 default rows fit one Letter page; the same 31 rows
	// at 32px cannot.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	for i := 0; i < 30; i++ {
		pressKey(t, ed, kb.Enter)
		typeTextCDP(t, ed, "x")
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "1", "31 default-size rows fit on one page, got pages=%s", field(state, "pages"))
	pressKey(t, ed, "a", input.ModifierCtrl)
	selectOptionCDP(t, ed, "#toolbar-fontsize", "32")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "2", "the same rows at 32px grew tall enough to overflow onto a second page, got pages=%s", field(state, "pages"))

	// --- Multi-click selection: double-click selects the word under
	// the pointer, triple-click selects the whole sentence. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world. Second sentence.")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowRight) // caret just before "world"
	}
	state = docStateCDP(t, ed)
	wordX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	wordY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)

	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+wordX, b.Y+wordY, chromedp.ClickCount(2))); err != nil {
		t.Fatalf("double-clicking: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "6-11", `double-click should select "world" (6-11), got sel=%s`, field(state, "sel"))

	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+wordX, b.Y+wordY, chromedp.ClickCount(3))); err != nil {
		t.Fatalf("triple-clicking: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "0-12", `triple-click should select "hello world." (0-12), got sel=%s`, field(state, "sel"))

	// A plain single click still just collapses the cursor.
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(b.X+wordX, b.Y+wordY), chromedp.Sleep(400*time.Millisecond)); err != nil { // let the browser's own click-count timer lapse
		t.Fatalf("single-clicking after the multi-click sequence: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == "6-6", "a later single click should collapse to a plain cursor at 6, got sel=%s", field(state, "sel"))

	reportCDP(t, ed)
}
