// outlinemodel.go holds the document outline/navigator's pure logic
// -- document.outline() -- with no js/wasm build tag, the same "pure
// logic gets a plain native unit test" split undomodel.go's own doc
// comment establishes for undo.go. outline.go (wasm-only) is the
// panel wiring on top: rendering the list and jumping the cursor when
// an entry is clicked.
package editor

// outlineEntry is one heading's own entry in the document outline:
// Level (1/2/3, matching BlockHeading1/2/3), Text (that heading's own
// text, with no formatting), and Pos (its first character's position
// -- what clicking the entry moves the cursor to).
type outlineEntry struct {
	Level int
	Text  string
	Pos   int
}

// outline returns one entry per heading block, in document order --
// the data a document-outline/navigator panel lists to jump around a
// long document by its own heading structure, distinct from a
// generated table of contents (real document content, inserted into
// the document itself) -- this is editor chrome, closer to an IDE's
// own outline view.
func (d *document) outline() []outlineEntry {
	lines := d.logicalLines()
	var entries []outlineEntry
	for li, b := range d.Blocks {
		var level int
		switch b.Kind {
		case BlockHeading1:
			level = 1
		case BlockHeading2:
			level = 2
		case BlockHeading3:
			level = 3
		default:
			continue
		}
		if li >= len(lines) {
			continue
		}
		entries = append(entries, outlineEntry{
			Level: level,
			Text:  d.textRange(lines[li].Start, lines[li].End),
			Pos:   lines[li].Start,
		})
	}
	return entries
}
