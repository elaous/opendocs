// blocks.go adds Notion/Google-Docs-style block typing on top of
// model.go's GapBuffer-backed character buffer: a BlockKind per logical line,
// Markdown-style shortcuts ("# " -> heading, "- " -> bullet, ...) that
// convert a line as you type, and Enter's "continue a list, exit an
// empty one" behavior. A block's Kind is metadata about a line, not a
// property of any character in it -- see BlockMeta's doc comment for
// the invariant every mutating method in model.go/linewise.go
// maintains.
package editor

import "strings"

// BlockKind is the structural type of one logical line.
type BlockKind int

const (
	BlockParagraph BlockKind = iota
	BlockHeading1
	BlockHeading2
	BlockHeading3
	BlockBulletItem
	BlockNumberedItem
	BlockQuote
	BlockCode
	// BlockImage is a line whose content is an image, not text: the
	// logical line itself stays empty (no characters besides its '\n'
	// separator, so every text command degrades sanely), and the image
	// reference lives on the BlockMeta (ImageSrc/ImageW/ImageH). The
	// row's height comes from the image's own scaled height instead of
	// a font metric -- see imageRowHeight.
	BlockImage
	// BlockTableCell is one cell of a table: unlike BlockImage, its
	// logical line's own text is real, editable cell content, not an
	// empty placeholder -- a table is TableRows*TableCols consecutive
	// BlockTableCell lines in row-major order (row 0's cells, then row
	// 1's, ...), each carrying its own TableRow/TableCol coordinate
	// plus the table's own shared TableRows/TableCols/TableColWidths
	// (duplicated onto every cell rather than referenced from one
	// "table header" block, so a cell's own row/column geometry is
	// recoverable from itself alone -- see tableBoundsAt). Cell text is
	// deliberately single-row (no word-wrap within a cell, v1's scope
	// boundary -- see layoutDocument's table branch): the row/column
	// grid this implies is what a shared, per-row height and per-column
	// width need to stay simple math instead of a wrap pre-pass. See
	// InsertTable for how a table is created and BlockMeta's own
	// TableRow doc comment for the rest of the fields.
	BlockTableCell
)

// String names k the way #doc-state (and a future toolbar) reports it,
// and the way sync.go's docSync sends it as a gojiberry/crdt.Block's
// Kind field -- see parseBlockKind for the reverse direction.
func (k BlockKind) String() string {
	switch k {
	case BlockHeading1:
		return "heading1"
	case BlockHeading2:
		return "heading2"
	case BlockHeading3:
		return "heading3"
	case BlockBulletItem:
		return "bullet"
	case BlockNumberedItem:
		return "numbered"
	case BlockQuote:
		return "quote"
	case BlockCode:
		return "code"
	case BlockImage:
		return "image"
	case BlockTableCell:
		return "tableCell"
	default:
		return "paragraph"
	}
}

// parseBlockKind is String's inverse, for reconstructing a BlockKind
// from a gojiberry/crdt.Block's Kind string after a sync merge. Any
// unrecognized string (including "") falls back to BlockParagraph
// rather than erroring -- a remote peer running a newer/older version
// with unfamiliar kinds should degrade gracefully, not corrupt the
// document.
func parseBlockKind(s string) BlockKind {
	switch s {
	case "heading1":
		return BlockHeading1
	case "heading2":
		return BlockHeading2
	case "heading3":
		return BlockHeading3
	case "bullet":
		return BlockBulletItem
	case "numbered":
		return BlockNumberedItem
	case "quote":
		return BlockQuote
	case "code":
		return BlockCode
	case "image":
		return BlockImage
	case "tableCell":
		return BlockTableCell
	default:
		return BlockParagraph
	}
}

// isListKind reports whether k is a list item kind -- Enter continues
// these (starting a new item of the same kind), unlike
// headings/quote/code, which Enter always exits back to a paragraph.
func (k BlockKind) isListKind() bool {
	return k == BlockBulletItem || k == BlockNumberedItem
}

// BlockMeta is per-logical-line metadata, parallel to
// document.logicalLines(): len(document.Blocks) ==
// len(document.logicalLines()) is an invariant every mutating method
// on document maintains (see model.go's insert/deleteRange/backspace/
// delete and linewise.go's swapLines/duplicateLine). ID is a stable
// identity for the line itself -- assigned once, at the moment a new
// line is created (document.nextBlockID), and carried along whenever
// the line moves (swapLines) or is copied into a genuinely new line
// (duplicateLine assigns the copy its own fresh ID, since it's a
// distinct line, not the same one appearing twice). sync.go's docSync
// is ID's reason for existing: it's the key a gojiberry/crdt.Block is
// registered under, so a remote peer's edit to "this exact line" still
// resolves correctly even after local inserts/deletes/reorders have
// changed that line's numeric index.
// ColumnCount is not a per-document setting: a page's column layout
// can change partway through (half a page in two columns, the rest in
// one), so it's a property of the block itself, encoded sparsely --
// 0 means "inherit whatever was in effect at the previous block" (see
// effectiveColumnCount/columnCountsByLine), and only a block where the
// count actually changes carries a non-zero value. This mirrors an
// ANSI/terminal-color style stream of "from here on, apply X" markers,
// but resolved by scanning BlockMeta (already a plain, flat,
// per-line array) instead of a separate marker language threaded
// through the character buffer -- which would fight the same
// per-character CRDT merge and O(1) cursor-edit math the rest of this
// file depends on. See SetColumnCount for how a marker gets written.
// StyleName is empty by default, meaning "use defaultStyleNameForKind
// of this block's own Kind" (see styles.go) -- a block's Style is a
// separate axis from its Kind, not a replacement for it: Kind still
// governs structural/behavioral things (list continuation, Markdown
// shortcuts, Enter's exit-the-list-on-empty-item rule), while Style
// governs visual formatting (font size/weight, paragraph indent, line
// height, space before/after). This split is what lets "Heading 4"
// through "Heading 6" exist as styles a user picks explicitly, even
// though only "# "/"## "/"### " have Markdown shortcuts and only
// three heading Kinds exist at all -- a block's Kind can stay
// BlockParagraph while its Style is "Heading 5", the same way real
// word processors let you apply any paragraph style regardless of
// how the paragraph happens to be structured.
// imageFloat is where a BlockImage sits relative to the text flow:
// in it (floatNone, the default -- the image takes a row of its own),
// or floating at its column's left/right edge or center, taken out of
// the linear row flow entirely and wrapped by the surrounding text
// instead (see layout.go's exclusion handling) -- the word-processor
// float-plus-wrap model, with a centered float wrapped on BOTH sides.
type imageFloat int

