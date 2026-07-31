// blocks.go adds Notion/Google-Docs-style block typing on top of
// document.go's GapBuffer-backed character buffer: a BlockKind per logical line,
// Markdown-style shortcuts ("# " -> heading, "- " -> bullet, ...) that
// convert a line as you type, and Enter's "continue a list, exit an
// empty one" behavior. A block's Kind is metadata about a line, not a
// property of any character in it -- see BlockMeta's doc comment for
// the invariant every mutating method in document.go/linewise.go
// maintains.
package model

import (
	"strings"
	"unicode"
)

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
	// BlockFormula is a math-expression line (task #99): real, editable
	// text content, the same "just another simple-formatted-line kind"
	// shape BlockCode already has, not an empty-line-plus-BlockMeta-
	// widget the way BlockImage/BlockFormField are -- there's no
	// standalone math-typesetting engine anywhere in this codebase (or
	// a portable Go one to reach for), so a formula's own "layout" is
	// just its raw expression text rendered in a visually distinct
	// (italic serif, lightly tinted background) style, the same honest
	// degradation ColumnBreak's own static export already takes rather
	// than attempting real 2D glyph layout (fractions/exponents/
	// radicals) this codebase has no engine for. See FontFor's own
	// BlockFormula case and rendering.go's drawBlockDecorations.
	BlockFormula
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
	// BlockFormField is a line whose content is an interactive form
	// widget, not text: the same "empty logical line, real content on
	// BlockMeta" shape BlockImage already established (FormFieldType/
	// FormFieldLabel/... below, see formfields.go). The row's height
	// comes from the field's own fixed widget geometry, not a font
	// metric or an image's natural size -- see FormFieldRowHeight.
	BlockFormField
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
	case BlockFormField:
		return "formField"
	case BlockFormula:
		return "formula"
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
	case "formField":
		return BlockFormField
	case "formula":
		return BlockFormula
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
// on document maintains (see document.go's insert/deleteRange/backspace/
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
// ImageFloat is where a BlockImage sits relative to the text flow:
// in it (floatNone, the default -- the image takes a row of its own),
// or floating at its column's left/right edge or center, taken out of
// the linear row flow entirely and wrapped by the surrounding text
// instead (see layout.go's exclusion handling) -- the word-processor
// float-plus-wrap model, with a centered float wrapped on BOTH sides.
type ImageFloat int

const (
	FloatNone ImageFloat = iota
	FloatLeft
	FloatRight
	FloatCenter
)

// ParseImageFloat maps the toolbar picker's string values to an
// imageFloat, unrecognized strings degrading to floatNone the same
// way parseBlockKind degrades to paragraph.
func ParseImageFloat(s string) ImageFloat {
	switch s {
	case "left":
		return FloatLeft
	case "right":
		return FloatRight
	case "center":
		return FloatCenter
	default:
		return FloatNone
	}
}

