// blockshortcuts.go holds blocks.go's own Markdown/script/table typing
// shortcuts and Enter-key handling -- split out of blocks.go (which
// otherwise grew to hold every block-related concern in one file) as
// its own "typing converts a line/span as you go" grouping, alongside
// blockcolumns.go/blockformat.go/blockimages.go/blocktables.go.
package model

import (
	"strings"
	"unicode"
)

// markdownShortcut maps a line's exact text so far (not including the
// just-typed trigger space) to the BlockKind it converts to -- the
// same "type a prefix + space" convention Notion and Google Docs use.
// Only matches when the prefix is the *entire* line (checked by
// tryMarkdownShortcut), so "# " isn't a shortcut when it isn't at the
// very start of an otherwise-empty line.
var markdownShortcut = map[string]BlockKind{
	"#":   BlockHeading1,
	"##":  BlockHeading2,
	"###": BlockHeading3,
	"-":   BlockBulletItem,
	"*":   BlockBulletItem,
	"1.":  BlockNumberedItem,
	">":   BlockQuote,
	"$$":  BlockFormula,
}

// TryMarkdownShortcut checks whether the line containing the primary
// cursor now reads as one of markdownShortcut's triggers (a recognized
// prefix immediately followed by triggerRune, a space -- or three
// backticks for code, triggerRune being the third) and, if so,
// converts that line to the matching BlockKind and deletes the typed
// trigger text (the shortcut consumes itself, the same way Notion's
// does). Reports whether a conversion happened. Must be called
// immediately after the triggering rune has already been inserted.
//
// Multi-cursor support isn't implemented for this: converting one
// line's Kind and deleting its trigger text is a single-line,
// single-cursor operation, and doing it independently per cursor would
// mean each cursor's own line might convert to a different kind in the
// same keystroke -- a much bigger feature than "port the existing
// shortcut". Rather than leave multi-cursor state silently
// corrupted by a same-keystroke conversion on just one line, this only
// collapses to the primary cursor when a shortcut actually fires (not
// unconditionally), so plain multi-cursor typing that never happens to
// match a trigger is unaffected.
func (d *Document) TryMarkdownShortcut(triggerRune rune) bool {
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	line := lines[li]

	// A table cell's Kind is load-bearing grid structure (every other
	// cell's own TableRow/TableCol math assumes every cell in the
	// table is still BlockTableCell) -- converting one to a heading/
	// bullet/quote/code block here would corrupt the table, so typing
	// what would otherwise be a shortcut trigger inside a cell just
	// stays plain text instead.
	if d.Blocks[li].Kind == BlockTableCell {
		return false
	}

	if triggerRune == '`' {
		if d.TextRange(line.Start, d.Cursor) == "```" {
			d.CollapseCursors()
			d.removeRange(line.Start, d.Cursor)
			d.Blocks[li].Kind = BlockCode
			d.Blocks[li].StyleName = ""
			return true
		}
		return false
	}

	prefix := d.TextRange(line.Start, d.Cursor-1)
	kind, ok := markdownShortcut[prefix]
	if !ok {
		return false
	}
	d.CollapseCursors()
	d.removeRange(line.Start, d.Cursor)
	d.Blocks[li].Kind = kind
	// A shortcut converting this line's own Kind also clears any
	// leftover explicit StyleName (back to "", meaning "use this new
	// Kind's own DefaultStyleNameForKind") -- without this, a line that
	// happens to already carry an explicit StyleName from an earlier,
	// unrelated pick (even "Normal", which SetBlockStyle writes
	// literally rather than clearing to "") would silently keep
	// resolving to that stale style after the shortcut fires: it would
	// look and behave like whatever that old style was, not the heading/
	// bullet/quote/code block the user just asked for by typing the
	// shortcut. StyleForBlock's own "explicit StyleName always wins over
	// Kind's default" rule (styles.go) makes that silent, easy to miss
	// visually, and -- since Document.Outline() switched from reading
	// Kind directly to reading the resolved Style's own OutlineLevel --
	// it would also silently exclude a real, freshly-typed "# " heading
	// from the outline/TOC/link-heading-picker.
	d.Blocks[li].StyleName = ""
	return true
}

// InsertFormula converts the primary cursor's own current line to
// BlockFormula -- the toolbar's own Insert Formula button, a discoverable
// alternative to typing the "$$ " Markdown shortcut (markdownShortcut's
// own "$$" entry above) for the same conversion. Unlike InsertImage/
// InsertFormField, this never splits the line or adds a trailing
// paragraph: a formula holds real, further-typed text (the same shape
// BlockCode already has), so the cursor stays exactly where it is,
// ready to keep typing the expression, the same place "$$ " itself
// would leave it. A no-op on a BlockTableCell line, the same
// grid-integrity guard TryMarkdownShortcut's own doc comment explains.
func (d *Document) InsertFormula() {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if d.Blocks[li].Kind == BlockTableCell {
		return
	}
	d.Blocks[li].Kind = BlockFormula
}

