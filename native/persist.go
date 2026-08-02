// persist.go adds native's own real disk persistence (task #107, Phase
// 27, MOBILE.md's own Tier C item 8) -- until now every launch started
// from NewDocState's one hardcoded seed edit, with nothing surviving a
// restart. Native has real disk access (unlike the browser sandbox
// editor/storage's own LocalStorage/IndexedDB/Remote adapters exist
// to work around), so this is deliberately simpler than the web
// build's own flushSave: a plain JSON file via the same
// model.MarshalDocument/model.UnmarshalDocument round-trip DocState's
// own Undo/Redo snapshots already use, written with os.WriteFile, no
// new storage adapter of its own (editor/storage's three concrete
// backends are wasm-only anyway -- confirmed by browser.go's own
// "//go:build js && wasm" tag -- so none of them are importable here
// regardless).
//
// model.AppConfig persistence (this phase's own originally-left-open
// gap) is a separate file, configpersist.go, as of task #107 Phase 59
// -- this file persists the document only.
//
// As of task #107 Phase 61, RecordUndoPoint's own write is debounced
// (PersistDebounceInterval/schedulePersist/FlushPersistIfDue below) --
// editor's own flushSave debounces its write behind a window.SetTimeout
// so a burst of keystrokes doesn't each trigger their own write; native
// has no window.SetTimeout of its own, so this mirrors the same
// Touch/Ready/NextWake shape grammar.go's own GrammarLLMDebounceState
// already established for a different real debounce (arm a pending
// flag/timestamp from wherever the real event happens -- RecordUndoPoint,
// which has no gtx of its own, so it uses time.Now() directly, the same
// way undo.go's own coalescing already does -- and let cmd/native/
// main.go's own frame loop poll+flush it, threading gtx.Now through the
// same way grammarDebounce.Ready(gtx.Now) already does). Undo/Redo keep
// writing immediately (persistNow, doc.go) rather than debouncing --
// see Undo's own doc comment for why that's deliberate, not an
// inconsistency.
package native

import (
	"os"
	"path/filepath"
	"time"

	"github.com/elaous/OnDesign/editor/model"
)

// PersistDebounceInterval is how long RecordUndoPoint's own debounced
// disk write waits after the most recent real edit before actually
// writing -- long enough that a fast typing burst batches into one
// real write instead of one per keystroke (BenchmarkPersist's own
// ~30ms/op figure, task #107 Phase 60, is a real, measured cost worth
// not paying on every single character), short enough that a crash or
// force-quit mid-burst only ever loses a fraction of a second of
// typing, not arbitrarily much -- and FlushPersistNow (below) closes
// even that gap for an ordinary quit. Named as a const, not a literal,
// for the same reason GrammarLLMDebounceInterval is: a test can
// reference the exact value a real caller uses without duplicating the
// number.
const PersistDebounceInterval = 500 * time.Millisecond

// docFileName is the single hardcoded document this preview build
// persists -- native has no document manager of its own yet (task #81
// is wasm-only), so there's exactly one document, the same footing
// NewDocState's own single hardcoded replica ("native") already
// stands on.
const docFileName = "document.json"

// docDir resolves the directory persist.go's own file lives in:
// os.UserConfigDir() (respecting $XDG_CONFIG_HOME on Linux, the
// platform-appropriate equivalent elsewhere) joined with
// "ondesign-native", created if it doesn't exist yet. A function, not
// a package-level var, so a test can override HOME/XDG_CONFIG_HOME in
// its own environment and get a fresh answer each call rather than one
// resolved at package-init time.
func docDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "ondesign-native")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// docPath resolves the full path to the persisted document file.
func docPath() (string, error) {
	dir, err := docDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, docFileName), nil
}