// String names f the way #doc-state reports it.
func (f ImageFloat) String() string {
	switch f {
	case FloatLeft:
		return "left"
	case FloatRight:
		return "right"
	case FloatCenter:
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
// object shape, contour: alpha channel". See layout.go's
// alphaBand/contourExclusions for the shape data and layout.go's
// registerFloat for where it replaces the single bounding box.
type BlockMeta struct {
	ID          string
	Kind        BlockKind
	ColumnCount int
	// ColumnGap is task #136's own column-spacing sub-feature: the
	// horizontal whitespace between adjacent columns wherever
	// ColumnCount (in effect at this block, not necessarily set on it
	// directly) is more than 1. On the exact same sparse "0 means
	// inherit whatever was in effect at the previous block" footing as
	// ColumnCount itself (see ColumnCount's own doc comment) rather
	// than a per-document setting -- a column-count region that starts
	// partway through a document can reasonably want its own spacing
	// too, and piggybacking on the same per-block marker mechanism
	// ColumnCount already established avoids inventing a second,
	// differently-shaped way to say "from here on". EffectiveColumnGap/
	// ColumnGapsByLine resolve it exactly as EffectiveColumnCount/
	// ColumnCountsByLine already do for ColumnCount, falling back to
	// DefaultColumnGap (layout.go) rather than to 1 when nothing in the
	// document has ever set one -- so an older save (or a document
	// that's never touched the Column Spacing picker) keeps today's
	// fixed-24px behavior unchanged.
	ColumnGap float64
	// ColumnWidths is task #136's own asymmetric-column sub-feature
	// (the "2+1"/"1+2" presets): an explicit per-column weight-ratio
	// list -- e.g. [2, 1] gives column 0 twice column 1's width -- on
	// the exact same sparse "0/nil means inherit whatever was in
	// effect at the previous block" footing ColumnCount/ColumnGap
	// already use, resolved by EffectiveColumnWidths/ColumnWidthsByLine
	// the same way. nil (every existing document, and any new one that
	// never touches the "2+1"/"1+2" buttons) means "even split",
	// exactly the ColumnContentWidth math already in effect before
	// this field existed -- ColumnWidthAt/ColumnLeftAt (layout.go) both
	// fall back to that plain uniform math whenever len(ColumnWidths)
	// doesn't match the effective ColumnCount in play (a stale marker
	// inherited across a since-changed column count, most simply
	// self-correcting rather than needing ColumnCount and ColumnWidths
	// to be kept in lockstep everywhere). SetColumnCount clears this on
	// the block it writes to -- picking a plain 1/2/3/4 layout means
	// "even split", not "keep whatever asymmetry was set before".
	ColumnWidths []float64
	StyleName    string
	ImageSrc     string
	ImageW       float64
	ImageH       float64
	ImageFloat   ImageFloat
	WrapContour  bool
	// ImageClipTop/Right/Bottom/Left are a floating-image's own crop
	// insets (task #108), each a 0..1 fraction of the *natural* image's
	// own width (Left/Right) or height (Top/Bottom) trimmed off that
	// edge before display -- e.g. ImageClipLeft=0.1 crops 10% off the
	// image's left edge. All zero (the field's own zero value) means
	// uncropped, the same "zero means off" footing WrapContour's own
	// false default takes. Applied before ImageRotation below, so a
	// crop is always relative to the image's own original orientation,
	// not its rotated one -- ImageDisplaySize/rendering.go's drawing
	// pass both apply crop-then-rotate in that fixed order.
	ImageClipTop    float64
	ImageClipRight  float64
	ImageClipBottom float64
	ImageClipLeft   float64
	// ImageRotation is the image's own clockwise rotation in degrees,
	// one of 0/90/180/270 -- StepImageRotation (blocks.go) is the only
	// way it's ever set, cycling through those four values one click at
	// a time, the same "no free-angle" scope cut ImageDisplaySize's own
	// doc comment explains (continuous rotation would need real
	// bounding-box trigonometry throughout layout, not just a width/
	// height swap). 90/270 swap the displayed width/height from the
	// (post-crop) source's own natural ones; 0/180 don't.
	ImageRotation int
	// ImageCaption is a BlockImage's own optional caption/legend text
	// (task #158), drawn in the newly-reserved strip below the image
	// (see ImageCaptionExtraHeight, layout.go) and threaded into every
	// ExportX's own image handling (alt text, a <figcaption>, or an
	// appended line, depending on what the format supports). v1 scope
	// is deliberately narrower than "any image": a floating image
	// (ImageFloat != FloatNone) can still carry a caption in the data
	// model via SetImageCaption, but it isn't rendered and reserves no
	// extra layout space -- a floating image's own exclusion rect is
	// already load-bearing for text wrap around it (layout.go's
	// FloatExclusion/ContourExclusions), and growing it to fit a
	// caption too is a meaningfully separate wrapping problem, not
	// attempted here. Empty means no caption, the same "" convention
	// Tag/StyleName/Alignment already use.
	ImageCaption string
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
	// (IncreaseBulletLevel/DecreaseBulletLevel, bulletlist.go)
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
	// TableScheme is this table's own color scheme (task #153) -- see
	// tablescheme.go's own doc comment. Shared across every cell the
	// same way TableRows/TableCols/TableColWidths already are.
	TableScheme string

	// Tag is this block's own free-text label (task #83's Tag system,
	// tag.go) -- at most one per block, the same "singular per-
	// block" footing StyleName/Alignment already take, unlike
	// document.Tags below (a document carries a *set* of tags).
	// Empty means untagged. This is the foundation task #82's own
	// "background image by page tag" mode was deferred pending (see
	// background.go's own doc comment) -- resolving a *page's*
	// tag from its blocks' tags is still open, not attempted here; see
	// docs/ROADMAP.md's own Tag system entry.
	Tag string

	// FormFieldType/FormFieldLabel/... describe a BlockFormField line's
	// own widget -- task #95/#96, see formfields.go for the full
	// doc comment on the field-kind-specific property split and
	// FormFieldValue's own "one string holds every kind's value"
	// design.
	FormFieldType         FormFieldType
	FormFieldLabel        string
	FormFieldPlaceholder  string
	FormFieldMinLen       int
	FormFieldMaxLen       int
	FormFieldAutocomplete string
	FormFieldMin          float64
	FormFieldMax          float64
	FormFieldStep         float64
	FormFieldOptions      []string
	FormFieldValue        string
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

// EffectiveColumnCount returns the column count actually in effect at
// block li: its own ColumnCount if it explicitly set one, otherwise
// the nearest explicit value at or before li, or 1 if none of blocks[0:li+1]
// ever set one. A one-off, random-access query (used by SetColumnCount
// to find "whatever was in effect before this edit" at an arbitrary
// block) -- a rendering/layout pass over every line should use
// columnCountsByLine instead, which computes the same thing for every
// line in one forward pass rather than paying this backward scan once
// per line.
func EffectiveColumnCount(blocks []BlockMeta, li int) int {
	for i := li; i >= 0; i-- {
		if blocks[i].ColumnCount > 0 {
			return blocks[i].ColumnCount
		}
	}
	return 1
}

// ColumnCountsByLine returns, for every block in blocks, the column
// count actually in effect there -- the same value effectiveColumnCount
// would return for that index, computed for all of them together in a
// single forward pass (each block either sets a new value or carries
// the previous one forward) instead of a backward scan per line.
func ColumnCountsByLine(blocks []BlockMeta) []int {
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
func (d *Document) SetColumnCount(n int) {
	if n < 1 {
		n = 1
	}
	if n > 4 {
		n = 4
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnCount == 0 {
		d.Blocks[last+1].ColumnCount = EffectiveColumnCount(d.Blocks, last)
	}
	d.Blocks[first].ColumnCount = n
	// Picking a plain N-column layout means "even split, no
	// asymmetry" -- clear any "2+1"/"1+2" override this exact block
	// previously carried (see BlockMeta.ColumnWidths) rather than
	// leaving a now-stale weight list behind it.
	d.Blocks[first].ColumnWidths = nil
}

// minColumnGap/maxColumnGap bound SetColumnGap's input, the same
// "clamp rather than reject" posture SetColumnCount's own [1, 4] clamp
// takes. minColumnGap is deliberately > 0: 0 is ColumnGap's own
// "inherit" sentinel (see BlockMeta.ColumnGap), so a real override can
// never collide with it.
const (
	minColumnGap = 4.0
	maxColumnGap = 120.0
)

// EffectiveColumnGap returns the column gap actually in effect at
// block li -- its own ColumnGap if it explicitly set one, otherwise the
// nearest explicit value at or before li, or DefaultColumnGap if none
// of blocks[0:li+1] ever set one. The exact same shape as
// EffectiveColumnCount, just resolving ColumnGap instead of ColumnCount
// and falling back to DefaultColumnGap instead of 1.
func EffectiveColumnGap(blocks []BlockMeta, li int) float64 {
	for i := li; i >= 0; i-- {
		if blocks[i].ColumnGap > 0 {
			return blocks[i].ColumnGap
		}
	}
	return DefaultColumnGap
}

// ColumnGapsByLine returns, for every block in blocks, the column gap
// actually in effect there -- the exact same shape as
// ColumnCountsByLine, just resolving ColumnGap instead of ColumnCount.
func ColumnGapsByLine(blocks []BlockMeta) []float64 {
	out := make([]float64, len(blocks))
	gap := DefaultColumnGap
	for i, b := range blocks {
		if b.ColumnGap > 0 {
			gap = b.ColumnGap
		}
		out[i] = gap
	}
	return out
}

// SetColumnGap changes the horizontal whitespace between columns from
// here on, clamped to [minColumnGap, maxColumnGap] -- the Column
// Spacing picker's own effect, mirroring SetColumnCount exactly (same
// open-ended "from here on" marker with no selection, same
// selection-bounded restore-the-prior-value-just-past-it behavior with
// one) with ColumnGap in place of ColumnCount throughout.
func (d *Document) SetColumnGap(px float64) {
	if px < minColumnGap {
		px = minColumnGap
	}
	if px > maxColumnGap {
		px = maxColumnGap
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnGap == 0 {
		d.Blocks[last+1].ColumnGap = EffectiveColumnGap(d.Blocks, last)
	}
	d.Blocks[first].ColumnGap = px
}

// EffectiveColumnWidths returns the column width-ratio list actually in
// effect at block li -- its own ColumnWidths if it explicitly set one
// (len > 0), otherwise the nearest explicit list at or before li, or
// nil if none of blocks[0:li+1] ever set one (meaning "even split",
// see BlockMeta.ColumnWidths). The exact same shape as
// EffectiveColumnCount/EffectiveColumnGap, just resolving ColumnWidths
// and falling back to nil instead of a numeric default.
func EffectiveColumnWidths(blocks []BlockMeta, li int) []float64 {
	for i := li; i >= 0; i-- {
		if len(blocks[i].ColumnWidths) > 0 {
			return blocks[i].ColumnWidths
		}
	}
	return nil
}

// ColumnWidthsByLine returns, for every block in blocks, the column
// width-ratio list actually in effect there -- the exact same shape as
// ColumnCountsByLine/ColumnGapsByLine, just resolving ColumnWidths.
func ColumnWidthsByLine(blocks []BlockMeta) [][]float64 {
	out := make([][]float64, len(blocks))
	var widths []float64
	for i, b := range blocks {
		if len(b.ColumnWidths) > 0 {
			widths = b.ColumnWidths
		}
		out[i] = widths
	}
	return out
}

// ColumnWidthsEqual reports whether a and b are the same width-ratio
// list -- both nil (or both empty) counts as equal. Slices aren't
// comparable with Go's own == the way ColumnCount/ColumnGap's plain
// ints are, so layout.go's own region-transition check (editor
// package, wasm-only) uses this instead to detect whether
// ColumnWidths actually changed between two adjacent lines.
func ColumnWidthsEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SetColumnWidths applies an explicit width-ratio layout (task #136's
// asymmetric "2+1"/"1+2" presets) from here on -- e.g. weights
// [2, 1] for "2+1" (a wide column then a narrow one), [1, 2] for "1+2"
// (the mirror image). Sets both ColumnCount (len(weights), clamped to
// [1, 4] the same as SetColumnCount) and ColumnWidths (a copy of
// weights) together on the same block, mirroring SetColumnCount's own
// open-ended (no selection) / selection-bounded behavior exactly --
// restoring both the prior ColumnCount and ColumnWidths on the block
// right after a bounded selection, not just ColumnCount. A nil or
// empty weights is a no-op: there's no sensible "0-column" layout to
// apply.
func (d *Document) SetColumnWidths(weights []float64) {
	if len(weights) == 0 {
		return
	}
	n := len(weights)
	if n > 4 {
		n = 4
		weights = weights[:4]
	}
	cp := append([]float64(nil), weights...)
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnCount == 0 {
		d.Blocks[last+1].ColumnCount = EffectiveColumnCount(d.Blocks, last)
		d.Blocks[last+1].ColumnWidths = EffectiveColumnWidths(d.Blocks, last)
	}
	d.Blocks[first].ColumnCount = n
	d.Blocks[first].ColumnWidths = cp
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
func (d *Document) SetBlockStyle(name string) {
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	if d.HasSelection() {
		last = LineContaining(lines, hi)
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
func (d *Document) spannedBlocks() (first, last int) {
	d.CollapseCursors()
	return d.SpannedBlockRange()
}

// SpannedBlockRange is spannedBlocks without the collapseCursors call
// -- safe to call from a read-only query (currentBlockFormat) that
// runs on every redraw and must not discard extra cursors as a side
// effect.
func (d *Document) SpannedBlockRange() (first, last int) {
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first = LineContaining(lines, lo)
	last = first
	if d.HasSelection() {
		last = LineContaining(lines, hi)
	}
	return first, last
}

// SetBlockLineHeightMultiplier sets BlockMeta.LineHeightMultiplier
// directly on every block the selection spans -- 0 clears the
// override back to "inherit from the block's own Style" (see
// BlockMeta's own doc comment), the toolbar's Line Spacing picker's
// effect.
func (d *Document) SetBlockLineHeightMultiplier(v float64) {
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
func (d *Document) SetBlockSpaceBefore(v float64) {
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
func (d *Document) SetBlockFirstLineIndent(v float64) {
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
func (d *Document) IncreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentExtra = d.StyleForBlock(li).IndentExtra + indentStepPx
	}
}

// DecreaseBlockIndent subtracts indentStepPx the same way, clamped to
// never go negative (a "less indented than none" state makes no
// sense). The toolbar's Decrease Indent button.
func (d *Document) DecreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.StyleForBlock(li).IndentExtra - indentStepPx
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
func (d *Document) IncreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentRight = d.StyleForBlock(li).IndentRight + indentStepPx
	}
}

func (d *Document) DecreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.StyleForBlock(li).IndentRight - indentStepPx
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
func (d *Document) SetBlockAlignment(align string) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].Alignment = align
	}
}

// blockUniform reports whether get returns the same value for every
// block in [first, last], returning that shared value (OK=true), or a
// "mixed" result (OK=false) if it differs anywhere in the span or the
// span is out of range -- spannedBlockRange/blockUniform's block-level
// counterpart to document.go's selectionUniform.
func blockUniform[T comparable](d *Document, first, last int, get func(li int) T) Uniform[T] {
	if first < 0 || last >= len(d.Blocks) || first > last {
		return Uniform[T]{}
	}
	firstVal := get(first)
	for li := first + 1; li <= last; li++ {
		if get(li) != firstVal {
			return Uniform[T]{}
		}
	}
	return Uniform[T]{Value: firstVal, OK: true}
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
	StyleName            Uniform[string]
	LineHeightMultiplier Uniform[float64]
	IndentExtra          Uniform[float64]
	IndentRight          Uniform[float64]
	SpaceBefore          Uniform[float64]
	FirstLineIndent      Uniform[float64]
	Alignment            Uniform[string]
	// Kind is the spanned blocks' own uniform BlockKind (task #233's
	// own fix): lets the toolbar reflect a bullet/numbered list button
	// as active when the cursor sits in one, the same way Alignment
	// already lets it reflect Left/Center/Right/Justify.
	Kind Uniform[BlockKind]
}

// CurrentBlockFormat computes blockFormatState for d's primary
// cursor. Uses spannedBlockRange, not spannedBlocks, since this runs
// on every redraw and must not collapse extra cursors as a side
// effect of merely querying state.
func (d *Document) CurrentBlockFormat() blockFormatState {
	first, last := d.SpannedBlockRange()
	return blockFormatState{
		StyleName: blockUniform(d, first, last, func(li int) string {
			name := d.Blocks[li].StyleName
			if name == "" {
				name = DefaultStyleNameForKind(d.Blocks[li].Kind)
			}
			return name
		}),
		LineHeightMultiplier: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).LineHeightMultiplier
		}),
		IndentExtra: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).IndentExtra
		}),
		IndentRight: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).IndentRight
		}),
		SpaceBefore: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).SpaceBefore
		}),
		FirstLineIndent: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).FirstLineIndent
		}),
		Alignment: blockUniform(d, first, last, func(li int) string {
			return NormalizeAlignment(d.StyleForBlock(li).Alignment)
		}),
		Kind: blockUniform(d, first, last, func(li int) BlockKind {
			return d.Blocks[li].Kind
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
func (d *Document) InsertImage(src string, w, h float64) {
	if src == "" || w <= 0 || h <= 0 {
		return
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		d.Blocks[li].Kind = BlockImage
		d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = src, w, h
		d.Insert("\n") // a fresh paragraph after the image, where the cursor lands
		return
	}
	d.Insert("\n\n")
	mid := LineContaining(d.LogicalLines(), d.Cursor) - 1 // the empty line between the two breaks
	d.Blocks[mid].Kind = BlockImage
	d.Blocks[mid].ImageSrc, d.Blocks[mid].ImageW, d.Blocks[mid].ImageH = src, w, h
}

// SetImageFloat sets the float placement of the image block the
// primary cursor is on -- the toolbar Float picker's effect. A no-op
// when the cursor's line isn't a BlockImage: float is a property of an
// image, not of text. Collapses multi-cursor state first, same
// reasoning as every other single-line structural operation here.
func (d *Document) SetImageFloat(f ImageFloat) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageFloat = f
}

// SetImageWrapContour sets whether the image block under the primary
// cursor wraps text around its alpha-channel contour rather than its
// rectangular bounds -- the toolbar Wrap picker's effect, a no-op on
// non-image lines like SetImageFloat.
func (d *Document) SetImageWrapContour(contour bool) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].WrapContour = contour
}

