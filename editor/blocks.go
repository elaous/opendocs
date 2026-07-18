// blocks.go adds Notion/Google-Docs-style block typing on top of
// model.go's GapBuffer-backed character buffer: a BlockKind per logical line,
// Markdown-style shortcuts ("# " -> heading, "- " -> bullet, ...) that
// convert a line as you type, and Enter's "continue a list, exit an
// empty one" behavior. A block's Kind is metadata about a line, not a
// property of any character in it -- see BlockMeta's doc comment for
// the invariant every mutating method in model.go/linewise.go
// maintains.
package main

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
