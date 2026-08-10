// linewise.go adds VSCode-style commands on top of document.go's
// GapBuffer-backed character buffer: move/duplicate the *logical* line
// containing the cursor, transform a selection's case, and jump/select
// by word boundary. "Logical line" here means a run of characters
// delimited by '\n' -- deliberately not layout.go's charLayout.Line,
// which counts word-*wrapped* visual rows instead (a single logical
// line wrapped across three rows is still one line to Alt+Up/Down or
// Shift+Alt+Down, the same distinction a real editor with soft wrap
// makes).
package model

import "unicode"

// lineRange is one logical line's character span in document: [Start,
// End), not including its own trailing '\n' (there is none for the
// last line).
type lineRange struct {
	Start, End int
}

// LogicalLines splits d's characters on '\n' into lineRanges.
func (d *Document) LogicalLines() []lineRange {
	lines := make([]lineRange, 0, 1)
	start := 0
	n := d.Len()
	for i := 0; i < n; i++ {
		if d.RuneAt(i) == '\n' {
			lines = append(lines, lineRange{Start: start, End: i})
			start = i + 1
		}
	}
	return append(lines, lineRange{Start: start, End: n})
}

// LineContaining returns the index into lines of the line containing
// character position idx (idx == a line's End -- the position right
// before its '\n', or end of document -- still belongs to that line,
// not the next one).
func LineContaining(lines []lineRange, idx int) int {
	for i, l := range lines {
		if idx >= l.Start && idx <= l.End {
			return i
		}
	}
	return len(lines) - 1
}

// MoveLineUp swaps the logical line containing the primary cursor with
// the one immediately above it (VSCode's Alt+Up), keeping the cursor
// at the same column within its line's content and moving that line's
// BlockMeta along with it. No-op on the first line.
//
// Multi-cursor support isn't implemented for this (or moveLineDown/
// duplicateLine below): swapping lines while other cursors sit
// somewhere in the affected span would leave their Pos/Anchor silently
// pointing at the wrong place, since -- unlike insert/backspace/delete,
// which fan out across every cursor deliberately -- this mutates the
// buffer (and Blocks) via a single, primary-cursor-specific path.
// Rather than leave that corruption possible, these three collapse to
// just the primary first: using one of them while multiple cursors are
// active drops back to single-cursor mode, a clearly-visible effect
// instead of a silent bug.
func (d *Document) MoveLineUp() {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if li == 0 {
		return
	}
	// Swapping either line's BlockMeta out from under a table cell
	// (its own, or the neighbor it would trade places with) would
	// scramble the table's row-major grid without any of the
	// TableRow/TableCol fields actually changing to match -- table
	// rows/columns move via InsertTableRow/InsertTableColumn/
	// DeleteTableRow/DeleteTableColumn instead, never this.
	if d.Blocks[li].Kind == BlockTableCell || d.Blocks[li-1].Kind == BlockTableCell {
		return
	}
	d.swapLines(lines[li-1], lines[li], li-1, li)
}

// MoveLineDown is moveLineUp's mirror (VSCode's Alt+Down). No-op on
// the last line. See moveLineUp's doc comment for why this collapses
// to the primary cursor first.
func (d *Document) MoveLineDown() {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if li >= len(lines)-1 {
		return
	}
	// See moveLineUp's own doc comment for why a table cell blocks this.
	if d.Blocks[li].Kind == BlockTableCell || d.Blocks[li+1].Kind == BlockTableCell {
		return
	}
	d.swapLines(lines[li], lines[li+1], li, li+1)
}

// swapLines exchanges two adjacent lineRanges (a immediately above b,
// at indices ai/bi) in place, moving the cursor and both lines'
// BlockMeta along with their text.
func (d *Document) swapLines(a, b lineRange, ai, bi int) {
	col := d.Cursor - a.Start
	onA := d.Cursor <= a.End
	if !onA {
		col = d.Cursor - b.Start
	}

	aChars := d.buf.Slice(a.Start, a.End)
	bChars := d.buf.Slice(b.Start, b.End)

	d.buf.DeleteAt(a.Start, b.End-a.Start)
	replacement := make([]Char, 0, len(aChars)+len(bChars)+1)
	replacement = append(replacement, bChars...)
	replacement = append(replacement, Char{Rune: '\n'})
	replacement = append(replacement, aChars...)
	d.buf.InsertAt(a.Start, replacement...)

	d.Blocks[ai], d.Blocks[bi] = d.Blocks[bi], d.Blocks[ai]

	// b's content now sits first (at a.Start), a's content second, right
	// after b's (possibly different) length plus the separator.
	if onA {
		d.Cursor = a.Start + len(bChars) + 1 + col
	} else {
		d.Cursor = a.Start + col
	}
	d.Anchor = d.Cursor
}