// SetImageCaption sets the caption/legend text of the image block
// under the primary cursor (task #158) -- the canvas context menu's
// "Edit Caption…" action, a no-op on non-image lines like
// SetImageFloat/SetImageWrapContour. caption is stored verbatim,
// including "" (the same effect ClearImageCaption below has, kept as
// its own named method purely for a clearer call site in the "Clear
// Caption" menu item).
func (d *Document) SetImageCaption(caption string) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageCaption = caption
}

// ClearImageCaption removes the caption/legend text of the image
// block under the primary cursor -- see SetImageCaption's own doc
// comment.
func (d *Document) ClearImageCaption() {
	d.SetImageCaption("")
}

// ReplaceImageSrc swaps the image block under the primary cursor's
// own ImageSrc/ImageW/ImageH for src/w/h, leaving every other image
// property (ImageFloat, WrapContour, the four ImageClip insets,
// ImageRotation) and the block's own position in the document
// untouched -- the "Replace Image..." context-menu action's own
// effect (task #119): since a browser sandbox can't hand a file to an
// arbitrary external editor and get the result back automatically,
// "editing with an external editor" is this round trip instead --
// download the image (editor/images.go's downloadCurrentImage), edit
// it in whatever app the user likes, then bring the edited file back
// into this exact same block via this method, rather than inserting a
// brand new one the way InsertImage does. A no-op on non-image lines,
// or an invalid src/w/h, like InsertImage's own validation.
func (d *Document) ReplaceImageSrc(src string, w, h float64) {
	d.CollapseCursors()
	if src == "" || w <= 0 || h <= 0 {
		return
	}
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = src, w, h
}