const (
	floatNone imageFloat = iota
	floatLeft
	floatRight
	floatCenter
)

// parseImageFloat maps the toolbar picker's string values to an
// imageFloat, unrecognized strings degrading to floatNone the same
// way parseBlockKind degrades to paragraph.
func parseImageFloat(s string) imageFloat {
	switch s {
	case "left":
		return floatLeft
	case "right":
		return floatRight
	case "center":
		return floatCenter
	default:
		return floatNone
	}
}

// String names f the way #doc-state reports it.
func (f imageFloat) String() string {
	switch f {
	case floatLeft:
		return "left"
	case floatRight:
		return "right"
	case floatCenter:
		return "center"
	default:
		return "none"
	}
}

// ImageSrc/ImageW/ImageH describe a BlockImage line's image: the
// source (a data: URL today, self-contained in the saved document --
// a real asset story is future work) and its natural pixel
// dimensions, captured once at insert time so layout can compute the
// row's scaled height as pure math, natively testable, with no image
// decode (or browser at all) required. ImageFloat is the image's
// placement relative to the text flow (see imageFloat).
// WrapContour, for a floating image, switches the text wrap from the
// image's rectangular bounds (the default) to its actual opaque
// shape, read off the PNG's alpha channel -- InDesign's "wrap around
// object shape, contour: alpha channel". See layoutmodel.go's
// alphaBand/contourExclusions for the shape data and layout.go's
// registerFloat for where it replaces the single bounding box.
type BlockMeta struct {
	ID          string
	Kind        BlockKind
	ColumnCount int
	StyleName   string
	ImageSrc    string
	ImageW      float64
	ImageH      float64
	ImageFloat  imageFloat
	WrapContour bool
	// LineHeightMultiplier/IndentExtra/SpaceBefore/FirstLineIndent are
	// direct per-block overrides of the same-named Style fields -- the
	// paragraph-formatting cascade's most specific layer
	// (document.styleForBlock merges them on top of whatever Style the
	// block resolves to), on the same 0-means-inherit footing
	// charFormat.FontSize already uses. This is what lets a selection
	// get its own line spacing/indent/space-before/first-line-indent
	// directly (SetBlockLineHeightMultiplier, Increase/
	// DecreaseBlockIndent, SetBlockSpaceBefore, SetBlockFirstLineIndent
	// -- the toolbar's Line Spacing/Space Before/First-Line Indent
	// pickers and Indent buttons) without needing a whole new named
	// Style just for one block -- the Style Editor's own matching
	// fields are a different, reusable target, not a replacement for
	// this. SpaceAfter has no BlockMeta override: not asked for, and
	// "space after paragraph" is inherently more of a style-level,
	// document-consistency knob than something you'd reach for on one
	// selection at a time the way the others are.
	LineHeightMultiplier float64
	IndentExtra          float64
	// IndentRight directly overrides Style.IndentRight, on the same
	// 0-means-inherit footing as IndentExtra -- IncreaseBlockIndentRight/
	// DecreaseBlockIndentRight (the toolbar's own Right Indent buttons,
	// mirroring the existing Indent buttons for the left side).
	IndentRight     float64
	SpaceBefore     float64
	FirstLineIndent float64
	// Alignment is a direct per-block override of Style.Alignment, on
	// the same ""-means-inherit footing as StyleName itself (not
	// LineHeightMultiplier/IndentExtra/SpaceBefore/FirstLineIndent's
	// 0-means-inherit, since "left" -- the meaningful zero-ish default
	// -- isn't Go's own zero value for a string) -- SetBlockAlignment,
	// the toolbar's Left/Center/Right/Justify buttons' effect.
	Alignment string
	// Level is a BlockBulletItem's own nesting depth (0 = top level),
	// meaningless for every other Kind. Tab/Shift+Tab
	// (IncreaseBulletLevel/DecreaseBulletLevel, bulletlistmodel.go)
	// step it, clamped to [0, maxBulletLevel] -- see that file's own
	// doc comment for how Level feeds into a nested bullet's own
	// indent and symbol.
	Level int
	// TableRow/TableCol/TableRows/TableCols/TableColWidths are a
	// BlockTableCell's own grid coordinates, meaningless for every
	// other Kind -- see BlockTableCell's own doc comment for why every
	// cell carries the whole table's shape (Rows/Cols/ColWidths)
	// instead of just its own Row/Col. TableColWidths is a fraction
	// (summing to 1) of the table's own frame width per column --
	// tableBoundsAt/retagTable keep all of a table's cells consistent
	// with each other after any row/column insert or delete
	// (InsertTableRow/InsertTableColumn/DeleteTableRow/
	// DeleteTableColumn).
	TableRow       int
	TableCol       int
	TableRows      int
	TableCols      int
	TableColWidths []float64

	// Tag is this block's own free-text label (task #83's Tag system,
	// tagmodel.go) -- at most one per block, the same "singular per-
	// block" footing StyleName/Alignment already take, unlike
	// document.Tags below (a document carries a *set* of tags).
	// Empty means untagged. This is the foundation task #82's own
	// "background image by page tag" mode was deferred pending (see
	// backgroundmodel.go's own doc comment) -- resolving a *page's*
	// tag from its blocks' tags is still open, not attempted here; see
	// docs/ROADMAP.md's own Tag system entry.
	Tag string
}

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
}

