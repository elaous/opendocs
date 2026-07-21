package editor

import (
	"testing"
	"time"
)

func TestUndoStateRecordIgnoresNoRealChange(t *testing.T) {
	u := &undoState{current: "a"}
	u.record("a", time.Now())
	if len(u.stack) != 0 {
		t.Fatalf("stack after recording an identical snapshot = %v, want empty (nothing actually changed)", u.stack)
	}
}

func TestUndoStateRecordPushesFreshCheckpointOutsideCoalesceWindow(t *testing.T) {
	u := &undoState{current: "a", lastEditAt: time.Now().Add(-2 * undoCoalesceWindow)}
	u.record("b", time.Now())
	if len(u.stack) != 1 || u.stack[0] != "a" {
		t.Fatalf("stack = %v, want [\"a\"] (the pre-edit state pushed as a checkpoint)", u.stack)
	}
	if u.current != "b" {
		t.Fatalf("current = %q, want %q", u.current, "b")
	}
}

func TestUndoStateRecordCoalescesWithinWindow(t *testing.T) {
	now := time.Now()
	u := &undoState{current: "a", lastEditAt: now}
	u.record("ab", now.Add(undoCoalesceWindow/2))
	if len(u.stack) != 0 {
		t.Fatalf("stack after a coalescing edit = %v, want empty (merged into the in-progress group)", u.stack)
	}
	if u.current != "ab" {
		t.Fatalf("current = %q, want %q", u.current, "ab")
	}
}

func TestUndoStateRecordClearsRedoOnFreshCheckpoint(t *testing.T) {
	u := &undoState{current: "a", redoStack: []string{"z"}, lastEditAt: time.Now().Add(-2 * undoCoalesceWindow)}
	u.record("b", time.Now())
	if u.redoStack != nil {
		t.Fatalf("redoStack after a fresh (non-coalescing) edit = %v, want nil (a new edit branches away from redo history)", u.redoStack)
	}
}

func TestUndoStateRecordFirstEverEditPushesNoCheckpoint(t *testing.T) {
	// current == "" means "nothing recorded yet" (initUndo's own seed);
	// the very first real edit has no prior state worth pushing.
	u := &undoState{}
	u.record("a", time.Now())
	if len(u.stack) != 0 {
		t.Fatalf("stack after the very first edit = %v, want empty", u.stack)
	}
	if u.current != "a" {
		t.Fatalf("current = %q, want %q", u.current, "a")
	}
}

func TestUndoStateRecordCapsStackAtMaxUndoDepth(t *testing.T) {
	u := &undoState{current: "0"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	for i := 1; i <= maxUndoDepth+10; i++ {
		u.record(string(rune('a'+i%26))+string(rune(i)), past)
		past = past.Add(2 * undoCoalesceWindow) // always outside the window -- every call is a fresh checkpoint
	}
	if len(u.stack) != maxUndoDepth {
		t.Fatalf("stack length = %v, want capped at maxUndoDepth (%v)", len(u.stack), maxUndoDepth)
	}
}

func TestUndoStateUndoRedoRoundTrip(t *testing.T) {
	u := &undoState{current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.record("b", past)
	past = past.Add(2 * undoCoalesceWindow)
	u.record("c", past)

	got, ok := u.undo()
	if !ok || got != "b" {
		t.Fatalf("first undo = (%q, %v), want (\"b\", true)", got, ok)
	}
	if u.current != "b" {
		t.Fatalf("current after first undo = %q, want %q", u.current, "b")
	}

	got, ok = u.undo()
	if !ok || got != "a" {
		t.Fatalf("second undo = (%q, %v), want (\"a\", true)", got, ok)
	}

	_, ok = u.undo()
	if ok {
		t.Fatalf("undo with nothing left to undo returned ok=true, want false")
	}

	got, ok = u.redo()
	if !ok || got != "b" {
		t.Fatalf("first redo = (%q, %v), want (\"b\", true)", got, ok)
	}
	got, ok = u.redo()
	if !ok || got != "c" {
		t.Fatalf("second redo = (%q, %v), want (\"c\", true)", got, ok)
	}
	_, ok = u.redo()
	if ok {
		t.Fatalf("redo with nothing left to redo returned ok=true, want false")
	}
}

func TestUndoStateNewEditAfterUndoClearsRedo(t *testing.T) {
	u := &undoState{current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.record("b", past)

	u.undo() // current back to "a", redoStack now holds "b"
	if len(u.redoStack) != 1 {
		t.Fatalf("redoStack after undo = %v, want 1 entry", u.redoStack)
	}

	u.record("x", time.Now().Add(2*undoCoalesceWindow))
	if u.redoStack != nil {
		t.Fatalf("redoStack after a fresh edit following undo = %v, want nil (redo history is discarded)", u.redoStack)
	}
}

func TestUndoStateUndoBreaksCoalescing(t *testing.T) {
	u := &undoState{current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.record("b", past)
	u.undo() // lastEditAt reset to the zero value

	// Even a call "immediately after" (now) must not coalesce, since
	// undo explicitly resets lastEditAt to force a fresh group.
	u.record("c", time.Now())
	if len(u.stack) != 1 || u.stack[0] != "a" {
		t.Fatalf("stack after an edit right after undo = %v, want [\"a\"] (a fresh checkpoint, not coalesced)", u.stack)
	}
}
