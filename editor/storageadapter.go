//go:build js && wasm

// storageadapter.go is document persistence's own thin adapter-
// selection glue: editor/storage holds the real Adapter interface and
// its three concrete backends (LocalStorage/IndexedDB/Remote),
// genuinely independent of this app -- Save/Load/Delete/List all
// operate on plain []byte, so unlike editor/export, moving storage
// into its own subpackage needed no DTO/Snapshot translation step at
// all, only parameterizing the two places a concrete adapter used to
// reach into this app's own globals directly (LocalStorageAdapter's
// legacy default-document key, RemoteAdapter's auth header). This
// file supplies those two app-specific pieces and picks a concrete
// adapter from appConfig.StorageBackend.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/storage"
)

// storageAdapterFor builds the storage.Adapter cfg.StorageBackend
// names -- the "default adapter" the settings panel's picker and
// appConfig.StorageBackend expose. An unrecognized name (should never
// happen once parseConfig's own validation runs, but defensive here
// too) falls back to LocalStorage rather than panicking.
func storageAdapterFor(cfg model.AppConfig) storage.Adapter {
	switch cfg.StorageBackend {
	case storage.IndexedDB:
		return &storage.IndexedDBAdapter{}
	case storage.Remote:
		return &storage.RemoteAdapter{BaseURL: cfg.StorageRemoteURL, AuthHeaders: remoteAuthHeaders}
	default:
		return storage.LocalStorageAdapter{LegacyDefaultKey: storageKey}
	}
}

// remoteAuthHeaders returns the Authorization header every
// storage.RemoteAdapter request sends, if a session token is stored --
// see identity.go's own authTokenStorageKey. nil (no header added)
// when signed out, so an unshared/no-ACL document -- the overwhelming
// common case -- keeps working exactly as it did before task #140's
// docstore ACL existed. Read fresh on every call (storage.RemoteAdapter
// calls this, not caches it) rather than cached, since signing in/out
// mid-session (identity.go) should take effect on the very next
// request, not just after a reload.
func remoteAuthHeaders() map[string]string {
	token, ok := browser.LocalStorage.Get(authTokenStorageKey)
	if !ok || token == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + token}
}
