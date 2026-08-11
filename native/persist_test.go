package native

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/elaous/opendocs/editor/model"
)

// TestMain overrides XDG_CONFIG_HOME for the whole native package's
// test binary, not just this file's own tests: RecordUndoPoint/Undo/
// Redo (doc.go) call persist() unconditionally as of Phase 27, so
// every pre-existing test in this package that already exercises them
// (interact_test.go, toolbar_formatting_test.go, findpanel_test.go,
// marginspanel_test.go, historypanel_test.go, and this file's own)
// would otherwise write real files under the actual test-running
// machine's real os.UserConfigDir() -- docDir's own doc comment
// documents this exact override mechanism as the intended way a test
// gets a fresh answer, but a single TestMain here covers every test in
// the package instead of touching each of those files individually to
// add its own t.Setenv.
func TestMain(m *testing.M) {
	os.Setenv("XDG_CONFIG_HOME", filepathJoinTemp())
	os.Exit(m.Run())
}

// filepathJoinTemp returns a fresh directory under the OS temp dir,
// unique per test-binary run (not per t.TempDir(), since TestMain has
// no *testing.T to call that on) -- os.MkdirTemp is the same
// underlying primitive t.TempDir() itself uses.
func filepathJoinTemp() string {
	dir, err := os.MkdirTemp("", "opendocs-native-test-config")
	if err != nil {
		panic(err)
	}
	return dir
}

// TestDocPathCreatesAndReturnsAConsistentPath confirms docPath resolves
// under the overridden XDG_CONFIG_HOME (not the real user's config
// dir), creates its own parent directory, and returns the identical
// path on a second call.
func TestDocPathCreatesAndReturnsAConsistentPath(t *testing.T) {
	p1, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	if filepath.Base(p1) != docFileName {
		t.Fatalf("docPath = %q, want a path ending in %q", p1, docFileName)
	}
	if _, err := os.Stat(filepath.Dir(p1)); err != nil {
		t.Fatalf("docPath's own parent directory wasn't created: %v", err)
	}
	p2, err := docPath()
	if err != nil {
		t.Fatalf("docPath (second call): %v", err)
	}
	if p1 != p2 {
		t.Fatalf("docPath returned different paths across calls: %q vs %q", p1, p2)
	}
}

// TestPersistWritesARealFileUnmarshalDocumentCanReadBack proves
// DocState.persist actually writes real, valid model.MarshalDocument
// output to disk -- not just that it returns a nil error -- by reading
// the file back through model.UnmarshalDocument and comparing the
// resulting document's own text against the original.
func TestPersistWritesARealFileUnmarshalDocumentCanReadBack(t *testing.T) {
	ds := NewDocState("persist-write-test")
	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" A second sentence.")

	if err := ds.persist(); err != nil {
		t.Fatalf("persist: %v", err)
	}

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() != ds.Doc.String() {
		t.Fatalf("persisted file round-trips to %q, want %q", got.String(), ds.Doc.String())
	}
}

// TestRecordUndoPointPersistsToDisk confirms RecordUndoPoint's own
// Phase 27 behavior still holds as of Phase 61's own debounce: a real
// edit still reaches disk without persist() being called directly --
// just via FlushPersistNow (mirroring the real app.DestroyEvent flush
// path, cmd/native/main.go) rather than immediately, since Phase 61
// made the actual write debounced (schedulePersist). See the new
// debounce-specific tests near the end of this file for the debounce
// window itself (not flushed immediately, flushed once
// PersistDebounceInterval elapses).
func TestRecordUndoPointPersistsToDisk(t *testing.T) {
	ds := NewDocState("record-persists-test")
	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" Recorded and persisted.")
	ds.RecordUndoPoint()
	ds.FlushPersistNow()

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() != ds.Doc.String() {
		t.Fatalf("disk content = %q after RecordUndoPoint, want %q", got.String(), ds.Doc.String())
	}
}

