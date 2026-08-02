// doc.go is native's first genuinely real application state -- not
// plumbing that only logs which id fired, but an actual
// *model.Document plus a real *model.UndoState behind it, so
// Toolbar's real "toolbar-undo"/"toolbar-redo" buttons can revert and
// reapply a real edit instead of just proving their own click fires.
//
// editor/model carries no "//go:build js" tag anywhere (confirmed by
// grepping all 110 of its files) -- it's pure, portable Go, so it
// imports into this module exactly like editor/ui already does,
// without pulling gioui.org's own wasm-only dependents along.
//
// DocState's own initUndo/RecordUndoPoint/undo/redo/restoreSnapshot
// mirror editor/undo.go's real wasm-only glue method for method (same
// names, same shape) rather than reinventing the integration -- see
// that file's own doc comments for why each step is shaped the way it
// is (snapshot-based undo, current document's own replica identity
// reused on restore, etc). The one deliberate difference: native has
// no save()/autosave call site to hang RecordUndoPoint off yet, so
// NewDocState calls it directly around the one seed edit it performs.
//
// As of Phase 27 (persist.go), RecordUndoPoint/Undo/Redo also persist
// ds.Doc to a real file on disk -- see persist.go's own doc comment.
package native

import (
	"time"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// DocState is native's real document plus its real undo history --
// there's exactly one, created once in cmd/native/main.go's own run().
type DocState struct {
	Doc     *model.Document
	history *model.UndoState

	// sync/syncClient (task #107, Phase 45) are nil unless EnableSync
	// was called -- the same opt-in-only posture editor/main.gox.go's
	// own ed.docSync/ed.syncURL take (nil there until the page's own
	// URL carries ?sync=), so a solo user pays no extra allocation,
	// network call, or CRDT bookkeeping at all. See sync.go's own doc
	// comment for the fuller design.
	sync       *model.DocSync
	syncClient *SyncClient
	// Peers is the last real []model.PresencePeer SyncTick fetched --
	// exported so cmd/native/main.go can hand it straight to
	// GioCanvas.SetPeers (task #107, Phase 43) every frame, the same
	// way editor/main.gox.go's own ed.peers feeds drawPeerCursors.
	// nil until the first successful SyncTick.
	Peers []model.PresencePeer

	// grammarClient (task #107, Phase 46) is nil unless EnableGrammarLLM
	// was called -- the same opt-in-only posture sync/syncClient just
	// above already take. GrammarLLMIssues is the last real
	// []model.GrammarIssue GrammarLLMCheck fetched, exported so
	// render_document.go's own squiggle pass can read it directly the
	// same way canvas.peers/canvas.spell already feed their own passes
	// (see grammar.go's own doc comment for the fuller design). nil
	// until the first successful GrammarLLMCheck.
	grammarClient    *GrammarClient
	GrammarLLMIssues []model.GrammarIssue

	// persistPending/persistSince (task #107, Phase 61) track
	// RecordUndoPoint's own debounced disk write -- see persist.go's
	// own PersistDebounceInterval/FlushPersistIfDue doc comments for
	// the full design. persistPending false means nothing's waiting to
	// be written; persistSince is only meaningful while it's true.
	persistPending bool
	persistSince   time.Time
}

// NewDocState creates a real document under the given replica identity
// (see model.NewDocumentWithReplica's own doc comment for why replica
// must be unique -- "native" is fine here since exactly one native
// window exists per process), seeds undo history against its initial
// (empty) state, then performs one real edit -- inserting a sentence
// of real text through the real Document.Insert path -- and records it
// as a genuine undo checkpoint, so the toolbar's real Undo button has
// something real to revert on the very first frame.
func NewDocState(replica string) *DocState {
	ds := &DocState{Doc: model.NewDocumentWithReplica(replica)}
	ds.initUndo()
	ds.Doc.Insert("Hello from native!")
	ds.RecordUndoPoint()
	return ds
}

// initUndo mirrors editor's own (*editor).initUndo: seed history with
// the document's own starting state as its checkpoint, so the first
// real RecordUndoPoint call has something to compare against instead
// of treating a blank "" as a valid prior state.
func (ds *DocState) initUndo() {
	ds.history = &model.UndoState{}
	if s, err := model.MarshalDocument(ds.Doc); err == nil {
		ds.history.Current = s
	}
}

// RecordUndoPoint mirrors editor's own (*editor).recordUndoPoint --
// exported here (unlike that wasm-only method) since cmd/native/
// main.go, a separate package, is now the caller that wires it to
// real per-keystroke/per-toolbar-click edits (task #107, Phase 20),
// not just NewDocState's own one seeded edit. As of Phase 27 it also
// persisted ds.Doc to disk on every single call; as of task #107 Phase
// 61 that write is debounced (schedulePersist, persist.go) rather than
// synchronous and immediate -- mirroring editor's own save() calling
// recordUndoPoint() then (debounced) flushSave(), the real gap
// persist.go's own doc comment used to disclose (BenchmarkPersist,
// Phase 60, measured the real cost this was paying on every keystroke:
// ~30ms/op for a realistic document, blocking the UI thread on every
// single character typed).
func (ds *DocState) RecordUndoPoint() {
	if ds.history == nil {
		return
	}
	s, err := model.MarshalDocument(ds.Doc)
	if err != nil {
		return
	}
	ds.history.Record(s, time.Now())
	ds.schedulePersist()
}

// Undo mirrors editor's own (*editor).undo: pop the matching snapshot
// off history and restore it, a no-op with nothing to undo. Returns
// whether it actually did anything, so a caller can decide whether a
// repaint is worth triggering. Persists immediately (persistNow, not
// schedulePersist) -- unlike RecordUndoPoint, Undo only ever fires from
// a real, deliberate, infrequent user action (a toolbar click), never
// in a rapid per-keystroke burst, so there's no real write-storm to
// debounce here, and writing the restored state to disk right away
// matches what a user just explicitly asked for landing immediately,
// not batched behind an unrelated typing-debounce window.
func (ds *DocState) Undo() bool {
	if ds.history == nil {
		return false
	}
	snapshot, ok := ds.history.Undo()
	if !ok {
		return false
	}
	if !ds.restoreSnapshot(snapshot) {
		return false
	}
	ds.persistNow()
	return true
}

// Redo mirrors editor's own (*editor).redo -- see Undo's own doc
// comment for why this persists immediately rather than debouncing.
func (ds *DocState) Redo() bool {
	if ds.history == nil {
		return false
	}
	snapshot, ok := ds.history.Redo()
	if !ok {
		return false
	}
	if !ds.restoreSnapshot(snapshot) {
		return false
	}
	ds.persistNow()
	return true
}

// History returns ds's own command-history entries (task #118), newest
// last, matching editor/model.UndoState.History's own append order --
// nil if ds.history hasn't been seeded (initUndo always seeds it in
// NewDocState, so in practice this is only nil for a *DocState
// constructed some other way). Exported for native/historypanel.go's
// own HistoryPanelNode, which needs real entries to render, not the
// underlying *model.UndoState itself.
func (ds *DocState) History() []model.HistoryEntry {
	if ds.history == nil {
		return nil
	}
	return ds.history.History
}

// restoreSnapshot mirrors editor's own (*editor).restoreSnapshot:
// replace ds.Doc wholesale with data, reusing the current document's
// own replica identity so undo/redo doesn't disturb CRDT sync. Unlike
// the real browser glue, there's no redraw() of native's own to call
// here -- the caller (cmd/native/main.go) already repaints every
// frame. persist() is also the caller's job, not this function's own
// (Undo/Redo call it after a successful restore) -- restoreSnapshot
// stays the same plain in-memory swap Phase 15 gave it.
func (ds *DocState) restoreSnapshot(data string) bool {
	d, err := model.UnmarshalDocument(data, ds.Doc.Replica)
	if err != nil {
		return false
	}
	ds.Doc = d
	return true
}

// StatusLineNode builds a small, deliberately native-only node showing
// ds.Doc's own live text -- not a real editor/ui/*.gox component (no
// .gox source in this repo shows raw document text as a standalone
// line; the real app renders it on the canvas via main.gox's own
// Context2D drawing, which native doesn't attempt yet), so it's built
// directly with gox.El/gox.Text rather than borrowed from ui, keeping
// it clearly separate from the real, unmodified component tree
// RenderToolbar/RenderOutlinePanel mount. Exists purely so a real
// Undo/Redo click's own effect is visible on screen at all.
func (ds *DocState) StatusLineNode() gox.Node {
	return gox.El("div", []gox.Attr{gox.A("id", "native-doc-status")},
		gox.Text("Document: "+ds.Doc.String()),
	)
}

// RenderStatusLine lays out ds.StatusLineNode() via r.
func (ds *DocState) RenderStatusLine(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, ds.StatusLineNode())
}
