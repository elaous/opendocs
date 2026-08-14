// Package model implements OpenDocs's canvas-rendered block editor:
// the "Google Docs meets Notion" generic block model (paragraph,
// heading, bullet/numbered list, quote, code), ported from
// gojiberry/examples/canvas-editor-app and generalized from flat rich
// text into typed blocks. document.go holds the document itself
// (independent of rendering); blocks.go adds block-kind tracking and
// Markdown-style shortcuts on top of it; linewise.go adds
// VSCode-style line/word commands; layout.go does word-wrap/
// hit-testing, kind-aware (a heading is bigger, a list item is
// indented); main.gox wires it all to a real canvas, a hidden input
// for keyboard capture, and a formatting toolbar. document.go/blocks.go/
// linewise.go carry no js/wasm-only dependency, so they -- and
// native_stub.go's no-op func main -- build and unit-test natively via
// a plain `go test`, fast and without a browser; editor_test.go
// separately drives the real, GOOS=js GOARCH=wasm-built binary through
// Playwright for true end-to-end coverage.
package model

import (
	"sort"
	"strconv"

	"github.com/elaous/gojiberry/buffer"
)

// SoftLineBreak (U+2028 LINE SEPARATOR) is Shift+Enter's character: a
// forced visual line wrap that, unlike '\n', does not start a new
// logical line or BlockMeta -- still the same paragraph/heading/list
// item, just wrapped onto its own row. Ordinary insert/backspace/
// delete need no special-casing for it at all: it's just another rune
// as far as the buffer and every cursor-fan-out method are concerned
// (countRune's own '\n' count, which drives Blocks growth, simply
// never matches it); only layout.go's layoutDocument (word-wrap) and
// main.gox's render loop treat it specially, forcing a row break
// without incrementing the logical line index.
const SoftLineBreak = ' '

// ColumnBreak (U+2029 PARAGRAPH SEPARATOR) is Ctrl/Cmd+Shift+Enter's
// character (task #136): forces the text flow to jump straight to the
// top of the *next column* -- or the next page, in a single-column
// region, the natural fallback -- rather than merely wrapping onto a
// new row the way SoftLineBreak does. Same footing as SoftLineBreak in
// every other respect: it doesn't start a new logical line or
// BlockMeta (still the same paragraph), so ordinary insert/backspace/
// delete and every cursor-fan-out method need no special-casing for
// it, and export approximates it as a plain SoftBreak segment (see
// exportSegments) rather than adding a whole new Segment kind just for
// a distinction static export formats have no real column-flow
// semantics to represent anyway. Only layout.go's layoutDocument
// treats it specially, forcing an unconditional jump to the next
// column instead of advanceRow's own "does this row still fit here"
// check.
const ColumnBreak = ' '