// tryMarkdownShortcut checks whether the line containing the primary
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
func (d *document) tryMarkdownShortcut(triggerRune rune) bool {
	lines := d.logicalLines()
	li := lineContaining(lines, d.Cursor)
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
		if d.textRange(line.Start, d.Cursor) == "```" {
			d.collapseCursors()
			d.removeRange(line.Start, d.Cursor)
			d.Blocks[li].Kind = BlockCode
			return true
		}
		return false
	}

	prefix := d.textRange(line.Start, d.Cursor-1)
	kind, ok := markdownShortcut[prefix]
	if !ok {
		return false
	}
	d.collapseCursors()
	d.removeRange(line.Start, d.Cursor)
	d.Blocks[li].Kind = kind
	return true
}

// removeRange deletes buf[lo:hi) and collapses the primary cursor to
// lo. Callers must already have collapsed ExtraCursors first (see
// tryMarkdownShortcut), since this only ever touches the primary.
func (d *document) removeRange(lo, hi int) {
	d.deleteRange(lo, hi)
	d.Cursor = lo
	d.Anchor = lo
}

// newlineSmart handles the Enter key specifically -- unlike insert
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
func (d *document) newlineSmart() {
	d.collapseCursors()
	lines := d.logicalLines()
	li := lineContaining(lines, d.Cursor)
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
		d.insert(string(softLineBreak))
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
	d.insert("\n")
	if next != BlockParagraph {
		d.Blocks[li+1].Kind = next
	}
}

// lineOf returns the logical line index containing character position
// idx.
func (d *document) lineOf(idx int) int {
	return lineContaining(d.logicalLines(), idx)
}

