package ondesign

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Store is the chapter store: plain database/sql business logic (no
// framework dependency) shared by both entry points -- the
// Encore-annotated handlers (api.go) and the Gin dev server
// (cmd/devserver) -- the same split canvas-app uses. A Chapter's
// entire content (title + ordered blocks) is stored as one JSONB
// column: the schema.go types are the single source of truth for
// shape, so there's no separate SQL column per field to keep in sync
// as the content model grows.
type Store struct {
	db *sql.DB
}

// NewStore wraps an existing *sql.DB (already migrated).
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// sqlQuery strips a leading `//language=SQL` Go comment line if
// present -- an editor annotation (see the gox VS Code extension), not
// SQL syntax, so it has to come out before the string reaches the
// driver.
func sqlQuery(q string) string {
	if i := strings.IndexByte(q, '\n'); i >= 0 {
		if first := strings.TrimSpace(q[:i]); strings.HasPrefix(first, "//") {
			return q[i+1:]
		}
	}
	return q
}

// ChapterRecord is one row of the home page's chapter list.
type ChapterRecord struct {
	ID    string
	Title string
}

// CreateChapter inserts a new chapter and returns its ID.
func (s *Store) CreateChapter(ctx context.Context, chapter Chapter) (string, error) {
	content, err := json.Marshal(chapter)
	if err != nil {
		return "", fmt.Errorf("ondesign: encoding chapter: %w", err)
	}
	id := uuid.NewString()
	query := sqlQuery(`//language=SQL
		INSERT INTO chapters (id, content) VALUES ($1, $2)
	`)
	if _, err := s.db.ExecContext(ctx, query, id, content); err != nil {
		return "", fmt.Errorf("ondesign: creating chapter: %w", err)
	}
	return id, nil
}

// GetChapter returns one chapter's full content, or an error wrapping
// sql.ErrNoRows if it doesn't exist.
func (s *Store) GetChapter(ctx context.Context, id string) (*Chapter, error) {
	query := sqlQuery(`//language=SQL
		SELECT content FROM chapters WHERE id = $1
	`)
	var content []byte
	if err := s.db.QueryRowContext(ctx, query, id).Scan(&content); err != nil {
		return nil, fmt.Errorf("ondesign: getting chapter %s: %w", id, err)
	}
	var chapter Chapter
	if err := json.Unmarshal(content, &chapter); err != nil {
		return nil, fmt.Errorf("ondesign: decoding chapter %s: %w", id, err)
	}
	return &chapter, nil
}

// ListChapters returns every chapter's id and title, most recently
// updated first -- reading title straight out of the JSONB column
// (content->>'title') instead of decoding every chapter's full
// content just to list them.
func (s *Store) ListChapters(ctx context.Context) ([]ChapterRecord, error) {
	query := sqlQuery(`//language=SQL
		SELECT id, coalesce(content->>'title', '(untitled)') FROM chapters ORDER BY updated_at DESC
	`)
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ondesign: listing chapters: %w", err)
	}
	defer rows.Close()

	var out []ChapterRecord
	for rows.Next() {
		var r ChapterRecord
		if err := rows.Scan(&r.ID, &r.Title); err != nil {
			return nil, fmt.Errorf("ondesign: listing chapters: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SeedIfEmpty inserts the bundled Elven Dreams excerpt (seed/seed_chapter.json,
// see LoadSeedChapter) as the only chapter, if the table has none yet --
// so a freshly migrated database has something to render on first run
// instead of an empty list.
func (s *Store) SeedIfEmpty(ctx context.Context) error {
	var count int
	query := sqlQuery(`//language=SQL
		SELECT count(*) FROM chapters
	`)
	if err := s.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return fmt.Errorf("ondesign: counting chapters: %w", err)
	}
	if count > 0 {
		return nil
	}
	chapter, err := LoadSeedChapter()
	if err != nil {
		return fmt.Errorf("ondesign: loading seed chapter: %w", err)
	}
	_, err = s.CreateChapter(ctx, *chapter)
	return err
}
