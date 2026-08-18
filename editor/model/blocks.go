// blocks.go adds Notion/Google-Docs-style block typing on top of
// document.go's GapBuffer-backed character buffer: a BlockKind per logical line,
// Markdown-style shortcuts ("# " -> heading, "- " -> bullet, ...) that
// convert a line as you type, and Enter's "continue a list, exit an
// empty one" behavior. A block's Kind is metadata about a line, not a
// property of any character in it -- see BlockMeta's doc comment for
// the invariant every mutating method in document.go/linewise.go
// maintains.
package model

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
	// recoverable from itself alone -- see tableBoundsAt). Cell text
	// word-wraps within its own column width the same character-by-
	// character way an ordinary paragraph does (TableCellWrapLineCount,
	// layoutmetrics.go); a row's shared height is the tallest wrapped
	// cell in it (TableRowHeightsAt), computed as its own wrap pre-pass
	// before that row's Y is reserved in the outer flow -- see
	// layoutDocument's table branch. See InsertTable for how a table is
	// created and BlockMeta's own TableRow doc comment for the rest of
	// the fields.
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
	// TableColSpan/TableRowSpan/TableMergeOwner back cell merge/split
	// (MergeTableCells/SplitTableCell, blocktables.go): every cell in a
	// table is still exactly one BlockTableCell line, in the same dense
	// TableRows*TableCols row-major grid TableBoundsAt/retagTable
	// already assume -- merging never removes or adds blocks, it only
	// marks which grid positions a merge's own top-left "owner" cell now
	// visually claims. TableColSpan/TableRowSpan (0, the Go zero value,
	// treated as 1 -- EffectiveTableSpan) are >1 only on an owner cell,
	// meaningless (left at the zero value) everywhere else; every other
	// cell an owner's own span covers sets TableMergeOwner to that
	// owner's BlockMeta.ID instead, marking itself as absorbed rather
	// than an independently editable/renderable cell of its own --
	// layout, rendering, and cell navigation all skip a covered cell
	// entirely and defer to its owner. At most one of "is an owner"
	// (TableColSpan/TableRowSpan > 1) or "is covered" (TableMergeOwner
	// != "") is ever true for a given cell; an ordinary, unmerged cell
	// is neither.
	TableColSpan    int
	TableRowSpan    int
	TableMergeOwner string
	// TableCellBackground/TableCellBorderColor are one cell's own manual
	// color override, layered above (and winning over) the table-wide
	// TableScheme above -- see tablecellstyle.go's own doc comment for
	// the fixed palette both draw from and the "" (inherit)/"none"
	// (explicitly blank, even under a scheme that would otherwise paint
	// something) distinction. Meaningless for every other Kind, and for
	// a covered cell (TableMergeOwner != "") -- layout/rendering already
	// skip a covered cell entirely in favor of its owner, the same way
	// they do for every other per-cell rendering concern.
	TableCellBackground  string
	TableCellBorderColor string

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