// TryScriptShortcut is markdownShortcut's own sibling for task #163's
// `x^2^`/`x_2_` Superscript/Subscript typing shortcuts (Pandoc's own
// closing-delimiter convention): unlike TryMarkdownShortcut, this
// converts a mid-line *span*'s CharFormat, not a whole line's own
// Kind, so it can't reuse that function's line-Kind-only shape --
// triggered the moment the *second* matching delimiter (`^` for
// Superscript, `_` for Subscript) is typed, it scans backward for the
// nearest unmatched opening delimiter of the same rune since the
// current line's own start, and if one exists with at least one
// character between the two, removes both delimiters and turns
// everything that was between them into one Superscript/Subscript
// span via toggleSelectionFormat -- exactly ToggleSelectionFormatAllCursors'
// own single-cursor building block, just fed a range this hook
// computed instead of a live selection. No opening delimiter found (or
// an empty `^^`/`__` immediately typed) simply doesn't fire, leaving
// the typed text alone -- the same "no match, no-op" posture
// TryMarkdownShortcut already takes. Reports whether a conversion
// happened. Must be called immediately after the triggering rune has
// already been inserted.
//
// Multi-cursor support isn't implemented, for the same reason
// TryMarkdownShortcut's own doc comment gives: this only collapses to
// the primary cursor when a span actually converts (not
// unconditionally), so ordinary multi-cursor typing that never
// happens to complete a `^.../_...` pair is unaffected. Unlike
// TryMarkdownShortcut, there's no BlockTableCell guard -- this only
// ever touches CharFormat, never a block's own Kind, so it's just as
// safe inside a table cell as anywhere else.
func (d *Document) TryScriptShortcut(triggerRune rune) bool {
	var kind formatKind
	switch triggerRune {
	case '^':
		kind = FormatSuperscript
	case '_':
		kind = FormatSubscript
	default:
		return false
	}

	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	line := lines[li]

	closeIdx := d.Cursor - 1 // the just-typed closing delimiter itself
	openIdx := -1
	for i := closeIdx - 1; i >= line.Start; i-- {
		if d.RuneAt(i) == triggerRune {
			openIdx = i
			break
		}
	}
	if openIdx < 0 || closeIdx-openIdx < 2 {
		return false
	}

	d.CollapseCursors()
	d.removeRange(closeIdx, closeIdx+1)
	d.removeRange(openIdx, openIdx+1)
	spanLo, spanHi := openIdx, closeIdx-1
	d.toggleSelectionFormat(spanLo, spanHi, kind)
	d.Cursor, d.Anchor = spanHi, spanHi
	return true
}

