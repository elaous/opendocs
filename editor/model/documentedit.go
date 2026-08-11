// documentedit.go holds document.go's own text-editing primitives --
// Insert/InsertPlain/InsertText, ReplaceRange, Backspace, Delete --
// split out of that file alongside documentformat.go/
// documentserialize.go, the same "split by concern" approach blocks.go
// was split by.
package model

import "unicode/utf8"

// Insert inserts text at every live cursor (replacing each one's own
// selection first, if any), formatted like the character immediately
// before each insertion point (or unformatted, at the very start of
// the document). Any '\n' within text grows Blocks with a new,
// default-Paragraph entry per new line at each cursor's own insertion
// point, keeping document's invariant intact even for a plain
// multi-line paste -- newlineSmart (blocks.go) is the dedicated
// Enter-key path that overrides this default with real
// list-continuation behavior.
func (d *Document) Insert(text string) {
	d.InsertText(text, true)
}

// InsertPlain is insert's counterpart for text that should never
// inherit whatever formatting already sits at the cursor -- always a
// blank charFormat{} instead. "Paste as text"/"paste without styles"'s
// own entry point: there's no *rich* clipboard format for this app to
// strip (the system clipboard only ever gives back plain text -- see
// browser.ReadClipboardText's own doc comment), so the only formatting
// a "without styles" paste can meaningfully strip is exactly this
// inherited-from-the-cursor default plain typing/insert already apply.
func (d *Document) InsertPlain(text string) {
	d.InsertText(text, false)
}

// InsertText is insert/insertPlain's shared body; inherit selects
// which of their two format rules applies -- see each one's own doc
// comment.
func (d *Document) InsertText(text string, inherit bool) {
	runes := []rune(text)
	newLines := countRune(runes, '\n')
	d.forEachCursorDescending(func(pos, anchor int) (int, int) {
		lo, hi := pos, anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		if hi > lo {
			d.deleteRange(lo, hi)
			pos = lo
		}
		format := CharFormat{}
		if inherit && pos > 0 {
			format = d.FmtAt(pos - 1)
		}
		li := LineContaining(d.LogicalLines(), pos)

		items := make([]Char, 0, utf8.RuneCountInString(text))
		for _, r := range text {
			items = append(items, Char{Rune: r, Fmt: format})
		}
		d.buf.InsertAt(pos, items...)

		if newLines > 0 {
			inserted := make([]BlockMeta, newLines)
			for i := range inserted {
				inserted[i] = BlockMeta{ID: d.nextBlockID(), Kind: BlockParagraph}
			}
			blocks := make([]BlockMeta, 0, len(d.Blocks)+newLines)
			blocks = append(blocks, d.Blocks[:li+1]...)
			blocks = append(blocks, inserted...)
			blocks = append(blocks, d.Blocks[li+1:]...)
			d.Blocks = blocks
		}

		newPos := pos + len(runes)
		return newPos, newPos
	})
	d.resetBlockIfEmptyDoc()
	d.resetFormulaLineIfEmpty()
}

// ReplaceRange replaces buf[lo:hi) with replacement's own runes,
// inheriting formatting from the character immediately before lo (the
// same "formatted like the character immediately before each
// insertion point" rule insert() itself follows) and collapsing the
// primary cursor to just after the inserted text. Shared by the
// context menu's own "apply a spelling suggestion" action
// (spellSuggestions' counterpart in document space) and "Translate"'s
// own real-backend result (task #106) -- both replace a fixed range
// with plain text chosen once, not a per-cursor operation, so both
// discard every other live cursor, the same posture insertLink
// already takes for the same reason.
func (d *Document) ReplaceRange(lo, hi int, replacement string) {
	format := CharFormat{}
	if hi > lo {
		// The replaced range's own first character's format, captured
		// before deleteRange -- not the character preceding lo (task
		// #224's own "spellchecker removes links"): a corrected word's
		// own Href/StyleName/Color would otherwise be discarded and the
		// replacement would instead inherit whatever formatting
		// precedes it, which is often plain text right before a link.
		format = d.FmtAt(lo)
		d.deleteRange(lo, hi)
	} else if lo > 0 {
		format = d.FmtAt(lo - 1)
	}
	runes := []rune(replacement)
	items := make([]Char, len(runes))
	for i, r := range runes {
		items[i] = Char{Rune: r, Fmt: format}
	}
	d.buf.InsertAt(lo, items...)
	d.Cursor, d.Anchor = lo+len(runes), lo+len(runes)
	d.ExtraCursors = nil
}

// Backspace deletes, at every live cursor, that cursor's own selection
// -- or the character before it if it has none -- removing the
// BlockMeta for any line that gets merged away when that character is
// a '\n'.
func (d *Document) Backspace() {
	d.forEachCursorDescending(func(pos, anchor int) (int, int) {
		lo, hi := pos, anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		if hi > lo {
			d.deleteRange(lo, hi)
			return lo, lo
		}
		if pos == 0 {
			return pos, anchor
		}
		mergedLine := -1
		if d.RuneAt(pos-1) == '\n' {
			li := LineContaining(d.LogicalLines(), pos)
			// Merging a table cell's own line into its predecessor (or a
			// predecessor's line into a cell) would fold two of the
			// table's own grid slots into one without any of the
			// TableRow/TableCol/TableRows/TableCols bookkeeping updating to
			// match -- backspace at a cell's own start is a no-op instead,
			// the same boundary DeleteTableRow/DeleteTableColumn (not
			// backspace) are the deliberate way to shrink a table.
			if d.Blocks[li].Kind == BlockTableCell || (li > 0 && d.Blocks[li-1].Kind == BlockTableCell) {
				return pos, anchor
			}
			mergedLine = li
		}
		d.buf.DeleteAt(pos-1, 1)
		if mergedLine >= 0 {
			d.Blocks = append(d.Blocks[:mergedLine], d.Blocks[mergedLine+1:]...)
		}
		return pos - 1, pos - 1
	})
	d.resetBlockIfEmptyDoc()
	d.resetFormulaLineIfEmpty()
}

// Delete deletes, at every live cursor, that cursor's own selection --
// or the character after it if it has none -- removing the BlockMeta
// for any line that gets merged away when that character is a '\n'.
func (d *Document) Delete() {
	d.forEachCursorDescending(func(pos, anchor int) (int, int) {
		lo, hi := pos, anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		if hi > lo {
			d.deleteRange(lo, hi)
			return lo, lo
		}
		if pos >= d.Len() {
			return pos, anchor
		}
		mergedLine := -1
		if d.RuneAt(pos) == '\n' {
			li := LineContaining(d.LogicalLines(), pos+1)
			// See backspace's own doc comment for why a table cell boundary
			// blocks this merge.
			if d.Blocks[li].Kind == BlockTableCell || (li > 0 && d.Blocks[li-1].Kind == BlockTableCell) {
				return pos, anchor
			}
			mergedLine = li
		}
		d.buf.DeleteAt(pos, 1)
		if mergedLine >= 0 {
			d.Blocks = append(d.Blocks[:mergedLine], d.Blocks[mergedLine+1:]...)
		}
		return pos, pos
	})
	d.resetBlockIfEmptyDoc()
	d.resetFormulaLineIfEmpty()
}