// DuplicateLine inserts a copy of the logical line containing the
// primary cursor (text and BlockMeta both) directly below itself
// (VSCode's Shift+Alt+Down), leaving the cursor at the same column in
// the new copy. See moveLineUp's doc comment for why this collapses to
// the primary cursor first.
func (d *Document) DuplicateLine() {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	// A duplicated table cell would be an extra BlockTableCell the
	// table's own TableRows*TableCols shape doesn't account for --
	// InsertTableRow/InsertTableColumn are the table-aware way to add
	// more cells; this is a no-op inside one instead of silently
	// corrupting the grid.
	if d.Blocks[li].Kind == BlockTableCell {
		return
	}
	l := lines[li]
	col := d.Cursor - l.Start

	lineChars := d.buf.Slice(l.Start, l.End)
	insert := make([]Char, 0, len(lineChars)+1)
	insert = append(insert, Char{Rune: '\n'})
	insert = append(insert, lineChars...)
	d.buf.InsertAt(l.End, insert...)

	// The copy is a genuinely new, distinct line -- it gets its own
	// fresh ID (matching Kind, but not ID, from the original), since
	// two lines sharing one ID would corrupt sync.go's docSync, which
	// keys a gojiberry/crdt.Block by BlockMeta.ID: a later edit to
	// either copy would look like an edit to the *same* remote block.
	blocks := make([]BlockMeta, 0, len(d.Blocks)+1)
	blocks = append(blocks, d.Blocks[:li+1]...)
	blocks = append(blocks, BlockMeta{ID: d.nextBlockID(), Kind: d.Blocks[li].Kind})
	blocks = append(blocks, d.Blocks[li+1:]...)
	d.Blocks = blocks

	d.Cursor = l.End + 1 + col
	d.Anchor = d.Cursor
}

// AddCursorsToLineEnds converts the current selection into one cursor
// per logical line it spans, each landed at that line's own end and
// collapsed (no residual selection) -- VSCode's own Shift+Alt+I
// ("Add Cursors to Line Ends", task #155). A no-op with no selection.
// Collapses to the primary cursor's own selection first (see
// moveLineUp's own doc comment for why: a pre-existing multi-cursor
// selection spanning several lines each has no single well-defined
// answer for "cursors at these lines' own ends" without inventing a
// merge rule nothing else in this file needs).
//
// hi (Selection's own exclusive upper bound) is looked up via hi-1,
// not hi itself: hi landing exactly on a later line's own Start (nothing
// of that line actually selected, just the previous line's trailing
// '\n') would otherwise credit that untouched line with its own
// cursor -- hi-1 is always the last genuinely selected character, so
// its line is the real last line touched.
func (d *Document) AddCursorsToLineEnds() {
	d.CollapseCursors()
	if !d.HasSelection() {
		return
	}
	lo, hi := d.Selection()
	lines := d.LogicalLines()
	firstLi := LineContaining(lines, lo)
	lastLi := LineContaining(lines, hi-1)

	cs := make([]Cursor, 0, lastLi-firstLi+1)
	for li := firstLi; li <= lastLi; li++ {
		pos := lines[li].End
		cs = append(cs, Cursor{Pos: pos, Anchor: pos})
	}
	d.setCursors(cs)
}

// isWordChar reports whether r counts as part of a "word" for
// word-boundary movement/selection -- letters, digits, underscore
// (the same class \w matches in most regex flavors), and combining
// marks (task #134's own IsCombiningMark: Thai/Devanagari vowel and
// tone signs, Hebrew niqqud, Arabic harakat, ...), so a Ctrl+Left/
// Right word jump stops at a whole base+marks cluster's own edge
// rather than mid-cluster, the same "one atomic step" treatment
// NextGraphemeBoundary/PrevGraphemeBoundary (graphemes.go) already
// give a plain, unmodified Left/Right.
func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || IsCombiningMark(r)
}

