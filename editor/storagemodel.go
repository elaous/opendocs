// storagemodel.go holds the storage-adapter abstraction's pure parts
// -- the StorageAdapter interface, StorageMeta, and the backend-name
// validation/defaulting logic -- with no js/wasm build tag, the same
// "pure logic gets a plain native unit test" split configmodel.go's
// own doc comment establishes for config.go. storage.go (wasm-only)
// holds the three concrete adapters themselves (LocalStorage,
// IndexedDB, Remote) since each one talks to a real browser API.
//
// A document is identified purely by a string ID; today's editor only
// ever edits one (storageDefaultDocID), but every adapter already
// speaks in terms of IDs so a future multi-document manager (task 81)
// can reuse this same interface unchanged instead of a redesign.
package main

// StorageMeta is one stored document's identity and bookkeeping
// (mirrors gojiberry/docstore.Meta) without its payload, for cheap
// listing -- again, not exercised by today's single-document editor,
// but needed the moment a document manager wants to list what's saved
// in the configured backend.
type StorageMeta struct {
	ID        string
	UpdatedAt string // RFC3339, empty when the backend doesn't track it
	Size      int
}

// StorageAdapter is the storage contract every backend implements.
// Save/Load/Delete/List block until complete (the same "looks
// synchronous, backed by a channel under the hood" convention
// browser.Fetch and browser.OpenDatabase already use elsewhere in
// this codebase) rather than taking a callback, so main.gox's
// existing straight-line save/load code needs no restructuring to
// use whichever adapter is configured.
type StorageAdapter interface {
	// Save creates or overwrites the document with the given ID.
	Save(id string, data []byte) error
	// Load returns ok=false (not an error) when id has no saved
	// document -- the same "nothing saved yet" case
	// browser.LocalStorage.Get's own bool return already models.
	Load(id string) (data []byte, ok bool, err error)
	// Delete removes the document with the given ID. Deleting an ID
	// that doesn't exist is not an error.
	Delete(id string) error
	// List returns metadata for every stored document.
	List() ([]StorageMeta, error)
}

// storageDefaultDocID is the fixed document ID today's single-document
// editor saves/loads under. A future document manager would generate
// or track real IDs per document instead of this one constant.
const storageDefaultDocID = "default"

// Storage backend names, as stored in appConfig.StorageBackend and
// offered by the settings panel's picker.
const (
	storageBackendLocalStorage = "localstorage"
	storageBackendIndexedDB    = "indexeddb"
	storageBackendRemote       = "remote"
)

// defaultStorageBackend is what a fresh install, or a saved config
// predating this setting, uses -- the same LocalStorage-only behavior
// this editor always had, so upgrading never silently switches an
// existing user's storage out from under them.
const defaultStorageBackend = storageBackendLocalStorage

// isValidStorageBackend reports whether name is one of the three
// backends the settings panel and storageAdapterFor actually know how
// to build. Used to fall back a corrupt or outdated saved config value
// (e.g. a name from a since-removed backend) to defaultStorageBackend,
// the same "don't crash startup over a bad save" posture parseConfig's
// own doc comment describes for the config JSON as a whole.
func isValidStorageBackend(name string) bool {
	switch name {
	case storageBackendLocalStorage, storageBackendIndexedDB, storageBackendRemote:
		return true
	default:
		return false
	}
}
