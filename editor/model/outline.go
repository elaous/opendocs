// outline.go holds the document outline/navigator's pure logic
// -- document.outline() -- with no js/wasm build tag, the same "pure
// logic gets a plain native unit test" split undo.go's own doc
// comment establishes for undo.go. outline.go (wasm-only) is the
// panel wiring on top: rendering the list and jumping the cursor when
// an entry is clicked.
package model

// outlineEntry is one heading's own entry in the document outline:
// Level (1-6, from the resolved Style's own OutlineLevel), Text (that
// heading's own text, with no formatting), and Pos (its first
// character's position -- what clicking the entry moves the cursor
// to).
type outlineEntry struct {
	Level int
	Text  string
	Pos   int
}

// Outline returns one entry per heading block, in document order --
// the data a document-Outline/navigator panel lists to jump around a
// long document by its own heading structure, distinct from a
// generated table of contents (real document content, inserted into
// the document itself) -- this is editor chrome, closer to an IDE's
// own Outline view. GenerateTableOfContents (toc.go) formats this same
// list into that document content, so both features always agree on
// which blocks are headings.
//
// A block counts as a heading purely by its resolved Style's own
// OutlineLevel (StyleForBlock(li).OutlineLevel), not by BlockKind --
// so a block styled "Heading 4" (a real style, but no BlockKind of its
// own -- see styles.go's own doc comment on why Kind and Style are
// deliberately separate) shows up here too, and a custom style with
// its own OutlineLevel set via the Style Editor works identically to a
// built-in heading style. This also means adding, removing, or
// changing a style's own OutlineLevel changes what Outline()/TOC
// includes the next time either runs -- no separate "which styles
// build the outline" list to keep in sync, since the style *is* that
// list.
func (d *Document) Outline() []outlineEntry {
	lines := d.LogicalLines()
	var entries []outlineEntry
	for li := range d.Blocks {
		level := d.StyleForBlock(li).OutlineLevel
		if level <= 0 {
			continue
		}
		if li >= len(lines) {
			continue
		}
		entries = append(entries, outlineEntry{
			Level: level,
			Text:  d.TextRange(lines[li].Start, lines[li].End),
			Pos:   lines[li].Start,
		})
	}
	return entries
}
