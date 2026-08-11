//go:build cdp

package editor

// layout_cdp_test.go is the chromedp port of e2e/verify_layout.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// drawPNGCDP renders a w x h PNG via an in-page <canvas>, drawJS given
// the local variables c (the canvas element) and g (its 2d context) to
// paint with -- the chromedp counterpart of verify_layout.ts's own
// inline page.evaluate(() => canvas.toDataURL(...)) calls. Returns the
// raw decoded bytes, ready for os.WriteFile + chromedp.SetUploadFiles
// the same way canvascontextmenu_cdp_test.go's own tinyPNGCDP (a
// solid-fill-only special case of this) already does.
func drawPNGCDP(t *testing.T, ed *cdpEditor, w, h int, mimeType, drawJS string) []byte {
	t.Helper()
	var b64 string
	js := fmt.Sprintf(`(() => {
		const c = document.createElement('canvas');
		c.width = %d; c.height = %d;
		const g = c.getContext('2d');
		%s
		return c.toDataURL(%q).split(',')[1];
	})()`, w, h, drawJS, mimeType)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &b64)); err != nil {
		t.Fatalf("drawPNGCDP: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("drawPNGCDP: decoding: %v", err)
	}
	return raw
}

// insertImageFileCDP writes raw (already-encoded image bytes) to a
// temp file named name and sets it on #image-file-input, the chromedp
// counterpart of Playwright's page.setInputFiles with an in-memory
// buffer -- chromedp.SetUploadFiles only takes real file paths.
func insertImageFileCDP(t *testing.T, ed *cdpEditor, name string, raw []byte) {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatalf("insertImageFileCDP: writing %s: %v", name, err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#image-file-input", []string{p}, chromedp.ByID)); err != nil {
		t.Fatalf("insertImageFileCDP: setting %s on #image-file-input: %v", name, err)
	}
}

// waitForImageBlockCDP blocks until #doc-state's own "blocks=" field
// lists at least one "image" token -- checking the whole #doc-state
// string for the raw substring "image" would false-positive
// immediately on its own always-present imageFloat=/imageWrap= fields,
// before the async decode+insert actually lands an image *block* (the
// same false-positive verify_layout.ts's own doc comments call out
// repeatedly), so this parses the blocks= field's own comma-separated
// token list instead, the same way field(state, "blocks") would, but
// polling rather than a single read.
func waitForImageBlockCDP(t *testing.T, ed *cdpEditor) {
	t.Helper()
	const js = `(() => { const m = (document.getElementById('doc-state').textContent || '').match(/ blocks=([^ ]+)/); return !!m && m[1].split(',').includes('image'); })()`
	waitForConditionCDP(t, ed, js, 5*time.Second)
}

