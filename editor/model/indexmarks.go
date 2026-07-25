// indexmarks.go is the back-of-book index's own data (task #87,
// the second, separate gap this task's own ROADMAP entry named
// alongside the table of contents): a document-level list of marked
// terms, each anchored to the position it was marked at, and
// GenerateIndex, which collects them into the alphabetized "term,
// page, page, page" listing a printed book's own index uses.
//
// IndexMark.Pos is a plain position, not a per-character anchor the
// way Comment's own CommentID is (see charFormat.CommentID's own doc
// comment for that trick) -- see document.IndexMarks's own doc
// comment for why: an index entry has no highlighted range of its own
// to keep in sync as the surrounding text is edited, so there's
// nothing a per-character field would buy here that a plain Pos
// doesn't already give more simply, at the honestly-documented cost
// of a mark's own page number going stale if the document is edited
// elsewhere before Insert Index is re-run.
package model

import (
	"sort"
	"strconv"
	"strings"
)

// IndexMark is one back-of-book index entry: Term is the marked
// phrase (as the user typed it, not normalized -- GenerateIndex
// does its own case-insensitive grouping without mutating this), Pos
// is the document position it was marked at.
type IndexMark struct {
	Term string
	Pos  int
}

// MarkForIndex appends a new index mark at pos -- a no-op with an
// empty term (the "Mark for Index" prompt was cancelled or left
// blank). Multiple marks may share a term (marking the same word
// wherever it appears in the document is the whole point of an
// index) or even the exact same Pos (re-marking doesn't overwrite/
// dedupe -- GenerateIndex's own page-number dedup is what keeps a
// double-mark from showing a duplicate page).
func (d *Document) MarkForIndex(pos int, term string) {
	if term == "" {
		return
	}
	d.IndexMarks = append(d.IndexMarks, IndexMark{Term: term, Pos: pos})
}

// RemoveIndexMark removes the mark at index i (as listed in
// d.IndexMarks) -- a no-op if i is out of range.
func (d *Document) RemoveIndexMark(i int) {
	if i < 0 || i >= len(d.IndexMarks) {
		return
	}
	d.IndexMarks = append(d.IndexMarks[:i], d.IndexMarks[i+1:]...)
}

// GenerateIndex formats marks into a static, alphabetized index: one
// line per distinct term (grouped case-insensitively, trimmed of
// surrounding whitespace -- a mark left blank/whitespace-only by some
// other path is silently skipped), each followed by every page it was
// marked on, deduplicated and sorted, comma-separated. A term's own
// displayed casing comes from whichever mark for it was added first.
// "" for no marks.
//
// Like GenerateTableOfContents, this is a snapshot, not a live field
// -- see IndexMark's own doc comment for the staleness tradeoff that
// implies.
func GenerateIndex(marks []IndexMark, pageOf func(pos int) int) string {
	type entry struct {
		display string
		pages   map[int]bool
	}
	var order []string
	byKey := map[string]*entry{}
	for _, m := range marks {
		term := strings.TrimSpace(m.Term)
		if term == "" {
			continue
		}
		key := strings.ToLower(term)
		e, ok := byKey[key]
		if !ok {
			e = &entry{display: term, pages: map[int]bool{}}
			byKey[key] = e
			order = append(order, key)
		}
		e.pages[pageOf(m.Pos)+1] = true
	}
	if len(order) == 0 {
		return ""
	}
	sort.Strings(order)
	lines := make([]string, len(order))
	for i, key := range order {
		e := byKey[key]
		pages := make([]int, 0, len(e.pages))
		for p := range e.pages {
			pages = append(pages, p)
		}
		sort.Ints(pages)
		pageStrs := make([]string, len(pages))
		for j, p := range pages {
			pageStrs[j] = strconv.Itoa(p)
		}
		lines[i] = e.display + "  " + strings.Join(pageStrs, ", ")
	}
	return strings.Join(lines, "\n")
}
