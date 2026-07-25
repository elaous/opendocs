// Package storage holds the storage-adapter abstraction editor uses
// to persist a document: the Adapter interface, Meta, and backend-name
// validation/defaulting logic here have no js/wasm build tag (plain
// native-testable logic); browser.go (wasm-only) holds the three
// concrete adapters (LocalStorage, IndexedDB, Remote) since each one
// talks to a real browser API.
//
// This package knows nothing about editor's own document type at
// all -- Save/Load/Delete take and return plain []byte (an already-
// marshaled document), the same seam editor/export's own Snapshot
// draws for a different reason: Adapter was already shaped this way
// before editor/export existed, which is what made moving it into a
// real subpackage require no DTO translation step at all, unlike
// export's own document.exportSnapshot -- see docs/ROADMAP.md's own
// entry on both for the fuller comparison.
//
// A document is identified purely by a string ID; a single-document
// editor only ever needs one, but every adapter already speaks in
// terms of IDs so a multi-document manager can reuse this same
// interface unchanged instead of a redesign.
package storage

import "strconv"

// Meta is one stored document's identity and bookkeeping (mirrors
// gojiberry/docstore.Meta) without its payload, for cheap listing.
type Meta struct {
	ID        string
	UpdatedAt string // RFC3339, empty when the backend doesn't track it
	Size      int
}

// Adapter is the storage contract every backend implements.
// Save/Load/Delete/List block until complete (the same "looks
// synchronous, backed by a channel under the hood" convention
// browser.Fetch and browser.OpenDatabase already use elsewhere in
// gojiberry) rather than taking a callback, so straight-line
// save/load code needs no restructuring to use whichever adapter is
// configured.
type Adapter interface {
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
	List() ([]Meta, error)
}

// Quota is one backend's own "how much space is left" answer, in
// bytes -- mirrors gojiberry/docstore.Quota (RemoteAdapter's own
// QuotaReporter implementation talks to docstore's `GET /quota`
// directly), kept as this package's own type rather than importing
// docstore's so LocalStorageAdapter/IndexedDBAdapter (whose own
// answer comes from the browser's Storage API, nothing to do with
// docstore at all) aren't forced to depend on it either.
type Quota struct {
	Used  int64
	Total int64
}

// QuotaReporter is Adapter's optional sibling, the same shape
// gojiberry/docstore.QuotaReporter takes on the server side: an
// adapter implements this if and only if it has a real, checkable
// answer to "how much space is left." Not every backend does --
// callers should type-assert (`a.(QuotaReporter)`) and treat a
// missing implementation the same as this package's own docs/LIMITS.md
// already does for a backend with no enforced ceiling: "not
// available," not zero.
type QuotaReporter interface {
	Quota() (Quota, error)
}

// FormatByteSize64 renders n bytes as a short human-readable size
// (B/KB/MB/...) for a Quota's own Used/Total -- int64, not
// model.formatByteSize's own plain int, since a disk's own Quota.Total
// can run well past what a 32-bit int holds on this app's wasm32
// target, unlike the per-document byte counts that helper was written
// for.
func FormatByteSize64(n int64) string {
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(n)/float64(div), 'f', 1, 64) + " " + string("KMGTPE"[exp]) + "B"
}

// DefaultDocID is the fixed document ID a single-document editor
// saves/loads under. A multi-document manager would generate or
// track real IDs per document instead of this one constant.
const DefaultDocID = "default"

// Backend names, as stored in a caller's own persisted config and
// offered by a settings picker.
const (
	LocalStorage = "localstorage"
	IndexedDB    = "indexeddb"
	Remote       = "remote"
)

// DefaultBackend is what a fresh install, or a saved config predating
// this setting, uses.
const DefaultBackend = LocalStorage

// IsValidBackend reports whether name is one of the three backends
// this package knows how to build an Adapter for. Used to fall back a
// corrupt or outdated saved config value (e.g. a name from a
// since-removed backend) to DefaultBackend, the same "don't crash
// startup over a bad save" posture a config parser's own doc comment
// typically describes for its JSON as a whole.
func IsValidBackend(name string) bool {
	switch name {
	case LocalStorage, IndexedDB, Remote:
		return true
	default:
		return false
	}
}