// imageRotationSteps is the fixed cycle StepImageRotation walks --
// 90-degree increments only (see BlockMeta.ImageRotation's own doc
// comment for why).
const imageRotationStep = 90

// StepImageRotation rotates the image block under the primary cursor
// by one more 90-degree clockwise step (wrapping 270 -> 0) -- the
// canvas context menu's own Rotate action, a no-op on non-image lines
// like SetImageFloat/SetImageWrapContour.
func (d *Document) StepImageRotation() {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageRotation = (d.Blocks[li].ImageRotation + imageRotationStep) % 360
}

// ImageClipStep is how far a single Crop +/- context-menu click moves
// one crop edge (canvascontextmenu.go) -- a coarse 5% step, matching
// the toolbar's other click-to-step pickers (indent, line spacing)
// rather than needing a dedicated numeric input for v1.
const ImageClipStep = 0.05

// SetImageClip directly sets all four crop insets (each clamped to
// [0, 1], and top+bottom / left+right each clamped to sum to at most
// 1 so opposite edges can't crop the image away to nothing) of the
// image block under the primary cursor -- a no-op on non-image lines
// like SetImageFloat/SetImageWrapContour. The canvas context menu's
// Crop Top/Right/Bottom/Left +/- actions (canvascontextmenu.go) each
// read the block's current insets and call this with one edge
// adjusted by +/-ImageClipStep, rather than exposing this directly.
func (d *Document) SetImageClip(top, right, bottom, left float64) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	top, bottom = clampOpposingInsets(top, bottom)
	left, right = clampOpposingInsets(left, right)
	d.Blocks[li].ImageClipTop = top
	d.Blocks[li].ImageClipRight = right
	d.Blocks[li].ImageClipBottom = bottom
	d.Blocks[li].ImageClipLeft = left
}