// CharFormat is the formatting applied to a single character.
// StyleName references a *character*-scoped named style (Link is the
// only built-in one -- see styles.go's Style.CharacterStyle) the same
// way BlockMeta.StyleName references a paragraph-scoped one; empty
// means "no character style applied here", not "inherit the
// surrounding style" -- unlike a block's own Style, a character style
// is always an explicit, deliberate application to a specific run
// (typically shorter than the whole paragraph), so there's no
// Kind-based default to fall back to.
// FontSize/FontFamily are per-character *overrides*, the most-specific
// layer of the formatting cascade: 0/"" (the zero values) mean
// "inherit" -- size from the block style's own FontSizeMultiplier,
// family from the default sans-serif (or BlockCode's monospace) -- and
// any other value wins over both, the same most-specific-wins rule
// effectiveStyle already applies to a character style's Bold/Italic/
// Underline. Size is absolute CSS pixels, not a multiplier: picking
// "24" in a font-size menu means exactly 24px regardless of which
// paragraph style the run sits in, matching what every word
// processor's size picker does.
type CharFormat struct {
	Bold          bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Superscript   bool
	Subscript     bool
	StyleName     string
	FontSize      float64
	FontFamily    string
	// Color/Highlight are per-character overrides on the same
	// set-not-toggle, ""-means-inherit footing as FontSize/FontFamily:
	// Color replaces the default text fill, Highlight paints a
	// background behind the glyph (a text highlighter, not a code
	// block's fixed tint). Both are CSS color strings -- in practice
	// always what an <input type="color"> produces (#rrggbb), so
	// neither can ever contain a space, unlike an arbitrary CSS color
	// name.
	Color     string
	Highlight string
	// Href is the destination a Link-styled run points at (see
	// link.go's insertLink) -- "" alongside StyleName == "Link"
	// is reachable (the pre-existing toolbar Link button only ever
	// toggled StyleName, with no href of its own) but a hover preview
	// has nothing to show in that case.
	Href string
	// CommentID marks a character as anchored to one of document.Comments'
	// own entries (task #80, comment.go) -- the same "attach
	// metadata to the character itself, not a separately-tracked buffer
	// position" trick Href already uses, so a comment's own anchor
	// range survives ordinary insert/delete without any extra
	// position-rebasing logic: text typed in the middle of a commented
	// run inherits CommentID the same way it inherits Bold, and text
	// deleted from it just shrinks the run. "" means no comment. A
	// character carries at most one CommentID -- overlapping comments
	// (Word/Docs support several on the same run) aren't modeled, a
	// deliberate v1 scope cut (comment.go's own doc comment).
	CommentID string
	// FootnoteID marks a character as one document.Footnotes entry's own
	// reference mark (task #84/footnote.go) -- the same "attach metadata
	// to the character itself" trick CommentID already uses, but the
	// character it's attached to is always the single FootnoteMark rune
	// AddFootnote inserts, never a range of the surrounding text the way
	// a comment's own anchor is: a footnote's own reference mark is new
	// inline content (a small drawn superscript number, computed fresh
	// from FootnoteNumbers rather than stored as a literal digit, the
	// same "never stale" property NumberedItemIndex already gives
	// numbered-list markers), not a label applied to text already there.
	// "" means "not a footnote mark" -- true for every character except
	// the handful of real FootnoteMark runes a document contains.
	FootnoteID string
	// AnchorID marks a character as covered by one of document.Anchors'
	// own entries (anchor.go) -- an in-document link *target*, the same
	// "attach metadata to the character itself" trick CommentID already
	// uses, so an anchor's own range survives ordinary insert/delete the
	// identical way. "" means no anchor. A character carries at most one
	// AnchorID -- overlapping anchors aren't modeled, the same v1 scope
	// cut CommentID's own doc comment already takes for overlapping
	// comments.
	AnchorID string
	// Hyphenatable marks a character as eligible for task #97's own
	// word-lookahead hyphenation at layout time (hyphenation.go/
	// layout.go) -- set via ToggleSelectionFormatAllCursors
	// (FormatHyphenatable), the canvas context menu's own "Hyphenate"
	// action. Deliberately on-request and scoped to whatever text the
	// user selected when they asked for it, not a single always-on
	// document-wide toggle: the same "attach metadata to the character
	// itself, not a separately-tracked buffer position" trick CommentID
	// above already uses, so a hyphenated run survives ordinary
	// insert/delete without any extra position-rebasing logic, and
	// layoutDocument's own word-lookahead still recomputes *where*
	// (never *whether*) to break a given word fresh on every redraw --
	// nothing about the chosen break point itself is ever stored. Not
	// reset by Clear Formatting (clearSelectionFormat): like Href/
	// CommentID, this is a data association a user explicitly asked
	// for, not a visual style Clear Formatting's own "how does this
	// text look" scope covers.
	Hyphenatable bool
}

// Char pairs a rune with its own format in a single buffer.GapBuffer
// element -- deliberately one buffer, not two parallel ones, since two
// structures that must always agree on length and index is a real,
// avoidable bug class; one struct per position can't drift out of sync
// with itself.
type Char struct {
	Rune rune
	Fmt  CharFormat
}

// Cursor is one caret plus its selection anchor (Anchor == Pos means
// no selection).
type Cursor struct {
	Pos, Anchor int
}

