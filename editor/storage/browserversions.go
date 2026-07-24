//go:build js && wasm

// browserversions.go implements VersionStore (versions.go) via its own
// dedicated IndexedDB database -- "ondesign-versions", entirely separate
// from IndexedDBAdapter's own "ondesign" database above, precisely
// because version history doesn't follow a document's own configurable
// live storage.Adapter choice (see versions.go's own doc comment for
// why). Mirrors IndexedDBAdapter's ensureOpen/Transaction/ObjectStore
// pattern exactly, just against a different database/store and a
// composite docID+versionID key instead of a plain document ID.
package storage

import (
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

const (
	indexedDBVersionsName      = "ondesign-versions"
	indexedDBVersionsVersion   = 1
	indexedDBVersionsStoreName = "versions"
	indexedDBVersionsStoreKey  = "key"
)

// IndexedDBVersionStore is the only VersionStore implementation --
// version history always persists this way regardless of the
// document's own live storage backend choice.
type IndexedDBVersionStore struct {
	db *browser.Database
}

func (s *IndexedDBVersionStore) ensureOpen() (*browser.Database, error) {
	if s.db != nil {
		return s.db, nil
	}
	db, err := browser.OpenDatabase(indexedDBVersionsName, indexedDBVersionsVersion, func(db *browser.Database) {
		db.CreateObjectStore(indexedDBVersionsStoreName, indexedDBVersionsStoreKey)
	})
	if err != nil {
		return nil, err
	}
	s.db = db
	return db, nil
}

func (s *IndexedDBVersionStore) SaveVersion(docID string, data []byte, label string) (VersionMeta, error) {
	db, err := s.ensureOpen()
	if err != nil {
		return VersionMeta{}, err
	}
	meta := VersionMeta{
		ID:        formatVersionID(time.Now()),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Label:     label,
		Size:      len(data),
	}
	store := db.Transaction([]string{indexedDBVersionsStoreName}, "readwrite").ObjectStore(indexedDBVersionsStoreName)
	err = store.Put(map[string]any{
		"key":       versionKey(docID, meta.ID),
		"docID":     docID,
		"id":        meta.ID,
		"createdAt": meta.CreatedAt,
		"label":     meta.Label,
		"data":      string(data),
		"size":      meta.Size,
	})
	if err != nil {
		return VersionMeta{}, err
	}
	return meta, nil
}

func (s *IndexedDBVersionStore) ListVersions(docID string) ([]VersionMeta, error) {
	db, err := s.ensureOpen()
	if err != nil {
		return nil, err
	}
	store := db.Transaction([]string{indexedDBVersionsStoreName}, "readonly").ObjectStore(indexedDBVersionsStoreName)
	all, err := store.GetAll()
	if err != nil {
		return nil, err
	}
	n := all.Length()
	var metas []VersionMeta
	for i := 0; i < n; i++ {
		v := all.Index(i)
		if v.Get("docID").String() != docID {
			continue
		}
		metas = append(metas, VersionMeta{
			ID:        v.Get("id").String(),
			CreatedAt: v.Get("createdAt").String(),
			Label:     v.Get("label").String(),
			Size:      int(v.Get("size").Int()),
		})
	}
	sortVersionsNewestFirst(metas)
	return metas, nil
}

func (s *IndexedDBVersionStore) LoadVersion(docID, versionID string) ([]byte, bool, error) {
	db, err := s.ensureOpen()
	if err != nil {
		return nil, false, err
	}
	store := db.Transaction([]string{indexedDBVersionsStoreName}, "readonly").ObjectStore(indexedDBVersionsStoreName)
	v, err := store.Get(versionKey(docID, versionID))
	if err != nil {
		return nil, false, err
	}
	if v.IsUndefined() {
		return nil, false, nil
	}
	return []byte(v.Get("data").String()), true, nil
}

func (s *IndexedDBVersionStore) DeleteVersion(docID, versionID string) error {
	db, err := s.ensureOpen()
	if err != nil {
		return err
	}
	store := db.Transaction([]string{indexedDBVersionsStoreName}, "readwrite").ObjectStore(indexedDBVersionsStoreName)
	return store.Delete(versionKey(docID, versionID))
}