// clampOpposingInsets clamps a and b (a pair of opposing crop edges,
// e.g. top/bottom) each to [0, 1] individually, then -- if their sum
// still exceeds 1, which would crop the image away to zero or negative
// size -- scales both down proportionally so they sum to exactly 1.
func clampOpposingInsets(a, b float64) (float64, float64) {
	if a < 0 {
		a = 0
	}
	if b < 0 {
		b = 0
	}
	if a > 1 {
		a = 1
	}
	if b > 1 {
		b = 1
	}
	if sum := a + b; sum > 1 {
		a, b = a/sum, b/sum
	}
	return a, b
}

// DeleteImageBlock removes the image block the primary cursor is on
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
func (d *Document) DeleteImageBlock() {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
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
// TableRows/TableCols/TableColWidths/TableScheme shared across all of
// them. Used after any structural change to a table (row/column
// insert or delete) to bring every cell's own bookkeeping back in sync
// in one pass, rather than trying to patch just the cells a given
// change actually touched -- simpler, and cheap enough (a table's own
// cell count, bounded by maxTableRows*maxTableCols) to always just
// redo the whole table. scheme must be read by the caller *before*
// any buffer mutation that could place a freshly-inserted (so far
// zero-valued) cell at start -- see InsertTableRow/InsertTableColumn's
// own doc comments for why they capture it up front instead of
// re-reading d.Blocks[start] here.
func (d *Document) retagTable(start, rows, cols int, widths []float64, scheme string) {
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
			d.Blocks[li].TableScheme = scheme
		}
	}
}