// Document is the whole editor buffer: a buffer.GapBuffer of char
// (rune + per-character format together), one or more simultaneous
// cursors, and one BlockMeta per logical line (see blocks.go). A
// GapBuffer here (rather than a plain []rune/[]charFormat pair) is
// what makes typing in a large Document cheap -- see buffer.GapBuffer's
// own doc comment for why a flat slice's O(n)-shift-per-keystroke
// doesn't scale to "500+ pages without dropping below 60fps".
// Document's zero value (buf's own zero value is an empty,
// ready-to-use GapBuffer) is itself ready to use for everything except
// Blocks, which newDocument seeds with the one entry a zero-length
// buffer's one (empty) logical line always needs.
//
// Cursor/Anchor is always the leftmost (lowest-Pos) live cursor --
// "primary" only in the sense that a few structurally complex,
// single-cursor-oriented operations (moveLineUp/Down, duplicateLine,
// newlineSmart, tryMarkdownShortcut -- see their own doc comments for
// why multi-cursor support isn't implemented for these) act on it and
// drop any others. ExtraCursors holds every additional simultaneous
// cursor (Alt+Click adds one; Escape drops back to just the primary),
// kept sorted by Pos and never coincident with the primary or each
// other -- setCursors enforces this after every edit that touches
// cursors.
//
// Invariant every mutating method below maintains: len(Blocks) ==
// len(logicalLines()) always -- one BlockMeta per line delimited by
// '\n', kept in sync as lines are created (a '\n' inserted), destroyed
// (a '\n' deleted, merging two lines), or reordered (moveLineUp/Down,
// duplicateLine).
type Document struct {
	buf    buffer.GapBuffer[Char]
	Blocks []BlockMeta

	Cursor, Anchor int
	ExtraCursors   []Cursor

	// Replica prefixes every block ID this document generates
	// (nextBlockID), and is also the identity sync.go's docSync
	// registers with gojiberry/crdt -- one identity per document
	// instance, shared by both, so two independent documents (e.g. two
	// browser tabs) can never generate colliding IDs for genuinely
	// different lines they each create while offline. blockSeq is the
	// per-document counter that, combined with Replica, makes each
	// generated ID unique; it never resets or reuses a value, even
	// across a deleted line, since a block ID must stay a stable,
	// never-recycled identity for as long as the document exists (see
	// BlockMeta's doc comment).
	Replica  string
	blockSeq int
	// commentSeq is nextCommentID's own counter, the same
	// never-reused-per-document shape blockSeq gives nextBlockID --
	// see comment.go.
	commentSeq int
	// footnoteSeq is nextFootnoteID's own counter, the same
	// never-reused-per-document shape blockSeq/commentSeq give their
	// own IDs -- see footnote.go.
	footnoteSeq int
	// anchorSeq is nextAnchorID's own counter, the same
	// never-reused-per-document shape blockSeq/commentSeq/footnoteSeq
	// give their own IDs -- see anchor.go.
	anchorSeq int

	// Comments holds every review comment ever added (task #80,
	// comment.go) -- both open and resolved, so a document keeps
	// its own comment history rather than losing a resolved comment's
	// own text/author the moment it's dealt with. Each entry's own
	// anchor range lives on the characters it covers (charFormat.CommentID),
	// not here -- see that field's own doc comment for why.
	Comments []Comment

	// Footnotes holds every footnote ever added (task #84, footnote.go)
	// -- each entry's own reference mark lives on the single
	// FootnoteMark character it's anchored to (charFormat.FootnoteID),
	// not here, the same split Comments/CommentID already establishes.
	Footnotes []Footnote

	// Anchors holds every named in-document link target ever added
	// (anchor.go) -- each entry's own range lives on the characters it
	// covers (charFormat.AnchorID), not here, the same split Comments/
	// CommentID already establishes.
	Anchors []Anchor

	// ColumnFrames/PageFrames hold Design mode's explicit frame
	// overrides -- see frames.go's own doc comment for the template-
	// vs-page-override distinction. Both nil (the zero value) for any
	// document that's never used Design mode, so the common case pays
	// nothing beyond the two nil map headers.
	ColumnFrames map[int][]Frame
	PageFrames   map[FrameKey][]Frame

	// Styles holds only the named styles this document has explicitly
	// added or modified -- see styles.go's own doc comment for the
	// full built-in-table-vs-override design and why resolveStyle
	// never needs this map to be populated to resolve every built-in
	// name correctly.
	Styles map[string]Style

	// BulletSymbols holds this document's own per-nesting-level bullet
	// glyph overrides, indexed by BlockMeta.Level (index 0 is level 0,
	// and so on) -- see bulletlist.go's own doc comment for the
	// built-in fallback a nil/short slice (or an empty entry within it)
	// degrades to. Absent entirely for any document that's never
	// opened the Bullet List Editor, the same "only the override, not
	// every level" footing Styles takes for named styles.
	BulletSymbols []string

	// Contours caches each distinct ImageSrc's alpha-channel shape (see
	// alphaBand) for contour text wrap. Runtime render data, not
	// document content: unexported so it never serializes, rebuilt by
	// the editor's own alpha scan whenever an image decodes (main.gox's
	// scanAlphaBands) -- which is also why it lives on the document at
	// all: layoutDocument takes only (ctx, d), and the bands must reach
	// its float handling. Native tests populate it directly.
	Contours map[string][]AlphaBand

	// Pageless switches the document from discrete fixed-size pages
	// (the default -- Word's print layout, Google Docs' pages view) to
	// one continuous flow with no page breaks at all (Google Docs'
	// "pageless" view). A per-document setting, not a transient UI
	// preference, the same choice Google Docs itself makes: the two
	// views paginate content differently enough that collaborators
	// should see the same one. While pageless, per-block column counts
	// are ignored (a column only ever ends where a page's own bottom
	// forces it to -- with no page bottom, text would simply never
	// reach a second column) and Design mode's frames don't apply,
	// again matching the real product this mirrors.
	Pageless bool

	// PageSize is the document's page-size choice ("letter"/"a4"/
	// "custom", see pageSizeName) -- a per-document property like
	// Pageless, not a transient UI preference, since collaborators
	// should paginate identically. Empty means Letter (see
	// pageDimensions), so older saves (and documents that never
	// touched the picker) are unaffected. PageW/PageH are the explicit
	// pixel dimensions PageSize=="custom" resolves to; meaningless for
	// either named preset.
	PageSize string
	PageW    float64
	PageH    float64

	// BackgroundMode/BackgroundImages are task #82's own per-page
	// background image (background.go) -- a per-document setting
	// like PageSize/Pageless, not a transient UI preference, since
	// collaborators should see the same background. BackgroundMode
	// empty means "none" (BackgroundImages ignored entirely even if
	// non-empty, the same "the mode gates the data" relationship
	// StorageBackend/StorageRemoteURL have in appConfig).
	BackgroundMode   string
	BackgroundImages []string

	// Tags holds this document's own free-text labels (task #83's Tag
	// system, tag.go) -- a set, unlike a block's own singular Tag
	// (BlockMeta.Tag above), consumed by the document manager's own
	// tag filter (documentmanager.go's filterDocumentSummariesByTag).
	// Nil for a document that's never used it, so an older save's
	// "no tags" state round-trips unchanged.
	Tags []string

	// Deleted/DeletedAt are the soft-delete/trash system's own state:
	// a "deleted" document is never actually removed from storage by
	// deleteDocument (documentmanager.go) -- it stays saved under its
	// own ID with Deleted set true and DeletedAt recording when, so the
	// document manager's own trash view can list it, restore it
	// (clearing both back), or permanently delete it (a real
	// storage.Delete, the one case that still needs a confirmation
	// dialog -- see confirm.go). DeletedAt is meaningful only when
	// Deleted is true; TrashRetentionDays (documentmanager.go) is how
	// long a document sits in the trash before an automatic sweep
	// hard-deletes it for good.
	Deleted   bool
	DeletedAt string

	// PageNumberPosition/PageNumberFormat and HeaderText/FooterText
	// are task #84's own page elements (pageelements.go) -- a
	// per-document setting like PageSize/BackgroundMode, not a
	// transient UI preference, since collaborators should see the
	// same page numbers/header/footer. PageNumberPosition empty means
	// off. HeaderText/FooterText may embed "{page}"/"{pages}" tokens,
	// resolved per page by resolveHeaderFooterText.
	PageNumberPosition string
	PageNumberFormat   string
	HeaderText         string
	FooterText         string

	// MarginLeft/MarginTop/MarginRight/MarginBottom are task #85's own
	// per-document page margin overrides (margins.go), in the
	// same CSS-px units every other page-geometry field here uses. 0
	// means "use the default" (marginLeft/marginTop/marginRight/
	// marginBottom resolve that), the same footing PageW/PageH
	// already take for a custom page size.
	MarginLeft   float64
	MarginTop    float64
	MarginRight  float64
	MarginBottom float64

	// Signatures holds every cryptographic signature ever applied to
	// this document (task #98, signing.go) -- a document-level slice,
	// not anchored to any block/text range, since signing is an act
	// over the document's own whole content at a point in time.
	// Multiple people can each sign the same document, the same real
	// multi-party-contract shape a slice (rather than a single
	// optional field) exists for. Nil for a document that's never been
	// signed, so an older save's "no signatures" state round-trips
	// unchanged.
	Signatures []Signature

	// IndexMarks holds every back-of-book index entry ever added (task
	// #87, indexmarks.go) -- Term plus the document position it was
	// marked at. Deliberately a raw position, not a per-character
	// anchor the way Comments' own CommentID is (charFormat.CommentID's
	// own doc comment): an index entry, unlike a comment, has no
	// visible highlighted range of its own to keep in sync as text
	// around it is edited, so there's nothing for a per-character field
	// to buy here that a plain Pos doesn't already give more simply.
	// The tradeoff (documented on GenerateIndex, model/indexmarks.go)
	// is the same one a printed book's own index already has against a
	// later reprint's changed pagination: editing the document
	// elsewhere after marking a term can leave that mark's own page
	// number stale until the index is regenerated.
	IndexMarks []IndexMark
}