// WordBoundaryForward returns the index just past the end of the next
// word in d after idx (skipping any non-word run first) -- Ctrl+
// Right's target.
func WordBoundaryForward(d *Document, idx int) int {
	n := d.Len()
	i := idx
	for i < n && !isWordChar(d.RuneAt(i)) {
		i++
	}
	for i < n && isWordChar(d.RuneAt(i)) {
		i++
	}
	return i
}

// WordBoundaryBackward is wordBoundaryForward's mirror for Ctrl+Left.
func WordBoundaryBackward(d *Document, idx int) int {
	i := idx
	for i > 0 && !isWordChar(d.RuneAt(i-1)) {
		i--
	}
	for i > 0 && isWordChar(d.RuneAt(i-1)) {
		i--
	}
	return i
}

// WordRangeAt returns the bounds of the "word" touching idx -- a
// double-click's target. Prefers the run of word chars (isWordChar)
// that idx sits inside or right after; if idx isn't touching a word at
// all (clicked whitespace/punctuation, e.g. between two words), falls
// back to the contiguous run of non-word, non-newline chars there
// instead, so a double-click anywhere still selects *something*
// bounded rather than either nothing or the whole line.
func WordRangeAt(d *Document, idx int) (lo, hi int) {
	n := d.Len()
	idx = Clamp(idx, 0, n)

	at := idx
	if at >= n || !isWordChar(d.RuneAt(at)) {
		if at > 0 && isWordChar(d.RuneAt(at-1)) {
			at--
		}
	}
	if at < n && isWordChar(d.RuneAt(at)) {
		lo, hi = at, at+1
		for lo > 0 && isWordChar(d.RuneAt(lo-1)) {
			lo--
		}
		for hi < n && isWordChar(d.RuneAt(hi)) {
			hi++
		}
		return lo, hi
	}

	lo, hi = idx, idx
	for lo > 0 && !isWordChar(d.RuneAt(lo-1)) && d.RuneAt(lo-1) != '\n' {
		lo--
	}
	for hi < n && !isWordChar(d.RuneAt(hi)) && d.RuneAt(hi) != '\n' {
		hi++
	}
	return lo, hi
}

// isSentenceTerminator reports whether r ends a sentence -- the
// standard '.'/'!'/'?' set, not a full abbreviation-aware parse (a
// triple-click's own target only needs "roughly the phrase around
// here," not perfect grammar).
func isSentenceTerminator(r rune) bool {
	return r == '.' || r == '!' || r == '?'
}

// isClosingQuoteOrParen reports whether r is a closing bracket or
// quote mark that conventionally trails right after a sentence's own
// terminator (e.g. the '"' in `He said "no."`) -- SentenceRangeAt
// folds a run of these into the sentence rather than stopping at the
// bare terminator.
func isClosingQuoteOrParen(r rune) bool {
	switch r {
	case '"', '\'', ')', ']', '}', '”', '’', '»':
		return true
	}
	return false
}

// SentenceRangeAt returns the bounds of the sentence containing idx,
// scoped to idx's own logical line -- a triple-click's target. A
// sentence runs from just after the previous terminator (.!?) plus any
// whitespace immediately following it (or the line's own start, if
// there's no previous terminator) up to and including the next
// terminator plus any immediately-following closing quote/paren (or
// the line's own end, if there's no next terminator).
func SentenceRangeAt(d *Document, idx int) (lo, hi int) {
	lines := d.LogicalLines()
	li := LineContaining(lines, idx)
	if li < 0 {
		return idx, idx
	}
	start, end := lines[li].Start, lines[li].End
	idx = Clamp(idx, start, end)

	lo = idx
	for lo > start && !isSentenceTerminator(d.RuneAt(lo-1)) {
		lo--
	}
	for lo < end && lo < idx && unicode.IsSpace(d.RuneAt(lo)) {
		lo++
	}

	hi = idx
	for hi < end && !isSentenceTerminator(d.RuneAt(hi)) {
		hi++
	}
	if hi < end {
		hi++
		for hi < end && isClosingQuoteOrParen(d.RuneAt(hi)) {
			hi++
		}
	}
	return lo, hi
}
