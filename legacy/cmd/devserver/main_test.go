package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/elaous/OnDesign/legacy/ondesign"
)

// TestDevserverEndToEnd exercises the seed -> list -> view flow
// against a real Postgres. Skipped (not failed) when none is
// reachable, since this sandbox has no Docker daemon to start one --
// see the README for how to run this against a real database.
func TestDevserverEndToEnd(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://ondesign:ondesign@127.0.0.1:5434/ondesign?sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Skipf("no reachable postgres at %s: %v", dsn, err)
	}
	t.Cleanup(func() { db.Exec(`DELETE FROM chapters`) })

	store := ondesign.NewStore(db)
	srv := httptest.NewServer(newRouter(store))
	defer srv.Close()

	// The home page should seed itself on first load and list the
	// bundled Elven Dreams chapter.
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /: status %d, body: %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "Elven Dreams") {
		t.Fatalf("expected home page to list the seeded chapter, got: %s", body)
	}

	records, err := store.ListChapters(t.Context())
	if err != nil {
		t.Fatalf("listing chapters: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected exactly one seeded chapter, got %d", len(records))
	}

	// The chapter page should render every block kind's own markup.
	resp, err = http.Get(srv.URL + "/chapters/" + records[0].ID)
	if err != nil {
		t.Fatalf("GET /chapters/%s: %v", records[0].ID, err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /chapters/%s: status %d, body: %s", records[0].ID, resp.StatusCode, body)
	}
	page := string(body)
	for _, want := range []string{
		"Blink Dog",                    // stat_block
		"Throne Room",                  // read_aloud
		"Junk Table",                   // roll_table
		"Damaged Gatekeeper",           // encounter
		"chiralium",                    // loot
		"The Sanctuary of Tavarayndol", // section
	} {
		if !strings.Contains(page, want) {
			t.Errorf("expected chapter page to contain %q, got: %s", want, page)
		}
	}

	// Viewing a nonexistent chapter should 404.
	resp, err = http.Get(srv.URL + "/chapters/does-not-exist")
	if err != nil {
		t.Fatalf("GET /chapters/does-not-exist: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for a missing chapter, got status %d", resp.StatusCode)
	}
}
