package native

import (
	"io"
	"strings"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/transfer"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
)

// TestCopyWritesSelectionToRealClipboard proves a real Ctrl+C, routed
// through the real input.Router the same way every other interact_test.go
// keyboard test already is, reaches Gio's own real clipboard queue with
// the exact selected text -- checked via router.WriteClipboard() (the
// same accessor gioui.org/io/input's own clipboard_test.go uses to
// assert what a real Ctrl+C wrote), not a native-only shortcut around
// Gio's real clipboard.WriteCmd/gtx.Execute path.
func TestCopyWritesSelectionToRealClipboard(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-copy-test")
	d.Insert("Hello World")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[0]

	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	for range 5 { // select "Hello" (indices 0..5)
		router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModShift})
		interactFrame(t, w, &router, canvas, d, nil)
	}
	if lo, hi := d.Selection(); d.TextRange(lo, hi) != "Hello" {
		t.Fatalf("selection before Ctrl+C = %q, want %q", d.TextRange(lo, hi), "Hello")
	}

	router.Queue(key.Event{Name: "C", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)

	mime, content, ok := router.WriteClipboard()
	if !ok {
		t.Fatal("router.WriteClipboard() ok = false, want true (Ctrl+C should have written the selection)")
	}
	if mime != "application/text" {
		t.Fatalf("clipboard write MIME type = %q, want %q", mime, "application/text")
	}
	if string(content) != "Hello" {
		t.Fatalf("clipboard write content = %q, want %q", string(content), "Hello")
	}
	// The document itself is untouched by Copy -- unlike Cut.
	if d.String() != "Hello World" {
		t.Fatalf("Ctrl+C changed the document to %q, want it untouched", d.String())
	}
}

// TestCopyWithNoSelectionIsANoOp confirms Ctrl+C with nothing selected
// doesn't queue a clipboard write at all -- mirrors editor/clipboard.go's
// own copySelection doc comment ("a no-op with nothing selected").
func TestCopyWithNoSelectionIsANoOp(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-copy-empty-test")
	d.Insert("Hello World")

	var router input.Router
	interactFrame(t, w, &router, canvas, d, nil)

	router.Queue(key.Event{Name: "C", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)

	if _, _, ok := router.WriteClipboard(); ok {
		t.Fatal("router.WriteClipboard() ok = true after Ctrl+C with no selection, want false")
	}
}

// TestCutCopiesThenDeletesSelection proves Ctrl+X does both halves of
// its own job through the real clipboard/document path: the selected
// text reaches the real clipboard queue exactly like Copy's own test
// above, and the document itself loses that range too, unlike Copy.
func TestCutCopiesThenDeletesSelection(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-cut-test")
	d.Insert("Hello World")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[0]

	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	for range 5 { // select "Hello"
		router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModShift})
		interactFrame(t, w, &router, canvas, d, nil)
	}

	router.Queue(key.Event{Name: "X", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)

	_, content, ok := router.WriteClipboard()
	if !ok || string(content) != "Hello" {
		t.Fatalf("clipboard content after Ctrl+X = %q (ok=%v), want %q (ok=true)", string(content), ok, "Hello")
	}
	if d.String() != " World" {
		t.Fatalf("document after Ctrl+X = %q, want %q (\"Hello\" removed)", d.String(), " World")
	}
}

// TestPasteInsertsRealClipboardContentAtCursor drives the real
// Ctrl+V -> clipboard.ReadCmd -> transfer.DataEvent round trip end to
// end: queuing a real transfer.DataEvent (the same synthetic event
// gioui.org/io/input's own clipboard_test.go uses to simulate the OS
// clipboard responding, since there's no real system clipboard in this
// headless sandbox) after Ctrl+V proves HandleDocumentInput's own
// transfer.DataEvent case actually inserts the delivered content at
// the cursor, not just that gtx.Execute(ReadCmd{...}) was called.
func TestPasteInsertsRealClipboardContentAtCursor(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-paste-test")
	d.Insert("Hello World")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	targetChar := lay.Chars[5] // "Hello| World" -- right after "Hello"

	router.Queue(pressAt(targetChar.X, targetChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	if d.Cursor != 5 {
		t.Fatalf("click landed Cursor at %d, want 5", d.Cursor)
	}

	router.Queue(key.Event{Name: "V", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)

	router.Queue(transfer.DataEvent{
		Type: "application/text",
		Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader(" pasted!")) },
	})
	interactFrame(t, w, &router, canvas, d, nil)

	if want := "Hello pasted! World"; d.String() != want {
		t.Fatalf("document after Ctrl+V = %q, want %q", d.String(), want)
	}
}

// TestPasteReplacesActiveSelection confirms a Ctrl+V with a real
// selection active replaces it, the same way typed text already does
// (model.Document.Insert's own forEachCursorDescending contract) --
// not an insert alongside the still-present selection.
func TestPasteReplacesActiveSelection(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-paste-replace-test")
	d.Insert("Hello World")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[0]

	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)
	for range 5 { // select "Hello"
		router.Queue(key.Event{Name: key.NameRightArrow, State: key.Press, Modifiers: key.ModShift})
		interactFrame(t, w, &router, canvas, d, nil)
	}

	router.Queue(key.Event{Name: "V", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, nil)
	router.Queue(transfer.DataEvent{
		Type: "application/text",
		Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader("Goodbye")) },
	})
	interactFrame(t, w, &router, canvas, d, nil)

	if want := "Goodbye World"; d.String() != want {
		t.Fatalf("document after Ctrl+V over a selection = %q, want %q", d.String(), want)
	}
}

// TestPasteFiresOnEditWhenContentArrives confirms onEdit fires once
// the pasted content actually lands (the transfer.DataEvent case), not
// merely when Ctrl+V itself is pressed -- the real edit only happens
// once the (simulated) clipboard responds, so that's the meaningful
// moment for a caller wiring onEdit to RecordUndoPoint (task #107,
// Phase 20) to see it.
func TestPasteFiresOnEditWhenContentArrives(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("clipboard-paste-onedit-test")
	d.Insert("Hi")

	var router input.Router
	lay := interactFrame(t, w, &router, canvas, d, nil)
	startChar := lay.Chars[0]

	// Establish real keyboard focus first (a plain click, the same way
	// every other keyboard-driven test in this package does) --
	// key.Filter{Focus: canvas, ...} only ever matches once canvas
	// actually has focus, and this test's own first draft skipped this
	// step, so its "V" key.Event silently never arrived at all.
	router.Queue(pressAt(startChar.X, startChar.Y))
	interactFrame(t, w, &router, canvas, d, nil)

	edits := 0
	onEdit := func() { edits++ }

	router.Queue(key.Event{Name: "V", State: key.Press, Modifiers: key.ModCtrl})
	interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 1 {
		t.Fatalf("onEdit fired %d times after Ctrl+V itself (before any clipboard content arrived), want 1 (the key.Event itself already fires onEdit unconditionally, matching every other named key)", edits)
	}

	router.Queue(transfer.DataEvent{
		Type: "application/text",
		Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader("!")) },
	})
	interactFrame(t, w, &router, canvas, d, onEdit)
	if edits != 2 {
		t.Fatalf("onEdit fired %d times total after the pasted content arrived, want 2", edits)
	}
}
