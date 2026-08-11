package opendocs

import (
	"net/http"
	"sync"

	"encore.dev/storage/sqldb"

	"github.com/elaous/gojiberry/gox"
)

// encoreStore wires the same Store business logic (store.go) that
// cmd/devserver's Gin handlers use into a real Encore-managed Postgres
// database. Lazily initialized (not a package-level var) so importing
// this package -- which cmd/devserver does, for the shared Store/
// pages -- never calls sqldb.NewDatabase outside of an actual
// Encore-annotated handler actually being invoked, i.e. never outside
// `encore run`.
var (
	encoreStoreOnce sync.Once
	encoreStoreVal  *Store
)

func encoreStore() *Store {
	encoreStoreOnce.Do(func() {
		db := sqldb.NewDatabase("opendocs", sqldb.DatabaseConfig{Migrations: "migrations"})
		encoreStoreVal = NewStore(db.Stdlib())
	})
	return encoreStoreVal
}

// Home lists existing chapters.
//
//encore:api public raw method=GET path=/
func Home(w http.ResponseWriter, r *http.Request) {
	store := encoreStore()
	if err := store.SeedIfEmpty(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	records, err := store.ListChapters(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	summaries := make([]ChapterSummary, len(records))
	for i, rec := range records {
		summaries[i] = ChapterSummary{ID: rec.ID, Title: rec.Title}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := gox.Render(w, HomePage(HomePageProps{Chapters: summaries})); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ViewChapter serves one chapter's rendered page. A raw endpoint (not
// a typed API) because it renders HTML via gox, not JSON.
//
//encore:api public raw method=GET path=/chapters/:id
func ViewChapter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	chapter, err := encoreStore().GetChapter(r.Context(), id)
	if err != nil {
		http.Error(w, "chapter not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := gox.Render(w, ChapterPage(ChapterPageProps{ID: id, Chapter: chapter})); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