// newDocument returns an empty document with the single BlockMeta a
// zero-length buffer's one (empty) logical line always needs, using a
// process-local replica identity -- fine for tests and any document
// that never goes through sync.go's docSync, but not for two
// independent documents that might actually sync with each other (see
// newDocumentWithReplica).
func newDocument() *Document {
	return NewDocumentWithReplica(nextLocalReplica())
}

// NewDocumentWithReplica is newDocument's sync-aware sibling: replica
// must be unique across every document this one might ever sync with
// (e.g. a fresh random string generated once per browser session) --
// see document.replica's doc comment.
func NewDocumentWithReplica(replica string) *Document {
	d := &Document{Replica: replica, Contours: map[string][]AlphaBand{}}
	d.Blocks = []BlockMeta{{ID: d.nextBlockID(), Kind: BlockParagraph}}
	return d
}

// nextBlockID returns a fresh, never-repeated block ID for this
// document.
func (d *Document) nextBlockID() string {
	id := d.Replica + "-" + strconv.Itoa(d.blockSeq)
	d.blockSeq++
	return id
}

// localReplicaSeq hands out distinct replica identities to successive
// newDocument() calls within one process -- only meant to keep
// same-process documents (chiefly in tests) from colliding with each
// other, not a substitute for newDocumentWithReplica's real,
// cross-process-unique identity.
var localReplicaSeq int

