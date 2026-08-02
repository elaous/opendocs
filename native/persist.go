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
// Deliberately out of scope: editor's own flushSave debounces its
// write behind a window.SetTimeout so a burst of keystrokes doesn't
// each trigger their own write -- native has no equivalent timer
// primitive wired up yet, so persist (below) instead does one
// synchronous write per call, called from every real mutation this
// package already tracks (RecordUndoPoint, and a successful Undo/Redo).
// Fine for a preview build editing one small document; worth
// debouncing once perf actually matters, the same "worth a go test
// -bench ... before it stops being fine" posture MOBILE.md's own
// testing section already takes with RenderDocument's per-frame
// relayout. model.AppConfig persistence (MOBILE.md's own Tier B item 6
// gap this phase left open) is a separate file, configpersist.go, as
// of task #107 Phase 59 -- this phase persists the document only.
package native

import (
	"os"
	"path/filepath"

	"github.com/elaous/OnDesign/editor/model"
)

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
