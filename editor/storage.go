//go:build js && wasm

// storage.go implements the three concrete StorageAdapter backends
// storagemodel.go's interface describes: LocalStorage (the original,
// still-default behavior), IndexedDB (gojiberry/domrt/browser's
// existing wrapper), and Remote (an HTTP client for a
// gojiberry/docstore server -- see that package for the
// Postgres/MongoDB/S3/LocalFS backends actually live behind it,
// server-side, out of the browser's reach). storageAdapterFor selects
// one from the current appConfig.
package main

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// ---------------------------------------------------------------
// LocalStorage
// ---------------------------------------------------------------

// localStorageAdapter is the editor's original storage backend: one
// LocalStorage key per document, under localStorageDocPrefix so it
// never collides with configStorageKey or another key this editor
// might use for something else entirely.
type localStorageAdapter struct{}

const localStorageDocPrefix = "ondesign-doc-"

// localStorageDocKey maps storageDefaultDocID onto storageKey (the
// unprefixed key this editor has always saved its one document
// under, main.gox) rather than a freshly-prefixed one, so an existing
// user's already-saved document keeps loading correctly the moment
// this adapter abstraction ships -- no migration step, no one-time
// "upgrade" logic, just the same key it was always at. Any other ID
// (a future document manager's own documents) gets its own prefixed
// key instead.
func localStorageDocKey(id string) string {
	if id == storageDefaultDocID {
		return storageKey
	}
	return localStorageDocPrefix + id
}

func (localStorageAdapter) Save(id string, data []byte) error {
	browser.LocalStorage.Set(localStorageDocKey(id), string(data))
	return nil
}

func (localStorageAdapter) Load(id string) ([]byte, bool, error) {
	s, ok := browser.LocalStorage.Get(localStorageDocKey(id))
	if !ok || s == "" {
		return nil, false, nil
	}
	return []byte(s), true, nil
}

func (localStorageAdapter) Delete(id string) error {
	browser.LocalStorage.Remove(localStorageDocKey(id))
	return nil
}

func (localStorageAdapter) List() ([]StorageMeta, error) {
	var metas []StorageMeta
	for _, key := range browser.LocalStorage.Keys() {
		var id string
		switch {
		case key == storageKey:
			id = storageDefaultDocID
		case strings.HasPrefix(key, localStorageDocPrefix):
			id = strings.TrimPrefix(key, localStorageDocPrefix)
		default:
			continue
		}
		s, ok := browser.LocalStorage.Get(key)
		if !ok {
			continue
		}
		// LocalStorage tracks no last-modified time of its own, so
		// UpdatedAt stays "" here -- see StorageMeta's own doc comment.
		metas = append(metas, StorageMeta{ID: id, Size: len(s)})
	}
	return metas, nil
}

// ---------------------------------------------------------------
// IndexedDB
// ---------------------------------------------------------------

const (
	indexedDBName      = "ondesign"
	indexedDBVersion   = 1
	indexedDBStoreName = "documents"
	indexedDBStoreKey  = "id"
)

// indexedDBAdapter opens its database lazily, once, the first time
// any method is called -- not eagerly at construction, so choosing
// this backend in Settings without ever actually saving/loading never
// prompts the browser for anything.
type indexedDBAdapter struct {
	db *browser.Database
}

func (a *indexedDBAdapter) ensureOpen() (*browser.Database, error) {
	if a.db != nil {
		return a.db, nil
	}
	db, err := browser.OpenDatabase(indexedDBName, indexedDBVersion, func(db *browser.Database) {
		db.CreateObjectStore(indexedDBStoreName, indexedDBStoreKey)
	})
	if err != nil {
		return nil, err
	}
	a.db = db
	return db, nil
}

func (a *indexedDBAdapter) Save(id string, data []byte) error {
	db, err := a.ensureOpen()
	if err != nil {
		return err
	}
	store := db.Transaction([]string{indexedDBStoreName}, "readwrite").ObjectStore(indexedDBStoreName)
	return store.Put(map[string]any{
		"id":        id,
		"data":      string(data),
		"updatedAt": time.Now().Format(time.RFC3339),
	})
}

func (a *indexedDBAdapter) Load(id string) ([]byte, bool, error) {
	db, err := a.ensureOpen()
	if err != nil {
		return nil, false, err
	}
	store := db.Transaction([]string{indexedDBStoreName}, "readonly").ObjectStore(indexedDBStoreName)
	v, err := store.Get(id)
	if err != nil {
		return nil, false, err
	}
	if v.IsUndefined() {
		return nil, false, nil
	}
	return []byte(v.Get("data").String()), true, nil
}

