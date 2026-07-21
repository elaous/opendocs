// undomodel.go holds undo/redo's pure bookkeeping -- undo.go
// (wasm-only) is the thin glue that actually snapshots/restores
// ed.doc via marshalDocument/unmarshalDocument. Split the same way
// layoutmodel.go/layout.go and configmodel.go/config.go already are:
// no js/wasm dependency here, so it gets a plain native unit test.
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
package editor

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
type UndoState struct {
	stack      []string
	redoStack  []string
	current    string
	lastEditAt time.Time
}

// Record considers a fresh snapshot next taken at time now: a no-op if
// it's identical to the already-recorded current (nothing actually
// changed -- a toggle that ended up back where it started, say), a
// same-group coalesce if now falls within undoCoalesceWindow of the
// last edit (current is simply replaced, no new checkpoint pushed),
// or a fresh checkpoint otherwise -- pushing current onto stack
// (capped at maxUndoDepth, dropping the oldest) and clearing
// redoStack, since a new edit branches away from whatever redo
// history existed.
func (u *UndoState) Record(next string, now time.Time) {
	if next == u.current {
		return
	}
	coalescing := u.current != "" && !u.lastEditAt.IsZero() && now.Sub(u.lastEditAt) < undoCoalesceWindow
	if !coalescing {
		if u.current != "" {
			u.stack = append(u.stack, u.current)
			if len(u.stack) > maxUndoDepth {
				u.stack = u.stack[len(u.stack)-maxUndoDepth:]
			}
		}
		u.redoStack = nil
	}
	u.current = next
	u.lastEditAt = now
}

// Undo pops the most recent checkpoint (ok=false with nothing to
// Undo), pushes the pre-Undo current onto redoStack, and returns the
// popped snapshot for the caller to actually restore. Clears
// lastEditAt so the very next edit after an Undo always starts a
// fresh group rather than silently coalescing into whatever was
// happening before the Undo.
func (u *UndoState) Undo() (string, bool) {
	if len(u.stack) == 0 {
		return "", false
	}
	prev := u.stack[len(u.stack)-1]
	u.stack = u.stack[:len(u.stack)-1]
	u.redoStack = append(u.redoStack, u.current)
	u.current = prev
	u.lastEditAt = time.Time{}
	return prev, true
}

// Redo is undo's mirror: pops the most recently undone snapshot,
// pushes the pre-Redo current back onto stack, and returns the
// snapshot to restore.
func (u *UndoState) Redo() (string, bool) {
	if len(u.redoStack) == 0 {
		return "", false
	}
	next := u.redoStack[len(u.redoStack)-1]
	u.redoStack = u.redoStack[:len(u.redoStack)-1]
	u.stack = append(u.stack, u.current)
	u.current = next
	u.lastEditAt = time.Time{}
	return next, true
}