// TableBoundsAt reports the table li belongs to, as the index of its
// first cell (row 0, col 0) plus its own Rows/Cols -- O(1), computed
// directly from li's own TableRow/TableCol rather than scanning for
// the table's edges, since every cell already carries its own
// position within the whole grid. ok is false when li isn't a table
// cell at all.
func (d *Document) TableBoundsAt(li int) (start, rows, cols int, ok bool) {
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
func (d *Document) deleteBlockLines(li, count int) {
	lines := d.LogicalLines()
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
func (d *Document) InsertTable(rows, cols int) {
	rows = Clamp(rows, 1, maxTableRows)
	cols = Clamp(cols, 1, maxTableCols)
	d.CollapseCursors()
	n := rows * cols
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	var start int
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		start = li
		d.Insert(strings.Repeat("\n", n))
	} else {
		start = li + 1
		d.Insert("\n" + strings.Repeat("\n", n))
	}
	d.retagTable(start, rows, cols, nil, TableSchemeDefault)
	startPos := d.LogicalLines()[start].Start
	d.Cursor, d.Anchor = startPos, startPos
}

// InsertTableRow inserts one new blank row into the table the primary
// cursor's cell belongs to -- above that cell's own row if before,
// otherwise below it -- and re-tags the whole table (retagTable) to
// match its new (rows+1)*cols shape. A no-op when the cursor isn't in
// a table cell at all. The toolbar/context menu's own Insert Row
// Above/Below actions, and tableTab's own "Tab from the last cell
// appends a row" fallback.
func (d *Document) InsertTableRow(before bool) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	insertRow := d.Blocks[li].TableRow
	if !before {
		insertRow++
	}
	widths := d.Blocks[start].TableColWidths
	// Captured now, before Insert below can place a fresh (so far
	// zero-valued) cell at index start itself -- inserting a row
	// *above* the first row does exactly that, and retagTable's own
	// doc comment explains why re-reading d.Blocks[start].TableScheme
	// after the mutation would be wrong in that case.
	scheme := d.Blocks[start].TableScheme
	lines := d.LogicalLines()
	targetLi := start + insertRow*cols
	pos := d.buf.Len()
	if targetLi < len(lines) {
		pos = lines[targetLi].Start
	}
	d.Cursor, d.Anchor = pos, pos
	d.Insert(strings.Repeat("\n", cols))
	d.retagTable(start, rows+1, cols, widths, scheme)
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
func (d *Document) InsertTableColumn(before bool) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	insertCol := d.Blocks[li].TableCol
	if !before {
		insertCol++
	}
	// Captured now, before the loop below can place a fresh (so far
	// zero-valued) cell at index start itself -- inserting a column
	// before column 0 does exactly that on its own last (row 0)
	// iteration -- see retagTable's own doc comment.
	scheme := d.Blocks[start].TableScheme
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		targetLi := rowStart + insertCol
		lines := d.LogicalLines()
		pos := d.buf.Len()
		if targetLi < len(lines) {
			pos = lines[targetLi].Start
		}
		d.Cursor, d.Anchor = pos, pos
		d.Insert("\n")
	}
	d.retagTable(start, rows, cols+1, nil, scheme)
}