func (a *indexedDBAdapter) Delete(id string) error {
	db, err := a.ensureOpen()
	if err != nil {
		return err
	}
	store := db.Transaction([]string{indexedDBStoreName}, "readwrite").ObjectStore(indexedDBStoreName)
	return store.Delete(id)
}

func (a *indexedDBAdapter) List() ([]StorageMeta, error) {
	db, err := a.ensureOpen()
	if err != nil {
		return nil, err
	}
	store := db.Transaction([]string{indexedDBStoreName}, "readonly").ObjectStore(indexedDBStoreName)
	all, err := store.GetAll()
	if err != nil {
		return nil, err
	}
	n := all.Length()
	metas := make([]StorageMeta, 0, n)
	for i := 0; i < n; i++ {
		v := all.Index(i)
		metas = append(metas, StorageMeta{
			ID:        v.Get("id").String(),
			UpdatedAt: v.Get("updatedAt").String(),
			Size:      len(v.Get("data").String()),
		})
	}
	return metas, nil
}

// ---------------------------------------------------------------
// Remote (gojiberry/docstore HTTP client)
// ---------------------------------------------------------------

// remoteAdapter talks to a gojiberry/docstore server's HTTP API (see
// docstore.Server) over plain fetch -- the client never needs to know
// which concrete backend (Postgres/MongoDB/S3/LocalFS/Memory) the
// server operator actually configured.
type remoteAdapter struct {
	baseURL string
}

func (a *remoteAdapter) docURL(id string) string {
	return strings.TrimSuffix(a.baseURL, "/") + "/docs/" + id
}

// remoteAuthHeaders returns the Authorization header every
// remoteAdapter request below sends, if a session token is stored --
// see identity.go's own authTokenStorageKey. nil (no header added)
// when signed out, so an unshared/no-ACL document -- the overwhelming
// common case -- keeps working exactly as it did before task #140's
// docstore ACL existed. Read fresh on every call rather than cached,
// since signing in/out mid-session (identity.go) should take effect
// on the very next request, not just after a reload.
func remoteAuthHeaders() map[string]string {
	token, ok := browser.LocalStorage.Get(authTokenStorageKey)
	if !ok || token == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + token}
}

func (a *remoteAdapter) Save(id string, data []byte) error {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{
		Method:  "PUT",
		Body:    string(data),
		Headers: remoteAuthHeaders(),
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New("docstore: save failed, status " + strconv.Itoa(resp.Status))
	}
	return nil
}

func (a *remoteAdapter) Load(id string) ([]byte, bool, error) {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{Headers: remoteAuthHeaders()})
	if err != nil {
		return nil, false, err
	}
	if resp.Status == 404 {
		return nil, false, nil
	}
	if !resp.OK {
		return nil, false, errors.New("docstore: load failed, status " + strconv.Itoa(resp.Status))
	}
	text, err := resp.Text()
	if err != nil {
		return nil, false, err
	}
	return []byte(text), true, nil
}

func (a *remoteAdapter) Delete(id string) error {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{Method: "DELETE", Headers: remoteAuthHeaders()})
	if err != nil {
		return err
	}
	if !resp.OK && resp.Status != 404 {
		return errors.New("docstore: delete failed, status " + strconv.Itoa(resp.Status))
	}
	return nil
}

// remoteMeta mirrors docstore.Meta's JSON shape for List's response
// decoding.
type remoteMeta struct {
	ID        string `json:"ID"`
	UpdatedAt string `json:"UpdatedAt"`
	Size      int    `json:"Size"`
}

func (a *remoteAdapter) List() ([]StorageMeta, error) {
	resp, err := browser.FetchOpts(strings.TrimSuffix(a.baseURL, "/")+"/docs", browser.FetchOptions{Headers: remoteAuthHeaders()})
	if err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, errors.New("docstore: list failed, status " + strconv.Itoa(resp.Status))
	}
	var raw []remoteMeta
	if err := resp.JSON(&raw); err != nil {
		return nil, err
	}
	metas := make([]StorageMeta, len(raw))
	for i, m := range raw {
		metas[i] = StorageMeta(m)
	}
	return metas, nil
}

// ---------------------------------------------------------------
// Selection
// ---------------------------------------------------------------

// storageAdapterFor builds the StorageAdapter cfg.StorageBackend
// names -- the "default adapter" the settings panel's picker and
// appConfig.StorageBackend expose. An unrecognized name (should never
// happen once parseConfig's own validation runs, but defensive here
// too) falls back to LocalStorage rather than panicking.
func storageAdapterFor(cfg appConfig) StorageAdapter {
	switch cfg.StorageBackend {
	case storageBackendIndexedDB:
		return &indexedDBAdapter{}
	case storageBackendRemote:
		return &remoteAdapter{baseURL: cfg.StorageRemoteURL}
	default:
		return localStorageAdapter{}
	}
}
