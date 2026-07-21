// documentmanagermodel.go holds the document manager's pure logic --
// deriving a display title from a document's own text, ordering the
// list a document manager panel shows, and generating fresh document
// IDs -- with no js/wasm build tag, the same "pure logic gets a plain
// native unit test" split outlinemodel.go's own doc comment
// establishes for outline.go. documentmanager.go (wasm-only) is the
// panel wiring: rendering the list against whatever storage.Adapter is
// configured, and the open/duplicate/delete/new-document actions
// themselves.
package editor

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/elaous/OnDesign/editor/storage"
)

// documentSummary is one entry in the document manager's own grid:
// storage.Meta's identity/bookkeeping plus a human-readable Title and a
// longer Preview snippet, both derived from the document's own content
// -- documents have no separate title field of their own (see
// documentTitle/documentPreview).
type documentSummary struct {
	ID        string
	Title     string
	Preview   string
	UpdatedAt string
	Size      int
	// Tags mirrors the summarized document's own d.Tags (task #83) --
	// populated by summarizeDocument, consumed by
	// filterDocumentSummariesByTag/allDocumentTags below and rendered
	// as a small chip list on each card (documentmanager.go's own
	// renderDocumentManagerCards).
	Tags []string
}

// documentTitleMaxRunes caps how much of a document's first line
// documentTitle shows -- long enough to be recognizable, short enough
// that the document manager's own list stays scannable, the same
// "reasonable UI surface" tradeoff exportModel's siblings elsewhere in
// this package take (e.g. specialCharFontBrowseCap).
const documentTitleMaxRunes = 60

// documentTitle derives a display title from a document's own first
// non-empty line of text -- documents have no title field of their
// own, so the document manager falls back to a document's own
// content, the same way a file browser without a filename might show
// a snippet instead. "Untitled" for a document with no text at all (a
// brand new, still-empty document, or every line whitespace-only).
func documentTitle(d *document) string {
	for _, lr := range d.logicalLines() {
		text := strings.TrimSpace(d.textRange(lr.Start, lr.End))
		if text == "" {
			continue
		}
		r := []rune(text)
		if len(r) > documentTitleMaxRunes {
			return string(r[:documentTitleMaxRunes]) + "…"
		}
		return text
	}
	return "Untitled"
}

// documentPreviewMaxRunes caps documentPreview's own output -- long
// enough to fill a grid card's preview area with a few real lines,
// short enough that one huge document's summary doesn't dominate the
// bytes a document manager list keeps in memory at once.
const documentPreviewMaxRunes = 240

// documentPreviewMaxLines caps how many of a document's own logical
// lines documentPreview pulls from -- a card's preview area only has
// room for a handful of lines regardless of documentPreviewMaxRunes,
// and stopping early avoids walking a very long document just to
// throw most of it away.
const documentPreviewMaxLines = 8

// documentPreview renders a short, multi-line plain-text snippet of a
// document's own content for the document manager's grid card preview
// -- Google Drive's own card thumbnails for a plain-text file are this
// same idea (a peek at real content, not just a filename), scaled down
// to what this app can cheaply produce: real layout/rendering
// (layoutDocument, main.gox's redrawImpl) is tied to a live *editor's*
// own canvas/scroll/cursor state, not something a document manager
// list -- listing documents nothing is even open on -- can reuse
// as-is, so this walks the same logicalLines/textRange plumbing
// documentTitle does instead of drawing a pixel-accurate thumbnail.
// An image block's own line is empty (see BlockImage's own doc
// comment), so it gets a plain "[Image]" placeholder rather than a
// blank line in the preview.
func documentPreview(d *document) string {
	var lines []string
	for i, lr := range d.logicalLines() {
		if i >= len(d.Blocks) {
			break
		}
		var text string
		if d.Blocks[i].Kind == BlockImage {
			text = "[Image]"
		} else {
			text = strings.TrimSpace(d.textRange(lr.Start, lr.End))
		}
		if text == "" {
			continue
		}
		lines = append(lines, text)
		if len(lines) >= documentPreviewMaxLines {
			break
		}
	}
	preview := strings.Join(lines, "\n")
	r := []rune(preview)
	if len(r) > documentPreviewMaxRunes {
		return string(r[:documentPreviewMaxRunes]) + "…"
	}
	return preview
}

// summarizeDocument derives a documentSummary from one storage entry's
// own metadata plus its raw saved bytes. Data unparseable by
// unmarshalDocument (a corrupt save) still gets a summary, just with
// Title "Untitled" and an empty Preview rather than failing the whole
// list over one bad entry -- the same "don't let one bad save block
// everything else" posture parseConfig's own doc comment takes for
// settings.
func summarizeDocument(meta storage.Meta, data []byte) documentSummary {
	title := "Untitled"
	preview := ""
	var tags []string
	if d, err := unmarshalDocument(string(data), "docmanager-summary"); err == nil {
		title = documentTitle(d)
		preview = documentPreview(d)
		tags = d.Tags
	}
	return documentSummary{ID: meta.ID, Title: title, Preview: preview, UpdatedAt: meta.UpdatedAt, Size: meta.Size, Tags: tags}
}