// TestLayoutEndToEndCDP mirrors verify_layout.ts: image insertion
// (toolbar file picker/paste/drag-drop, float placement, contour
// wrap, task #159's tall-first-row-image baseline fix, the opt-in
// strip-image-metadata path), Shift+Enter soft line breaks,
// pagination, multi-column flow (per-block Columns/Column Spacing/
// asymmetric Column Widths markers, column-aware hit-testing, Column
// Break), page-size switching (Letter/A4/Custom via chained
// window.prompt() calls), zoom (fixed factors and Fit Width/Height),
// Design mode (frame drag/resize/Explode), Pageless view, View
// Margins, the Keyboard Shortcuts reference panel, the Document
// Outline, and the Command History panel.
func TestLayoutEndToEndCDP(t *testing.T) {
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

	near := func(actual string, expected float64, tol float64) bool {
		v, err := strconv.ParseFloat(actual, 64)
		if err != nil {
			return false
		}
		return math.Abs(v-expected) <= tol
	}

	// dragFrameGesture drags from (startX, startY) to (endX, endY),
	// canvas-local coordinates -- the chromedp counterpart of
	// verify_layout.ts's own dragFrameGesture (hover, then press/move/
	// release; chromedp has no "steps" option of Playwright's own
	// mouse.move to interpolate through, but applyHandleDelta only ever
	// reads the drag's final position, the same reason
	// dragSelectCDP -- toolbarstate_cdp_test.go's own single-hop drag --
	// already gets away with a single MouseMoved). Re-reads the canvas's
	// own box each call, the same reason the original does: an
	// intervening toolbar click can have scrolled the page.
	dragFrameGesture := func(startX, startY, endX, endY float64) {
		box := canvasBoxCDP(t, ed)
		if err := chromedp.Run(ed.ctx,
			chromedp.MouseEvent(input.MouseMoved, box.X+startX, box.Y+startY),
			chromedp.MouseEvent(input.MousePressed, box.X+startX, box.Y+startY, chromedp.Button("left")),
			chromedp.MouseEvent(input.MouseMoved, box.X+endX, box.Y+endY),
			chromedp.MouseEvent(input.MouseReleased, box.X+endX, box.Y+endY, chromedp.Button("left")),
		); err != nil {
			t.Fatalf("dragFrameGesture(%v,%v -> %v,%v): %v", startX, startY, endX, endY, err)
		}
	}

	// --- Images: the toolbar Image button inserts the chosen file as a
	// block of its own. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "above")
	circlePNG := drawPNGCDP(t, ed, 300, 200, "image/png", `g.fillStyle = 'rgb(200, 30, 60)'; g.beginPath(); g.arc(150, 100, 90, 0, 7); g.fill();`)
	insertImageFileCDP(t, ed, "circle.png", circlePNG)
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph,image,paragraph", "inserting an image split the line around an image block, got blocks=%s", field(state, "blocks"))

	// --- Clicking the image itself selects it and enables the Float/
	// Wrap toolbar pickers. ---
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-float"), "Float should start disabled -- the cursor is on the paragraph after the image, not the image itself")
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-wrap"), "Wrap should start disabled for the same reason")
	pressKey(t, ed, kb.ArrowLeft)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "6", `ArrowLeft from the trailing paragraph should land on the image's own line, got cursor=%s`, field(state, "cursor"))
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-float"), "moving onto the image with the keyboard should enable the Float picker too, not just a click")
	imgX, _ := strconv.ParseFloat(field(state, "cursorX"), 64)
	imgY, _ := strconv.ParseFloat(field(state, "cursorY"), 64)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10) // back onto "above", off the image
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-float"), "moving off the image should disable Float again")
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-wrap"), "moving off the image should disable Wrap again")
	clickCanvasCDP(t, ed, b.X+imgX+10, b.Y+imgY) // click squarely within the image's own row
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "6", `clicking within the image's own row should place the cursor on it, got cursor=%s`, field(state, "cursor"))
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-float"), "clicking the image should enable the Float picker")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-wrap"), "clicking the image should enable the Wrap picker")
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-float") == "none", `Float should reflect the clicked image's own current value, got %s`, inputValueCDP(t, ed, "#toolbar-float"))
	checkCDP(t, inputValueCDP(t, ed, "#toolbar-wrap") == "box", `Wrap should reflect the clicked image's own current value, got %s`, inputValueCDP(t, ed, "#toolbar-wrap"))

	// The image row is 200px tall, so the paragraph after it sits at
	// baseline 96 + 200 + 22 = 318.
	clickCanvasCDP(t, ed, b.X+100, b.Y+318)
	typeTextCDP(t, ed, "below")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "above\n\nbelow", "typing after clicking under the image landed on the trailing paragraph, got: %q", field(state, "text"))
	checkCDP(t, field(state, "blocks") == "paragraph,image,paragraph", "the image block survived the typing, got blocks=%s", field(state, "blocks"))

	// --- Task #159: a tall image landing as the very first row of a
	// fresh frame used to compute its own baseline as the frame's bare
	// top edge; model.FrameTopBaseline fixes this. Proven by reading
	// cursorY straight off #doc-state. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	tallPNG := drawPNGCDP(t, ed, 300, 500, "image/png", `g.fillStyle = 'rgb(30, 120, 200)'; g.fillRect(0, 0, 300, 500);`)
	insertImageFileCDP(t, ed, "tall.png", tallPNG)
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "image,paragraph", "inserting into an empty document should convert its own paragraph in place, got blocks=%s", field(state, "blocks"))
	const marginTop, imageRowHeight = 96, 500
	wantCursorY := marginTop + imageRowHeight
	checkCDP(t, field(state, "cursorY") == strconv.Itoa(wantCursorY),
		"the paragraph after a %dpx-tall first-row image should land at marginTop+imageRowHeight = %d, got cursorY=%s (a much smaller value close to marginTop+LineHeight means task #159's bug is back)",
		imageRowHeight, wantCursorY, field(state, "cursorY"))

	// --- Images: paste (Ctrl/Cmd+V with an image on the clipboard) and
	// drag-drop onto the canvas both insert through insertImageFile,
	// exercised via a synthetic ClipboardEvent/DragEvent carrying a
	// real File (chromedp, like Playwright, has no native paste/drop
	// API of its own). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "pasted")
	smallPNG := drawPNGCDP(t, ed, 40, 30, "image/png", `g.fillStyle = 'rgb(30, 120, 200)'; g.fillRect(0, 0, 40, 30);`)
	smallPNGB64 := base64.StdEncoding.EncodeToString(smallPNG)

	var pasteDefaultPrevented bool
	pasteJS := fmt.Sprintf(`(() => {
		const bytes = Uint8Array.from(atob(%q), c => c.charCodeAt(0));
		const file = new File([bytes], 'pasted.png', {type: 'image/png'});
		const dt = new DataTransfer();
		dt.items.add(file);
		const hidden = document.getElementById('editor-hidden-input');
		const evt = new ClipboardEvent('paste', {clipboardData: dt, bubbles: true, cancelable: true});
		hidden.dispatchEvent(evt);
		return evt.defaultPrevented;
	})()`, smallPNGB64)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(pasteJS, &pasteDefaultPrevented)); err != nil {
		t.Fatalf("dispatching a synthetic image paste event: %v", err)
	}
	checkCDP(t, pasteDefaultPrevented, "pasting an image clipboard item calls preventDefault so the browser does not also insert it as text")
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph,image,paragraph", "pasting an image split the line around an image block, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "pasted\n\n", "the pasted image did not also insert its own bytes/filename as text, got: %q", field(state, "text"))

	// A text-only paste (no image item on the clipboard) is untouched.
	var textPasteDefaultPrevented bool
	const textPasteJS = `(() => {
		const dt = new DataTransfer();
		dt.setData('text/plain', 'irrelevant');
		const hidden = document.getElementById('editor-hidden-input');
		const evt = new ClipboardEvent('paste', {clipboardData: dt, bubbles: true, cancelable: true});
		hidden.dispatchEvent(evt);
		return evt.defaultPrevented;
	})()`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(textPasteJS, &textPasteDefaultPrevented)); err != nil {
		t.Fatalf("dispatching a synthetic text-only paste event: %v", err)
	}
	checkCDP(t, !textPasteDefaultPrevented, "a text-only paste is left alone (not preventDefault-ed) so the browser's own paste-into-input still happens")

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "dropped")
	var dropDefaultPrevented bool
	dropJS := fmt.Sprintf(`(() => {
		const bytes = Uint8Array.from(atob(%q), c => c.charCodeAt(0));
		const file = new File([bytes], 'dropped.png', {type: 'image/png'});
		const dt = new DataTransfer();
		dt.items.add(file);
		const canvasEl = document.getElementById('editor-canvas');
		const opts = {clientX: %f, clientY: %f, bubbles: true, cancelable: true, dataTransfer: dt};
		canvasEl.dispatchEvent(new DragEvent('dragover', opts));
		const dropEvt = new DragEvent('drop', opts);
		canvasEl.dispatchEvent(dropEvt);
		return dropEvt.defaultPrevented;
	})()`, smallPNGB64, b.X+100, b.Y+20)
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(dropJS, &dropDefaultPrevented)); err != nil {
		t.Fatalf("dispatching a synthetic image drop event: %v", err)
	}
	checkCDP(t, dropDefaultPrevented, "dropping an image file calls preventDefault on the drop event")
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, containsToken(field(state, "blocks"), "image"), "dropping an image inserted an image block, got blocks=%s", field(state, "blocks"))
	checkCDP(t, strings.Contains(field(state, "text"), "dropped"), "the dropped image did not clobber the existing text, got: %q", field(state, "text"))

	// --- Images: float + wrap. Center-floating the image takes it out
	// of the linear row flow and the surrounding text wraps BOTH sides
	// of its bounding box. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	for i := 1; i <= 20; i++ {
		if i > 1 {
			pressKey(t, ed, kb.Enter)
		}
		typeTextCDP(t, ed, fmt.Sprintf("Line %d: the quick brown fox jumps over the lazy dog again and again.", i))
	}
	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+10, b.Y+140) // start of "Line 3"'s row
	insertImageFileCDP(t, ed, "circle.png", circlePNG)
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, containsToken(field(state, "blocks"), "image"), "inserted the image mid-document, got blocks=%s", field(state, "blocks"))

	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+200, b.Y+330)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageFloat") == "none", "the freshly inserted image starts in flow, got imageFloat=%s", field(state, "imageFloat"))
	selectOptionCDP(t, ed, "#toolbar-float", "center")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageFloat") == "center", "the Float picker set center on the image, got imageFloat=%s", field(state, "imageFloat"))

	// With the float in place, the image's old Y band belongs to
	// wrapped text.
	clickCanvasCDP(t, ed, b.X+600, b.Y+200)
	state = docStateCDP(t, ed)
	wrappedCursor, _ := strconv.Atoi(field(state, "cursor"))
	checkCDP(t, wrappedCursor > 150, "clicking beside the centered float landed in wrapped text (cursor=%d > 150), not on the image line", wrappedCursor)
	checkCDP(t, field(state, "imageFloat") == "none", "the wrapped text's own line reports no float, got imageFloat=%s", field(state, "imageFloat"))

	// --- Images: contour wrap. ---
	clickCanvasCDP(t, ed, b.X+300, b.Y+184)
	state = docStateCDP(t, ed)
	boxCursorX, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, boxCursorX < 265, "box wrap keeps text out of the whole bounding box: the click snapped left of it, got cursorX=%d", boxCursorX)

	clickCanvasCDP(t, ed, b.X+260, b.Y+162) // the float's own anchor point
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageFloat") == "center" && field(state, "imageWrap") == "box",
		"selected the floating image (imageFloat=%s imageWrap=%s)", field(state, "imageFloat"), field(state, "imageWrap"))
	selectOptionCDP(t, ed, "#toolbar-wrap", "contour")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "imageWrap") == "contour", "the Wrap picker switched the image to contour wrap, got imageWrap=%s", field(state, "imageWrap"))

	clickCanvasCDP(t, ed, b.X+300, b.Y+184)
	state = docStateCDP(t, ed)
	contourCursorX, _ := strconv.Atoi(field(state, "cursorX"))
	checkCDP(t, contourCursorX > 280, "contour wrap lets text into the transparent corner beside the circle, got cursorX=%d", contourCursorX)

	// --- Strip image metadata (task #130). ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	setCheckboxCDP(t, ed, "#settings-strip-image-metadata", true)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	jpegBytes := drawPNGCDP(t, ed, 150, 100, "image/jpeg", `g.fillStyle = 'rgb(30, 120, 200)'; g.fillRect(0, 0, 150, 100);`)
	insertImageFileCDP(t, ed, "strip-test.jpg", jpegBytes)
	waitForImageBlockCDP(t, ed)
	state = docStateCDP(t, ed)
	checkCDP(t, containsToken(field(state, "blocks"), "image"), "a JPEG inserted via the strip-metadata path should still land as a real image block, got blocks=%s", field(state, "blocks"))

	// Reset for cleanliness.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	setCheckboxCDP(t, ed, "#settings-strip-image-metadata", false)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings (reset): %v", err)
	}

	// --- Shift+Enter: a soft line break wraps visually without
	// starting a new block. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "first")
	pressKey(t, ed, kb.Enter, input.ModifierShift)
	typeTextCDP(t, ed, "second")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph", "Shift+Enter stayed within a single block, got blocks=%s", field(state, "blocks"))
	checkCDP(t, field(state, "text") == "first second", `Shift+Enter inserted a soft break (U+2028) between "first" and "second", got text=%q`, field(state, "text"))

	// --- Pagination: a short document is one page; typing enough to
	// overflow the first page's content area flows onto a second. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "short document")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "1", "a short document fits on a single page, got pages=%s", field(state, "pages"))

	for i := 0; i < 45 && field(state, "pages") == "1"; i++ {
		pressKey(t, ed, kb.Enter)
		typeTextCDP(t, ed, "x")
		state = docStateCDP(t, ed)
	}
	checkCDP(t, field(state, "pages") == "2", "typing enough content overflowed onto a second page, got pages=%s", field(state, "pages"))
	checkCDP(t, strings.HasSuffix(field(state, "text"), "x"), "text survived the page overflow intact")

	// --- Columns: ColumnCount is a per-block marker. ---
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-2", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns:2: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "2", "toolbar Columns:2 button set columns=2 at the cursor, got columns=%s", field(state, "columns"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	for i := 0; i < 45; i++ {
		pressKey(t, ed, kb.Enter)
		typeTextCDP(t, ed, "x")
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "1", "45 short lines that overflowed a single column now fit on page 1 split across 2 columns, got pages=%s", field(state, "pages"))

	// --- Columns: a click resolves to the column it visually falls
	// within. ---
	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+10, b.Y+20) // near the top of column 0
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "0", "clicking near the top-left of the page landed in column 0, got cursorCol=%s", field(state, "cursorCol"))

	clickCanvasCDP(t, ed, b.X+400, b.Y+20) // past the column-0/1 boundary
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "1", "clicking past the column boundary landed in column 1, got cursorCol=%s", field(state, "cursorCol"))

	// --- Task #136: Column Spacing. ---
	checkCDP(t, field(state, "columnGap") == "24", "a document that has never touched the Column Spacing picker reports the 24px default, got columnGap=%s", field(state, "columnGap"))
	selectOptionCDP(t, ed, "#toolbar-columngap", "48")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columnGap") == "48", "the Column Spacing picker set columnGap=48 at the cursor, got columnGap=%s", field(state, "columnGap"))

	// --- Task #136: asymmetric "2+1"/"1+2" column widths. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-2-1", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns 2+1: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "2", `the "2+1" button set columns=2, got columns=%s`, field(state, "columns"))
	checkCDP(t, field(state, "columnWidths") == "2,1", `the "2+1" button set columnWidths=2,1, got columnWidths=%s`, field(state, "columnWidths"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-1-2", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns 1+2: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columnWidths") == "1,2", `the "1+2" button set columnWidths=1,2, got columnWidths=%s`, field(state, "columnWidths"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-3", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns:3: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "3", `toolbar Columns:3 applied on top of the "1+2" region, got columns=%s`, field(state, "columns"))
	checkCDP(t, field(state, "columnWidths") == "", "toolbar Columns:3 cleared the prior asymmetric override, got columnWidths=%s", field(state, "columnWidths"))

	// --- Columns: applying a column-count change to a selection bounds
	// it to just the selected blocks. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "one")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "two")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "three")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "blocks") == "paragraph,paragraph,paragraph", "set up three one-line paragraphs, got blocks=%s", field(state, "blocks"))

	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+10, b.Y+118) // "two"'s row
	pressKey(t, ed, kb.Home)
	pressKey(t, ed, kb.End, input.ModifierShift)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-3", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns:3 on the selection: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "3", `toolbar Columns:3 applied to the selected middle block ("two"), got columns=%s`, field(state, "columns"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+140) // "three"'s row, right after the bounded selection
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "1", "the block after the selection reverted to the prior value (1) instead of the change leaking past it, got columns=%s", field(state, "columns"))

	clickCanvasCDP(t, ed, b.X+10, b.Y+96) // "one"'s row, before the selection
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "1", "the block before the selection was never touched, got columns=%s", field(state, "columns"))

	// --- Columns: a region that starts partway down a page keeps its
	// later columns below the region's own top row. ---
	clearDocCDP(t, ed, b)
	for i := 1; i <= 24; i++ {
		if i > 1 {
			pressKey(t, ed, kb.Enter)
		}
		typeTextCDP(t, ed, fmt.Sprintf("Line %d: the quick brown fox jumps over the lazy dog again and again.", i))
	}
	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+10, b.Y+250) // "Line 8"'s row
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-2", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns:2 at Line 8: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "columns") == "2", `set up a 2-column region starting at "Line 8", got columns=%s`, field(state, "columns"))

	clickCanvasCDP(t, ed, b.X+620, b.Y+118)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "0", "clicking column 1's band above the region top resolved to the full-width intro (cursorCol=0), got cursorCol=%s", field(state, "cursorCol"))
	checkCDP(t, field(state, "columns") == "1", "the block that click landed in is one of the 1-column intro lines, got columns=%s", field(state, "columns"))

	clickCanvasCDP(t, ed, b.X+500, b.Y+250)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "1", "clicking column 1 below the region top landed in the region's second column, got cursorCol=%s", field(state, "cursorCol"))
	checkCDP(t, field(state, "columns") == "2", "that block is part of the 2-column region, got columns=%s", field(state, "columns"))

	// --- Columns: ArrowUp at the very top of the document clamps in
	// place. ---
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-columns-2", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Columns:2: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.Enter)
		typeTextCDP(t, ed, "x")
	}
	resetScrollCDP(t, ed, b)
	clickCanvasCDP(t, ed, b.X+10, b.Y+20)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "0", "clicking the very first character moved the cursor to the start, got cursor=%s", field(state, "cursor"))
	checkCDP(t, field(state, "cursorCol") == "0", "the very start of the document is in column 0, got cursorCol=%s", field(state, "cursorCol"))
	pressKey(t, ed, kb.ArrowUp)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "0", "ArrowUp at the very top of column 0 stayed in place rather than jumping to column 1, got cursor=%s", field(state, "cursor"))
	checkCDP(t, field(state, "cursorCol") == "0", "ArrowUp at the top clamped within column 0, got cursorCol=%s", field(state, "cursorCol"))

	// --- Task #136: Column Break (Ctrl/Cmd+Shift+Enter). ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+20)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "0", "set up back at the very start, in column 0, got cursorCol=%s", field(state, "cursorCol"))
	pressKey(t, ed, kb.Enter, input.ModifierCtrl, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursorCol") == "1", "Ctrl+Shift+Enter jumped the cursor from column 0 straight to column 1, got cursorCol=%s", field(state, "cursorCol"))
	checkCDP(t, field(state, "blocks") == "paragraph,paragraph,paragraph,paragraph,paragraph", "a column break stays within the same paragraph block (no new block), got blocks=%s", field(state, "blocks"))

	// A column break in a single-column region falls back to the next page.
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "single column")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "1", "starting content fits on page 1, got pages=%s", field(state, "pages"))
	pressKey(t, ed, kb.Enter, input.ModifierCtrl, input.ModifierShift)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "2", "a column break with no further column falls back to the next page, got pages=%s", field(state, "pages"))
	checkCDP(t, field(state, "cursorPage") == "1", "the cursor followed the break onto the new page (0-indexed), got cursorPage=%s", field(state, "cursorPage"))

	// --- Page size: the toolbar picker switches the document's page
	// dimensions (Letter/A4/Custom). ---
	clearDocCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageSize") == "letter", "a document starts on the default Letter page size, got pageSize=%s", field(state, "pageSize"))
	checkCDP(t, field(state, "frameW") == "624", "Letter default frame width is 816 - 96 - 96 = 624, got frameW=%s", field(state, "frameW"))

	selectOptionCDP(t, ed, "#toolbar-pagesize", "a4")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageSize") == "a4", "the Page Size picker switched to A4, got pageSize=%s", field(state, "pageSize"))
	checkCDP(t, field(state, "frameW") == "602", "A4's default frame width is 794 - 96 - 96 = 602, got frameW=%s", field(state, "frameW"))

	// Custom: window.prompt() fires twice in sequence (width, then
	// height) -- answered by message content via setDialogResponder,
	// not a fixed setNextDialog value, since the second prompt opens
	// synchronously the instant the first's own window.prompt() call
	// returns (no event-loop tick in between for a test to change the
	// canned answer).
	ed.setDialogResponder(func(message string) (bool, string) {
		if message == "Custom page height (inches)" {
			return true, "6"
		}
		return true, "4" // "Custom page width (inches)"
	})
	selectOptionCDP(t, ed, "#toolbar-pagesize", "custom")
	waitForConditionCDP(t, ed, `(document.getElementById('doc-state').textContent || '').includes('pageSize=custom')`, 5*time.Second)
	ed.setDialogResponder(nil)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageSize") == "custom", "the Page Size picker accepted a custom size, got pageSize=%s", field(state, "pageSize"))
	checkCDP(t, field(state, "frameW") == "192", "4in (384px) custom page minus 2x96px margins is 192, got frameW=%s", field(state, "frameW"))

	selectOptionCDP(t, ed, "#toolbar-pagesize", "letter")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageSize") == "letter", "the Page Size picker switched back to Letter, got pageSize=%s", field(state, "pageSize"))
	checkCDP(t, field(state, "frameW") == "624", "switching back to Letter restored the default frame width, got frameW=%s", field(state, "frameW"))

	// --- Zoom: 100% (default)/50% are fixed factors; Fit Width/Fit
	// Height recompute a factor of their own against available space. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "zoom test")
	pressKey(t, ed, kb.Home)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "zoom") == "1", "a document starts at 100%% zoom, got zoom=%s", field(state, "zoom"))
	const canvasBorderPx = 2.0
	cb := canvasBoxCDP(t, ed)
	checkCDP(t, math.Round(cb.W) == 816+canvasBorderPx, "at 100%% zoom the canvas is exactly page-width (816px) plus its border, got width=%v", math.Round(cb.W))

	clickCanvasCDP(t, ed, b.X+700, b.Y+50)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "9", `clicking well past the end of "zoom test" lands on the last character at 100%% zoom, got cursor=%s`, field(state, "cursor"))

	selectOptionCDP(t, ed, "#toolbar-zoom", "0.5")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "zoom") == "0.5", "the zoom picker set 50%%, got zoom=%s", field(state, "zoom"))
	cb = canvasBoxCDP(t, ed)
	checkCDP(t, math.Round(cb.W) == 408+canvasBorderPx, "at 50%% zoom the canvas backing store (and so its rendered size) is half page-width (408px) plus its border, got width=%v", math.Round(cb.W))

	pressKey(t, ed, kb.Home)
	clickCanvasCDP(t, ed, b.X+350, b.Y+25)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "9", "clicking at half the 100%%-zoom offset lands on the same last character at 50%% zoom, got cursor=%s", field(state, "cursor"))

	selectOptionCDP(t, ed, "#toolbar-zoom", "fit-width")
	state = docStateCDP(t, ed)
	fitWidthZoom, _ := strconv.ParseFloat(field(state, "zoom"), 64)
	checkCDP(t, fitWidthZoom != 1 && fitWidthZoom != 0.5 && fitWidthZoom > 0, "Fit Width computed a zoom factor of its own, got zoom=%s", field(state, "zoom"))
	var bodyWidth float64
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.body.clientWidth`, &bodyWidth)); err != nil {
		t.Fatalf("reading document.body.clientWidth: %v", err)
	}
	cb = canvasBoxCDP(t, ed)
	checkCDP(t, math.Abs(cb.W-bodyWidth) < 2+canvasBorderPx, "Fit Width sized the canvas to the available body width (%v), got width=%v", bodyWidth, cb.W)

	selectOptionCDP(t, ed, "#toolbar-zoom", "fit-height")
	state = docStateCDP(t, ed)
	fitHeightZoom, _ := strconv.ParseFloat(field(state, "zoom"), 64)
	checkCDP(t, fitHeightZoom > 0 && fitHeightZoom != fitWidthZoom, "Fit Height computed its own zoom factor, independent of Fit Width's, got zoom=%s", field(state, "zoom"))
	cb = canvasBoxCDP(t, ed)
	expectedFitHeightWidth := 816 * (cb.H / 1056)
	checkCDP(t, math.Abs(cb.W-expectedFitHeightWidth) < 2+canvasBorderPx, "Fit Height's canvas width (%v) matches 816 * (canvasHeight/1056) = %v", cb.W, expectedFitHeightWidth)

	selectOptionCDP(t, ed, "#toolbar-zoom", "1")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "zoom") == "1", "switching back to 100%% zoom restored zoom=1, got zoom=%s", field(state, "zoom"))
	cb = canvasBoxCDP(t, ed)
	checkCDP(t, math.Round(cb.W) == 816+canvasBorderPx, "switching back to 100%% zoom restored the page-width canvas, got width=%v", math.Round(cb.W))

	// --- Design mode: breaking a column into stacked-but-linked
	// frames. ---
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#editor-hidden-input", chromedp.ByID)); err != nil {
		t.Fatalf("focusing #editor-hidden-input: %v", err)
	}
	typeTextCDP(t, ed, "Hello frame")
	resetScrollCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "scrollY") == "0", "scrollY reset to 0 before Design-mode coordinate math, got scrollY=%s", field(state, "scrollY"))
	checkCDP(t, field(state, "designMode") == "false", "Design mode starts off, got designMode=%s", field(state, "designMode"))
	checkCDP(t, field(state, "frameX") == "96" && field(state, "frameY") == "96" && field(state, "frameW") == "624" && field(state, "frameH") == "864",
		"the untouched column reports the default computed frame, got frameX=%s frameY=%s frameW=%s frameH=%s",
		field(state, "frameX"), field(state, "frameY"), field(state, "frameW"), field(state, "frameH"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-design", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Design mode: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "designMode") == "true", "toolbar Design mode button turned it on, got designMode=%s", field(state, "designMode"))

	// --- Design mode: dragging a frame's body moves it. ---
	dragFrameGesture(200, 200, 260, 240) // +60,+40 from a point well inside the body
	state = docStateCDP(t, ed)
	checkCDP(t, near(field(state, "frameX"), 156, 2) && near(field(state, "frameY"), 136, 2),
		"dragging the frame body moved it by the drag delta, got frameX=%s frameY=%s", field(state, "frameX"), field(state, "frameY"))
	checkCDP(t, near(field(state, "frameW"), 624, 2) && near(field(state, "frameH"), 864, 2),
		"moving the body left its size unchanged, got frameW=%s frameH=%s", field(state, "frameW"), field(state, "frameH"))

	// --- Design mode: dragging a top-right corner resizes both
	// dimensions from that corner. ---
	dragFrameGesture(780, 136, 730, 186) // -50 in X, +50 in Y
	state = docStateCDP(t, ed)
	checkCDP(t, near(field(state, "frameX"), 156, 2), "resizing from the top-right corner left X unchanged, got frameX=%s", field(state, "frameX"))
	checkCDP(t, near(field(state, "frameY"), 186, 2), "the top-right corner's Y moved by the drag delta, got frameY=%s", field(state, "frameY"))
	checkCDP(t, near(field(state, "frameW"), 574, 2), "the top-right corner's width shrank by the drag delta, got frameW=%s", field(state, "frameW"))
	checkCDP(t, near(field(state, "frameH"), 814, 2), "shrinking from the top made height shrink too (bottom edge fixed), got frameH=%s", field(state, "frameH"))

	// --- Design mode: the Explode tool re-partitions a frame's total
	// extent into N equal stacked boxes. ---
	ed.setNextDialog(true, "4")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-explode", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Explode: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+250, b.Y+300) // inside the (moved/resized) frame's body
	state = docStateCDP(t, ed)
	checkCDP(t, near(field(state, "frameH"), 814.0/4, 2), "Explode into 4 split the frame's ~814px height into four equal ~203.5px boxes, got frameH=%s", field(state, "frameH"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-design", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Design mode to turn it off: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "designMode") == "false", "toolbar Design mode button turned it back off, got designMode=%s", field(state, "designMode"))

	// --- Pageless: the toolbar toggle switches the document to one
	// continuous flow and back. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageless") == "false", "a document starts in the default paged view, got pageless=%s", field(state, "pageless"))

	for i := 0; i < 60; i++ {
		pressKey(t, ed, kb.Enter)
		typeTextCDP(t, ed, "x")
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pages") == "2", "60 short lines overflow onto a second page while paged, got pages=%s", field(state, "pages"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-pageless", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Pageless: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageless") == "true", "toolbar Pageless button switched to the continuous view, got pageless=%s", field(state, "pageless"))
	checkCDP(t, field(state, "pages") == "1", "pageless view has no page breaks -- the same content is one continuous flow, got pages=%s", field(state, "pages"))
	lastCharY, _ := strconv.Atoi(field(state, "cursorY"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-design", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Design mode (should be a no-op in pageless): %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "designMode") == "false", "Design mode stays off in pageless view, got designMode=%s", field(state, "designMode"))

	resetScrollToBottomCDP(t, ed, b)
	state = docStateCDP(t, ed)
	pagelessMaxScroll, _ := strconv.Atoi(field(state, "scrollY"))
	cb = canvasBoxCDP(t, ed)
	expectedMaxScroll := float64(lastCharY+96) - (cb.H - canvasBorderPx)
	checkCDP(t, math.Abs(float64(pagelessMaxScroll)-expectedMaxScroll) < 5,
		"pageless scroll clamps to content height minus the viewport height (not a page-derived height), got scrollY=%d want ~%v", pagelessMaxScroll, expectedMaxScroll)

	clickCanvasCDP(t, ed, b.X+100, b.Y+200)
	state = docStateCDP(t, ed)
	deepCursor, _ := strconv.Atoi(field(state, "cursor"))
	checkCDP(t, deepCursor > 0 && deepCursor < 119, "clicking deep in the continuous flow landed on the row under the pointer (not the end-of-document fallback), got cursor=%d", deepCursor)
	resetScrollCDP(t, ed, b)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "scrollY") == "0", "pageless wheel-scroll still clamps back to 0, got scrollY=%s", field(state, "scrollY"))

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-pageless", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Pageless to toggle back: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "pageless") == "false", "toolbar Pageless button toggled back to paged view, got pageless=%s", field(state, "pageless"))
	checkCDP(t, field(state, "pages") == "2", "the paged view paginates the same content onto two pages again, got pages=%s", field(state, "pages"))

	// --- View Margins: a purely visual guide-rectangle toggle. ---
	checkCDP(t, field(state, "showMargins") == "false", "margin guides start off, got showMargins=%s", field(state, "showMargins"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-view-margins", chromedp.ByID)); err != nil {
		t.Fatalf("clicking View Margins: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "showMargins") == "true", "toolbar View Margins button turned the guide on, got showMargins=%s", field(state, "showMargins"))
	checkCDP(t, field(state, "pages") == "2", "toggling margin guides does not affect pagination, got pages=%s", field(state, "pages"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-view-margins", chromedp.ByID)); err != nil {
		t.Fatalf("clicking View Margins to turn it off: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "showMargins") == "false", "toolbar View Margins button turned the guide back off, got showMargins=%s", field(state, "showMargins"))

	// --- Keyboard shortcut reference panel. ---
	checkCDP(t, !isVisibleCDP(t, ed, "#shortcuts-panel"), "the shortcuts panel starts hidden")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-shortcuts", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Shortcuts: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#shortcuts-panel"), "toolbar Shortcuts button opened the reference panel")
	checkCDP(t, countCDP(t, ed, ".shortcuts-table tr") > 10, "the shortcuts table lists a real set of rows, not an empty table")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#shortcuts-close", chromedp.ByID)); err != nil {
		t.Fatalf("clicking shortcuts Close: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#shortcuts-panel"), "Close hid the shortcuts panel")

	// --- Document outline. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	b = canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#editor-hidden-input", chromedp.ByID)); err != nil {
		t.Fatalf("focusing #editor-hidden-input: %v", err)
	}

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-outline", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Outline: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".outline-empty") == 1, "a document with no headings shows the outline's own empty state")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#outline-close", chromedp.ByID)); err != nil {
		t.Fatalf("clicking outline Close: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#editor-hidden-input", chromedp.ByID)); err != nil {
		t.Fatalf("re-focusing #editor-hidden-input: %v", err)
	}

	typeTextCDP(t, ed, "# Title")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "intro text")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "## Section")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "more text")

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-outline", chromedp.ByID)); err != nil {
		t.Fatalf("re-clicking Outline: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".outline-item") == 2, "the outline lists exactly the two heading blocks, not the plain paragraphs, got %d", countCDP(t, ed, ".outline-item"))
	checkCDP(t, nthTextContentCDP(t, ed, ".outline-item", 0) == "Title", "the first outline entry is the Heading 1 block's own text, got %s", nthTextContentCDP(t, ed, ".outline-item", 0))
	checkCDP(t, nthTextContentCDP(t, ed, ".outline-item", 1) == "Section", "the second outline entry is the Heading 2 block's own text, got %s", nthTextContentCDP(t, ed, ".outline-item", 1))
	checkCDP(t, cardHasClassIdxCDP(t, ed, ".outline-item", 0, "outline-level-1"), "the Heading 1 entry carries the level-1 CSS class")
	checkCDP(t, cardHasClassIdxCDP(t, ed, ".outline-item", 1, "outline-level-2"), "the Heading 2 entry carries the level-2 CSS class")

	nthClickCDP(t, ed, ".outline-item", 1)
	checkCDP(t, !isVisibleCDP(t, ed, "#outline-panel"), "clicking an outline entry closes the panel")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "17", `clicking the "Section" entry moved the cursor to that heading's own start, got cursor=%s`, field(state, "cursor"))

	// --- Command history panel (task #118). ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-history", chromedp.ByID)); err != nil {
		t.Fatalf("clicking History: %v", err)
	}
	checkCDP(t, isVisibleCDP(t, ed, "#history-panel"), "toolbar History button opened the panel")
	historyItemsBefore := countCDP(t, ed, ".history-item")
	checkCDP(t, historyItemsBefore > 0, "the history panel already lists entries for this session's own earlier edits, got %d", historyItemsBefore)
	firstDescription := nthTextContentCDP(t, ed, ".history-item-description", 0)
	checkCDP(t, firstDescription != "", "the most recent history entry has a real description, got %q", firstDescription)
	firstTime := nthTextContentCDP(t, ed, ".history-item-time", 0)
	checkCDP(t, firstTime != "", "the most recent history entry has a real timestamp, got %q", firstTime)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#history-close", chromedp.ByID)); err != nil {
		t.Fatalf("clicking history Close: %v", err)
	}
	checkCDP(t, !isVisibleCDP(t, ed, "#history-panel"), "Close hid the history panel")

	// A fresh edit after closing shows up as a new, most-recent entry --
	// waited past undoCoalesceWindow (700ms) first so this edit starts
	// its own checkpoint instead of merging into the "more text" typing
	// above.
	if err := chromedp.Run(ed.ctx, chromedp.Focus("#editor-hidden-input", chromedp.ByID), chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("focusing and waiting past the undo-coalesce window: %v", err)
	}
	typeTextCDP(t, ed, " extra")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-history", chromedp.ByID)); err != nil {
		t.Fatalf("re-clicking History: %v", err)
	}
	historyItemsAfter := countCDP(t, ed, ".history-item")
	checkCDP(t, historyItemsAfter == historyItemsBefore+1, "typing after closing the panel added exactly one new history entry, got %d -> %d", historyItemsBefore, historyItemsAfter)
	newestDescription := nthTextContentCDP(t, ed, ".history-item-description", 0)
	checkCDP(t, newestDescription == "Typed 6 characters", "the newest entry describes the just-typed text, got %q", newestDescription)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#history-close", chromedp.ByID)); err != nil {
		t.Fatalf("clicking history Close (final): %v", err)
	}

	reportCDP(t, ed)
}

// resetScrollToBottomCDP wheels the editor's own internal scroll
// position all the way down -- the mirror image of resetScrollCDP,
// needed by the pageless-view max-scroll-clamp check above the same
// way verify_layout.ts's own page.mouse.wheel(0, 100000) is.
func resetScrollToBottomCDP(t *testing.T, ed *cdpEditor, b box) {
	t.Helper()
	x, y := b.X+b.W/2, b.Y+b.H/2
	evt := input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaX(0).WithDeltaY(100000)
	if err := chromedp.Run(ed.ctx, evt); err != nil {
		t.Fatalf("resetScrollToBottomCDP: %v", err)
	}
}

// containsToken reports whether csv (a comma-separated field like
// #doc-state's own "blocks=" value) contains tok as one whole token,
// not merely as a substring -- field(state, "blocks").split(",")
// .includes("image") in Go terms.
func containsToken(csv, tok string) bool {
	for _, cur := range strings.Split(csv, ",") {
		if cur == tok {
			return true
		}
	}
	return false
}
