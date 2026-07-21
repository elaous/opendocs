//go:build js && wasm

// undo.go is undomodel.go's browser-side glue: taking/restoring the
// whole-document JSON snapshots undoState's pure bookkeeping works
// with. See undomodel.go's own doc comment for why this is
// snapshot-based rather than teaching every mutating method its own
// inverse.
package editor

import "time"

// initUndo seeds ed.history with the freshly loaded document as its
// own starting checkpoint -- called once from main(), before any user
// edit, so the very first real edit's own record call has something
// to compare against instead of treating a blank "" as a valid prior
// state.
func (ed *editor) initUndo() {
	ed.history = &undoState{}
	if s, err := marshalDocument(ed.doc); err == nil {
		ed.history.current = s
	}
}

// recordUndoPoint snapshots ed.doc's current state into ed.history --
// called from save() (main.gox), already the one place every
// mutating action in this package reaches, so every edit gets undo
// coverage with no other call site needing to know undo exists at
// all.
func (ed *editor) recordUndoPoint() {
	if ed.history == nil {
		return
	}
	s, err := marshalDocument(ed.doc)
	if err != nil {
		return
	}
	ed.history.record(s, time.Now())
}

// undo/redo are the toolbar Undo/Redo buttons' and Ctrl/Cmd+Z's/
// Ctrl+Shift+Z's effect: pop the matching snapshot off ed.history and
// restore it, a no-op with nothing to undo/redo.
func (ed *editor) undo() {
	if ed.history == nil {
		return
	}
	if snapshot, ok := ed.history.undo(); ok {
		ed.restoreSnapshot(snapshot)
	}
}

func (ed *editor) redo() {
	if ed.history == nil {
		return
	}
	if snapshot, ok := ed.history.redo(); ok {
		ed.restoreSnapshot(snapshot)
	}
}

// restoreSnapshot replaces ed.doc wholesale with data (a JSON
// document snapshot from ed.history), reusing the current document's
// own replica identity so undo/redo doesn't disturb CRDT sync -- then
// repaints and flushes to LocalStorage immediately (flushSave, not
// save's own debounce: undo/redo is a single decisive action, not a
// typing burst that benefits from coalescing writes).
func (ed *editor) restoreSnapshot(data string) {
	d, err := unmarshalDocument(data, ed.doc.replica)
	if err != nil {
		return
	}
	ed.doc = d
	ed.redraw()
	ed.flushSave()
}
