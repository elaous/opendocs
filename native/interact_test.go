package native

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
)

// pressAt builds a synthetic left-mouse-button press pointer.Event at
// (x, y) -- gesture.Click.Update itself ignores a Mouse-sourced Press
// whose Buttons don't include ButtonPrimary (its own "e.Source ==
// pointer.Mouse && e.Buttons != pointer.ButtonPrimary" guard), and
// both Source and Buttons default to their zero values (Mouse and no
// buttons) on a bare pointer.Event{} literal, so omitting Buttons here
// would silently produce a press gesture.Click always discards -- a
// real bug this test file's own first draft hit before adding this
// helper.
func pressAt(x, y float64) pointer.Event {
	return pointer.Event{
		Kind:     pointer.Press,
		Position: f32.Point{X: float32(x), Y: float32(y)},
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
	}
}

// dragTo builds a synthetic pointer.Move event at (x, y) --
// input.Router's own real driver-facing contract (see
// (*pointerQueue).processPointer's own pointer.Move case in
// gioui.org/io/input/pointer.go) is that real backends only ever
// report Press/Move/Release/Scroll; the router itself rewrites a Move
// into a Drag internally whenever that pointer is already pressed
// (`if p.pressed { e.Kind = pointer.Drag }`), which is what
// gesture.Drag.Update then actually observes. Queuing a raw
// pointer.Drag event directly (this test file's own first draft)
// panics with "unsupported pointer event type" -- the router's own
// injection path only recognizes Press/Move/Leave/Release, not every
// Kind gesture.Drag.Update itself can report.
func dragTo(x, y float64) pointer.Event {
	return pointer.Event{
		Kind:     pointer.Move,
		Position: f32.Point{X: float32(x), Y: float32(y)},
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
	}
}

// touchPressAt/touchDragTo (task #107, Phase 62) are pressAt/dragTo's
// own touch-sourced counterparts -- Source: pointer.Touch instead of
// pointer.Mouse, and no Buttons set (a real touch contact carries no
// mouse-button state at all), used to drive scroll_test.go's own real
// touch-drag-to-scroll test the same synthetic-event-through-a-real-
// input.Router way every mouse gesture in this file already is.
// touchDragTo returns a pointer.Move, not a pointer.Drag, for the
// identical reason dragTo's own doc comment gives: the router itself
// rewrites a Move into a Drag internally once that pointer is already
// pressed, regardless of Source.
func touchPressAt(x, y float64) pointer.Event {
	return pointer.Event{
		Kind:     pointer.Press,
		Position: f32.Point{X: float32(x), Y: float32(y)},
		Source:   pointer.Touch,
	}
}

func touchDragTo(x, y float64) pointer.Event {
	return pointer.Event{
		Kind:     pointer.Move,
		Position: f32.Point{X: float32(x), Y: float32(y)},
		Source:   pointer.Touch,
	}
}

// interactFrame drives one real frame of RenderDocument/
// HandleDocumentInput (the same two calls RenderDocumentWidget makes,
// inlined here so the test can also get back the exact *model.Layout
// this frame computed -- RenderDocumentWidget's own closure only
// returns layout.Dimensions) through a real input.Router (so real
// pointer.Event/key.Event injection via router.Queue reaches
// HandleDocumentInput's own registered click/key filters exactly the
// way a real click/keystroke would) and a real headless GPU window
// (gioui.org/gpu/headless, the same backend render_document_test.go's
// own paint-only tests already use) -- not a synthetic call directly
// into HandleDocumentInput, so this proves the real Gio event-routing/
// hit-testing path, not just the handler function's own logic in
// isolation. Returning lay lets a test target a click at a character's
// own *this-frame* position (see this file's own doc comment on why
// that matters more than it sounds like it should). size is always the
// document's own full content dims here, not a real bounded viewport
// (scrollY 0) -- this file's own tests are about click/drag/keyboard
// hit-testing, not scrolling (see scroll_test.go for that), and every
// document these tests build is small enough to fit in the 900x700
// window whole anyway.
func interactFrame(t *testing.T, w *headless.Window, router *input.Router, canvas *GioCanvas, d *model.Document, onEdit func()) *model.Layout {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 700)},
	}
	lay := model.LayoutDocument(canvas, d)
	w2, h2 := d.PageDimensions()
	contentH := d.PageTop(lay.Pages-1) + h2
	size := image.Pt(int(w2), int(contentH))
	RenderDocument(gtx, canvas, d, lay, 0)
	HandleDocumentInput(gtx, canvas, d, lay, size, 0, contentH, onEdit, nil)
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	return lay
}

