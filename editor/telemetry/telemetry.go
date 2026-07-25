// Package telemetry is task #178's own opt-in, command-only telemetry
// client: which fixed-identifier commands fired and how many times,
// batched over a coarse interval, never raw keystrokes, selection,
// document content, a document's own ID/filename/tags, or the
// authenticated identity task #141's sign-in system establishes.
// Genuinely independent of editor's own model/document types -- a
// Recorder only ever sees command identifiers, nothing document-
// shaped -- split the same way grammarllm splits itself: telemetry.go
// (pure counting logic, no js/wasm dependency, natively unit-testable)
// and fetch.go (the actual browser.FetchOpts call).
package telemetry

import "time"

// Commands is the fixed, exhaustive allowlist of command identifiers
// this package will ever report -- a structural constraint Record
// enforces itself (silently dropping anything not listed here), not
// just a documented intention, the same way comment.go's own
// CommentID-per-character field is a real constraint rather than a
// policy note. Deliberately small and hand-curated rather than
// derived from every button id in the app: model.CommandOrder's own
// ~20 keybinding-dispatched commands (bold, undo, selectAll, ...),
// plus the handful of toolbar-only actions the roadmap's own examples
// call out (insertTable, the export formats) that never go through
// the keybinding registry.
var Commands = map[string]bool{
	"selectAll":            true,
	"bold":                 true,
	"italic":               true,
	"underline":            true,
	"superscript":          true,
	"subscript":            true,
	"clearFormatting":      true,
	"copyFormat":           true,
	"uppercase":            true,
	"lowercase":            true,
	"undo":                 true,
	"redo":                 true,
	"openFindPanel":        true,
	"moveLineUp":           true,
	"moveLineDown":         true,
	"duplicateLine":        true,
	"addCursorsToLineEnds": true,
	"selectNextOccurrence": true,
	"selectAllOccurrences": true,
	"insertTable":          true,
	"export-txt":           true,
	"export-html":          true,
	"export-rtf":           true,
	"export-epub":          true,
	"export-pdf":           true,
	"export-docx":          true,
	"export-md":            true,
	"export-brf":           true,
}

// IsCommand reports whether id is on the fixed Commands allowlist.
func IsCommand(id string) bool {
	return Commands[id]
}

// Payload is the entire wire shape a Recorder ever produces --
// command identifiers and counts, plus the coarse interval they were
// counted over. No document content, no document identity, no user
// identity: those fields simply don't exist on this type, so there's
// nothing for a caller to accidentally populate.
type Payload struct {
	IntervalStart time.Time      `json:"intervalStart"`
	IntervalEnd   time.Time      `json:"intervalEnd"`
	Commands      map[string]int `json:"commands"`
}

// Recorder accumulates command counts between flushes -- pure
// in-memory counting, no I/O, safe to construct and exercise in a
// native test with no browser involved. Not safe for concurrent use
// without external locking, the same single-goroutine-at-a-time
// assumption every other *editor field mutation in this codebase
// already makes (the wasm runtime's own single JS event loop).
type Recorder struct {
	start    time.Time
	commands map[string]int
}

// NewRecorder starts a fresh accumulation window at now.
func NewRecorder(now time.Time) *Recorder {
	return &Recorder{start: now, commands: map[string]int{}}
}

// Record increments command's own count for the current window,
// silently ignoring anything not on the Commands allowlist -- this
// check, not caller discipline, is what actually keeps an arbitrary
// string from ever reaching a Payload.
func (r *Recorder) Record(command string) {
	if !IsCommand(command) {
		return
	}
	r.commands[command]++
}

// Flush returns the window's accumulated Payload and starts a fresh
// one beginning at now. ok is false (Payload is the zero value) when
// nothing was recorded since the last Flush, so a caller can skip an
// empty POST entirely rather than sending a payload with no commands
// in it.
func (r *Recorder) Flush(now time.Time) (payload Payload, ok bool) {
	if len(r.commands) == 0 {
		return Payload{}, false
	}
	payload = Payload{
		IntervalStart: r.start,
		IntervalEnd:   now,
		Commands:      r.commands,
	}
	r.start = now
	r.commands = map[string]int{}
	return payload, true
}