// TestLoadDocStateReadsBackPersistedContent proves LoadDocState's own
// success path end to end: persist a document with distinctive text
// under one *DocState, then confirm a wholly separate LoadDocState
// call returns that same real content -- not NewDocState's own
// unrelated seeded text -- and that its own undo history was seeded
// fresh at the loaded state, not inherited from the original
// DocState's own history: initUndo only sets history.Current as a
// baseline (mirroring NewDocState's own pre-seed-edit state), it never
// appends a History entry itself -- only a later Record call that
// actually changes the document does that (undo.go's own Record) -- so
// a freshly loaded DocState always starts with zero History entries,
// exactly like a freshly constructed NewDocState does before its own
// seed edit records anything.
func TestLoadDocStateReadsBackPersistedContent(t *testing.T) {
	const replica = "load-roundtrip-test"
	original := NewDocState(replica)
	original.Doc.ResetCursorTo(original.Doc.Len())
	original.Doc.Insert(" Distinctive persisted text.")
	original.RecordUndoPoint()
	original.FlushPersistNow() // RecordUndoPoint's own write is debounced as of Phase 61 -- force it through, same as TestRecordUndoPointPersistsToDisk

	loaded := LoadDocState(replica)
	if loaded.Doc.String() != original.Doc.String() {
		t.Fatalf("LoadDocState = %q, want %q", loaded.Doc.String(), original.Doc.String())
	}
	if len(loaded.History()) != 0 {
		t.Fatalf("LoadDocState's own History() has %d entries, want 0 (initUndo seeds Current only, not a History entry)", len(loaded.History()))
	}
}

// TestLoadDocStateFallsBackWhenNoFileExistsYet confirms LoadDocState's
// own "nothing persisted yet" path: pointed at a fresh, empty
// XDG_CONFIG_HOME (isolated per-test via t.Setenv, distinct from
// TestMain's own shared one, so no earlier test's own persisted file
// can leak in), it returns the identical seeded document NewDocState
// itself would produce.
func TestLoadDocStateFallsBackWhenNoFileExistsYet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	ds := LoadDocState("fresh-install-test")
	if got := ds.Doc.String(); got != "Hello from native!" {
		t.Fatalf("LoadDocState with no persisted file = %q, want NewDocState's own seeded text %q", got, "Hello from native!")
	}
}

// TestLoadDocStateFallsBackOnCorruptFile confirms a file that exists
// but doesn't parse (a partial write, disk corruption, a wholly
// unrelated file some other process left at the same path) is treated
// the same safe way as "no file at all" -- a working seeded document,
// not a crash or a silently empty one.
func TestLoadDocStateFallsBackOnCorruptFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	if err := os.WriteFile(path, []byte("not valid json at all"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	ds := LoadDocState("corrupt-file-test")
	if got := ds.Doc.String(); got != "Hello from native!" {
		t.Fatalf("LoadDocState with a corrupt file = %q, want NewDocState's own seeded text %q", got, "Hello from native!")
	}
}

// TestUndoRedoPersistTheRestoredStateNotTheStale that Undo/Redo's own
// new Phase 27 persist() call writes the state actually restored into
// memory, not whatever was on disk before the Undo/Redo -- proven by
// undoing a real edit and confirming disk now holds the pre-edit text.
func TestUndoRedoPersistTheRestoredStateNotTheStale(t *testing.T) {
	ds := NewDocState("undo-redo-persist-test")
	seeded := ds.Doc.String()

	// Sleeps past model.UndoState's own 700ms undoCoalesceWindow, the
	// same reason doc_test.go's own TestDocStateUndoRedoRevertsRealContent
	// has to: without it, this edit's own RecordUndoPoint call lands
	// within the same coalescing group as NewDocState's own seed-edit
	// checkpoint, so Undo would pop all the way back past the seed to
	// initUndo's own truly-blank starting state ("") instead of landing
	// on seeded text -- a real, correct coalescing property, not a bug,
	// but one this test has to sidestep the same way that one already
	// does.
	time.Sleep(750 * time.Millisecond)

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" Edit that will be undone.")
	ds.RecordUndoPoint()

	if !ds.Undo() {
		t.Fatal("Undo() = false, want true")
	}
	if ds.Doc.String() != seeded {
		t.Fatalf("in-memory Doc.String() after Undo = %q, want seed text %q", ds.Doc.String(), seeded)
	}

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() != seeded {
		t.Fatalf("disk content after Undo = %q, want seed text %q", got.String(), seeded)
	}
}