// TestClickPlacesCursorAtTheRealHitTestPosition proves a real
// pointer.Event{Kind: pointer.Press} routed through Gio's own real
// hit-testing (input.Router, not a direct HandleDocumentInput call)
// against RenderDocumentWidget's own registered gesture.Click area
// moves d.Cursor to the exact index model.HitTest itself would resolve
// for that same position -- clicking near a *later* character (not
// just index 0, which every bug in this area could satisfy by
// accident) to prove the click's own real position genuinely drives
// the result, not just "some click landed somewhere."
func TestClickPlacesCursorAtTheRealHitTestPosition(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-click-test")
	d.Insert("Hello World")
	target := 8 // "Hello Wo|rld" -- well past the document's own start,
	// and deliberately not adjacent to the space at index 5: this
	// canvas's own text shaper measures a space with zero advance
	// width, so lay.Chars[5] and lay.Chars[6] land at the exact same
	// X -- a genuine, pre-existing ambiguity in GioCanvas's own text
	// measurement (unrelated to this phase's interaction code), which
	// model.HitTest resolves deterministically (first match wins a
	// tie) but would make *this* test's own "click exactly at char N's
	// position resolves to N" assumption false for N=6 specifically.

	var router input.Router
	// Read the click target's own position from this exact frame's
	// returned layout, not a separately precomputed one, so this uses
	// the literal same layout HandleDocumentInput will resolve the
	// queued click against next frame.
	lay := interactFrame(t, w, &router, canvas, d, nil) // registers the click area
	targetChar := lay.Chars[target]

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)

	if d.Cursor != target || d.Anchor != target {
		t.Fatalf("after a real click at char %d's own position, Cursor=%d Anchor=%d, want both %d", target, d.Cursor, d.Anchor, target)
	}
}

// TestTypingAfterClickInsertsRealTextAtTheCursor proves the full
// click-then-type flow end to end: a real click both places the
// cursor and grabs real keyboard focus (key.FocusCmd), so a real
// key.EditEvent queued immediately afterward inserts through the real
// model.Document.Insert path at exactly that position -- not just
// that focus and typing each work in isolation.
func TestTypingAfterClickInsertsRealTextAtTheCursor(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-type-test")
	d.Insert("HelloWorld")
	target := 5 // "Hello|World" -- the exact splice point

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	targetChar := lay.Chars[target]

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)

	router.Queue(key.EditEvent{Text: ", "})
	interactFrame(t, w, &router, canvas, d, nil)

	if got, want := d.String(), "Hello, World"; got != want {
		t.Fatalf("after click-then-type, document text = %q, want %q", got, want)
	}
}

