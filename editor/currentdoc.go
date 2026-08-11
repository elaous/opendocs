//go:build js && wasm

package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/storage"
)

// docManagerStorageKey is where the currently-open document's own ID
// persists across reloads -- a plain LocalStorage key, deliberately
// not routed through the configured storage.Adapter, the same
// "meta-information outlives any one document, keep it separate from
// the document's own storage" reasoning configStorageKey's own doc
// comment draws for settings. Always LocalStorage regardless of which
// backend the document itself is saved through, since which document
// is open is this browser's own bookkeeping, not something a Remote
// backend's other clients should see or share.
const docManagerStorageKey = "opendocs-current-doc"

// loadCurrentDocID returns the last-open document's own ID, or
// storage.DefaultDocID (the fixed single-document key every install
// before this feature shipped already saved under) if none was ever
// recorded -- the same no-migration-step posture
// localStorageDocKey's own doc comment takes.
func loadCurrentDocID() string {
	if id, ok := browser.LocalStorage.Get(docManagerStorageKey); ok && id != "" {
		return id
	}
	return storage.DefaultDocID
}

// saveCurrentDocID persists which document is open, so a reload -- or
// a future session opening this same browser again -- resumes on the
// same one rather than snapping back to storage.DefaultDocID. Called
// both from newEditor's own initial load and from every place a
// document switch happens: the document manager panel
// (editor/docmanager, via SetCurrentDocID below) and the template/
// docx-import/pdf-import "start a fresh document" flows
// (templates.go, docximport_wire.go, pdfimport_wire.go).
func saveCurrentDocID(id string) {
	browser.LocalStorage.Set(docManagerStorageKey, id)
}