// toggleListKind converts the primary cursor's line to kind, or back
// to BlockParagraph if it's already that kind -- the toolbar Bullet/
// Numbered List buttons' effect, a direct alternative to typing "- "/
// "1. " (tryMarkdownShortcut). Collapses any active multi-cursor state
// first, same reasoning as newlineSmart/tryMarkdownShortcut (see their
// own doc comments): converting a line's Kind is inherently a
// single-line, single-cursor operation.
func (d *document) toggleListKind(kind BlockKind) {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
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

// effectiveColumnCount returns the column count actually in effect at
// block li: its own ColumnCount if it explicitly set one, otherwise
// the nearest explicit value at or before li, or 1 if none of blocks[0:li+1]
// ever set one. A one-off, random-access query (used by SetColumnCount
// to find "whatever was in effect before this edit" at an arbitrary
// block) -- a rendering/layout pass over every line should use
// columnCountsByLine instead, which computes the same thing for every
// line in one forward pass rather than paying this backward scan once
// per line.
func effectiveColumnCount(blocks []BlockMeta, li int) int {
	for i := li; i >= 0; i-- {
		if blocks[i].ColumnCount > 0 {
			return blocks[i].ColumnCount
		}
	}
	return 1
}

// columnCountsByLine returns, for every block in blocks, the column
// count actually in effect there -- the same value effectiveColumnCount
// would return for that index, computed for all of them together in a
// single forward pass (each block either sets a new value or carries
// the previous one forward) instead of a backward scan per line.
func columnCountsByLine(blocks []BlockMeta) []int {
	out := make([]int, len(blocks))
	cols := 1
	for i, b := range blocks {
		if b.ColumnCount > 0 {
			cols = b.ColumnCount
		}
		out[i] = cols
	}
	return out
}

// SetColumnCount changes how many side-by-side columns the page
// layout uses from here on, clamped to [1, 4] -- the toolbar Columns
// buttons' effect. With no selection, it writes an open-ended marker
// on the primary cursor's own block: that value becomes the new
// default for every following block until some later block sets its
// own marker (see effectiveColumnCount) -- a mode switch, like
// changing the ruler in a word processor, not a one-off edit. With a
// selection, the change is bounded to exactly the blocks it touches:
// unless the block right after the selection already has a marker of
// its own, this writes one there restoring whatever value was in
// effect just past the selection, so applying "2 columns" to the
// middle of a document doesn't also affect everything after it --
// this is what makes "half a page in two columns, the rest in one"
// possible. Collapses any active multi-cursor state first, same
// reasoning as toggleListKind: which blocks a selection spans is a
// single, primary-cursor-specific notion.
func (d *document) SetColumnCount(n int) {
	if n < 1 {
		n = 1
	}
	if n > 4 {
		n = 4
	}
	d.collapseCursors()
	lines := d.logicalLines()
	lo, hi := d.selection()
	first := lineContaining(lines, lo)
	last := first
	bounded := d.hasSelection()
	if bounded {
		last = lineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnCount == 0 {
		d.Blocks[last+1].ColumnCount = effectiveColumnCount(d.Blocks, last)
	}
	d.Blocks[first].ColumnCount = n
}

// SetBlockStyle sets StyleName to name on every block spanned by the
// current selection (or just the primary cursor's own block, with no
// selection) -- the toolbar's paragraph-style picker's effect. Unlike
// SetColumnCount's open-ended "from here on" default, a paragraph style
// is a direct per-block property: applying "Heading 2" to a selection
// spanning three blocks makes exactly those three blocks Heading 2,
// with no effect on anything before or after the selection. Collapses
// any active multi-cursor state first, same reasoning as
// toggleListKind/SetColumnCount: which blocks a selection spans is a
// single, primary-cursor-specific notion.
func (d *document) SetBlockStyle(name string) {
	d.collapseCursors()
	lines := d.logicalLines()
	lo, hi := d.selection()
	first := lineContaining(lines, lo)
	last := first
	if d.hasSelection() {
		last = lineContaining(lines, hi)
	}
	for li := first; li <= last; li++ {
		d.Blocks[li].StyleName = name
	}
}

// spannedBlocks resolves which blocks a paragraph-format command
// applies to -- the current selection's own blocks, or just the
// primary cursor's, with no selection -- the same span SetBlockStyle
// resolves, factored out since SetBlockLineHeightMultiplier and
// Increase/DecreaseBlockIndent below all need it identically.
// Collapses any active multi-cursor state first, same reasoning as
// SetBlockStyle: which blocks a selection spans is a single,
// primary-cursor-specific notion. currentBlockFormat needs the same
// span but must not mutate state on every redraw, so it calls
// spannedBlockRange directly instead.
func (d *document) spannedBlocks() (first, last int) {
	d.collapseCursors()
	return d.spannedBlockRange()
}

// spannedBlockRange is spannedBlocks without the collapseCursors call
// -- safe to call from a read-only query (currentBlockFormat) that
// runs on every redraw and must not discard extra cursors as a side
// effect.
func (d *document) spannedBlockRange() (first, last int) {
	lines := d.logicalLines()
	lo, hi := d.selection()
	first = lineContaining(lines, lo)
	last = first
	if d.hasSelection() {
		last = lineContaining(lines, hi)
	}
	return first, last
}

// SetBlockLineHeightMultiplier sets BlockMeta.LineHeightMultiplier
// directly on every block the selection spans -- 0 clears the
// override back to "inherit from the block's own Style" (see
// BlockMeta's own doc comment), the toolbar's Line Spacing picker's
// effect.
func (d *document) SetBlockLineHeightMultiplier(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].LineHeightMultiplier = v
	}
}

// SetBlockSpaceBefore sets BlockMeta.SpaceBefore directly on every
// block the selection spans -- 0 clears the override back to "inherit
// from the block's own Style", the toolbar's Space Before picker's
// effect. A set, like SetBlockLineHeightMultiplier, not a step: a
// picker names a target amount of space, not a relative nudge.
func (d *document) SetBlockSpaceBefore(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].SpaceBefore = v
	}
}

// SetBlockFirstLineIndent sets BlockMeta.FirstLineIndent directly on
// every block the selection spans -- 0 clears the override back to
// "the first line matches the rest of the paragraph" (see
// Style.FirstLineIndent's own doc comment for the positive/negative
// meaning), the toolbar's First-Line Indent picker's effect.
func (d *document) SetBlockFirstLineIndent(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].FirstLineIndent = v
	}
}

// indentStepPx is how far one Increase/Decrease Indent click moves a
// block's indent -- matching gutterIndentFor's own list-item gutter
// width (20px), so an indent step visually lines up with where a
// bullet/numbered item's own text already starts.
const indentStepPx = 20.0

// IncreaseBlockIndent adds indentStepPx to every spanned block's own
// *current effective* indent -- styleForBlock(li).IndentExtra, which
// already merges any prior override on top of whatever the block's
// own Style contributes, so stepping compounds correctly whether the
// starting indent came from a style or an earlier click of this same
// button -- and stores the result as a direct BlockMeta.IndentExtra
// override. The toolbar's Increase Indent button.
func (d *document) IncreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentExtra = d.styleForBlock(li).IndentExtra + indentStepPx
	}
}

// DecreaseBlockIndent subtracts indentStepPx the same way, clamped to
// never go negative (a "less indented than none" state makes no
// sense). The toolbar's Decrease Indent button.
func (d *document) DecreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.styleForBlock(li).IndentExtra - indentStepPx
		if v < 0 {
			v = 0
		}
		d.Blocks[li].IndentExtra = v
	}
}

// IncreaseBlockIndentRight/DecreaseBlockIndentRight are
// IncreaseBlockIndent/DecreaseBlockIndent's mirror image for the right
// side (BlockMeta.IndentRight) -- the toolbar's own Right Indent
// buttons, stepping every spanned block's own current effective right
// indent by indentStepPx, clamped to never go negative.
func (d *document) IncreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentRight = d.styleForBlock(li).IndentRight + indentStepPx
	}
}