// DeleteTableRow removes the row the primary cursor's cell is on from
// its table, re-tagging what remains to the new rows-1*cols shape --
// the toolbar/context menu's own Delete Row action, a no-op when the
// cursor isn't in a table cell. Deleting a table's only remaining row
// deletes the whole table instead (deleteTableBlock), the same "can't
// shrink to zero rows and still be a table" reasoning DeleteTableColumn
// applies to columns.
func (d *Document) DeleteTableRow() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	if rows <= 1 {
		d.DeleteTableBlock()
		return
	}
	row := d.Blocks[li].TableRow
	rowStart := start + row*cols
	d.deleteBlockLines(rowStart, cols)
	widths := d.Blocks[start].TableColWidths
	scheme := d.Blocks[start].TableScheme
	d.retagTable(start, rows-1, cols, widths, scheme)
	lines := d.LogicalLines()
	targetLi := Clamp(rowStart, start, len(d.Blocks)-1)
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
func (d *Document) DeleteTableColumn() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	if cols <= 1 {
		d.DeleteTableBlock()
		return
	}
	col := d.Blocks[li].TableCol
	for r := rows - 1; r >= 0; r-- {
		rowStart := start + r*cols
		d.deleteBlockLines(rowStart+col, 1)
	}
	// Safe to read after the deletions above (unlike the insert-side
	// functions): deleting only ever removes cells, so whatever
	// remains at index start is still one of the table's own
	// pre-existing cells, never a freshly fabricated zero-valued one.
	scheme := d.Blocks[start].TableScheme
	d.retagTable(start, rows, cols-1, nil, scheme)
	lines := d.LogicalLines()
	targetLi := Clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// DeleteTableBlock removes the whole table the primary cursor's cell
// belongs to -- the context menu's own Delete Table action, a no-op
// when the cursor isn't in a table cell. A table that's the document's
// only content collapses to one empty paragraph instead of leaving
// zero blocks, the same fallback resetBlockIfEmptyDoc/deleteImageBlock
// both take for the same reason.
func (d *Document) DeleteTableBlock() {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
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
	lines := d.LogicalLines()
	targetLi := Clamp(start, 0, len(d.Blocks)-1)
	pos := lines[targetLi].Start
	d.Cursor, d.Anchor = pos, pos
}