func nextLocalReplica() string {
	localReplicaSeq++
	return "local" + strconv.Itoa(localReplicaSeq)
}

// Len returns the number of characters in the document.
func (d *Document) Len() int { return d.buf.Len() }

// RuneAt returns the rune at index i (0 <= i < Len()).
func (d *Document) RuneAt(i int) rune { return d.buf.At(i).Rune }

// FmtAt returns the format at index i (0 <= i < Len()).
func (d *Document) FmtAt(i int) CharFormat { return d.buf.At(i).Fmt }

// SetFmtAt overwrites the format at index i (0 <= i < Len()).
func (d *Document) SetFmtAt(i int, f CharFormat) {
	c := d.buf.At(i)
	c.Fmt = f
	d.buf.Set(i, c)
}

// String returns the document's full text.
func (d *Document) String() string {
	n := d.buf.Len()
	runes := make([]rune, n)
	for i := 0; i < n; i++ {
		runes[i] = d.RuneAt(i)
	}
	return string(runes)
}

// TextRange returns the text of buf[lo:hi) -- used by blocks.go's
// Markdown-shortcut matching, which needs an actual string to compare
// against its trigger-prefix map.
func (d *Document) TextRange(lo, hi int) string {
	chars := d.buf.Slice(lo, hi)
	runes := make([]rune, len(chars))
	for i, c := range chars {
		runes[i] = c.Rune
	}
	return string(runes)
}