func (d *document) DecreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.styleForBlock(li).IndentRight - indentStepPx
		if v < 0 {
			v = 0
		}
		d.Blocks[li].IndentRight = v
	}
}

// SetBlockAlignment sets BlockMeta.Alignment directly on every block
// the selection spans -- "" clears the override back to "inherit from
// the block's own Style" (see BlockMeta's own doc comment), the
// toolbar's Left/Center/Right/Justify buttons' effect. A set, like
// SetBlockLineHeightMultiplier, not a toggle: each button names its
// own target alignment rather than flipping one bool.
func (d *document) SetBlockAlignment(align string) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].Alignment = align
	}
}

// blockUniform reports whether get returns the same value for every
// block in [first, last], returning that shared value (OK=true), or a
// "mixed" result (OK=false) if it differs anywhere in the span or the
// span is out of range -- spannedBlockRange/blockUniform's block-level
// counterpart to model.go's selectionUniform.
func blockUniform[T comparable](d *document, first, last int, get func(li int) T) uniform[T] {
	if first < 0 || last >= len(d.Blocks) || first > last {
		return uniform[T]{}
	}
	firstVal := get(first)
	for li := first + 1; li <= last; li++ {
		if get(li) != firstVal {
			return uniform[T]{}
		}
	}
	return uniform[T]{Value: firstVal, OK: true}
}

// blockFormatState summarizes the paragraph formatting the toolbar
// should reflect across the blocks the primary cursor's selection
// spans (or just its own block, with none) -- StyleName is the
// *resolved* name (defaultStyleNameForKind's fallback applied), since
// that's the concrete option the Style picker itself offers, and
// LineHeightMultiplier/IndentExtra/SpaceBefore/FirstLineIndent are
// styleForBlock's own resolved values (override-or-style), matching
// updateDebugState's existing "resolved, not raw" convention for
// LineHeightMultiplier/IndentExtra.
type blockFormatState struct {
	StyleName            uniform[string]
	LineHeightMultiplier uniform[float64]
	IndentExtra          uniform[float64]
	IndentRight          uniform[float64]
	SpaceBefore          uniform[float64]
	FirstLineIndent      uniform[float64]
	Alignment            uniform[string]
}

// currentBlockFormat computes blockFormatState for d's primary
// cursor. Uses spannedBlockRange, not spannedBlocks, since this runs
// on every redraw and must not collapse extra cursors as a side
// effect of merely querying state.
func (d *document) currentBlockFormat() blockFormatState {
	first, last := d.spannedBlockRange()
	return blockFormatState{
		StyleName: blockUniform(d, first, last, func(li int) string {
			name := d.Blocks[li].StyleName
			if name == "" {
				name = defaultStyleNameForKind(d.Blocks[li].Kind)
			}
			return name
		}),
		LineHeightMultiplier: blockUniform(d, first, last, func(li int) float64 {
			return d.styleForBlock(li).LineHeightMultiplier
		}),
		IndentExtra: blockUniform(d, first, last, func(li int) float64 {
			return d.styleForBlock(li).IndentExtra
		}),
		IndentRight: blockUniform(d, first, last, func(li int) float64 {
			return d.styleForBlock(li).IndentRight
		}),
		SpaceBefore: blockUniform(d, first, last, func(li int) float64 {
			return d.styleForBlock(li).SpaceBefore
		}),
		FirstLineIndent: blockUniform(d, first, last, func(li int) float64 {
			return d.styleForBlock(li).FirstLineIndent
		}),
		Alignment: blockUniform(d, first, last, func(li int) string {
			return normalizeAlignment(d.styleForBlock(li).Alignment)
		}),
	}
}

// InsertImage inserts an image block at the primary cursor: a new
// logical line of Kind BlockImage whose BlockMeta carries src (a data:
// URL) and the image's natural pixel dimensions (see BlockMeta's
// ImageSrc doc comment). The image always gets a line of its own --
// an empty paragraph under the cursor is converted in place (the
// Notion-style "insert into the empty block you're in"), otherwise
// the current line is split around a fresh image line. Either way a
// following line exists afterward and the cursor lands on it, so
// typing continues below the image. Splitting a line's tail into a
// fresh paragraph (rather than carrying the original block's own kind
// forward) matches what splitting a block around a non-text insertion
// does in those same editors. Collapses multi-cursor state first,
// same reasoning as every other single-line structural operation
// here.
func (d *document) InsertImage(src string, w, h float64) {
	if src == "" || w <= 0 || h <= 0 {
		return
	}
	d.collapseCursors()
	lines := d.logicalLines()
	li := lineContaining(lines, d.Cursor)
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		d.Blocks[li].Kind = BlockImage
		d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = src, w, h
		d.insert("\n") // a fresh paragraph after the image, where the cursor lands
		return
	}
	d.insert("\n\n")
	mid := lineContaining(d.logicalLines(), d.Cursor) - 1 // the empty line between the two breaks
	d.Blocks[mid].Kind = BlockImage
	d.Blocks[mid].ImageSrc, d.Blocks[mid].ImageW, d.Blocks[mid].ImageH = src, w, h
}

