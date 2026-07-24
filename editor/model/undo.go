// undo.go (this file, in editor/model) holds undo/redo's pure
// bookkeeping -- editor's own undo.go (wasm-only) is the thin glue
// that actually snapshots/restores ed.doc via marshalDocument/
// unmarshalDocument. Split the same way layout.go and config.go are
// each split between editor/model and editor: no js/wasm dependency
// here, so it gets a plain native unit test.
//
// Snapshot-based, not command/operation-based: rather than teaching
// every one of this package's dozens of document-mutating methods to
// record its own inverse, undo works off whole-document JSON
// snapshots (the same serialization autosave already uses) taken
// after each meaningful edit. This trades a little memory (one
// serialized copy of the document per undo step, capped at
// maxUndoDepth) for touching zero existing call sites: main.gox's
// save() -- already called after every mutating action, no exception
// -- is the one place that calls record, so every edit gets undo
// coverage automatically rather than requiring each new mutating
// method to remember to wire itself in.
package model

import "time"

// undoCoalesceWindow groups edits into one undo step if they land
// within this long of each other -- so a fast typist's whole burst
// undoes in one step, not one keystroke at a time, the same coarse
// granularity most editors' own undo has. Deliberately time-based
// only, not aware of *what* changed (an Enter press within the window
// coalesces with the typing around it same as any other character) --
// a documented simplification, not an attempt at Word/Docs' own more
// elaborate boundary rules.
const undoCoalesceWindow = 700 * time.Millisecond

// maxUndoDepth bounds how many checkpoints accumulate -- otherwise an
// editing session with no reload would grow the undo stack (and the
// memory each string snapshot costs) without limit.
const maxUndoDepth = 100

// UndoState is the undo/redo stacks plus enough bookkeeping to decide
// whether a new snapshot coalesces into the in-progress edit group or
// starts a fresh checkpoint. current is always the most recently
// recorded snapshot (the document's own state as of the last call to
// record, undo, or redo) -- callers restore *stack/redoStack*
// entries, never current itself.
//
// History (task #118) rides this exact same call site -- see
// history.go's own doc comment for why -- one entry per real
// checkpoint, index-aligned with Stack: groupStart holds the snapshot
// a coalescing group started from, so a rapid burst of edits (which
// share one Stack/History entry, same as undo already coalesces them)
// gets one description covering the group's own net effect, not just
// its first keystroke.
type UndoState struct {
	Stack       []string
	RedoStack   []string
	Current     string
	History     []HistoryEntry
	RedoHistory []HistoryEntry
	lastEditAt  time.Time
	groupStart  string
}

// Record considers a fresh snapshot next taken at time now: a no-op if
// it's identical to the already-recorded current (nothing actually
// changed -- a toggle that ended up back where it started, say), a
// same-group coalesce if now falls within undoCoalesceWindow of the
// last edit (current is simply replaced, no new checkpoint pushed --
// History's own last entry is instead re-described against the
// group's own start and its timestamp bumped to now, so it reflects
// the whole burst once it settles), or a fresh checkpoint otherwise --
// pushing current onto stack (capped at maxUndoDepth, dropping the
// oldest) and clearing redoStack, since a new edit branches away from
// whatever redo history existed.
func (u *UndoState) Record(next string, now time.Time) {
	if next == u.Current {
		return
	}
	coalescing := u.Current != "" && !u.lastEditAt.IsZero() && now.Sub(u.lastEditAt) < undoCoalesceWindow
	if coalescing {
		if m := len(u.History); m > 0 {
			u.History[m-1] = HistoryEntry{Description: DescribeChange(u.groupStart, next), At: now}
		}
	} else {
		if u.Current != "" {
			u.Stack = append(u.Stack, u.Current)
			if len(u.Stack) > maxUndoDepth {
				u.Stack = u.Stack[len(u.Stack)-maxUndoDepth:]
			}
			u.History = append(u.History, HistoryEntry{Description: DescribeChange(u.Current, next), At: now})
			if len(u.History) > maxUndoDepth {
				u.History = u.History[len(u.History)-maxUndoDepth:]
			}
		}
		u.groupStart = u.Current
		u.RedoStack = nil
	}
	u.Current = next
	u.lastEditAt = now
}

// Undo pops the most recent checkpoint (ok=false with nothing to
// Undo), pushes the pre-Undo current onto redoStack, and returns the
// popped snapshot for the caller to actually restore. Clears
// lastEditAt so the very next edit after an Undo always starts a
// fresh group rather than silently coalescing into whatever was
// happening before the Undo. History's own last entry (the
// description of the checkpoint being undone) moves to RedoHistory in
// lockstep with Stack/RedoStack, so an undone edit stops appearing in
// the history panel until/unless Redo brings it back -- History and
// Stack are always the same length (both only ever grow together, in
// Record's own non-coalescing branch), so this pop is always safe.
func (u *UndoState) Undo() (string, bool) {
	if len(u.Stack) == 0 {
		return "", false
	}
	prev := u.Stack[len(u.Stack)-1]
	u.Stack = u.Stack[:len(u.Stack)-1]
	u.RedoStack = append(u.RedoStack, u.Current)
	if m := len(u.History); m > 0 {
		u.RedoHistory = append(u.RedoHistory, u.History[m-1])
		u.History = u.History[:m-1]
	}
	u.Current = prev
	u.lastEditAt = time.Time{}
	return prev, true
}

// Redo is undo's mirror: pops the most recently undone snapshot,
// pushes the pre-Redo current back onto stack, and returns the
// snapshot to restore -- RedoHistory's own tail moves back onto
// History the same way.
func (u *UndoState) Redo() (string, bool) {
	if len(u.RedoStack) == 0 {
		return "", false
	}
	next := u.RedoStack[len(u.RedoStack)-1]
	u.RedoStack = u.RedoStack[:len(u.RedoStack)-1]
	u.Stack = append(u.Stack, u.Current)
	if m := len(u.RedoHistory); m > 0 {
		u.History = append(u.History, u.RedoHistory[m-1])
		u.RedoHistory = u.RedoHistory[:m-1]
	}
	u.Current = next
	u.lastEditAt = time.Time{}
	return next, true
}
