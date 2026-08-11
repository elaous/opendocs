//go:build js && wasm

// browser.go implements the three concrete Adapter backends adapter.go's
// interface describes: LocalStorage, IndexedDB (gojiberry/domrt/browser's
// existing wrapper), and Remote (an HTTP client for a
// gojiberry/docstore server -- see that package for the
// Postgres/MongoDB/S3/LocalFS backends that actually live behind it,
// server-side, out of the browser's reach).
package storage

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// ---------------------------------------------------------------
// LocalStorage
// ---------------------------------------------------------------

// localStorageDocPrefix is the key prefix every document besides
// LegacyDefaultKey's own ID is stored under, so it never collides
// with a caller's own other LocalStorage keys.
const localStorageDocPrefix = "opendocs-doc-"

// LocalStorageAdapter is the simplest Adapter: one LocalStorage key
// per document.
type LocalStorageAdapter struct {
	// LegacyDefaultKey, if non-empty, is the LocalStorage key
	// DefaultDocID maps onto instead of a freshly-prefixed one -- so a
	// caller that saved its one document under a fixed key before
	// this adapter abstraction existed keeps loading it correctly with
	// no migration step, no one-time "upgrade" logic, just the same
	// key it was always at. Every other ID (and DefaultDocID itself,
	// when this is "") gets its own localStorageDocPrefix-prefixed key
	// instead.
	LegacyDefaultKey string
}

func (a LocalStorageAdapter) docKey(id string) string {
	if id == DefaultDocID && a.LegacyDefaultKey != "" {
		return a.LegacyDefaultKey
	}
	return localStorageDocPrefix + id
}

// Save can fail for real -- a full quota, or a browser that blocks
// LocalStorage entirely in private-browsing mode, both make the
// underlying setItem throw a JS exception, which syscall/js surfaces
// to Go as a panic (Value.Call's own documented behavior for a thrown
// exception), not a returned error. The recover below is what turns
// that into an ordinary error return instead of crashing whichever
// goroutine called Save -- flushSave's own local-fallback path
// (main.gox, task #161) depends on this: it lands here as the very
// last resort once a configured IndexedDB/Remote backend has already
// failed, so this needs to report its own failure cleanly too, not
// take the whole app down with it.
func (a LocalStorageAdapter) Save(id string, data []byte) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("localStorage.setItem failed: %v", r)
		}
	}()
	browser.LocalStorage.Set(a.docKey(id), string(data))
	return nil
}

func (a LocalStorageAdapter) Load(id string) ([]byte, bool, error) {
	s, ok := browser.LocalStorage.Get(a.docKey(id))
	if !ok || s == "" {
		return nil, false, nil
	}
	return []byte(s), true, nil
}

func (a LocalStorageAdapter) Delete(id string) error {
	browser.LocalStorage.Remove(a.docKey(id))
	return nil
}

// Quota implements QuotaReporter via the browser's own Storage API
// (navigator.storage.estimate(), browser.EstimateStorage) --
// LocalStorage has no quota API of its own; Usage/Quota there instead
// cover this origin's *combined* LocalStorage+IndexedDB+Cache Storage
// footprint, the browser's own best estimate, not an exact
// LocalStorage-only number. IndexedDBAdapter's own Quota below reports
// the identical figures for the same reason -- picking either backend
// answers the same underlying "how much of this origin's storage is
// left" question.
func (a LocalStorageAdapter) Quota() (Quota, error) {
	est, err := browser.EstimateStorage()
	if err != nil {
		return Quota{}, err
	}
	return Quota{Used: est.Usage, Total: est.Quota}, nil
}