// TestRecordUndoPointDoesNotPersistImmediately proves task #107 Phase
// 61's own real debounce: right after RecordUndoPoint, persistPending
// is armed (schedulePersist ran) but the write itself hasn't happened
// yet -- disk still holds whatever was there before this specific
// edit, not this edit's own new content. Uses its own isolated
// XDG_CONFIG_HOME (unlike TestRecordUndoPointPersistsToDisk's own
// shared one) so no earlier test's own leftover file could confuse
// this specific before/after comparison.
func TestRecordUndoPointDoesNotPersistImmediately(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	ds := NewDocState("debounce-not-immediate-test")
	ds.FlushPersistNow() // land the seed edit first, so the assertion below is about *this* test's own edit specifically

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" Not yet on disk.")
	ds.RecordUndoPoint()

	if !ds.persistPending {
		t.Fatal("persistPending = false after RecordUndoPoint, want true (schedulePersist should have armed it)")
	}

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() == ds.Doc.String() {
		t.Fatal("disk content already matches the new edit right after RecordUndoPoint -- the write should still be debounced, not immediate")
	}
}

// TestFlushPersistIfDueWritesOnceIntervalElapses proves
// FlushPersistIfDue's own real interval gate: a no-op right up until
// PersistDebounceInterval has elapsed since the edit that armed it,
// then a real write exactly once it has.
func TestFlushPersistIfDueWritesOnceIntervalElapses(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	ds := NewDocState("flush-if-due-test")
	ds.FlushPersistNow()

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" Flushed once due.")
	ds.RecordUndoPoint()
	since := ds.persistSince

	ds.FlushPersistIfDue(since.Add(PersistDebounceInterval - time.Millisecond))
	if !ds.persistPending {
		t.Fatal("persistPending = false before the interval elapsed, want true (FlushPersistIfDue should still be a no-op)")
	}

	ds.FlushPersistIfDue(since.Add(PersistDebounceInterval))
	if ds.persistPending {
		t.Fatal("persistPending = true after the interval elapsed, want false (FlushPersistIfDue should have flushed)")
	}

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() != ds.Doc.String() {
		t.Fatalf("disk content = %q after FlushPersistIfDue with the interval elapsed, want %q", got.String(), ds.Doc.String())
	}
}

// TestFlushPersistNowWritesRegardlessOfInterval proves FlushPersistNow
// ignores PersistDebounceInterval entirely -- called with zero elapsed
// time since the edit, it still writes, mirroring the real
// app.DestroyEvent call site's own need to flush a just-armed pending
// write on an ordinary quit (cmd/native/main.go).
func TestFlushPersistNowWritesRegardlessOfInterval(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	ds := NewDocState("flush-now-test")
	ds.FlushPersistNow()

	ds.Doc.ResetCursorTo(ds.Doc.Len())
	ds.Doc.Insert(" Flushed immediately via FlushPersistNow.")
	ds.RecordUndoPoint()

	ds.FlushPersistNow()
	if ds.persistPending {
		t.Fatal("persistPending = true after FlushPersistNow, want false")
	}

	path, err := docPath()
	if err != nil {
		t.Fatalf("docPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got, err := model.UnmarshalDocument(string(data), "read-back")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if got.String() != ds.Doc.String() {
		t.Fatalf("disk content = %q after FlushPersistNow, want %q", got.String(), ds.Doc.String())
	}
}

// TestFlushPersistNowIsANoOpWithNothingPending proves FlushPersistNow
// never reaches persist() (which would panic against a zero-value
// DocState's own nil Doc, via model.MarshalDocument) when nothing is
// actually pending -- the early-return guard both FlushPersistIfDue
// and FlushPersistNow share.
func TestFlushPersistNowIsANoOpWithNothingPending(t *testing.T) {
	var ds DocState
	ds.FlushPersistNow()
}

// TestNextPersistWakeReturnsZeroWhenNothingPending mirrors
// GrammarLLMDebounceState.NextWake's own "nothing pending, no wake
// needed" case (grammar_test.go).
func TestNextPersistWakeReturnsZeroWhenNothingPending(t *testing.T) {
	var ds DocState
	if got := ds.NextPersistWake(); !got.IsZero() {
		t.Fatalf("NextPersistWake() = %v, want zero (nothing pending)", got)
	}
}

// TestNextPersistWakeReturnsSincePlusIntervalWhenPending proves
// NextPersistWake reports exactly when FlushPersistIfDue will next
// actually flush -- persistSince (schedulePersist's own timestamp)
// plus PersistDebounceInterval.
func TestNextPersistWakeReturnsSincePlusIntervalWhenPending(t *testing.T) {
	ds := &DocState{}
	ds.schedulePersist()
	want := ds.persistSince.Add(PersistDebounceInterval)
	if got := ds.NextPersistWake(); !got.Equal(want) {
		t.Fatalf("NextPersistWake() = %v, want %v", got, want)
	}
}