// SetTableScheme sets the color scheme (task #153, see tablescheme.go)
// of the whole table the primary cursor's cell belongs to -- the
// context menu's own Table Color submenu, a no-op when the cursor
// isn't in a table cell. Unlike InsertTableRow/Column, this never
// mutates the buffer at all (no cell is inserted, deleted, or moved),
// so there's no fresh-zero-valued-cell hazard to worry about here --
// every cell in [start, start+rows*cols) is already a real, existing
// table cell.
func (d *Document) SetTableScheme(scheme string) {
	d.CollapseCursors()
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return
	}
	for i := start; i < start+rows*cols; i++ {
		d.Blocks[i].TableScheme = scheme
	}
}

// TableTab moves the primary cursor to the next (or, backward, the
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
func (d *Document) TableTab(backward bool) bool {
	li := d.LineOf(d.Cursor)
	start, rows, cols, ok := d.TableBoundsAt(li)
	if !ok {
		return false
	}
	d.CollapseCursors()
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
	lines := d.LogicalLines()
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
func (d *Document) SetPageSize(name string) {
	d.PageSize = string(ParsePageSizeName(name))
}

// SetCustomPageSize sets the document to a custom page size of w x h
// pixels -- the toolbar Page Size picker's Custom entry, paired with a
// prompt for the actual dimensions. Non-positive values are rejected
// (pageDimensions' own fallback-to-Letter guard exists for exactly
// this: a custom size must never resolve to a degenerate page), and
// the whole call is a no-op rather than half-applying a bad size.
func (d *Document) SetCustomPageSize(w, h float64) {
	if w <= 0 || h <= 0 {
		return
	}
	d.PageSize = string(pageSizeCustom)
	d.PageW, d.PageH = w, h
}

// RowHeightAt returns the line-height of the logical line containing
// character position idx -- for drawing a selection rect or caret at
// the correct height on a heading line, not just fontSize's plain
// height. O(n) (via lineOf); callers looping over every character
// should track the logical line incrementally instead (see
// (*editor).redrawImpl in main.gox) rather than call this per
// character.
func (d *Document) RowHeightAt(idx int) float64 {
	li := d.LineOf(idx)
	if li < len(d.Blocks) {
		if d.Blocks[li].Kind == BlockImage {
			// A floating image's line is a thin anchor line, not an
			// image-tall row (see layout.go's float handling).
			if d.Blocks[li].ImageFloat != FloatNone {
				return LineHeight
			}
			// Sized against the line's own column width (the same
			// default geometry layout would use absent Design-mode
			// overrides) -- close enough for the caret/scroll uses this
			// serves; the layout pass itself uses the real frame width.
			cols := EffectiveColumnCount(d.Blocks, li)
			gap := EffectiveColumnGap(d.Blocks, li)
			return ImageRowHeight(d.Blocks[li], d.ColumnContentWidth(cols, gap))
		}
		if d.Blocks[li].Kind == BlockFormField {
			return FormFieldRowHeight(d.Blocks[li])
		}
		sizes := d.MaxFontSizeByLine()
		maxSize := 0.0
		if li < len(sizes) {
			maxSize = sizes[li]
		}
		return RowHeightForLine(d.StyleForBlock(li), maxSize)
	}
	return LineHeight
}

// CaretHeightAt returns the height the blinking caret should draw at
// idx -- unlike RowHeightAt (deliberately the *whole logical line's*
// tallest run, so a heading's own row is heading-tall throughout),
// this uses only the font size of the single character immediately
// before idx (the same "new text continues the preceding character's
// own formatting" convention CurrentFormat already uses for a
// collapsed cursor), so the caret itself matches the text actually
// being typed/near the cursor rather than inflating to match an
// unrelated larger run elsewhere in the same paragraph (task #228).
// Falls back to the block's own style size at the very start of a
// block, where there's no preceding character in the same block to
// inherit from.
func (d *Document) CaretHeightAt(idx int) float64 {
	li := d.LineOf(idx)
	style := d.StyleForBlock(li)
	size := FontSize * style.FontSizeMultiplier
	if pos := idx - 1; pos >= 0 && pos < d.Len() && d.LineOf(pos) == li {
		if f := d.FmtAt(pos).FontSize; f > 0 {
			size = f
		}
	}
	return RowHeightForLine(style, size)
}

// NumberedItemIndex returns li's 1-based position within the run of
// consecutive BlockNumberedItem lines ending at li (for rendering
// "1.", "2.", "3.", ...; resets whenever a non-numbered-item line
// interrupts the run, the same as every other numbered-list editor).
func NumberedItemIndex(blocks []BlockMeta, li int) int {
	n := 1
	for i := li - 1; i >= 0 && blocks[i].Kind == BlockNumberedItem; i-- {
		n++
	}
	return n
}