func (a LocalStorageAdapter) List() ([]Meta, error) {
	var metas []Meta
	for _, key := range browser.LocalStorage.Keys() {
		var id string
		switch {
		case a.LegacyDefaultKey != "" && key == a.LegacyDefaultKey:
			id = DefaultDocID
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
		// UpdatedAt stays "" here -- see Meta's own doc comment.
		metas = append(metas, Meta{ID: id, Size: len(s)})
	}
	return metas, nil
}

// ---------------------------------------------------------------
// IndexedDB
// ---------------------------------------------------------------

const (
	indexedDBName      = "opendocs"
	indexedDBVersion   = 1
	indexedDBStoreName = "documents"
	indexedDBStoreKey  = "id"
)

// IndexedDBAdapter opens its database lazily, once, the first time
// any method is called -- not eagerly at construction, so choosing
// this backend without ever actually saving/loading never prompts
// the browser for anything.
type IndexedDBAdapter struct {
	db *browser.Database
}

func (a *IndexedDBAdapter) ensureOpen() (*browser.Database, error) {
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

func (a *IndexedDBAdapter) Save(id string, data []byte) error {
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

func (a *IndexedDBAdapter) Load(id string) ([]byte, bool, error) {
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

func (a *IndexedDBAdapter) Delete(id string) error {
	db, err := a.ensureOpen()
	if err != nil {
		return err
	}
	store := db.Transaction([]string{indexedDBStoreName}, "readwrite").ObjectStore(indexedDBStoreName)
	return store.Delete(id)
}

// Quota implements QuotaReporter -- see LocalStorageAdapter.Quota's
// own doc comment for why this reports the same origin-wide estimate,
// not an IndexedDB-only number.
func (a *IndexedDBAdapter) Quota() (Quota, error) {
	est, err := browser.EstimateStorage()
	if err != nil {
		return Quota{}, err
	}
	return Quota{Used: est.Usage, Total: est.Quota}, nil
}

func (a *IndexedDBAdapter) List() ([]Meta, error) {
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
	metas := make([]Meta, 0, n)
	for i := 0; i < n; i++ {
		v := all.Index(i)
		metas = append(metas, Meta{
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

// remoteFetchTimeout bounds every RemoteAdapter request -- without it,
// a docstore that hangs rather than erroring would leave Save's own
// caller (flushSave/handleSaveFailure, task #161) blocked forever
// instead of ever reaching the local-storage fallback write that
// error path exists for; the same "tryBeginAsync guard wedged
// forever" risk docs/ROADMAP.md's own "Timeout/cancellation for
// third-party backend fetches" entry describes generally, but
// especially consequential here since triggering the *offline
// fallback itself* depends on Save actually returning an error rather
// than just never returning at all.
const remoteFetchTimeout = 15 * time.Second

// RemoteAdapter talks to a gojiberry/docstore server's HTTP API (see
// docstore.Server) over plain fetch -- the client never needs to know
// which concrete backend (Postgres/MongoDB/S3/LocalFS/Memory) the
// server operator actually configured.
type RemoteAdapter struct {
	BaseURL string
	// AuthHeaders, if non-nil, is called fresh on every request below
	// to get any extra headers to send (e.g. a bearer token read from
	// wherever the caller keeps its own session state) -- nil (the
	// zero value) sends every request with no extra headers, exactly
	// as if this field didn't exist. Called fresh rather than once at
	// construction so a caller whose own sign-in state can change
	// mid-session (a token appearing/disappearing) takes effect on
	// the very next request, not just after a new RemoteAdapter is
	// built.
	AuthHeaders func() map[string]string
}

func (a *RemoteAdapter) docURL(id string) string {
	return strings.TrimSuffix(a.BaseURL, "/") + "/docs/" + id
}

func (a *RemoteAdapter) authHeaders() map[string]string {
	if a.AuthHeaders == nil {
		return nil
	}
	return a.AuthHeaders()
}

func (a *RemoteAdapter) Save(id string, data []byte) error {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{
		Method:  "PUT",
		Body:    string(data),
		Headers: a.authHeaders(),
		Timeout: remoteFetchTimeout,
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New("docstore: save failed, status " + strconv.Itoa(resp.Status))
	}
	return nil
}

func (a *RemoteAdapter) Load(id string) ([]byte, bool, error) {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{Headers: a.authHeaders(), Timeout: remoteFetchTimeout})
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

func (a *RemoteAdapter) Delete(id string) error {
	resp, err := browser.FetchOpts(a.docURL(id), browser.FetchOptions{Method: "DELETE", Headers: a.authHeaders(), Timeout: remoteFetchTimeout})
	if err != nil {
		return err
	}
	if !resp.OK && resp.Status != 404 {
		return errors.New("docstore: delete failed, status " + strconv.Itoa(resp.Status))
	}
	return nil
}

// remoteQuota mirrors docstore.Server's own GET /quota response shape.
type remoteQuota struct {
	Available bool  `json:"available"`
	Used      int64 `json:"used"`
	Total     int64 `json:"total"`
}

// Quota implements QuotaReporter by asking the docstore server itself
// (GET /quota, gojiberry/docstore's own handleQuota) -- the server is
// the only side that knows whether its own configured Adapter
// implements gojiberry/docstore.QuotaReporter at all, so unlike
// LocalStorageAdapter/IndexedDBAdapter above, there's no local browser
// API to ask instead. Available:false in the response (a backend with
// no real quota answer, e.g. S3/Postgres/Mongo/Memory -- see that
// package's own QuotaReporter doc comment) surfaces as an error here
// too, so a caller's own "not available" handling stays the same
// whether an adapter doesn't implement QuotaReporter at all or
// implements it and reports exactly this.
func (a *RemoteAdapter) Quota() (Quota, error) {
	resp, err := browser.FetchOpts(strings.TrimSuffix(a.BaseURL, "/")+"/quota", browser.FetchOptions{Headers: a.authHeaders(), Timeout: remoteFetchTimeout})
	if err != nil {
		return Quota{}, err
	}
	if !resp.OK {
		return Quota{}, errors.New("docstore: quota request failed, status " + strconv.Itoa(resp.Status))
	}
	var raw remoteQuota
	if err := resp.JSON(&raw); err != nil {
		return Quota{}, err
	}
	if !raw.Available {
		return Quota{}, errors.New("docstore: quota not available from this backend")
	}
	return Quota{Used: raw.Used, Total: raw.Total}, nil
}

// remoteMeta mirrors docstore.Meta's JSON shape for List's response
// decoding.
type remoteMeta struct {
	ID        string `json:"ID"`
	UpdatedAt string `json:"UpdatedAt"`
	Size      int    `json:"Size"`
}

func (a *RemoteAdapter) List() ([]Meta, error) {
	resp, err := browser.FetchOpts(strings.TrimSuffix(a.BaseURL, "/")+"/docs", browser.FetchOptions{Headers: a.authHeaders(), Timeout: remoteFetchTimeout})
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
	metas := make([]Meta, len(raw))
	for i, m := range raw {
		metas[i] = Meta(m)
	}
	return metas, nil
}