// SetImageFloat sets the float placement of the image block the
// primary cursor is on -- the toolbar Float picker's effect. A no-op
// when the cursor's line isn't a BlockImage: float is a property of an
// image, not of text. Collapses multi-cursor state first, same
// reasoning as every other single-line structural operation here.
func (d *document) SetImageFloat(f imageFloat) {
	d.collapseCursors()
	li := lineContaining(d.logicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageFloat = f
}

// SetImageWrapContour sets whether the image block under the primary
// cursor wraps text around its alpha-channel contour rather than its
// rectangular bounds -- the toolbar Wrap picker's effect, a no-op on
// non-image lines like SetImageFloat.
func (d *document) SetImageWrapContour(contour bool) {
	d.collapseCursors()
	li := lineContaining(d.logicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].WrapContour = contour
}

// deleteImageBlock removes the image block the primary cursor is on
// entirely -- the canvas context menu's own Delete Image action, and a
// no-op on non-image lines like SetImageFloat/SetImageWrapContour.
// This can't go through deleteRange: that helper always keeps the
// block containing its lo argument and drops the block(s) after it
// (the same shape backspace/delete's line-merging wants), so it can
// never target the block a deletion *starts* on -- exactly the one
// "Delete Image" needs gone, with its neighbor left untouched. This
// splices d.Blocks directly instead.
// An image block's own line is always empty (Start == End -- see
// InsertImage's own invariant), so there's no content of its own to
// delete: the block disappears only once the buffer's own deletion
// also consumes one adjacent '\n', merging the image's empty line into
// whichever neighbor survives. InsertImage always leaves a fresh
// paragraph *after* the image, so the trailing '\n' is consumed
// whenever one exists; the leading '\n' is the fallback for an image
// block that ended up last (e.g. a later edit removed what followed
// it). An image that's the document's *only* block has no adjacent
// '\n' in either direction -- resetBlockIfEmptyDoc's own "collapse to
// a plain empty paragraph" shape is used directly instead, since the
// block can't disappear without leaving zero blocks, an invariant
// nothing else in this file allows.
func (d *document) deleteImageBlock() {
	d.collapseCursors()
	lines := d.logicalLines()
	li := lineContaining(lines, d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	if len(lines) == 1 {
		d.Blocks[li].Kind = BlockParagraph
		d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = "", 0, 0
		return
	}
	line := lines[li]
	var lo, hi int
	if li+1 < len(lines) {
		lo, hi = line.Start, line.End+1
	} else {
		lo, hi = line.Start-1, line.End
	}
	d.buf.DeleteAt(lo, hi-lo)
	d.Blocks = append(d.Blocks[:li], d.Blocks[li+1:]...)
	d.Cursor, d.Anchor = lo, lo
}

// maxTableRows/maxTableCols bound InsertTable's own rows/cols
// arguments -- generous enough for any real document, small enough
// that a typo'd huge number (or a hostile sync peer) can't blow up
// layout/rendering with an absurd cell count.
const (
	maxTableRows = 100
	maxTableCols = 20
)

// equalColWidths returns cols fractions (summing to 1, the last one
// absorbing any rounding remainder) -- InsertTable/InsertTableColumn's
// own default column layout, an even split of the table's frame
// width. TableColWidths' own doc comment on BlockMeta has the rest of
// the shape.
func equalColWidths(cols int) []float64 {
	widths := make([]float64, cols)
	if cols <= 0 {
		return widths
	}
	each := 1.0 / float64(cols)
	sum := 0.0
	for c := 0; c < cols-1; c++ {
		widths[c] = each
		sum += each
	}
	widths[cols-1] = 1 - sum
	return widths
}

// retagTable relabels rows*cols consecutive lines starting at start as
// one table's cells, row-major: TableRow/TableCol from position,
// TableRows/TableCols/TableColWidths shared across all of them. Used
// after any structural change to a table (row/column insert or
// delete) to bring every cell's own bookkeeping back in sync in one
// pass, rather than trying to patch just the cells a given change
// actually touched -- simpler, and cheap enough (a table's own cell
// count, bounded by maxTableRows*maxTableCols) to always just redo the
// whole table.
func (d *document) retagTable(start, rows, cols int, widths []float64) {
	if len(widths) != cols {
		widths = equalColWidths(cols)
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			li := start + r*cols + c
			d.Blocks[li].Kind = BlockTableCell
			d.Blocks[li].TableRow = r
			d.Blocks[li].TableCol = c
			d.Blocks[li].TableRows = rows
			d.Blocks[li].TableCols = cols
			d.Blocks[li].TableColWidths = widths
		}
	}
}

// tableBoundsAt reports the table li belongs to, as the index of its
// first cell (row 0, col 0) plus its own Rows/Cols -- O(1), computed
// directly from li's own TableRow/TableCol rather than scanning for
// the table's edges, since every cell already carries its own
// position within the whole grid. ok is false when li isn't a table
// cell at all.
func (d *document) tableBoundsAt(li int) (start, rows, cols int, ok bool) {
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockTableCell {
		return 0, 0, 0, false
	}
	b := d.Blocks[li]
	start = li - (b.TableRow*b.TableCols + b.TableCol)
	return start, b.TableRows, b.TableCols, true
}

// deleteBlockLines removes count consecutive logical lines starting at
// index li (their own text, plus one adjacent '\n' to merge the gap
// away cleanly) -- the same buffer-splice shape deleteImageBlock uses
// for a single line (see its own doc comment for why this can't go
// through deleteRange), generalized to a contiguous run so
// DeleteTableRow/DeleteTableColumn/deleteTableBlock can remove several
// lines in one splice. Callers must ensure li+count doesn't consume
// every remaining block (leaving zero blocks is an invariant nothing
// in this file allows -- deleteTableBlock's own "whole document" case
// handles that separately, the same way deleteImageBlock's does).
func (d *document) deleteBlockLines(li, count int) {
	lines := d.logicalLines()
	first, last := lines[li], lines[li+count-1]
	var lo, hi int
	if li+count < len(lines) {
		lo, hi = first.Start, last.End+1
	} else {
		lo, hi = first.Start-1, last.End
	}
	d.buf.DeleteAt(lo, hi-lo)
	d.Blocks = append(d.Blocks[:li], d.Blocks[li+count:]...)
}

// InsertTable inserts a rows x cols table at the primary cursor, every
// cell starting empty with an even column-width split (equalColWidths)
// -- the toolbar's own Insert Table action. Follows InsertImage's own
// two-branch shape exactly (see its doc comment): an empty paragraph
// under the cursor converts its own line into the table's first cell
// in place, otherwise the current line splits around the table. Either
// way, rows*cols new empty lines land immediately after the insertion
// point, tagged as cells by retagTable, with one more trailing
// paragraph line after the table (where the cursor would continue
// typing below it) -- except the cursor itself lands in the table's
// own first cell instead, so filling it in can start immediately.
// Collapses multi-cursor state first, same reasoning as every other
// single-line structural operation here.
func (d *document) InsertTable(rows, cols int) {
	rows = clamp(rows, 1, maxTableRows)
	cols = clamp(cols, 1, maxTableCols)
	d.collapseCursors()
	n := rows * cols
	lines := d.logicalLines()
	li := lineContaining(lines, d.Cursor)
	var start int
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		start = li
		d.insert(strings.Repeat("\n", n))
	} else {
		start = li + 1
		d.insert("\n" + strings.Repeat("\n", n))
	}
	d.retagTable(start, rows, cols, nil)
	startPos := d.logicalLines()[start].Start
	d.Cursor, d.Anchor = startPos, startPos
}