// countNewlines counts '\n' runes in buf[lo:hi).
func (d *Document) countNewlines(lo, hi int) int {
	n := 0
	for _, c := range d.buf.Slice(lo, hi) {
		if c.Rune == '\n' {
			n++
		}
	}
	return n
}

// deleteRange removes buf[lo:hi) and any BlockMeta entries for lines
// that get merged away by the deletion (a no-op if the range is
// empty). Shared by insert (replacing a cursor's own selection),
// backspace/delete (an explicit selection), and blocks.go's removeRange
// (consuming a Markdown shortcut's trigger text).
func (d *Document) deleteRange(lo, hi int) {
	if hi <= lo {
		return
	}
	if removedLines := d.countNewlines(lo, hi); removedLines > 0 {
		start := LineContaining(d.LogicalLines(), lo) + 1
		d.Blocks = append(d.Blocks[:start], d.Blocks[start+removedLines:]...)
	}
	d.buf.DeleteAt(lo, hi-lo)
}

// resetBlockIfEmptyDoc resets the document's one remaining (empty)
// block back to Paragraph, with no column-count/column-gap/column-
// widths marker of its own, once every character has been deleted --
// matching Google Docs: deleting everything, including a heading,
// leaves plain "Normal text" behind rather than an empty heading.
// ColumnCount/ColumnGap/ColumnWidths reset for the same reason Kind
// does: an empty document should start as a clean blank slate, not
// carry forward a page-layout mode left over from content that no
// longer exists. Called once after insert/backspace/delete fan out
// across every cursor, rather than per-cursor, since only the
// *document's* final emptiness matters, not any single cursor's edit.
//
// StyleName resets too, for the same "clean blank slate" reason: left
// alone, a named paragraph style (applied via the Style Editor, e.g. a
// custom "Heading 1" with its own size/weight/outline level) survives
// deleting everything and silently applies to whatever gets typed next
// -- StyleForBlock only falls back to the block's own Kind when
// StyleName is empty, so a leftover name wins outright regardless of
// Kind having already been reset to Paragraph above. Found investigating
// task #216/OPE-63 (typed text reportedly invisible after backspacing to
// empty): ruled out as that bug's own cause -- no built-in paragraph
// style sets Color -- but a real, separately confirmed gap against this
// function's own doc comment, which already claimed StyleName was reset.
func (d *Document) resetBlockIfEmptyDoc() {
	if d.Len() == 0 && len(d.Blocks) > 0 {
		d.Blocks[0].Kind = BlockParagraph
		d.Blocks[0].StyleName = ""
		d.Blocks[0].ColumnCount = 0
		d.Blocks[0].ColumnGap = 0
		d.Blocks[0].ColumnWidths = nil
		d.Blocks[0].ImageSrc, d.Blocks[0].ImageW, d.Blocks[0].ImageH = "", 0, 0
	}
}

