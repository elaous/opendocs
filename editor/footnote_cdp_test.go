//go:build cdp

package editor

// footnote_cdp_test.go covers the Insert Footnote dialog
// (footnotepanel.gox/footnote.go) -- previously untested end-to-end in
// either this suite or the Playwright one. Modeled on the shared
// "dialog with a required text field" shape comments_cdp_test.go's own
// Add Comment coverage already establishes.
import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/elaous/opendocs/editor/model"
)

// footnoteMarkRune is model.FootnoteMark (U+E000) as a string, for
// strings.Contains/Count/HasPrefix below -- see model/footnote.go's
// own doc comment for why this exact code point (the first in the
// Unicode Private Use Area) was chosen.
var footnoteMarkRune = string(model.FootnoteMark)

// TestFootnoteEndToEndCDP: the toolbar button opens the dialog, a
// blank submit is a no-op (the panel stays open), a real submit
// inserts a FootnoteMark character at the cursor and closes the panel,
// and Cancel closes it without inserting anything.
func TestFootnoteEndToEndCDP(t *testing.T) {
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
	typeTextCDP(t, ed, "hello world")

	openPanel := func() {
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-insert-footnote", chromedp.ByID)); err != nil {
			t.Fatalf("clicking Insert Footnote: %v", err)
		}
		if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(`#footnote-panel:not(.hidden)`)); err != nil {
			t.Fatalf("waiting for the footnote panel: %v", err)
		}
	}

	// --- The toolbar button opens the dialog, with an empty text field. ---
	openPanel()
	fieldVal := inputValueCDP(t, ed, "#footnote-text")
	checkCDP(t, fieldVal == "", "expected the footnote text field to start empty, got %q", fieldVal)

	// --- Submitting with a blank field is a no-op: the panel stays open. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#footnote-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert with a blank field: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "footnote-panel", "hidden"), "a blank submit should leave the footnote panel open")
	stateBeforeInsert := docStateCDP(t, ed)
	checkCDP(t, !strings.Contains(field(stateBeforeInsert, "text"), footnoteMarkRune), "a blank submit should not have inserted a footnote mark")

	// --- Cancel closes the dialog without inserting anything, even
	// with real text typed in. ---
	setInputValueCDP(t, ed, "#footnote-text", "a footnote nobody wanted")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#footnote-cancel", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Cancel: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "footnote-panel", "hidden"), "Cancel should close the footnote panel")
	stateAfterCancel := docStateCDP(t, ed)
	checkCDP(t, !strings.Contains(field(stateAfterCancel, "text"), footnoteMarkRune), "Cancel should not have inserted a footnote mark")

	// --- Position the cursor mid-document (after "hello"), then a real
	// submit inserts one FootnoteMark character right there and closes
	// the panel. ---
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight) // "hello"
	}
	stateBeforeInsert = docStateCDP(t, ed)
	cursorBefore, err := strconv.Atoi(field(stateBeforeInsert, "cursor"))
	if err != nil {
		t.Fatalf("parsing cursor before insert: %v", err)
	}

	openPanel()
	setInputValueCDP(t, ed, "#footnote-text", "the footnote text itself")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#footnote-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert with real text: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "footnote-panel", "hidden"), "a real submit should close the footnote panel")

	stateAfterInsert := docStateCDP(t, ed)
	text := field(stateAfterInsert, "text")
	checkCDP(t, strings.Count(text, footnoteMarkRune) == 1, "expected exactly one footnote mark inserted, got text=%q", text)
	checkCDP(t, strings.HasPrefix(text, "hello"+footnoteMarkRune+" world"), `expected the mark inserted right after "hello", got %q`, text)
	cursorAfter, err := strconv.Atoi(field(stateAfterInsert, "cursor"))
	if err != nil {
		t.Fatalf("parsing cursor after insert: %v", err)
	}
	checkCDP(t, cursorAfter == cursorBefore+1, "expected the cursor to land right after the inserted mark, got %d -> %d", cursorBefore, cursorAfter)

	// --- A second footnote inserts a second, distinct mark rather than
	// replacing the first. ---
	pressKey(t, ed, kb.End)
	openPanel()
	setInputValueCDP(t, ed, "#footnote-text", "a second footnote")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#footnote-insert", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Insert for the second footnote: %v", err)
	}
	stateAfterSecond := docStateCDP(t, ed)
	checkCDP(t, strings.Count(field(stateAfterSecond, "text"), footnoteMarkRune) == 2, "expected two footnote marks after a second insert, got text=%q", field(stateAfterSecond, "text"))

	reportCDP(t, ed)
}
