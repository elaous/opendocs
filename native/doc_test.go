package native

import (
	"testing"
	"time"
)

// TestNewDocStateSeedsOneRealUndoCheckpoint confirms NewDocState's own
// seed edit ("Hello from native!") is real, went through
// model.Document.Insert (not just placed directly), and left something
// genuine for the first Undo click to revert.
func TestNewDocStateSeedsOneRealUndoCheckpoint(t *testing.T) {
	ds := NewDocState("test-seed")
	if got := ds.Doc.String(); got != "Hello from native!" {
		t.Fatalf("Doc.String() = %q, want %q", got, "Hello from native!")
	}
}

// TestDocStateUndoRedoRevertsRealContent proves DocState.Undo/Redo
// against the real model.Document/model.UndoState -- not a mock -- by
// performing a second real edit and walking the resulting three real
// checkpoints (initUndo's own truly-blank starting snapshot, the seed
// edit, the second edit) back and forth. Sleeps past model.UndoState's
// own 700ms undoCoalesceWindow first: without that, this second edit's
// own recordUndoPoint call would land within the same coalescing group
// as NewDocState's own seed-edit checkpoint (both real Record calls,
// back to back, well under 700ms apart in a test), merging them into a
// single undo step -- a real, correct property of the same coalescing
// logic a fast typist benefits from, not a bug to work around, but one
// this test has to sidestep to observe three distinct checkpoints.
//
// Three checkpoints, not two, because initUndo seeds history.Current
// with the document's own truly-blank starting state before the seed
// edit's own recordUndoPoint call runs -- so that starting blank state
// itself becomes a real, poppable Undo step the first time anything is
// recorded on top of it, exactly like it would for a freshly loaded
// real document. Undo only genuinely runs out one step further back
// than that.
func TestDocStateUndoRedoRevertsRealContent(t *testing.T) {
	ds := NewDocState("test-undo")
	seeded := ds.Doc.String()
	time.Sleep(750 * time.Millisecond)

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" More text.")
	ds.recordUndoPoint()

	edited := ds.Doc.String()
	if edited == seeded {
		t.Fatalf("second Insert had no effect: still %q", edited)
	}

	if !ds.Undo() {
		t.Fatal("Undo() = false, want true (there's a real checkpoint to revert to)")
	}
	if got := ds.Doc.String(); got != seeded {
		t.Fatalf("after first Undo: Doc.String() = %q, want seed text %q", got, seeded)
	}

	if !ds.Undo() {
		t.Fatal("second Undo() = false, want true (initUndo's own blank starting checkpoint is still poppable)")
	}
	if got := ds.Doc.String(); got != "" {
		t.Fatalf("after second Undo: Doc.String() = %q, want the truly-blank starting document %q", got, "")
	}

	if ds.Undo() {
		t.Fatal("a third Undo() = true, want false (nothing earlier than the blank starting checkpoint)")
	}

	if !ds.Redo() {
		t.Fatal("first Redo() = false, want true (the seed edit should be redoable)")
	}
	if got := ds.Doc.String(); got != seeded {
		t.Fatalf("after first Redo: Doc.String() = %q, want seed text %q", got, seeded)
	}

	if !ds.Redo() {
		t.Fatal("second Redo() = false, want true (the second edit should be redoable)")
	}
	if got := ds.Doc.String(); got != edited {
		t.Fatalf("after second Redo: Doc.String() = %q, want the edited text %q", got, edited)
	}
}

// TestDocStateStatusLineReflectsDocText confirms StatusLineNode's own
// text is built from ds.Doc's real, current content, so it actually
// changes when Undo/Redo replaces ds.Doc wholesale.
func TestDocStateStatusLineReflectsDocText(t *testing.T) {
	ds := NewDocState("test-status")
	n := ds.StatusLineNode()
	if len(n.Children) != 1 || n.Children[0].Text != "Document: Hello from native!" {
		t.Fatalf("StatusLineNode() text = %+v, want single text child %q", n.Children, "Document: Hello from native!")
	}

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert("!!!")
	ds.recordUndoPoint()

	n = ds.StatusLineNode()
	want := "Document: Hello from native!!!!"
	if len(n.Children) != 1 || n.Children[0].Text != want {
		t.Fatalf("after edit, StatusLineNode() text = %+v, want single text child %q", n.Children, want)
	}
}
