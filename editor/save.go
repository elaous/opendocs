//go:build js && wasm

// save.go is the browser-side half of autosave/save-status: the debounced save() -> flushSave() pipeline, retry-on-failure handling, and #save-status text. Split out of main.gox (task: reduce main.gox's own size) -- no behavior change, same package, just its own file.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/storage"
)

const (
	saveStatusPending  = "Saving…"
	saveStatusSaved    = "Saved"
	saveStatusFallback = "Not saved -- using local backup"
	saveStatusFailed   = "Not saved -- edits may be lost"
)

// saveRetryDelayMs is how often flushSave retries the real configured
// backend once saveFallbackActive is true -- short enough that a
// reconnect (the network coming back, docstore restarting) recovers
// within a few seconds without the user needing to type anything to
// trigger a fresh save() debounce themselves.
const saveRetryDelayMs = 5000

// save marks the document dirty and (re)starts the autosave debounce
// timer, called after every mutating action exactly as before -- but
// no longer writes to LocalStorage synchronously. Restarting the
// timer on every call (rather than letting an already-pending one run
// its course) is what makes this a true debounce: a burst of
// keystrokes keeps pushing the actual write ed.autosaveDelayMs further
// out until typing actually stops. flushSave (called here once the
// timer fires, and directly from the beforeunload handler wire sets
// up) is the one place that actually touches LocalStorage.
func (ed *editor) save() {
	ed.recordUndoPoint()
	ed.setSaveStatus(saveStatusPending)
	// A fresh edit's own debounce below will reach flushSave on its
	// own shortly -- no need for scheduleSaveRetry's separate timer to
	// also fire and race it with a redundant concurrent Save call.
	ed.cancelSaveRetryTimer()
	window := browser.Window()
	if ed.saveTimerActive {
		window.ClearTimeout(ed.saveTimerID)
	}
	ed.saveTimerActive = true
	ed.saveTimerID = window.SetTimeout(func() {
		ed.saveTimerActive = false
		ed.flushSave()
	}, ed.autosaveDelayMs)
}

// flushSave writes the document through the configured storage
// adapter immediately, bypassing whatever's left of save()'s debounce
// delay -- used once the debounce timer itself fires, again by
// scheduleSaveRetry while a previous attempt is still failing, and
// again by the beforeunload handler as a last-few-keystrokes safety
// net for a tab closing mid-debounce.
//
// The actual Save call runs in its own goroutine rather than blocking
// this one directly: flushSave is always reached from a JS-callback
// goroutine (window.SetTimeout's, or beforeunload's), and a backend
// whose Save blocks on a real channel (IndexedDB, Remote -- unlike
// LocalStorage's genuinely synchronous Set) deadlocks the whole WASM
// runtime if that blocking happens directly in the callback goroutine
// itself, once main's own goroutine has already reached its terminal
// select{} -- confirmed by reproducing "fatal error: all goroutines
// are asleep" with browser.OpenDatabase called directly from a
// SetTimeout/click callback, and confirmed fixed by moving the
// blocking call into its own goroutine instead (matching the pattern
// the image-insert file-read handler already uses). A plain function
// call, not a method value, so the marshaled bytes are captured once
// up front rather than racing a later edit to ed.doc.
//
// Task #161: a non-nil error from the configured backend (the
// network's down, docstore/remote is unreachable, a quota exceeded)
// used to be silently discarded here, showing "Saved" regardless --
// see docs/ROADMAP.md's own former writeup of this exact gap. It now
// falls back to a plain LocalStorageAdapter (handleSaveFailure) and
// reports a status that actually says so.
func (ed *editor) flushSave() {
	s, err := model.MarshalDocument(ed.doc)
	if err != nil {
		ed.setSaveStatus(saveStatusSaved)
		return
	}
	data := []byte(s)
	backend := ed.storage
	docID := ed.docID
	go func() {
		if err := backend.Save(docID, data); err != nil {
			ed.handleSaveFailure(docID, data)
			return
		}
		ed.handleSaveSuccess()
	}()
}

// handleSaveSuccess clears any prior fallback state (canceling its own
// retry timer, if one was running) and reports the normal "Saved"
// status.
func (ed *editor) handleSaveSuccess() {
	if ed.saveFallbackActive {
		ed.saveFallbackActive = false
		ed.cancelSaveRetryTimer()
	}
	ed.setSaveStatus(saveStatusSaved)
}

// handleSaveFailure is flushSave's own error path: writes the same
// bytes the real backend just rejected to a plain LocalStorageAdapter
// instead -- always available regardless of which backend is actually
// configured, the same "local is the universal backstop" reasoning
// storage.DefaultBackend's own doc comment already gives for defaulting
// to it in the first place. Reports which of two distinct failure
// states this is (saveStatusFallback if the local write itself
// succeeded, the more severe saveStatusFailed if even that failed --
// a full disk/quota on top of the primary backend being down, rare but
// real) and arms scheduleSaveRetry either way, so a transient primary-
// backend failure recovers on its own once conditions improve.
//
// Deliberately v1-scoped: how this interacts with the opt-in CRDT
// sync path (?sync=, a different replication mechanism from
// storage.Save entirely) if both are active on the same document, and
// flagging a local-fallback write so a later reconnect can tell "this
// local copy is newer than the remote" apart from an ordinary save,
// are both still open -- see docs/ROADMAP.md's own entry.
func (ed *editor) handleSaveFailure(docID string, data []byte) {
	fallback := storage.LocalStorageAdapter{}
	if err := fallback.Save(docID, data); err != nil {
		ed.saveFallbackActive = true
		ed.setSaveStatus(saveStatusFailed)
		ed.scheduleSaveRetry()
		return
	}
	ed.saveFallbackActive = true
	ed.setSaveStatus(saveStatusFallback)
	ed.scheduleSaveRetry()
}

// scheduleSaveRetry arms (if not already armed) a timer that retries
// flushSave every saveRetryDelayMs for as long as saveFallbackActive
// stays true -- a separate timer from saveTimerID/saveTimerActive
// (save()'s own per-edit debounce) so a stretch with no further typing
// still keeps retrying the real backend on its own instead of leaving
// the document stuck showing a fallback/failed status until the user
// happens to type something again.
func (ed *editor) scheduleSaveRetry() {
	if ed.saveRetryTimerActive {
		return
	}
	ed.saveRetryTimerActive = true
	ed.saveRetryTimerID = browser.Window().SetTimeout(func() {
		ed.saveRetryTimerActive = false
		if ed.saveFallbackActive {
			ed.flushSave()
		}
	}, saveRetryDelayMs)
}

// cancelSaveRetryTimer stops a pending retry -- called once a save
// (real or retried) actually succeeds, so a stale timer doesn't fire a
// redundant flushSave after the document is already caught up.
func (ed *editor) cancelSaveRetryTimer() {
	if !ed.saveRetryTimerActive {
		return
	}
	ed.saveRetryTimerActive = false
	browser.Window().ClearTimeout(ed.saveRetryTimerID)
}

// setSaveStatus writes status into the toolbar's #save-status
// indicator -- autosave's one visible affordance, since the write
// itself (a debounced LocalStorage.Set, or whichever backend is
// configured) has nothing else to show for it otherwise.
func (ed *editor) setSaveStatus(status string) {
	ed.element("save-status").SetTextContent(status)
}
