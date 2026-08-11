// trash.go is the soft-delete/trash system's own pure logic -- no
// js/wasm build tag, the same "pure logic gets a plain native unit
// test" split tag.go/outline.go already establish. A "deleted"
// document (document.Deleted/DeletedAt, see document.go's own doc
// comment on those two fields) is never actually removed from
// storage by the document manager's own deleteDocument -- it's
// marked and stays saved under its own ID until either Restore
// clears the mark or TrashRetentionDays elapses and an automatic
// sweep (documentmanager.go's sweepExpiredTrash) removes it for real,
// the one path that still needs a confirmation dialog (confirm.go),
// since it's the only step here that isn't reversible.
package model

import (
	"strconv"
	"time"
)

// TrashRetentionDays is how long a soft-deleted document sits in the
// trash before ExpiredTrash considers it eligible for a real,
// permanent delete.
const TrashRetentionDays = 30

// SoftDelete marks d as deleted, recording the current time -- the
// document manager's own deleteDocument. No confirmation dialog
// needed for this step: it's fully reversible, Restore undoes it
// exactly.
func (d *Document) SoftDelete() {
	d.Deleted = true
	d.DeletedAt = time.Now().UTC().Format(time.RFC3339)
}

// Restore clears d's own deleted state -- the trash view's own
// Restore action.
func (d *Document) Restore() {
	d.Deleted = false
	d.DeletedAt = ""
}

// ActiveDocumentSummaries returns every entry that isn't in the trash
// -- the document manager's own default (non-trash) view, and the
// base a text search widens to include trashed matches from (see
// documentmanager.go's own applyDocumentManagerFilter).
func ActiveDocumentSummaries(summaries []DocumentSummary) []DocumentSummary {
	var out []DocumentSummary
	for _, s := range summaries {
		if !s.Deleted {
			out = append(out, s)
		}
	}
	return out
}

// TrashedDocumentSummaries returns every entry currently in the trash
// -- the document manager's own trash view.
func TrashedDocumentSummaries(summaries []DocumentSummary) []DocumentSummary {
	var out []DocumentSummary
	for _, s := range summaries {
		if s.Deleted {
			out = append(out, s)
		}
	}
	return out
}

// IsTrashExpired reports whether s has sat in the trash long enough
// (TrashRetentionDays) that an automatic sweep should permanently
// delete it -- false for anything not actually in the trash, or whose
// DeletedAt failed to parse (a corrupt or pre-this-feature save should
// never be swept away by surprise).
func IsTrashExpired(s DocumentSummary, now time.Time) bool {
	if !s.Deleted || s.DeletedAt == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, s.DeletedAt)
	if err != nil {
		return false
	}
	return now.Sub(t) >= TrashRetentionDays*24*time.Hour
}

// TrashExpiryText renders how long s has left in the trash -- the
// document manager's own trash-view caption, DocumentManagerMetaText's
// sibling for a trashed entry. "less than a day left" rather than
// "0 days left" right up against the boundary, the same rounding-down
// a countdown display always needs to avoid reading as already expired
// a moment before an automatic sweep actually reaches it.
func TrashExpiryText(s DocumentSummary, now time.Time) string {
	if s.DeletedAt == "" {
		return "Trashed"
	}
	t, err := time.Parse(time.RFC3339, s.DeletedAt)
	if err != nil {
		return "Trashed"
	}
	daysLeft := TrashRetentionDays - int(now.Sub(t).Hours()/24)
	if daysLeft <= 0 {
		return "Trashed · expires soon"
	}
	if daysLeft == 1 {
		return "Trashed · 1 day left"
	}
	return "Trashed · " + strconv.Itoa(daysLeft) + " days left"
}