// InsertTableRow inserts one new blank row into the table the primary
// cursor's cell belongs to -- above that cell's own row if before,
// otherwise below it -- and re-tags the whole table (retagTable) to
// match its new (rows+1)*cols shape. A no-op when the cursor isn't in
// a table cell at all. The toolbar/context menu's own Insert Row
// Above/Below actions, and tableTab's own "Tab from the last cell
// appends a row" fallback.
func (d *document) InsertTableRow(before bool) {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return
	}
	insertRow := d.Blocks[li].TableRow
	if !before {
		insertRow++
	}
	widths := d.Blocks[start].TableColWidths
	lines := d.logicalLines()
	targetLi := start + insertRow*cols
	pos := d.buf.Len()
	if targetLi < len(lines) {
		pos = lines[targetLi].Start
	}
	d.Cursor, d.Anchor = pos, pos
	d.insert(strings.Repeat("\n", cols))
	d.retagTable(start, rows+1, cols, widths)
}

// InsertTableColumn inserts one new blank cell into every row of the
// table the primary cursor's cell belongs to, at that cell's own
// column if before, otherwise the next one -- growing the table to
// rows*(cols+1) cells, then re-tagging it with a fresh even column-
// width split (whatever custom widths were set are simplest to reset
// here rather than try to preserve proportionally around a newly
// inserted column). A no-op when the cursor isn't in a table cell.
// Rows are processed from the last to the first so that a not-yet-
// processed (lower-index, earlier-in-the-buffer) row's own position
// is never disturbed by a later row's insertion -- the same descending
// order forEachCursorDescending uses, and for the same reason.
func (d *document) InsertTableColumn(before bool) {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return
	}
	insertCol := d.Blocks[li].TableCol
	if !before {
		insertCol++
	}
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		targetLi := rowStart + insertCol
		lines := d.logicalLines()
		pos := d.buf.Len()
		if targetLi < len(lines) {
			pos = lines[targetLi].Start
		}
		d.Cursor, d.Anchor = pos, pos
		d.insert("\n")
	}
	d.retagTable(start, rows, cols+1, nil)
}

// DeleteTableRow removes the row the primary cursor's cell is on from
// its table, re-tagging what remains to the new rows-1*cols shape --
// the toolbar/context menu's own Delete Row action, a no-op when the
// cursor isn't in a table cell. Deleting a table's only remaining row
// deletes the whole table instead (deleteTableBlock), the same "can't
// shrink to zero rows and still be a table" reasoning DeleteTableColumn
// applies to columns.
func (d *document) DeleteTableRow() {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return
	}
	if rows <= 1 {
		d.deleteTableBlock()
		return
	}
	row := d.Blocks[li].TableRow
	rowStart := start + row*cols
	d.deleteBlockLines(rowStart, cols)
	widths := d.Blocks[start].TableColWidths
	d.retagTable(start, rows-1, cols, widths)
	lines := d.logicalLines()
	targetLi := clamp(rowStart, start, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// DeleteTableColumn removes the column the primary cursor's cell is on
// from its table (one cell out of every row), re-tagging what remains
// to the new rows*(cols-1) shape with a fresh even column-width split
// -- the toolbar/context menu's own Delete Column action, a no-op when
// the cursor isn't in a table cell. Deleting a table's only remaining
// column deletes the whole table instead (deleteTableBlock). Rows are
// processed last-to-first, the same reasoning as InsertTableColumn.
func (d *document) DeleteTableColumn() {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return
	}
	if cols <= 1 {
		d.deleteTableBlock()
		return
	}
	col := d.Blocks[li].TableCol
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		d.deleteBlockLines(rowStart+col, 1)
	}
	d.retagTable(start, rows, cols-1, nil)
	lines := d.logicalLines()
	targetLi := clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// deleteTableBlock removes the whole table the primary cursor's cell
