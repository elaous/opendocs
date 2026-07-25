// toc.go generates a table of contents (task #87) -- real document
// content inserted into the document itself, distinct from the
// document outline/navigator (task #110, editor chrome, see
// outline.go's own doc comment on Outline). GenerateTableOfContents
// is pure, taking Outline's own entries and a pageOf lookup rather
// than computing page numbers itself, so it needs no js/wasm
// dependency and no real layout pass to unit test -- toc.go (wasm-
// only) supplies the real pageOf (Layout.Chars[pos].Page, see that
// field's own doc comment) and wires the toolbar/File-menu action.
package model

import (
	"strconv"
	"strings"
)

// tocLineWidth is the target rune width of one generated TOC line
// (label + leader dots + page number) -- a fixed best-effort column,
// not a pixel-precise one: this app's canvas rendering uses
// proportional fonts, so unlike a real word processor's own right-tab
// stop, the printed dots won't land on an exactly common right edge.
// Still the recognizable "table of contents" shape, just approximate.
const tocLineWidth = 60

// GenerateTableOfContents formats entries (Document.Outline()'s own
// heading list) into a static block of text: one line per heading,
// indented two spaces per level beyond the first, leader-dotted out
// to pageOf's own 1-indexed page number for that heading's position.
// "" for a document with no headings.
//
// This is a snapshot, not a live field: like Word's own un-updated
// TOC, or this app's own BlockFormula ("no real math typesetting"),
// it reflects the document exactly as it stood the moment Insert
// Table of Contents ran, and doesn't reflow on later edits --
// re-running the same command replaces it with a fresh one.
func GenerateTableOfContents(entries []outlineEntry, pageOf func(pos int) int) string {
	if len(entries) == 0 {
		return ""
	}
	lines := make([]string, len(entries))
	for i, e := range entries {
		label := strings.Repeat("  ", e.Level-1) + e.Text
		page := pageOf(e.Pos) + 1
		pageStr := strconv.Itoa(page)
		dots := tocLineWidth - len([]rune(label)) - len(pageStr)
		if dots < 3 {
			dots = 3
		}
		lines[i] = label + " " + strings.Repeat(".", dots-1) + pageStr
	}
	return strings.Join(lines, "\n")
}