// resetFormulaLineIfEmpty reverts the primary cursor's own line back
// to Paragraph if it's a BlockFormula whose own text has become empty
// (task #218: "the Insert Formula box outlives the text it was
// attached to"). InsertFormula only ever marks an existing line's Kind
// in place, the same way BlockCode's own "$$ "/"```" shortcuts do
// (InsertFormula's own doc comment) -- so deleting a formula's typed
// expression the ordinary way (select, Backspace/Delete) leaves Kind
// permanently BlockFormula with nothing to distinguish it from any
// other empty line except drawBlockDecorations' own tinted background
// box, which then keeps drawing there (and visually behind/through
// whatever text is typed next at that position) with no way to detect
// this line no longer holds a real formula.
//
// Scoped to BlockFormula specifically, not every "text-bearing but
// visually special" Kind (headings/quote/code): an emptied heading
// staying a heading until changed some other way is this editor's own
// established behavior elsewhere, with nothing broken to fix -- a
// formula's own persistent colored box has no such precedent once its
// content is gone.
func (d *Document) resetFormulaLineIfEmpty() {
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockFormula {
		return
	}
	if lines[li].Start == lines[li].End {
		d.Blocks[li].Kind = BlockParagraph
		d.Blocks[li].StyleName = ""
	}
}

// Selection returns the primary cursor's Selection as an ordered
// [lo, hi) range (possibly empty, when Anchor == Cursor).
func (d *Document) Selection() (lo, hi int) {
	if d.Anchor < d.Cursor {
		return d.Anchor, d.Cursor
	}
	return d.Cursor, d.Anchor
}

// HasSelection reports whether the primary cursor has a non-empty
// selection.
func (d *Document) HasSelection() bool {
	lo, hi := d.Selection()
	return hi > lo
}

// Cursors returns every live cursor (primary first, then
// ExtraCursors) as a fresh slice -- mutate freely and pass to
// setCursors to write changes back.
func (d *Document) Cursors() []Cursor {
	out := make([]Cursor, 0, 1+len(d.ExtraCursors))
	out = append(out, Cursor{Pos: d.Cursor, Anchor: d.Anchor})
	out = append(out, d.ExtraCursors...)
	return out
}

// setCursors replaces every live cursor with cs (in any order),
// sorting by Pos ascending and merging any two that land at the exact
// same Pos (the common outcome of two cursors' edits ending up in the
// same place) down to one. The lowest-Pos survivor becomes the
// primary Cursor/Anchor; the rest become ExtraCursors.
func (d *Document) setCursors(cs []Cursor) {
	sort.Slice(cs, func(i, j int) bool { return cs[i].Pos < cs[j].Pos })
	merged := cs[:0]
	for _, c := range cs {
		if n := len(merged); n > 0 && merged[n-1].Pos == c.Pos {
			continue
		}
		merged = append(merged, c)
	}
	d.Cursor, d.Anchor = merged[0].Pos, merged[0].Anchor
	if len(merged) > 1 {
		d.ExtraCursors = append([]Cursor{}, merged[1:]...)
	} else {
		d.ExtraCursors = nil
	}
}

// AddCursorAt appends a new, unselected cursor at pos (clamped into
// range) -- Alt+Click's effect.
func (d *Document) AddCursorAt(pos int) {
	pos = Clamp(pos, 0, d.Len())
	d.setCursors(append(d.Cursors(), Cursor{Pos: pos, Anchor: pos}))
}

// ResetCursorTo collapses every cursor to a single one at pos, with no
// selection -- a plain (non-modifier) click's effect.
func (d *Document) ResetCursorTo(pos int) {
	pos = Clamp(pos, 0, d.Len())
	d.Cursor, d.Anchor = pos, pos
	d.ExtraCursors = nil
}

// SelectRange collapses to a single cursor selecting [lo, hi) -- a
// double/triple-click's effect (word/sentence selection, see
// WordRangeAt/SentenceRangeAt), the selection-carrying counterpart to
// ResetCursorTo's plain collapsed-cursor placement. lo/hi need not
// already be ordered; Anchor/Cursor are assigned so hi ends up as
// Cursor, matching a left-to-right selection's usual "caret at the
// end" feel.
func (d *Document) SelectRange(lo, hi int) {
	if hi < lo {
		lo, hi = hi, lo
	}
	lo = Clamp(lo, 0, d.Len())
	hi = Clamp(hi, 0, d.Len())
	d.Anchor, d.Cursor = lo, hi
	d.ExtraCursors = nil
}