// belongs to -- the context menu's own Delete Table action, a no-op
// when the cursor isn't in a table cell. A table that's the document's
// only content collapses to one empty paragraph instead of leaving
// zero blocks, the same fallback resetBlockIfEmptyDoc/deleteImageBlock
// both take for the same reason.
func (d *document) deleteTableBlock() {
	d.collapseCursors()
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return
	}
	n := rows * cols
	if len(d.Blocks) <= n {
		d.buf.DeleteAt(0, d.buf.Len())
		d.Blocks = []BlockMeta{{ID: d.nextBlockID(), Kind: BlockParagraph}}
		d.Cursor, d.Anchor = 0, 0
		return
	}
	d.deleteBlockLines(start, n)
	lines := d.logicalLines()
	targetLi := clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// tableTab moves the primary cursor to the next (or, backward, the
// previous) cell of the table it's currently in -- Tab/Shift+Tab's
// effect inside a table, wrapping a row's last cell to the next row's
// first (or the previous row's last, going backward). Tab from the
// table's very last cell appends a fresh row (InsertTableRow) and
// moves into its own first cell -- the same convention spreadsheets
// and Word/Google Docs tables use, so filling in a table can stay on
// the keyboard the whole way through without pre-sizing it first.
// Reports whether the cursor was in a table cell at all: false is the
// signal callers (main.gox's Tab handler) use to fall through to this
// app's other Tab behaviors (spell-check autocomplete, bullet indent).
func (d *document) tableTab(backward bool) bool {
	li := d.lineOf(d.Cursor)
	start, rows, cols, ok := d.tableBoundsAt(li)
	if !ok {
		return false
	}
	d.collapseCursors()
	idx := li - start
	switch {
	case backward && idx == 0:
		return true
	case backward:
		idx--
	case idx+1 >= rows*cols:
		d.InsertTableRow(false)
		idx = rows * cols
	default:
		idx++
	}
	lines := d.logicalLines()
	target := start + idx
	if target >= 0 && target < len(lines) {
		pos := lines[target].Start
		d.Cursor, d.Anchor = pos, pos
	}
	return true
}

// SetPageSize sets the document's page-size choice to a named preset
// (Letter/A4) -- the toolbar Page Size picker's non-custom entries.
// Unlike SetCustomPageSize, this leaves PageW/PageH untouched: they
// only matter once the choice is actually "custom" again, so there's
// no reason to clear (and potentially lose) whatever custom dimensions
// were last set.
func (d *document) SetPageSize(name string) {
	d.PageSize = string(parsePageSizeName(name))
}

// SetCustomPageSize sets the document to a custom page size of w x h
// pixels -- the toolbar Page Size picker's Custom entry, paired with a
// prompt for the actual dimensions. Non-positive values are rejected
// (pageDimensions' own fallback-to-Letter guard exists for exactly
// this: a custom size must never resolve to a degenerate page), and
// the whole call is a no-op rather than half-applying a bad size.
func (d *document) SetCustomPageSize(w, h float64) {
	if w <= 0 || h <= 0 {
		return
	}
	d.PageSize = string(pageSizeCustom)
	d.PageW, d.PageH = w, h
}

// rowHeightAt returns the line-height of the logical line containing
// character position idx -- for drawing a selection rect or caret at
// the correct height on a heading line, not just fontSize's plain
// height. O(n) (via lineOf); callers looping over every character
// should track the logical line incrementally instead (see
// (*editor).redrawImpl in main.gox) rather than call this per
// character.
func (d *document) rowHeightAt(idx int) float64 {
	li := d.lineOf(idx)
	if li < len(d.Blocks) {
		if d.Blocks[li].Kind == BlockImage {
			// A floating image's line is a thin anchor line, not an
			// image-tall row (see layout.go's float handling).
			if d.Blocks[li].ImageFloat != floatNone {
				return lineHeight
			}
			// Sized against the line's own column width (the same
			// default geometry layout would use absent Design-mode
			// overrides) -- close enough for the caret/scroll uses this
			// serves; the layout pass itself uses the real frame width.
			cols := effectiveColumnCount(d.Blocks, li)
			return imageRowHeight(d.Blocks[li], d.columnContentWidth(cols))
		}
		sizes := d.maxFontSizeByLine()
		maxSize := 0.0
		if li < len(sizes) {
			maxSize = sizes[li]
		}
		return rowHeightForLine(d.styleForBlock(li), maxSize)
	}
	return lineHeight
}

// numberedItemIndex returns li's 1-based position within the run of
// consecutive BlockNumberedItem lines ending at li (for rendering
// "1.", "2.", "3.", ...; resets whenever a non-numbered-item line
// interrupts the run, the same as every other numbered-list editor).
func numberedItemIndex(blocks []BlockMeta, li int) int {
	n := 1
	for i := li - 1; i >= 0 && blocks[i].Kind == BlockNumberedItem; i-- {
		n++
	}
	return n
}
