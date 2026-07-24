// versions.go holds document versioning's own pure logic (task #157):
// the VersionMeta/VersionStore shapes and the two small
// native-testable helpers browserversions.go's own IndexedDBVersionStore
// (wasm-only) builds on -- the same "pure logic gets a plain native
// unit test" split adapter.go's own Meta/Adapter/IsValidBackend
// already establishes for live-document storage.
//
// VersionStore is deliberately a separate interface from Adapter, not
// a second method set bolted onto it: a version is scoped to a
// document (docID) *plus* its own version identity, a dimension
// Adapter's plain per-ID Save/Load/Delete/List has no room for, and --
// more importantly -- version history doesn't follow a document's own
// configurable live storage.Adapter choice (LocalStorage/IndexedDB/
// Remote, the settings panel's own picker) at all: it always persists
// through its own dedicated IndexedDB database instead, regardless of
// that choice. Teaching all three existing backends this same second,
// timeline-shaped operation (and, for Remote, a whole server-side API
// addition to gojiberry/docstore) is a meaningfully larger, separate
// change deliberately not attempted here -- the same "documented v1
// scope cut" every other feature in this codebase takes rather than
// trying to do everything reachable from one data-model addition at
// once. See docs/CHANGELOG.md's own entry for the fuller writeup.
package storage

import (
	"sort"
	"time"
)

// VersionMeta is one saved version's identity and bookkeeping, without
// its payload, for cheap listing -- mirrors Meta, scoped to a specific
// document instead of being the document's own top-level identity.
type VersionMeta struct {
	// ID is opaque to callers but always a formatVersionID result
	// internally -- see that function's own doc comment for why a
	// plain lexicographic sort over it is already a correct
	// newest-first chronological sort, with no separate CreatedAt
	// parse-and-compare step needed.
	ID        string
	CreatedAt string // RFC3339
	// Label is "" for an unlabeled version (SaveVersion's own caller
	// left the name prompt empty or cancelled it -- see versions.go's
	// (editor package) own saveNamedVersion doc comment for why that's
	// still saved, not treated as "abort"), or a user-given name for
	// an explicitly "named" one -- both are just entries in the same
	// flat list; there's no separate "named version" kind.
	Label string
	Size  int
}

// VersionStore is document versioning's own persistence contract.
// SaveVersion/ListVersions/LoadVersion/DeleteVersion all block until
// complete, the same "looks synchronous, backed by a channel under
// the hood" convention Adapter's own methods already take -- callers
// still need to run them in their own goroutine from a UI callback,
// for the exact same reason flushSave's own doc comment (editor
// package) gives for Adapter.
type VersionStore interface {
	// SaveVersion stores a new version of docID's current content,
	// returning its own generated VersionMeta (ID/CreatedAt/Size are
	// always computed here, never taken from a caller-supplied value).
	SaveVersion(docID string, data []byte, label string) (VersionMeta, error)
	// ListVersions returns every version of docID, newest first.
	ListVersions(docID string) ([]VersionMeta, error)
	// LoadVersion returns ok=false (not an error) when versionID
	// doesn't exist for docID -- the same "nothing saved" case
	// Adapter.Load's own doc comment already models.
	LoadVersion(docID, versionID string) (data []byte, ok bool, err error)
	// DeleteVersion removes one version. Deleting an ID that doesn't
	// exist is not an error, the same posture Adapter.Delete already
	// takes for a document ID.
	DeleteVersion(docID, versionID string) error
}

// formatVersionID renders t as a fixed-width, sortable version ID:
// nanosecond-precision UTC in a plain lexicographic-sortable layout,
// so two versions saved within the same second (or even the same
// millisecond, in principle) never collide, and sortVersionsNewestFirst
// below never needs to parse timestamps back out just to compare two
// IDs -- string comparison alone already agrees with chronological
// order.
func formatVersionID(t time.Time) string {
	return t.UTC().Format("20060102T150405.000000000Z")
}

// versionKey composes the composite primary key
// IndexedDBVersionStore stores each version under: every document's
// own versions share one flat IndexedDB object store (no secondary
// index needed -- ListVersions fetches the whole store and filters/
// sorts client-side instead, plenty cheap at the scale a single-user
// local editor's own version history ever reaches), disambiguated by
// prefixing each key with its own docID. NUL is never a legal
// character in a document ID (model.NewDocumentID's own generated IDs,
// and every existing storage.DefaultDocID-shaped ID, are plain
// alphanumeric), so this can never accidentally straddle two different
// documents' own key ranges.
func versionKey(docID, versionID string) string {
	return docID + "\x00" + versionID
}

// sortVersionsNewestFirst sorts metas in place, newest first -- see
// formatVersionID's own doc comment for why a plain reverse string
// sort over VersionMeta.ID already is a correct chronological sort.
func sortVersionsNewestFirst(metas []VersionMeta) {
	sort.Slice(metas, func(i, j int) bool { return metas[i].ID > metas[j].ID })
}