// filterDocumentSummaries returns the entries whose own Title contains
// query, case-insensitively -- the document manager's own search box,
// re-run against the already-loaded list on every keystroke rather
// than a fresh List/Load round trip each time (the same "filter what's
// already in memory" approach the font/special-character pickers'
// own search boxes already take). An empty/whitespace-only query
// matches everything, so clearing the box restores the full list
// rather than showing nothing.
func filterDocumentSummaries(summaries []documentSummary, query string) []documentSummary {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return summaries
	}
	var out []documentSummary
	for _, s := range summaries {
		if strings.Contains(strings.ToLower(s.Title), query) {
			out = append(out, s)
		}
	}
	return out
}

// filterDocumentSummariesByTag returns the entries that carry tag
// exactly (case-sensitive, matching AddDocumentTag's own exact-string
// footing) -- the document manager's own tag filter dropdown, applied
// alongside filterDocumentSummaries' text search rather than instead
// of it (applyDocumentManagerFilter runs both). An empty tag matches
// everything, the same "no filter selected" convention
// filterDocumentSummaries' own empty query takes.
func filterDocumentSummariesByTag(summaries []documentSummary, tag string) []documentSummary {
	if tag == "" {
		return summaries
	}
	var out []documentSummary
	for _, s := range summaries {
		for _, t := range s.Tags {
			if t == tag {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// allDocumentTags collects every distinct tag across summaries,
// sorted -- the document manager's own tag filter dropdown builds its
// option list from this each render, rather than keeping a separate
// cross-document tag registry: whatever tags are actually in use
// right now are the only ones worth offering as a filter.
func allDocumentTags(summaries []documentSummary) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range summaries {
		for _, t := range s.Tags {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	sort.Strings(out)
	return out
}

// sortDocumentSummariesByModified orders a document manager's own list
// most-recently-updated first -- the default order, matching Google
// Drive's own default "Last modified" sort. UpdatedAt is an RFC3339
// string, which sorts correctly as plain text; empty (LocalStorage
// tracks no timestamp of its own -- see storage.Meta's own doc comment)
// sorts last rather than first, so a backend with real timestamps
// still shows its newest documents up top. Ties -- including every
// entry on a backend with no timestamps at all -- fall back to ID,
// for a stable, deterministic order rather than whatever List happened
// to return them in.
func sortDocumentSummariesByModified(summaries []documentSummary) {
	sort.SliceStable(summaries, func(i, j int) bool {
		a, b := summaries[i], summaries[j]
		if a.UpdatedAt != b.UpdatedAt {
			if a.UpdatedAt == "" {
				return false
			}
			if b.UpdatedAt == "" {
				return true
			}
			return a.UpdatedAt > b.UpdatedAt
		}
		return a.ID < b.ID
	})
}

// sortDocumentSummariesByName orders a document manager's own list
// alphabetically by Title (case-insensitive, so "apple" and "Banana"
// interleave the way a user expects rather than every capital letter
// sorting before every lowercase one) -- the document manager's other
// sort option, alongside sortDocumentSummariesByModified. Ties fall
// back to ID for a stable, deterministic order.
func sortDocumentSummariesByName(summaries []documentSummary) {
	sort.SliceStable(summaries, func(i, j int) bool {
		a, b := summaries[i], summaries[j]
		al, bl := strings.ToLower(a.Title), strings.ToLower(b.Title)
		if al != bl {
			return al < bl
		}
		return a.ID < b.ID
	})
}

// newDocumentID generates a fresh, unique document identity for the
// document manager's "New Document"/"Duplicate" actions -- the same
// pattern newReplicaID (main.gox) uses for a document's own replica
// identity, just prefixed distinctly so the two ID spaces (documents
// vs. sync replicas) are never confused reading a saved storage key.
func newDocumentID() string {
	return "doc" + strconv.FormatInt(rand.Int63(), 36)
}

// formatByteSize renders n bytes as a short human-readable size
// (B/KB/MB/...) for the document manager's own list -- a document with
// an embedded image (an ImageSrc data URL, see exportsnapshot.go's own
// doc comment on that same encoding) can run well past what a raw
// byte count reads comfortably as.
func formatByteSize(n int) string {
	const unit = 1024
	if n < unit {
		return strconv.Itoa(n) + " B"
	}
	div, exp := int64(unit), 0
	for v := int64(n) / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(n)/float64(div), 'f', 1, 64) + " " + string("KMGTPE"[exp]) + "B"
}

// documentManagerMetaText formats a documentSummary's own UpdatedAt/
// Size into the one-line caption the document manager panel shows
// under each entry's own title -- just the size when the backend
// tracks no timestamp (LocalStorage -- see storage.Meta's own doc
// comment), "<timestamp> · <size>" once it does.
func documentManagerMetaText(s documentSummary) string {
	size := formatByteSize(s.Size)
	if s.UpdatedAt == "" {
		return size
	}
	return s.UpdatedAt + " · " + size
}