// CollapseCursors drops every ExtraCursor, keeping only the primary
// (always the leftmost live cursor -- see setCursors) where it already
// is -- Escape's effect, and the first step of any structurally
// complex per-line command that isn't multi-cursor aware (see
// blocks.go/linewise.go).
func (d *Document) CollapseCursors() {
	d.ExtraCursors = nil
}

// SelectAll collapses to a single cursor selecting the whole document
// -- Ctrl/Cmd+A's effect. Matches most editors in discarding any
// additional cursors rather than selecting everything under each one.
func (d *Document) SelectAll() {
	d.Anchor, d.Cursor = 0, d.Len()
	d.ExtraCursors = nil
}

// MoveCursor sets the *primary* cursor to idx (clamped in range),
// extending its selection instead of collapsing it when extend is
// true. Used only for mouse-drag selection, which can only ever follow
// one pointer path and so only ever extends the primary regardless of
// how many other cursors are active -- everywhere else (arrow keys,
// word jumps, Home/End) uses moveCursors instead, to move every live
// cursor at once.
func (d *Document) MoveCursor(idx int, extend bool) {
	idx = Clamp(idx, 0, d.Len())
	d.Cursor = idx
	if !extend {
		d.Anchor = idx
	}
}

// MoveCursors moves every live cursor to newPos(currentPos), extending
// each one's own selection instead of collapsing it when extend is
// true -- moveCursor's single-cursor rule, applied independently to
// every cursor. No buffer mutation happens here, so (unlike insert/
// backspace/delete) cursors never need processing in any particular
// order relative to each other.
func (d *Document) MoveCursors(newPos func(pos int) int, extend bool) {
	cs := d.Cursors()
	for i := range cs {
		p := Clamp(newPos(cs[i].Pos), 0, d.Len())
		cs[i].Pos = p
		if !extend {
			cs[i].Anchor = p
		}
	}
	d.setCursors(cs)
}

// forEachCursorDescending calls edit once per live cursor, in
// descending order of max(Pos, Anchor) -- so applying edit (which may
// insert/delete characters, and update Blocks to match) at one cursor
// never needs to look at a not-yet-processed cursor's own Pos/Anchor,
// since by construction every not-yet-processed cursor's positions are
// still strictly less than the current one's edit range. That same
// ordering also keeps Blocks correct for free: a lower character
// position always maps to a same-or-lower logical line index, so an
// edit's line-index math (computed fresh from d.logicalLines() right
// before each per-cursor edit, inside edit itself) only ever needs the
// document as it stands after all higher-position edits, never a
// separately-tracked delta.
//
// The reverse direction still needs handling explicitly, though: every
// *already*-processed cursor (the ones with a higher original
// position, run earlier in this descending loop) sits *after* the
// current edit, so if that edit changed the document's length, every
// already-processed cursor's already-computed new position must shift
// by the same delta -- e.g. three cursors typing "X" simultaneously at
// increasing positions must each still land right after their own X,
// not at increasingly stale offsets that ignore the X's typed after
// them.
//
// Known limitation: this assumes cursors' selections don't overlap
// each other. Two cursors with overlapping ranges (not something
// Alt+Click or the built-in movement commands can produce, since
// there's no "select next occurrence" command yet to create one) can
// produce surprising results -- the same edge case most editors handle
// by merging overlapping cursors on creation, not implemented here.
func (d *Document) forEachCursorDescending(edit func(pos, anchor int) (int, int)) {
	cs := d.Cursors()
	sort.Slice(cs, func(i, j int) bool {
		return max(cs[i].Pos, cs[i].Anchor) > max(cs[j].Pos, cs[j].Anchor)
	})
	for i := range cs {
		before := d.Len()
		cs[i].Pos, cs[i].Anchor = edit(cs[i].Pos, cs[i].Anchor)
		delta := d.Len() - before
		if delta != 0 {
			for j := 0; j < i; j++ {
				cs[j].Pos += delta
				cs[j].Anchor += delta
			}
		}
	}
	d.setCursors(cs)
}

func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func countRune(rs []rune, target rune) int {
	n := 0
	for _, r := range rs {
		if r == target {
			n++
		}
	}
	return n
}