// TryScriptShortcutOnEnter is TryScriptShortcut's natural-input
// counterpart (task #234): "2^3" or "H_2O" typed plainly, with no
// closing delimiter, converting on Enter rather than needing a second
// "^"/"_" typed as a closer. Scans backward from the cursor over a run
// of letters/digits for a single "^"/"_" immediately before it, itself
// preceded by at least one more letter/digit (so a delimiter with
// nothing on one side isn't treated as a script marker) -- and, since
// this fires on every Enter rather than only when a matching second
// delimiter was just typed, additionally requires a digit somewhere in
// the run being converted, matching both reported examples (exponent
// "3", subscript "2") and keeping this from firing on ordinary
// snake_case identifiers ending a line, which normally have no digits
// in their final segment. Only called from NewlineSmart, which has
// already collapsed to the primary cursor.
func (d *Document) TryScriptShortcutOnEnter() bool {
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	line := lines[li]

	end := d.Cursor
	hasDigit := false
	i := end - 1
	for i >= line.Start {
		r := d.RuneAt(i)
		if r == '^' || r == '_' {
			break
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		i--
	}
	if i < line.Start || end-i < 2 || !hasDigit {
		return false // no delimiter found, nothing after it, or no digit to convert
	}
	if i == line.Start || (!unicode.IsLetter(d.RuneAt(i-1)) && !unicode.IsDigit(d.RuneAt(i-1))) {
		return false // delimiter has nothing before it to attach to
	}

	var kind formatKind
	switch d.RuneAt(i) {
	case '^':
		kind = FormatSuperscript
	case '_':
		kind = FormatSubscript
	}
	d.removeRange(i, i+1)
	spanLo, spanHi := i, end-1
	d.toggleSelectionFormat(spanLo, spanHi, kind)
	d.Cursor, d.Anchor = spanHi, spanHi
	return true
}

// removeRange deletes buf[lo:hi) and collapses the primary cursor to
// lo. Callers must already have collapsed ExtraCursors first (see
// tryMarkdownShortcut), since this only ever touches the primary.
func (d *Document) removeRange(lo, hi int) {
	d.deleteRange(lo, hi)
	d.Cursor = lo
	d.Anchor = lo
}

// insertPlainTextAt inserts s's runes at raw buffer position pos with
// a zero-value CharFormat, the same "insert directly into the buffer,
// bypassing the cursor" primitive InsertLink's own d.buf.InsertAt call
// already establishes -- used by tryTableShortcut to fill in each
// header cell's own text at an exact position, independent of wherever
// the primary cursor currently sits.
func (d *Document) insertPlainTextAt(pos int, s string) {
	runes := []rune(s)
	items := make([]Char, len(runes))
	for i, r := range runes {
		items[i] = Char{Rune: r}
	}
	d.buf.InsertAt(pos, items...)
}

// tableSeparatorCols reports the column count of a Markdown table
// separator row (e.g. "|---|:---:|---|"): s must start and end with
// '|', splitting the interior into cells each made up only of '-' (at
// least one) with optional leading/trailing ':' alignment markers --
// captured only to validate the shape, not applied anywhere, since
// this codebase's own table model has no per-column alignment concept
// yet. Any other content (a real header row, most commonly) reports
// ok=false.
func tableSeparatorCols(s string) (cols int, ok bool) {
	if len(s) < 2 || s[0] != '|' || s[len(s)-1] != '|' {
		return 0, false
	}
	cells := strings.Split(s[1:len(s)-1], "|")
	for _, c := range cells {
		c = strings.TrimSpace(c)
		c = strings.TrimPrefix(c, ":")
		c = strings.TrimSuffix(c, ":")
		if c == "" || strings.Trim(c, "-") != "" {
			return 0, false
		}
	}
	return len(cells), true
}

// tablePipeRowCells splits a Markdown pipe-row line (e.g.
// "| Name | Age |") into its own cell texts, trimmed of surrounding
// whitespace -- s must start and end with '|', the same shape
// tableSeparatorCols requires. ok is false for anything else
// (including a line missing either outer pipe).
func tablePipeRowCells(s string) (cells []string, ok bool) {
	if len(s) < 2 || s[0] != '|' || s[len(s)-1] != '|' {
		return nil, false
	}
	parts := strings.Split(s[1:len(s)-1], "|")
	cells = make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells, true
}

// TryTableShortcut is Markdown auto-conversion's table half (task
// #162): the Enter right after a just-typed separator row
// ("|---|---|", tableSeparatorCols) converts that row and the header
// row immediately above it into a real single-row BlockTableCell
// table (the same InsertTable/retagTable grid every other table on
// this document uses), each header cell's own typed text copied into
// its matching cell -- the pipe/dash syntax is dropped entirely, the
// same "shortcut consumes itself" posture TryMarkdownShortcut already
// takes. Only fires at the very end of the document (the common
// "typing a table live" case): mid-document, deciding what happens to
// whatever already follows the separator row is a meaningfully bigger
// problem (splitting it around the new table the way InsertTable's
// own two-branch shape already knows how to, but only for an *empty*
// insertion point) than this v1 attempts -- see docs/ROADMAP.md's own
// note on this. Reports whether a conversion happened; false leaves
// NewlineSmart's own normal Enter behavior untouched.
//
// Multi-cursor support isn't implemented, for the same reason every
// other single-line structural shortcut in this file gives -- this is
// only ever called from NewlineSmart, which already collapses to the
// primary cursor before doing anything else.
func (d *Document) TryTableShortcut() bool {
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if li == 0 || li != len(lines)-1 || d.Cursor != d.Len() {
		return false // only fires completing the document's own last line
	}
	if d.Blocks[li].Kind != BlockParagraph {
		return false
	}
	sepLine := lines[li]
	cols, ok := tableSeparatorCols(d.TextRange(sepLine.Start, sepLine.End))
	if !ok {
		return false
	}
	if d.Blocks[li-1].Kind != BlockParagraph {
		return false
	}
	headerLine := lines[li-1]
	cells, ok := tablePipeRowCells(d.TextRange(headerLine.Start, headerLine.End))
	if !ok || len(cells) != cols {
		return false
	}

	// Drop the separator row entirely (and the '\n' that led into it),
	// then the header row's own pipe syntax, leaving one empty
	// paragraph line exactly where InsertTable's own "convert an empty
	// paragraph in place" branch expects one.
	d.deleteRange(headerLine.End, sepLine.End)
	d.deleteRange(headerLine.Start, headerLine.End)
	rowStart := headerLine.Start

	// Inserting cols newlines at that single empty line produces
	// cols+1 lines in its place -- the first cols become this table's
	// own row, the (cols+1)th a fresh trailing paragraph after it,
	// exactly the shape InsertTable's own doc comment describes.
	d.Cursor, d.Anchor = rowStart, rowStart
	d.Insert(strings.Repeat("\n", cols))
	d.retagTable(li-1, 1, cols, nil, TableSchemeDefault)

	lines = d.LogicalLines()
	for c := cols - 1; c >= 0; c-- {
		if cells[c] == "" {
			continue
		}
		d.insertPlainTextAt(lines[li-1+c].Start, cells[c])
	}

	lines = d.LogicalLines()
	trailing := lines[li-1+cols].Start
	d.Cursor, d.Anchor = trailing, trailing
	return true
}

// NewlineSmart handles the Enter key specifically -- unlike insert
// ("\n"), which a plain multi-line paste also goes through and which
// always defaults new lines to Paragraph, this implements Notion/
// Google Docs' actual Enter behavior: pressing Enter on an empty list
// item exits the list (converts it back to a paragraph in place,
// inserting no new line) rather than adding another empty item, and
// otherwise continues the current line's kind into the new line when
// it's a list item (so Enter partway through a bullet list keeps
// adding bullets) while every other kind's next line reverts to plain
// Paragraph (a heading/quote/code block's own formatting doesn't leak
// into whatever comes after it).
//
// Multi-cursor support isn't implemented here, for the same reason as
// moveLineUp/Down and duplicateLine (see linewise.go): deciding each
// new line's Kind is a per-line, primary-cursor-specific decision, and
// applying it independently at several cursors while they share and
// mutate the same Blocks slice would risk silently corrupting whichever
// cursor isn't processed first. Collapsing to the primary first makes
// that a visible, documented effect (multi-cursor Enter drops to
// single-cursor mode) instead of a latent bug.
func (d *Document) NewlineSmart() {
	d.CollapseCursors()
	// Task #234's own fix: a plain "2^3"/"H_2O" (no closing delimiter)
	// converts here, on Enter, rather than needing TryScriptShortcut's
	// own second "^"/"_" to be typed as a closer -- see
	// TryScriptShortcutOnEnter's own doc comment. Called before
	// computing lines/li/line/kind below (not after, the way
	// TryTableShortcut's own early-return call is): it mutates the
	// buffer in place (removing the delimiter) without changing block
	// structure, so unlike TryTableShortcut this never returns early --
	// the rest of NewlineSmart's own Enter handling still needs to run
	// against post-mutation positions, which recomputing lines/line
	// here (rather than after) guarantees.
	d.TryScriptShortcutOnEnter()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	line := lines[li]
	kind := d.Blocks[li].Kind

	// A table cell has nowhere for a new BlockMeta line to go without
	// corrupting the grid (every cell after it would need renumbering,
	// and the line would sit outside the row/col shape entirely) -- a
	// cell can only ever be one logical line, so Enter inside one
	// inserts a soft break instead (the same character Shift+Enter
	// inserts everywhere else), growing the cell's own text without
	// touching Blocks at all.
	if kind == BlockTableCell {
		d.Insert(string(SoftLineBreak))
		return
	}

	// Task #162's own table half: a separator row ("|---|---|") just
	// completed at the document's very end converts it, and the
	// header row above it, into a real table instead of an ordinary
	// new line -- see TryTableShortcut's own doc comment.
	if d.TryTableShortcut() {
		return
	}

	if kind.isListKind() && line.Start == line.End {
		d.Blocks[li].Kind = BlockParagraph
		return
	}

	next := BlockParagraph
	if kind.isListKind() {
		next = kind
	}
	d.Insert("\n")
	if next != BlockParagraph {
		d.Blocks[li+1].Kind = next
	}
}

// LineOf returns the logical line index containing character position
// idx.
func (d *Document) LineOf(idx int) int {
	return LineContaining(d.LogicalLines(), idx)
}

// ToggleListKind converts the primary cursor's line to kind, or back
// to BlockParagraph if it's already that kind -- the toolbar Bullet/
// Numbered List buttons' effect, a direct alternative to typing "- "/
// "1. " (tryMarkdownShortcut). Collapses any active multi-cursor state
// first, same reasoning as newlineSmart/tryMarkdownShortcut (see their
// own doc comments): converting a line's Kind is inherently a
// single-line, single-cursor operation.
func (d *Document) ToggleListKind(kind BlockKind) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	// Same reasoning as tryMarkdownShortcut's own table-cell guard:
	// a cell's Kind must stay BlockTableCell for the table's grid math
	// to keep working.
	if d.Blocks[li].Kind == BlockTableCell {
		return
	}
	if d.Blocks[li].Kind == kind {
		d.Blocks[li].Kind = BlockParagraph
	} else {
		d.Blocks[li].Kind = kind
	}
}
