//go:build cdp

package editor

// comments_cdp_test.go is the chromedp port of e2e/verify_comments.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestCommentsEndToEndCDP mirrors verify_comments.ts: the Add Comment
// dialog, the comments sidebar (list, jump-to, Resolve/Reopen, Edit,
// Delete), the canvas context menu's own comment items, a comment's
// own anchor surviving ordinary editing, @mention/#ref/rich-text
// rendering inside a comment's own text, filter tabs, the hover
// tooltip + click-to-reveal, and View mode hiding every comment
// action entirely.
func TestCommentsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// itemIndexWithText finds the .comment-item whose own textContent
	// includes substr -- several sections need to target a specific
	// comment among more than one, the same way the original script's
	// own `.filter({ hasText: ... })` locator does.
	itemIndexWithText := func(substr string) int {
		var idx int
		js := fmt.Sprintf(`Array.from(document.querySelectorAll('.comment-item')).findIndex(el => el.textContent.includes(%q))`, substr)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &idx)); err != nil {
			t.Fatalf("itemIndexWithText(%q): %v", substr, err)
		}
		return idx
	}
	scopedText := func(itemIdx int, childSel string, nth int) string {
		var s string
		js := fmt.Sprintf(`(() => { const item = document.querySelectorAll('.comment-item')[%d]; if (!item) return ''; const kids = item.querySelectorAll(%q); return kids[%d] ? kids[%d].textContent : ''; })()`, itemIdx, childSel, nth, nth)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &s)); err != nil {
			t.Fatalf("scopedText(%d, %q, %d): %v", itemIdx, childSel, nth, err)
		}
		return s
	}
	scopedCount := func(itemIdx int, childSel string) int {
		var n int
		js := fmt.Sprintf(`(() => { const item = document.querySelectorAll('.comment-item')[%d]; return item ? item.querySelectorAll(%q).length : 0; })()`, itemIdx, childSel)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &n)); err != nil {
			t.Fatalf("scopedCount(%d, %q): %v", itemIdx, childSel, err)
		}
		return n
	}
	clickScopedChild := func(itemIdx int, childSel string, nth int) {
		js := fmt.Sprintf(`(() => { const item = document.querySelectorAll('.comment-item')[%d]; const kids = item.querySelectorAll(%q); kids[%d].click(); })()`, itemIdx, childSel, nth)
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, nil)); err != nil {
			t.Fatalf("clickScopedChild(%d, %q, %d): %v", itemIdx, childSel, nth, err)
		}
	}

	openAddCommentDialog := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-add-comment", chromedp.ByID)); err != nil {
			t.Fatalf("clicking Add Comment: %v", err)
		}
	}
	insertComment := func(text string) {
		openAddCommentDialog()
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#comment-panel:not(.hidden)`)); err != nil {
			t.Fatalf("waiting for the comment panel: %v", err)
		}
		setInputValueCDP(t, ed, "#comment-text", text)
		if err := chromedp.Run(ed.ctx, chromedp.Click("#comment-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
			t.Fatalf("clicking Insert on the comment panel: %v", err)
		}
	}
	openCommentsPanel := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-comments", chromedp.ByID), chromedp.WaitVisible(`#comments-panel:not(.hidden)`)); err != nil {
			t.Fatalf("opening the comments panel: %v", err)
		}
	}
	deleteAllComments := func() {
		openCommentsPanel()
		for countCDP(t, ed, ".comment-item") > 0 {
			clickButtonWithTextCDP(t, ed, ".comment-item", 0, "Delete")
			if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
				t.Fatalf("waiting after Delete: %v", err)
			}
		}
		if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
			t.Fatalf("closing the comments panel: %v", err)
		}
	}
	rightClickCommentMenu := func(x, y float64) {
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

	// --- Add Comment needs a real selection: the toolbar button is a
	// no-op with a collapsed cursor. ---
	typeTextCDP(t, ed, "The quick brown fox")
	pressKey(t, ed, kb.Home)
	openAddCommentDialog()
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Add Comment with no selection: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comment-panel", "hidden"), "Add Comment should stay closed with no selection to anchor to")
	refocusCDP(t, ed)

	// --- With a real selection, the dialog opens and committing it
	// anchors the comment to that range. ---
	for i := 0; i < 9; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "The quick"
	}
	insertComment("Is this phrase necessary?")
	checkCDP(t, hasClassCDP(t, ed, "comment-panel", "hidden"), "committing the dialog closed it")

	// --- The comments sidebar lists it. ---
	openCommentsPanel()
	checkCDP(t, countCDP(t, ed, ".comment-item") == 1, "the comments panel should list exactly one comment")
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-author", 0) == "You", `the comment author should default to "You"`)
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-text", 0) == "Is this phrase necessary?", "the comment text should match what was typed")
	checkCDP(t, !cardHasClassIdxCDP(t, ed, ".comment-item", 0, "comment-resolved"), "a freshly-added comment should not start resolved")

	// --- Typing inside the commented range grows its own anchor. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight) // inside "The"
	}
	typeTextCDP(t, ed, "XX")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing XX: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, strings.HasPrefix(field(state, "text"), "TheXX quick"), "expected the typed text inside the commented range, got %q", field(state, "text"))

	// --- The context menu's own comment items appear when the click
	// lands on commented text. ---
	state = docStateCDP(t, ed)
	cx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	cy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickCommentMenu(b.X+cx+2, b.Y+cy-5)
	items := allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	hasResolve, hasDelete := false, false
	for _, i := range items {
		if strings.Contains(i, "Resolve Comment") {
			hasResolve = true
		}
		if strings.Contains(i, "Delete Comment") {
			hasDelete = true
		}
	}
	checkCDP(t, hasResolve, `expected "Resolve Comment" on a right-click over commented text, got %v`, items)
	checkCDP(t, hasDelete, `expected "Delete Comment" on a right-click over commented text, got %v`, items)

	clickCanvasMenuItem("Resolve Comment")
	openCommentsPanel()
	checkCDP(t, cardHasClassIdxCDP(t, ed, ".comment-item", 0, "comment-resolved"), "Resolve Comment should mark the comment resolved")
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-actions button", 0) == "Reopen", `a resolved comment's own button should now read "Reopen"`)

	// --- Reopen via the panel's own button. ---
	clickButtonWithTextCDP(t, ed, ".comment-item", 0, "Reopen")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Reopen: %v", err)
	}
	checkCDP(t, !cardHasClassIdxCDP(t, ed, ".comment-item", 0, "comment-resolved"), "Reopen should clear the resolved state")

	// --- Edit via the panel's own button: prefilled with the current
	// text, and a real edit updates it. ---
	ed.setNextDialog(true, "Edited via panel")
	clickButtonWithTextCDP(t, ed, ".comment-item", 0, "Edit")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Edit: %v", err)
	}
	checkCDP(t, ed.lastDialogDefaultValue() == "Is this phrase necessary?", "expected the Edit prompt prefilled with the current text, got %q", ed.lastDialogDefaultValue())
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-text", 0) == "Edited via panel", "Edit should update the comment's own text")

	// --- Cancelling the Edit prompt leaves the text unchanged. ---
	ed.setNextDialog(false, "")
	clickButtonWithTextCDP(t, ed, ".comment-item", 0, "Edit")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after cancelling Edit: %v", err)
	}
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-text", 0) == "Edited via panel", "Cancel should not change the comment's own text")

	// --- Edit via the canvas context menu, on the same commented text. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}
	refocusCDP(t, ed)
	state = docStateCDP(t, ed)
	ecx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	ecy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickCommentMenu(b.X+ecx+2, b.Y+ecy-5)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	found := false
	for _, i := range items {
		if strings.Contains(i, "Edit Comment") {
			found = true
		}
	}
	checkCDP(t, found, `expected "Edit Comment" on a right-click over commented text, got %v`, items)
	ed.setNextDialog(true, "Edited via context menu")
	clickCanvasMenuItem("Edit Comment")
	openCommentsPanel()
	checkCDP(t, nthTextContentCDP(t, ed, ".comment-text", 0) == "Edited via context menu", "Edit Comment from the context menu should update the comment's own text")

	// --- Clicking a comment's own text in the panel jumps the cursor
	// to its anchor and closes the panel. ---
	nthClickCDP(t, ed, ".comment-text", 0)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after clicking the comment text: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comments-panel", "hidden"), "clicking a comment jumped and closed the panel")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "0", "expected the cursor to jump to the comment's own anchor start (0), got cursor=%s", field(state, "cursor"))

	// --- Delete Comment removes it from the panel and clears its
	// highlight. ---
	rightClickCommentMenu(b.X+cx+2, b.Y+cy-5)
	clickCanvasMenuItem("Delete Comment")
	openCommentsPanel()
	checkCDP(t, countCDP(t, ed, ".comment-item") == 0, "Delete Comment should remove it from the panel")
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#comments-list"), "No comments yet"), "the panel should show its own empty state once the last comment is gone")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}

	// --- View mode hides both the Add Comment toolbar button's own
	// effect and the context menu's comment items entirely. ---
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 3; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	insertComment("view mode check")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("entering View mode: %v", err)
	}
	state = docStateCDP(t, ed)
	vx, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	vy, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	rightClickCommentMenu(b.X+vx-10, b.Y+vy-5)
	items = allTextContentsCDP(t, ed, ".canvas-contextmenu button")
	hasAdd, hasMutating := false, false
	for _, i := range items {
		if strings.Contains(i, "Add Comment") {
			hasAdd = true
		}
		if strings.Contains(i, "Edit Comment") || strings.Contains(i, "Resolve Comment") || strings.Contains(i, "Delete Comment") {
			hasMutating = true
		}
	}
	checkCDP(t, !hasAdd, "View mode should hide Add Comment entirely")
	checkCDP(t, !hasMutating, "View mode should hide Edit/Resolve/Delete Comment entirely")
	if err := chromedp.Run(ed.ctx, chromedp.MouseClickXY(5, 5)); err != nil {
		t.Fatalf("closing the context menu via the backdrop: %v", err)
	}
	waitForConditionCDP(t, ed, `document.querySelector('.canvas-contextmenu') === null`, 5*time.Second)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("leaving View mode: %v", err)
	}

	// --- Clean up the "view mode check" comment before starting a
	// fresh section. ---
	deleteAllComments()

	// --- Task #138: an @mention in a comment's own text renders as a
	// highlighted span, not just plain text. ---
	refocusCDP(t, ed)
	pressKey(t, ed, "a", input.ModifierCtrl)
	pressKey(t, ed, kb.Backspace)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hello"
	}
	insertComment("cc @alice@example.com please take a look")
	openCommentsPanel()
	mentionText := nthTextContentCDP(t, ed, ".comment-mention", 0)
	checkCDP(t, mentionText == "@alice@example.com", "expected the mention highlighted as its own span, got %q", mentionText)
	fullCommentText := nthTextContentCDP(t, ed, ".comment-text", 0)
	checkCDP(t, fullCommentText == "cc @alice@example.com please take a look", "expected the mention span to still read as part of the comment's own full text, got %q", fullCommentText)

	// --- Task #137: filter tabs. ---
	checkCDP(t, hasClassCDP(t, ed, "comments-filter-all", "active"), "expected All to start as the active filter tab")
	checkCDP(t, countCDP(t, ed, ".comment-item") == 1, "expected the one comment under the default All filter")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-resolved", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the Resolved filter: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comments-filter-resolved", "active"), "expected Resolved to become the active tab")
	checkCDP(t, !hasClassCDP(t, ed, "comments-filter-all", "active"), "expected All to lose active once Resolved is picked")
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#comments-list"), "No comments match this filter"), "expected the still-open comment hidden under Resolved")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-open", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the Open filter: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".comment-item") == 1, "expected the still-open comment to show under Open")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-tome", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the To Me filter: %v", err)
	}
	checkCDP(t, strings.Contains(textContentCDP(t, ed, "#comments-list"), "No comments match this filter"), "expected To Me to match nothing with nobody signed in")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-all", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the All filter: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".comment-item") == 1, "expected All to show the comment again")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}

	// --- Rich comment text: @me/@here, #<N> cross-reference,
	// **bold**/_italic_/~~strikethrough~~, and a Markdown/auto-linked
	// URL each render as their own distinctly classed span/link. ---
	deleteAllComments()

	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "first target")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "first"
	}
	insertComment("the original point")

	pressKey(t, ed, kb.End)
	typeTextCDP(t, ed, " second target")
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End)
	for i := 0; i < 6; i++ {
		pressKey(t, ed, kb.ArrowLeft, input.ModifierShift) // "target"
	}
	insertComment("cc @me and @here, see #1: **bold** _italic_ ~~struck~~ [the spec](https://example.com/spec) and https://example.com/bare.")

	openCommentsPanel()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-all", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the All filter: %v", err)
	}

	secondIdx := itemIndexWithText("struck")
	checkCDP(t, scopedText(secondIdx, ".comment-mention-me", 0) == "@me", "expected @me highlighted as its own mention span")
	checkCDP(t, scopedText(secondIdx, ".comment-mention-here", 0) == "@here", "expected @here highlighted as its own mention span")
	checkCDP(t, scopedText(secondIdx, ".comment-bold", 0) == "bold", "expected **bold** rendered as its own bold span with markers stripped")
	checkCDP(t, scopedText(secondIdx, ".comment-italic", 0) == "italic", "expected _italic_ rendered as its own italic span with markers stripped")
	checkCDP(t, scopedText(secondIdx, ".comment-strike", 0) == "struck", "expected ~~struck~~ rendered as its own strikethrough span with markers stripped")
	linkCount := scopedCount(secondIdx, ".comment-link")
	checkCDP(t, linkCount == 2, "expected two .comment-link spans (Markdown link + bare URL), got %d", linkCount)
	checkCDP(t, scopedText(secondIdx, ".comment-link", 0) == "the spec", "expected the Markdown link's own label text, not its URL")
	checkCDP(t, scopedText(secondIdx, ".comment-link", 1) == "https://example.com/bare", "expected the bare URL auto-linked with its own trailing period trimmed off")
	refText := scopedText(secondIdx, ".comment-ref", 0)
	checkCDP(t, refText == "#1", "expected #1 rendered as its own ref span, got %q", refText)

	// --- Clicking a #ref reveals the referenced comment without also
	// firing the surrounding text's own "jump to my own anchor" click. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-resolved", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the Resolved filter: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-all", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the All filter: %v", err)
	}
	state = docStateCDP(t, ed)
	selBeforeRefClick := field(state, "sel")
	secondIdx = itemIndexWithText("struck")
	clickScopedChild(secondIdx, ".comment-ref", 0)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after clicking the #ref: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comments-filter-all", "active"), "expected the #ref click to switch to (or keep) the All filter tab")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "sel") == selBeforeRefClick, "expected the #ref click to leave the document selection untouched, was %s now %s", selBeforeRefClick, field(state, "sel"))

	// --- Clicking a link span opens its own href, the same
	// window.open("_blank", "noopener") pattern the canvas's own Open
	// Link context-menu action already uses (window.open stubbed
	// rather than letting headless Chromium spawn a real popup tab). ---
	stubJS := `window.__openedURL = null; window.open = (url) => { window.__openedURL = String(url); return null; };`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stubJS, nil)); err != nil {
		t.Fatalf("stubbing window.open: %v", err)
	}
	secondIdx = itemIndexWithText("struck")
	clickScopedChild(secondIdx, ".comment-link", 0)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after clicking the Markdown link: %v", err)
	}
	var openedURL string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__openedURL || ''`, &openedURL)); err != nil {
		t.Fatalf("reading window.__openedURL: %v", err)
	}
	checkCDP(t, openedURL == "https://example.com/spec", "expected clicking the Markdown link span to open its own href, got %s", openedURL)

	secondIdx = itemIndexWithText("struck")
	clickScopedChild(secondIdx, ".comment-link", 1)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after clicking the bare-URL link: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__openedURL || ''`, &openedURL)); err != nil {
		t.Fatalf("reading window.__openedURL: %v", err)
	}
	checkCDP(t, openedURL == "https://example.com/bare", "expected clicking the bare-URL link span to open its own (trimmed) href, got %s", openedURL)

	// Clean up before the hover-tooltip section below.
	deleteAllComments()

	// --- Hover tooltip + click-to-reveal (task #139). Fresh document,
	// fresh comment: "hover me" (indices 0-8) gets commented. ---
	b = canvasBoxCDP(t, ed) // canvas position can drift after this many panel open/closes
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hover me please")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 8; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // "hover me"
	}
	insertComment("a hover-tooltip comment")

	// Hovering the commented text shows its own preview tooltip -- x+130,
	// not x+100: CommentAt uses the same "immediately before pos"
	// convention LinkAt does, so hovering right at the document's very
	// start (idx=0) reports no comment even though "hover me" begins
	// there -- x+130 lands safely inside the commented range instead
	// of right on its own leading edge.
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+130, b.Y+100)); err != nil {
		t.Fatalf("hovering the commented text: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#comment-preview:not(.hidden)`)); err != nil {
		t.Fatalf("waiting for the hover preview: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#comment-preview") == "a hover-tooltip comment",
		"the hover tooltip should show the commented range's own text")
	if err := chromedp.Run(ed.ctx, chromedp.MouseEvent(input.MouseMoved, b.X+400, b.Y+100)); err != nil {
		t.Fatalf("moving off the commented text: %v", err)
	}
	waitForConditionCDP(t, ed, `document.getElementById('comment-preview').classList.contains('hidden')`, 5*time.Second)

	// Clicking the commented text reveals it in the sidebar --
	// switching to the All filter first even under a mismatched tab.
	openCommentsPanel()
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-filter-resolved", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking the Resolved filter: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comments-filter-resolved", "active"), "Resolved should be active ahead of the click-to-reveal check")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}
	refocusCDP(t, ed)
	checkCDP(t, hasClassCDP(t, ed, "comments-panel", "hidden"), "the comments panel should start closed for this click-to-reveal check")
	b = canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+130, b.Y+100) // inside "hover me" again
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#comments-panel:not(.hidden)`)); err != nil {
		t.Fatalf("waiting for the comments panel to open via reveal: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "comments-filter-all", "active"), "revealing a comment should switch to the All filter so it's actually visible")
	revealedIdx := itemIndexWithText("a hover-tooltip comment")
	checkCDP(t, revealedIdx >= 0, "the revealed comment should be in the (now All-filtered) list")

	var commentItemID string
	idJS := fmt.Sprintf(`document.querySelectorAll('.comment-item')[%d]?.id || ''`, revealedIdx)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(idJS, &commentItemID)); err != nil {
		t.Fatalf("reading the revealed comment's own id: %v", err)
	}
	checkCDP(t, strings.HasPrefix(commentItemID, "comment-item-"), "each rendered comment item should carry a comment-item-<id> id, got: %s", commentItemID)

	var inViewport bool
	viewportJS := fmt.Sprintf(`(() => { const el = document.querySelectorAll('.comment-item')[%d]; const r = el.getBoundingClientRect(); return r.top >= 0 && r.top < window.innerHeight; })()`, revealedIdx)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(viewportJS, &inViewport)); err != nil {
		t.Fatalf("checking the revealed comment's own viewport position: %v", err)
	}
	checkCDP(t, inViewport, "ScrollIntoView should have brought the revealed comment into the viewport")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#comments-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the comments panel: %v", err)
	}

	reportCDP(t, ed)
}

// cardHasClassIdxCDP reports whether the nth element sel matches
// carries CSS class cls -- like hasClassCDP, but indexed rather than
// keyed by id, for repeated elements (.comment-item, ...) that share
// no id of their own.
func cardHasClassIdxCDP(t *testing.T, ed *cdpEditor, sel string, n int, cls string) bool {
	t.Helper()
	var has bool
	js := fmt.Sprintf(`(() => { const el = document.querySelectorAll(%q)[%d]; return !!el && el.classList.contains(%q); })()`, sel, n, cls)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &has)); err != nil {
		t.Fatalf("cardHasClassIdxCDP(%q, %d, %q): %v", sel, n, cls, err)
	}
	return has
}