// persist writes ds.Doc's current state to disk, via a temp file plus
// os.Rename rather than a direct os.WriteFile to the final path -- a
// process killed mid-write (a crash, a force-quit) leaves the old file
// intact rather than a torn, half-written one, since Rename is atomic
// on every platform this targets (POSIX rename(2); Windows'
// MoveFileEx via os.Rename is documented to replace atomically too).
// Best-effort: errors are returned to the caller, who (per this file's
// own callers in doc.go) logs and otherwise ignores them -- a failed
// disk write shouldn't block the edit that triggered it from taking
// effect in memory, the same posture editor's own flushSave takes
// (handleSaveFailure falls back rather than reverting the edit).
func (ds *DocState) persist() error {
	s, err := model.MarshalDocument(ds.Doc)
	if err != nil {
		return err
	}
	path, err := docPath()
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(s), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// persistNow writes immediately and clears any pending debounced write
// -- Undo/Redo's own real call site (doc.go), and the shared core
// FlushPersistIfDue/FlushPersistNow both delegate to below. Clearing
// persistPending here (not just calling persist()) matters: without
// it, a debounced write already scheduled by an earlier RecordUndoPoint
// call would still fire later and redundantly re-write the identical
// content this call just wrote, wasted work though not a correctness
// bug.
func (ds *DocState) persistNow() {
	ds.persistPending = false
	ds.persist()
}

// schedulePersist arms RecordUndoPoint's own debounced disk write
// (task #107, Phase 61) -- restarts the debounce window every time
// it's called while a burst of edits is still in progress, mirroring
// GrammarLLMDebounceState.Touch's own "restart on every real change"
// shape (grammar.go). Uses time.Now() directly, not a threaded-in
// gtx.Now, since RecordUndoPoint (its only real caller) has no
// layout.Context of its own to read one from -- the same reasoning
// this file's own sibling, undo.go's coalescing window, already
// accepts for calling time.Now() directly.
func (ds *DocState) schedulePersist() {
	ds.persistPending = true
	ds.persistSince = time.Now()
}

// FlushPersistIfDue writes ds.Doc to disk if a debounced write is
// pending and PersistDebounceInterval has elapsed since the most
// recent real edit -- call every frame from cmd/native/main.go's own
// frame loop. Cheap on every frame this isn't due (a bool check plus a
// time comparison), the same "cheap, no separate invalidation path"
// shape canvas.SetSpellCheck/SetFindMatches's own every-frame call
// sites already establish -- only the (rare, debounced) actually-due
// frame pays a real disk write. now is the caller's own gtx.Now, not
// time.Now(), the same "Gio's own recommended frame-relative clock"
// reasoning grammarDebounce.Ready(gtx.Now)'s own call site already
// gives.
func (ds *DocState) FlushPersistIfDue(now time.Time) {
	if !ds.persistPending || now.Sub(ds.persistSince) < PersistDebounceInterval {
		return
	}
	ds.persistNow()
}

// NextPersistWake reports when cmd/native/main.go's own
// gtx.Execute(op.InvalidateCmd{...}) should next wake the frame loop to
// re-check FlushPersistIfDue -- the zero Time if nothing is pending
// right now (no wake needed), mirroring GrammarLLMDebounceState.NextWake's
// own identical contract.
func (ds *DocState) NextPersistWake() time.Time {
	if !ds.persistPending {
		return time.Time{}
	}
	return ds.persistSince.Add(PersistDebounceInterval)
}

// FlushPersistNow writes immediately if a debounced write is still
// pending, ignoring PersistDebounceInterval entirely -- call once from
// cmd/native/main.go's own app.DestroyEvent case so quitting the app
// within the debounce window of the most recent keystroke never
// silently drops it: without this, closing the window less than
// PersistDebounceInterval after the last edit would exit the process
// before FlushPersistIfDue's own next scheduled check ever ran, losing
// whatever hadn't been flushed yet.
func (ds *DocState) FlushPersistNow() {
	if !ds.persistPending {
		return
	}
	ds.persistNow()
}

// LoadDocState resolves persist's own file under replica and, if it
// exists and parses, returns a *DocState built from its real saved
// content -- undo history seeded at that loaded state (initUndo,
// mirroring NewDocState's own call) so Undo has nothing earlier than
// the file's own content to revert to, matching editor's own
// loadDocument posture (a reload always starts a fresh undo history,
// not a persisted one). Falls back to NewDocState(replica)'s own
// seeded-edit document -- covering both "no file yet" (a fresh
// install, os.ReadFile's own os.IsNotExist) and "file exists but is
// unreadable/corrupt" (a partial write from a wholly different
// process, disk corruption) with the same safe default, since a
// fresh seeded document beats refusing to start at all.
func LoadDocState(replica string) *DocState {
	path, err := docPath()
	if err != nil {
		return NewDocState(replica)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return NewDocState(replica)
	}
	d, err := model.UnmarshalDocument(string(data), replica)
	if err != nil {
		return NewDocState(replica)
	}
	ds := &DocState{Doc: d}
	ds.initUndo()
	return ds
}
