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

func TestUndoStateRecordAppendsOneHistoryEntryPerCheckpoint(t *testing.T) {
	u := &UndoState{Current: "a", lastEditAt: time.Now().Add(-2 * undoCoalesceWindow)}
	u.Record("b", time.Now())
	if len(u.History) != 1 {
		t.Fatalf("history after one fresh checkpoint = %v, want 1 entry", u.History)
	}
	if u.History[0].Description == "" {
		t.Fatalf("history entry has no description")
	}
	if u.History[0].At.IsZero() {
		t.Fatalf("history entry has a zero timestamp")
	}
}

func TestUndoStateRecordFirstEverEditLogsNoHistory(t *testing.T) {
	// Same "nothing to compare against yet" rule Stack itself follows.
	u := &UndoState{}
	u.Record("a", time.Now())
	if len(u.History) != 0 {
		t.Fatalf("history after the very first edit = %v, want empty", u.History)
	}
}

func TestUndoStateRecordCoalescingUpdatesLastHistoryEntryInPlace(t *testing.T) {
	now := time.Now()
	u := &UndoState{Current: "a", lastEditAt: now.Add(-2 * undoCoalesceWindow)}
	u.Record("ab", now) // fresh checkpoint: "a" -> "ab"
	if len(u.History) != 1 {
		t.Fatalf("history after the seeding checkpoint = %v, want 1 entry", u.History)
	}
	first := u.History[0]

	u.Record("abc", now.Add(undoCoalesceWindow/2)) // coalesces
	if len(u.History) != 1 {
		t.Fatalf("history after a coalescing edit = %v, want still 1 entry (updated in place)", u.History)
	}
	if u.History[0].At.Equal(first.At) {
		t.Fatalf("history entry's own timestamp wasn't bumped by the coalescing edit")
	}
}

func TestUndoStateUndoMovesHistoryEntryToRedoHistory(t *testing.T) {
	u := &UndoState{Current: "a"}
	past := time.Now().Add(-2 * undoCoalesceWindow)
	u.Record("b", past)
	if len(u.History) != 1 {
		t.Fatalf("history before undo = %v, want 1 entry", u.History)
	}

	u.Undo()
	if len(u.History) != 0 {
		t.Fatalf("history after undo = %v, want empty (the undone edit's entry moved to redoHistory)", u.History)
	}
	if len(u.RedoHistory) != 1 {
		t.Fatalf("redoHistory after undo = %v, want 1 entry", u.RedoHistory)
	}

	u.Redo()
	if len(u.History) != 1 {
		t.Fatalf("history after redo = %v, want 1 entry (moved back from redoHistory)", u.History)
	}
	if len(u.RedoHistory) != 0 {
		t.Fatalf("redoHistory after redo = %v, want empty", u.RedoHistory)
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
