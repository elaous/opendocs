// documentmanagermodel.go holds the document manager's pure logic --
// deriving a display title from a document's own text, ordering the
// list a document manager panel shows, and generating fresh document
// IDs -- with no js/wasm build tag, the same "pure logic gets a plain
// native unit test" split outlinemodel.go's own doc comment
// establishes for outline.go. documentmanager.go (wasm-only) is the
// panel wiring: rendering the list against whatever StorageAdapter is
// configured, and the open/duplicate/delete/new-document actions
// themselves.
package main

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// documentSummary is one entry in the document manager's own list:
// StorageMeta's identity/bookkeeping plus a human-readable Title
// derived from the document's own content -- documents have no
// separate title field of their own (see documentTitle).
type documentSummary struct {
	ID        string
	Title     string
	UpdatedAt string
	Size      int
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

// summarizeDocument derives a documentSummary from one storage entry's
// own metadata plus its raw saved bytes. Data unparseable by
// unmarshalDocument (a corrupt save) still gets a summary, just with
// Title "Untitled" rather than failing the whole list over one bad
// entry -- the same "don't let one bad save block everything else"
// posture parseConfig's own doc comment takes for settings.
func summarizeDocument(meta StorageMeta, data []byte) documentSummary {
	title := "Untitled"
	if d, err := unmarshalDocument(string(data), "docmanager-summary"); err == nil {
		title = documentTitle(d)
	}
	return documentSummary{ID: meta.ID, Title: title, UpdatedAt: meta.UpdatedAt, Size: meta.Size}
}

// sortDocumentSummaries orders a document manager's own list most-
// recently-updated first. UpdatedAt is an RFC3339 string, which sorts
// correctly as plain text; empty (LocalStorage tracks no timestamp of
// its own -- see StorageMeta's own doc comment) sorts last rather than
// first, so a backend with real timestamps still shows its newest
// documents up top. Ties -- including every entry on a backend with no
// timestamps at all -- fall back to ID, for a stable, deterministic
// order rather than whatever List happened to return them in.
func sortDocumentSummaries(summaries []documentSummary) {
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
// an embedded image (an ImageSrc data URL, see exportmodel.go's own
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
// tracks no timestamp (LocalStorage -- see StorageMeta's own doc
// comment), "<timestamp> · <size>" once it does.
func documentManagerMetaText(s documentSummary) string {
	size := formatByteSize(s.Size)
	if s.UpdatedAt == "" {
		return size
	}
	return s.UpdatedAt + " · " + size
}
