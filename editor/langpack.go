//go:build js && wasm

// langpack.go is the "make dictionaries downloadable, then cacheable"
// layer on top of spell.go's availableLanguages list:
// ensureLanguageLoaded fetches a non-English language pack over HTTP
// (a same-origin static file, dict/<code>.txt.gz, served alongside
// index.html/main.wasm -- no dedicated server needed) the first time
// it's selected, decompresses it client-side (spell.go's
// gunzipToString -- Response.Bytes() is needed here, not Text(),
// since a gzip body isn't valid UTF-8 text; see that gojiberry method's
// own doc comment), and caches the decompressed text in its own
// IndexedDB database (dictCacheDBName) so a later reload/re-selection
// loads instantly from disk instead of refetching over the network.
// English never reaches any of this -- it's embedded in the wasm
// binary itself (spell.go's enDictGz) and always available
// offline.
package editor

import (
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
)

const (
	dictCacheDBName    = "ondesign-dictcache"
	dictCacheDBVersion = 1
	dictCacheStoreName = "packs"
	dictCacheStoreKey  = "lang"
)

// langPackFetchTimeout bounds the wait on pack.File -- longer than
// guard.go's own backendFetchTimeout since a dictionary file is a real
// (if small) download, not just a JSON API round trip. Without it, a
// hung fetch here never returns, so the deferred cleanup in
// ensureLanguageLoaded's own goroutine (which clears
// ed.spellLanguageLoading) never runs either -- the "Loading..." UI
// state would be stuck forever, not just delayed.
const langPackFetchTimeout = 30 * time.Second

// dictCacheDB is opened lazily, once, the first time any language
// pack other than English is ever selected -- not eagerly at startup,
// so a session that only ever uses the built-in English dictionary
// never prompts the browser for anything extra.
var dictCacheDB *browser.Database

func ensureDictCacheDB() (*browser.Database, error) {
	if dictCacheDB != nil {
		return dictCacheDB, nil
	}
	db, err := browser.OpenDatabase(dictCacheDBName, dictCacheDBVersion, func(db *browser.Database) {
		db.CreateObjectStore(dictCacheStoreName, dictCacheStoreKey)
	})
	if err != nil {
		return nil, err
	}
	dictCacheDB = db
	return db, nil
}

// dictCacheGet returns the cached decompressed word-list text for
// lang, if IndexedDB already has it.
func dictCacheGet(lang string) (string, bool) {
	db, err := ensureDictCacheDB()
	if err != nil {
		return "", false
	}
	store := db.Transaction([]string{dictCacheStoreName}, "readonly").ObjectStore(dictCacheStoreName)
	v, err := store.Get(lang)
	if err != nil || v.IsUndefined() {
		return "", false
	}
	return v.Get("text").String(), true
}

// dictCachePut persists lang's decompressed word-list text, best-
// effort -- a failed write (quota, private browsing, ...) just means
// the next selection re-downloads instead of loading from disk; there's
// nothing more useful to do about it here, the same "no toast/
// notification system to surface it through" reasoning
// copySelection's own doc comment (clipboard.go) already gives for a
// failed clipboard write.
func dictCachePut(lang, text string) {
	db, err := ensureDictCacheDB()
	if err != nil {
		return
	}
	store := db.Transaction([]string{dictCacheStoreName}, "readwrite").ObjectStore(dictCacheStoreName)
	_ = store.Put(map[string]any{"lang": lang, "text": text})
}

// ensureLanguageLoaded makes lang's dictionary available to
// spellRanges/tryAutocomplete, downloading (and caching) it first if
// necessary. A no-op for English (always already loaded) or a
// language whose dictionary is already sitting in memory
// (spell.go's languageDicts). Runs entirely in its own goroutine
// -- like clipboard.go's own Copy/Paste, both browser.Fetch and the
// IndexedDB calls above block on a real JS Promise/request, and
// blocking a DOM event callback (rather than a goroutine dispatched
// from one) freezes the single-threaded JS event loop those need in
// order to ever resolve, which wasm's own runtime detects and fatally
// exits on.
func (ed *editor) ensureLanguageLoaded(lang string) {
	if lang == "" || lang == "en" {
		return
	}
	if _, ok := model.LanguageDicts[lang]; ok {
		return
	}
	pack, ok := model.LanguagePackByCode(lang)
	if !ok {
		return
	}
	go func() {
		ed.spellLanguageLoading = true
		ed.refreshSpellLanguageStatus()
		defer func() {
			ed.spellLanguageLoading = false
			ed.refreshSpellLanguageStatus()
			ed.redraw()
		}()

		if text, ok := dictCacheGet(lang); ok {
			model.LoadLanguageDictText(lang, text)
			ed.spellLanguageError = ""
			return
		}

		resp, err := browser.FetchTimeout(pack.File, langPackFetchTimeout)
		if err != nil || !resp.OK {
			ed.spellLanguageError = "couldn't download " + pack.Name
			return
		}
		gz, err := resp.Bytes()
		if err != nil {
			ed.spellLanguageError = "couldn't download " + pack.Name
			return
		}
		text, err := model.GunzipToString(gz)
		if err != nil {
			ed.spellLanguageError = "couldn't decompress " + pack.Name
			return
		}
		model.LoadLanguageDictText(lang, text)
		dictCachePut(lang, text)
		ed.spellLanguageError = ""
	}()
}