// TestBackspaceAndArrowKeysEditThroughRealKeyEvents proves the named-
// key half of HandleDocumentInput (Backspace, Left/Right arrows) --
// not just printable key.EditEvent text -- by driving a real focus-
// then-key-press sequence and checking the real model.Document state
// after each step.
func TestBackspaceAndArrowKeysEditThroughRealKeyEvents(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-keys-test")
	d.Insert("Hello")
	// Insert leaves Cursor at the end (5); click at char 0 to start
	// from a known, deliberately different position instead of relying
	// on Insert's own trailing-cursor placement.
	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[0]

	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 0 {
		t.Fatalf("click at char 0's own position landed Cursor at %d, want 0", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 1 {
		t.Fatalf("after Right arrow, Cursor = %d, want 1", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 2 {
		t.Fatalf("after a second Right arrow, Cursor = %d, want 2", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameLeftArrow, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 1 {
		t.Fatalf("after Left arrow, Cursor = %d, want 1", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameDeleteBackward, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	// Backspace removes the character *before* the cursor (index 0,
	// 'H'), not the one at/after it -- matching every real editor's
	// own convention, model.Document.Backspace included.
	if got, want := d.String(), "ello"; got != want {
		t.Fatalf("after Backspace at Cursor=1, document text = %q, want %q", got, want)
	}
	if d.Cursor != 0 {
		t.Fatalf("after Backspace, Cursor = %d, want 0", d.Cursor)
	}
}

// TestDragSelectsARealRange proves Phase 18's own drag-selection path:
// a real Press followed by a real Drag (both routed through the same
// gesture.Drag input.Router hands HandleDocumentInput, not synthetic
// direct calls) extends the primary cursor's own selection from the
// press position to the drag position, leaving Anchor fixed at the
// press and Cursor tracking the drag -- model.Document.MoveCursor's
// own single-primary-cursor extend rule.
func TestDragSelectsARealRange(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-drag-test")
	d.Insert("Hello World")
	pressTarget, dragTarget := 2, 8 // "He|llo Wo|rld"

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	pressChar, dragChar := lay.Chars[pressTarget], lay.Chars[dragTarget]

	router.Queue(pressAt(pressChar.X, pressChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != pressTarget || d.Anchor != pressTarget {
		t.Fatalf("after press, Cursor=%d Anchor=%d, want both %d", d.Cursor, d.Anchor, pressTarget)
	}

	router.Queue(dragTo(dragChar.X, dragChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Anchor != pressTarget || d.Cursor != dragTarget {
		t.Fatalf("after drag, Anchor=%d Cursor=%d, want Anchor=%d Cursor=%d", d.Anchor, d.Cursor, pressTarget, dragTarget)
	}
	if lo, hi := d.Selection(); lo != pressTarget || hi != dragTarget {
		t.Fatalf("after drag, Selection = [%d, %d), want [%d, %d)", lo, hi, pressTarget, dragTarget)
	}
}

// TestShiftArrowExtendsSelection proves the keyboard half of Phase
// 18's selection work: Shift+Right/Left extend the primary cursor's
// own selection one grapheme at a time (Anchor stays put, matching
// model.Document.MoveCursors' own extend=true contract), while a
// plain (non-Shift) arrow afterward collapses it back down -- not
// just that Shift+arrow moves the cursor, but that dropping Shift
// again genuinely un-selects, the same as every other real editor.
func TestShiftArrowExtendsSelection(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-shift-test")
	d.Insert("Hello")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[1]

	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 1 {
		t.Fatalf("click at char 1's own position landed Cursor at %d, want 1", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModShift})
	interactFrame(t, w, &router, canvas, d, nil)
	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModShift})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Anchor != 1 || d.Cursor != 3 {
		t.Fatalf("after two Shift+Right, Anchor=%d Cursor=%d, want Anchor=1 Cursor=3", d.Anchor, d.Cursor)
	}
	if !d.HasSelection() {
		t.Fatalf("after Shift+Right, HasSelection() = false, want true")
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.HasSelection() {
		t.Fatalf("after a plain Right arrow, HasSelection() = true, want the selection collapsed")
	}
	if d.Cursor != 4 || d.Anchor != 4 {
		t.Fatalf("after collapsing Right arrow, Cursor=%d Anchor=%d, want both 4", d.Cursor, d.Anchor)
	}
}

// TestOnEditFiresForKeyEventsNotForPointerEvents proves
// HandleDocumentInput's own onEdit contract (see that function's doc
// comment): it fires once per real key.EditEvent/key.Event processed,
// mirroring main.gox's own "input"/"keydown" handlers (each calls
// ed.save() unconditionally, even for a pure cursor move) -- but never
// for a bare pointer.Press/Move, since main.gox's own OnMouseDown never
// calls ed.save() either (placing or extending a selection isn't
// itself an edit).
func TestOnEditFiresForKeyEventsNotForPointerEvents(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-onedit-test")
	d.Insert("Hello")

	var edits int
	onEdit := func() { edits++ }

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 0 {
		t.Fatalf("onEdit fired %d times before any input", edits)
	}

	startChar := lay.Chars[0]
	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 0 {
		t.Fatalf("onEdit fired %d times after a plain click, want 0 (a click alone isn't an edit)", edits)
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press})
	interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 1 {
		t.Fatalf("onEdit fired %d times after one arrow key, want 1", edits)
	}

	router.Queue(key.EditEvent{Text: "!"})
	interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 2 {
		t.Fatalf("onEdit fired %d times after one arrow key + one typed character, want 2", edits)
	}
}

// TestUndoRevertsARealKeystroke proves task #107 Phase 20's own real
// point: typing through HandleDocumentInput with a real *DocState's
// RecordUndoPoint wired as onEdit (the same wiring cmd/native/main.go
// itself uses) means a real Undo click genuinely reverts real typed
// text, not just the one seeded startup edit NewDocState performs.
// Sleeps past model.UndoState's own 700ms undoCoalesceWindow between
// the seeded edit and the typed one so they land in separate undo
// groups -- the same real coalescing property doc_test.go's own
// TestDocStateUndoRedoRevertsRealContent documents, not a workaround
// for a bug.
func TestUndoRevertsARealKeystroke(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	doc := NewDocState("interact-undo-test")
	seeded := doc.Doc.String()
	time.Sleep(750 * time.Millisecond)

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, doc.Doc, doc.RecordUndoPoint)
	last := lay.Chars[doc.Doc.Len()]
	router.Queue(pressAt(last.X, last.Y))
	interactFrame(t, w, &router, canvas, doc.Doc, doc.RecordUndoPoint)

	router.Queue(key.EditEvent{Text: "!"})
	interactFrame(t, w, &router, canvas, doc.Doc, doc.RecordUndoPoint)

	typed := doc.Doc.String()
	if typed == seeded {
		t.Fatalf("typing had no effect: still %q", seeded)
	}

	if !doc.Undo() {
		t.Fatal("Undo() returned false -- expected a real edit to revert")
	}
	if got := doc.Doc.String(); got != seeded {
		t.Fatalf("after Undo, document text = %q, want the pre-typing text %q", got, seeded)
	}
}

// TestHomeEndAndWordBoundaryJumps proves task #107 Phase 21's own real
// point: Ctrl+Left/Right and Home/End, routed through the same real
// input.Router/key.Event path every other test in this file uses, land
// exactly where model.WordBoundaryBackward/Forward and
// model.LineStart/LineEnd say they should -- not just that some
// movement happens. "Hello World" fits on one visual line at this
// window width, so LineStart/LineEnd resolve to the document's own
// start/end here, same as every other single-line document this file
// already tests against.
func TestHomeEndAndWordBoundaryJumps(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-wordjump-test")
	d.Insert("Hello World")
	target := 8 // "Hello Wo|rld" -- inside the second word, not adjacent
	// to the space at index 5 (GioCanvas's own text shaper measures a
	// space with zero advance width, so lay.Chars[5] and lay.Chars[6]
	// share the exact same X -- the identical quirk
	// TestClickPlacesCursorAtTheRealHitTestPosition's own doc comment
	// already documents; picking index 8 here sidesteps it the same
	// way that test does).

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	targetChar := lay.Chars[target]

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != target {
		t.Fatalf("click at char %d's own position landed Cursor at %d, want %d", target, d.Cursor, target)
	}

	router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != d.Len() {
		t.Fatalf("after Ctrl+Right from %d, Cursor = %d, want %d (end of \"World\")", target, d.Cursor, d.Len())
	}

	router.Queue(key.Event{Name: key.NameHome, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 0 {
		t.Fatalf("after Home, Cursor = %d, want 0", d.Cursor)
	}

	router.Queue(key.Event{Name: key.NameEnd, State: key.Press})
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != d.Len() {
		t.Fatalf("after End, Cursor = %d, want %d", d.Cursor, d.Len())
	}

	router.Queue(key.Event{Name: key.NameLeftArrow, State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)
	if want := 6; d.Cursor != want { // start of "World" -- one word at a time, not all the way to 0
		t.Fatalf("after Ctrl+Left from the document's own end, Cursor = %d, want %d (start of \"World\")", d.Cursor, want)
	}
}

// TestDoubleClickSelectsWordAndTripleClickSelectsSentence proves
// canvasInput's own hand-tracked clickCount (task: MultiClick, the
// native counterpart to the web build's evt.Detail) actually reaches
// HandleDocumentInput's own pointer.Press case: three real presses
// queued back to back at the exact same position (each defaulting to
// Time: 0, so every one lands well inside doubleClickDuration of the
// last -- see pressAt's own doc comment for why synthetic events'
// zero-value Time never breaks the *other* single-press tests in this
// file) should grow 1 -> 2 -> 3 and select, in turn, a plain collapsed
// cursor, the word "World", and the whole sentence "Hello World.".
func TestDoubleClickSelectsWordAndTripleClickSelectsSentence(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-multiclick-test")
	d.Insert("Hello World. Second sentence.")
	target := 8 // inside "World" -- see TestHomeEndAndWordBoundaryJumps's
	// own doc comment for why index 8, not 6, sidesteps the shared-X
	// space-glyph quirk.

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	targetChar := lay.Chars[target]

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != target || d.Anchor != target {
		t.Fatalf("after one press, Cursor=%d Anchor=%d, want a plain collapsed cursor at %d", d.Cursor, d.Anchor, target)
	}

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	wantLo, wantHi := model.WordRangeAt(d, target)
	if lo, hi := d.Selection(); lo != wantLo || hi != wantHi {
		t.Fatalf("after a second press (double-click), selection=(%d,%d), want (%d,%d) (\"World\")", lo, hi, wantLo, wantHi)
	}

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	wantLo, wantHi = model.SentenceRangeAt(d, target)
	if lo, hi := d.Selection(); lo != wantLo || hi != wantHi {
		t.Fatalf("after a third press (triple-click), selection=(%d,%d), want (%d,%d) (\"Hello World.\")", lo, hi, wantLo, wantHi)
	}
	if got, want := d.String()[wantLo:wantHi], "Hello World."; got != want {
		t.Fatalf("triple-click's own selected text = %q, want %q", got, want)
	}
}

// TestClickCountResetsAfterDoubleClickDuration proves a press arriving
// well after doubleClickDuration has elapsed since the last one is
// treated as a fresh single click (clickCount reset to 1), not folded
// into the previous streak -- without this, canvasInput.clickCount
// would only ever grow, permanently turning every future click into a
// word/sentence selection after the first real double-click anywhere
// in a session.
func TestClickCountResetsAfterDoubleClickDuration(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("interact-multiclick-reset-test")
	d.Insert("Hello World")
	target := 8

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	targetChar := lay.Chars[target]

	first := pressAt(targetChar.X, targetChar.Y)
	first.Time = 0
	router.Queue(first)
	interactFrame(t, w, &router, canvas, d, nil)

	second := pressAt(targetChar.X, targetChar.Y)
	second.Time = doubleClickDuration * 10 // far outside the double-click window
	router.Queue(second)
	interactFrame(t, w, &router, canvas, d, nil)

	if d.Cursor != target || d.Anchor != target {
		t.Fatalf("a press well after doubleClickDuration should reset to a plain collapsed cursor at %d, got Cursor=%d Anchor=%d", target, d.Cursor, d.Anchor)
	}
}
