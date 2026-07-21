package model

import (
	"testing"
	"time"
)

func TestUndoStateRecordIgnoresNoRealChange(t *testing.T) {
	u := &UndoState{Current: "a"}
	u.Record("a", time.Now())
	if len(u.Stack) != 0 {
		t.Fatalf("stack after recording an identical snapshot = %v, want empty (nothing actually changed)", u.Stack)
	}
}

func TestUndoStateRecordPushesFreshCheckpointOutsideCoalesceWindow(t *testing.T) {
	u := &UndoState{Current: "a", lastEditAt: time.Now().Add(-2 * undoCoalesceWindow)}
	u.Record("b", time.Now())
	if len(u.Stack) != 1 || u.Stack[0] != "a" {
		t.Fatalf("stack = %v, want [\"a\"] (the pre-edit state pushed as a checkpoint)", u.Stack)
	}
	if u.Current != "b" {
		t.Fatalf("current = %q, want %q", u.Current, "b")
	}
}

func TestUndoStateRecordCoalescesWithinWindow(t *testing.T) {
	now := time.Now()
	u := &UndoState{Current: "a", lastEditAt: now}
	u.Record("ab", now.Add(undoCoalesceWindow/2))
	if len(u.Stack) != 0 {
		t.Fatalf("stack after a coalescing edit = %v, want empty (merged into the in-progress group)", u.Stack)
	}
	if u.Current != "ab" {
		t.Fatalf("current = %q, want %q", u.Current, "ab")
	}
}

func TestUndoStateRecordClearsRedoOnFreshCheckpoint(t *testing.T) {
	u := &UndoState{Current: "a", RedoStack: []string{"z"}, lastEditAt: time.Now().Add(-2 * undoCoalesceWindow)}
	u.Record("b", time.Now())
	if u.RedoStack != nil {
		t.Fatalf("redoStack after a fresh (non-coalescing) edit = %v, want nil (a new edit branches away from redo history)", u.RedoStack)
	}
}

func TestUndoStateRecordFirstEverEditPushesNoCheckpoint(t *testing.T) {
	// current == "" means "nothing recorded yet" (initUndo's own seed);
	// the very first real edit has no prior state worth pushing.
	u := &UndoState{}
	u.Record("a", time.Now())
	if len(u.Stack) != 0 {
		t.Fatalf("stack after the very first edit = %v, want empty", u.Stack)
	}
	if u.Current != "a" {
		t.Fatalf("current = %q, want %q", u.Current, "a")
	}
}

func TestUndoStateRecordCapsStackAtMaxUndoDepth(t *testing.T) {
	u := &UndoState{Current: "0"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	for i := 1; i <= maxUndoDepth+10; i++ {
		u.Record(string(rune('a'+i%26))+string(rune(i)), past)
		past = past.Add(2 * undoCoalesceWindow) // always outside the window -- every call is a fresh checkpoint
	}
	if len(u.Stack) != maxUndoDepth {
		t.Fatalf("stack length = %v, want capped at maxUndoDepth (%v)", len(u.Stack), maxUndoDepth)
	}
}

func TestUndoStateUndoRedoRoundTrip(t *testing.T) {
	u := &UndoState{Current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.Record("b", past)
	past = past.Add(2 * undoCoalesceWindow)
	u.Record("c", past)

	got, ok := u.Undo()
	if !ok || got != "b" {
		t.Fatalf("first undo = (%q, %v), want (\"b\", true)", got, ok)
	}
	if u.Current != "b" {
		t.Fatalf("current after first undo = %q, want %q", u.Current, "b")
	}

	got, ok = u.Undo()
	if !ok || got != "a" {
		t.Fatalf("second undo = (%q, %v), want (\"a\", true)", got, ok)
	}

	_, ok = u.Undo()
	if ok {
		t.Fatalf("undo with nothing left to undo returned ok=true, want false")
	}

	got, ok = u.Redo()
	if !ok || got != "b" {
		t.Fatalf("first redo = (%q, %v), want (\"b\", true)", got, ok)
	}
	got, ok = u.Redo()
	if !ok || got != "c" {
		t.Fatalf("second redo = (%q, %v), want (\"c\", true)", got, ok)
	}
	_, ok = u.Redo()
	if ok {
		t.Fatalf("redo with nothing left to redo returned ok=true, want false")
	}
}

func TestUndoStateNewEditAfterUndoClearsRedo(t *testing.T) {
	u := &UndoState{Current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.Record("b", past)

	u.Undo() // current back to "a", redoStack now holds "b"
	if len(u.RedoStack) != 1 {
		t.Fatalf("redoStack after undo = %v, want 1 entry", u.RedoStack)
	}

	u.Record("x", time.Now().Add(2*undoCoalesceWindow))
	if u.RedoStack != nil {
		t.Fatalf("redoStack after a fresh edit following undo = %v, want nil (redo history is discarded)", u.RedoStack)
	}
}

func TestUndoStateUndoBreaksCoalescing(t *testing.T) {
	u := &UndoState{Current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.Record("b", past)
	u.Undo() // lastEditAt reset to the zero value

	// Even a call "immediately after" (now) must not coalesce, since
	// undo explicitly resets lastEditAt to force a fresh group.
	u.Record("c", time.Now())
	if len(u.Stack) != 1 || u.Stack[0] != "a" {
		t.Fatalf("stack after an edit right after undo = %v, want [\"a\"] (a fresh checkpoint, not coalesced)", u.Stack)
	}
}
