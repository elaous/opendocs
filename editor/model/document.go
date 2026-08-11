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
	"encoding/json"
	"sort"
	"strconv"
	"unicode"
	"unicode/utf8"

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
func (d *Document) resetBlockIfEmptyDoc() {
	if d.Len() == 0 && len(d.Blocks) > 0 {
		d.Blocks[0].Kind = BlockParagraph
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

// formatKind selects which field toggleSelectionFormat flips.
type formatKind int

const (
	FormatBold formatKind = iota
	FormatItalic
	FormatUnderline
	FormatSuperscript
	FormatStrikethrough
	FormatSubscript
	// FormatHyphenatable flips CharFormat.Hyphenatable -- see that
	// field's own doc comment. Unlike Superscript/Subscript, it has no
	// mutually-exclusive counterpart to clear alongside it.
	FormatHyphenatable
)

// fieldOf returns a pointer to the field kind selects within f, so
// toggleSelectionFormat/toggleSelectionFormatAllCursors can read and
// flip it generically instead of an if/else chain repeated per kind.
func (kind formatKind) fieldOf(f *CharFormat) *bool {
	switch kind {
	case FormatBold:
		return &f.Bold
	case FormatItalic:
		return &f.Italic
	case FormatUnderline:
		return &f.Underline
	case FormatStrikethrough:
		return &f.Strikethrough
	case FormatSubscript:
		return &f.Subscript
	case FormatHyphenatable:
		return &f.Hyphenatable
	default:
		return &f.Superscript
	}
}

// toggleSelectionFormat flips the field kind selects across every
// character in [lo, hi). The new value is based on the *first*
// selected character, so selecting mixed formatting and clicking Bold
// makes the whole selection bold (rather than an inconsistent
// per-char toggle). Superscript and Subscript are mutually exclusive
// -- switching one on for a character clears the other, the same
// convention every real word processor's own Superscript/Subscript
// pair follows, since a glyph can't visually be raised and lowered at
// once and FontFor's own 0.65x shrink doesn't stack -- toggling either
// one off just leaves both off, no special-casing needed there.
func (d *Document) toggleSelectionFormat(lo, hi int, kind formatKind) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	first := d.FmtAt(lo)
	target := !*kind.fieldOf(&first)
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		*kind.fieldOf(&f) = target
		if target && kind == FormatSuperscript {
			f.Subscript = false
		} else if target && kind == FormatSubscript {
			f.Superscript = false
		}
		d.SetFmtAt(i, f)
	}
}

// ToggleSelectionFormatAllCursors flips the field kind selects across
// every live cursor's own selection (a no-op for any cursor with
// none) -- the toolbar Bold/Italic/Underline/Superscript buttons'
// effect.
func (d *Document) ToggleSelectionFormatAllCursors(kind formatKind) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.toggleSelectionFormat(lo, hi, kind)
	}
}

// toggleCharacterStyle sets charFormat.StyleName to name across every
// character in [lo, hi), or clears it (back to "", meaning "no
// character style") if the selection's first character already carries
// name -- the same first-character-decides toggle rule
// toggleSelectionFormat uses for Bold/Italic/Underline/Superscript,
// just writing a Style by name (see styles.go) instead of flipping one
// bool field. This is how a character-scoped style like Link gets
// applied to or removed from a run of text.
func (d *Document) toggleCharacterStyle(lo, hi int, name string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	target := name
	if d.FmtAt(lo).StyleName == name {
		target = ""
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.StyleName = target
		d.SetFmtAt(i, f)
	}
}

// toggleCharacterStyleAllCursors applies toggleCharacterStyle across
// every live cursor's own selection (a no-op for any cursor with none)
// -- the toolbar Link button's effect.
func (d *Document) toggleCharacterStyleAllCursors(name string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.toggleCharacterStyle(lo, hi, name)
	}
}

// SetSelectionFontSize sets (not toggles) charFormat.FontSize across
// every character in [lo, hi) -- px 0 clears the override back to
// "inherit from the block style" (see charFormat's own doc comment).
// A set, unlike Bold's toggle, because a size picker names a target
// state, not a flip: picking "24" twice should still mean 24.
func (d *Document) SetSelectionFontSize(lo, hi int, px float64) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.FontSize = px
		d.SetFmtAt(i, f)
	}
}

// SetSelectionFontSizeAllCursors applies setSelectionFontSize across
// every live cursor's own selection -- the toolbar font-size picker's
// effect.
func (d *Document) SetSelectionFontSizeAllCursors(px float64) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.SetSelectionFontSize(lo, hi, px)
	}
}

// setSelectionFontFamily sets charFormat.FontFamily across every
// character in [lo, hi) -- family "" clears the override back to the
// default (sans-serif, or BlockCode's own monospace). Same
// set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionFontFamily(lo, hi int, family string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.FontFamily = family
		d.SetFmtAt(i, f)
	}
}

// SetSelectionFontFamilyAllCursors applies setSelectionFontFamily
// across every live cursor's own selection -- the toolbar font-family
// picker's effect.
func (d *Document) SetSelectionFontFamilyAllCursors(family string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionFontFamily(lo, hi, family)
	}
}

// setSelectionColor sets charFormat.Color across every character in
// [lo, hi) -- color "" clears the override back to the default text
// fill. Same set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionColor(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Color = color
		d.SetFmtAt(i, f)
	}
}

// SetSelectionColorAllCursors applies setSelectionColor across every
// live cursor's own selection -- the toolbar text-color picker's
// effect.
func (d *Document) SetSelectionColorAllCursors(color string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionColor(lo, hi, color)
	}
}

// setSelectionHighlight sets charFormat.Highlight across every
// character in [lo, hi) -- color "" clears the override back to no
// highlight. Same set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionHighlight(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Highlight = color
		d.SetFmtAt(i, f)
	}
}

// SetSelectionHighlightAllCursors applies setSelectionHighlight across
// every live cursor's own selection -- the toolbar highlight-color
// picker's effect.
func (d *Document) SetSelectionHighlightAllCursors(color string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionHighlight(lo, hi, color)
	}
}

// visualFormat returns f with Href/CommentID/FootnoteID/AnchorID/
// Hyphenatable zeroed -- the "visual formatting only" scope
// clearSelectionFormat already draws, reused here so Copy Formatting's
// own snapshot/apply pair can never carry a copied selection's own
// hyperlink destination, comment-thread anchor, footnote-mark anchor,
// in-document anchor target, or hyphenation eligibility onto an
// unrelated run of text it gets painted onto.
func visualFormat(f CharFormat) CharFormat {
	f.Href = ""
	f.CommentID = ""
	f.FootnoteID = ""
	f.AnchorID = ""
	f.Hyphenatable = false
	return f
}

// SelectionFormat returns the primary cursor's own current selection's
// visual formatting -- specifically the *first* selected character's,
// the same "first character decides" convention toggleSelectionFormat
// already uses -- for Copy Formatting's own "click to copy" step. ok
// is false with no (or an empty) selection to copy from.
func (d *Document) SelectionFormat() (CharFormat, bool) {
	lo, hi := d.Anchor, d.Cursor
	if lo > hi {
		lo, hi = hi, lo
	}
	if hi <= lo || lo < 0 || hi > d.Len() {
		return CharFormat{}, false
	}
	return visualFormat(d.FmtAt(lo)), true
}

// applySelectionFormat overwrites every *visual* charFormat field
// (the same set clearSelectionFormat resets) across [lo, hi) with f's
// own values, leaving each character's own Href/CommentID/FootnoteID/
// AnchorID exactly as they already were -- f itself never carries them
// either (see visualFormat), so there's nothing to overwrite them with
// even by accident.
func (d *Document) applySelectionFormat(lo, hi int, f CharFormat) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		existing := d.FmtAt(i)
		f.Href, f.CommentID, f.FootnoteID, f.AnchorID = existing.Href, existing.CommentID, existing.FootnoteID, existing.AnchorID
		d.SetFmtAt(i, f)
	}
}

// ApplySelectionFormatAllCursors applies applySelectionFormat across
// every live cursor's own selection (a no-op for any cursor with
// none) -- Copy Formatting's own "select new text to paint it" step.
func (d *Document) ApplySelectionFormatAllCursors(f CharFormat) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.applySelectionFormat(lo, hi, f)
	}
}

// clearSelectionFormat resets every *visual* charFormat field across
// every character in [lo, hi) back to its "inherit from the block/
// paragraph Style" default: Bold/Italic/Underline/Strikethrough/
// Superscript/Subscript/StyleName/FontSize/FontFamily/Color/Highlight. Href and
// CommentID are deliberately left untouched -- a hyperlink's
// destination and a comment thread's anchor are data associations, not
// visual formatting, the same distinction real word processors' own
// "Clear Formatting" commands draw (it strips how a link looks, not
// that it's a link).
func (d *Document) clearSelectionFormat(lo, hi int) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Bold = false
		f.Italic = false
		f.Underline = false
		f.Strikethrough = false
		f.Superscript = false
		f.Subscript = false
		f.StyleName = ""
		f.FontSize = 0
		f.FontFamily = ""
		f.Color = ""
		f.Highlight = ""
		d.SetFmtAt(i, f)
	}
}

// ClearSelectionFormatAllCursors applies clearSelectionFormat across
// every live cursor's own selection (a no-op for any cursor with none)
// -- the toolbar/menu "Clear Formatting" command's effect. Also resets
// every block that selection spans back to the "Normal" paragraph
// style, the same way a real word processor's own "Clear Formatting"
// clears paragraph-level formatting (heading level, and so on), not
// just character-level Bold/Italic/etc. Scoped per cursor's own span
// directly here rather than via SetBlockStyle (which collapses
// multi-cursor state first, wrong for this multi-cursor-aware
// command): each cursor's own selection resets its own spanned blocks
// independently, the same shape clearSelectionFormat itself already
// has.
func (d *Document) ClearSelectionFormatAllCursors() {
	lines := d.LogicalLines()
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.clearSelectionFormat(lo, hi)
		if hi <= lo {
			continue
		}
		first, last := LineContaining(lines, lo), LineContaining(lines, hi)
		for li := first; li <= last; li++ {
			d.Blocks[li].StyleName = "Normal"
		}
	}
}

// caseKind selects which text-case transform transformCaseRange
// applies.
type caseKind int

const (
	CaseUpper caseKind = iota
	CaseLower
	CaseTitle
	CaseSentence
)

// transformCaseRange transforms buf[lo:hi) in place per kind: caseUpper
// /caseLower are a flat per-character transform; caseTitle capitalizes
// the first letter of every word (defined the same way linewise.go's
// isWordChar does) and lowercases the rest; caseSentence capitalizes
// the first letter of the range and of every sentence following a
// '.', '!', or '?', lowercasing everything else -- the same
// "Capitalize Each Word"/"Sentence case" transforms most word
// processors offer alongside plain upper/lowercase.
func (d *Document) transformCaseRange(lo, hi int, kind caseKind) {
	switch kind {
	case CaseUpper, CaseLower:
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			if kind == CaseUpper {
				c.Rune = unicode.ToUpper(c.Rune)
			} else {
				c.Rune = unicode.ToLower(c.Rune)
			}
			d.buf.Set(i, c)
		}
	case CaseTitle:
		atWordStart := true
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			if isWordChar(c.Rune) {
				if atWordStart {
					c.Rune = unicode.ToUpper(c.Rune)
				} else {
					c.Rune = unicode.ToLower(c.Rune)
				}
				atWordStart = false
			} else {
				atWordStart = true
			}
			d.buf.Set(i, c)
		}
	case CaseSentence:
		atSentenceStart := true
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			switch {
			case c.Rune == '.' || c.Rune == '!' || c.Rune == '?':
				atSentenceStart = true
			case isWordChar(c.Rune):
				if atSentenceStart {
					c.Rune = unicode.ToUpper(c.Rune)
				} else {
					c.Rune = unicode.ToLower(c.Rune)
				}
				atSentenceStart = false
			}
			d.buf.Set(i, c)
		}
	}
}

// TransformSelectionCaseAllCursors applies kind's case transform to
// every live cursor's own selection in place (a no-op for any cursor
// with none).
func (d *Document) TransformSelectionCaseAllCursors(kind caseKind) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.transformCaseRange(lo, hi, kind)
	}
}

// Run is a maximal span of consecutive characters sharing the same
// format -- the unit a document (de)serializes to/from, and the unit
// layout.go measures/draws in one font-switch instead of
// per-character.
type Run struct {
	Text          string  `json:"text"`
	Bold          bool    `json:"bold"`
	Italic        bool    `json:"italic"`
	Underline     bool    `json:"underline"`
	Strikethrough bool    `json:"strikethrough,omitempty"`
	Superscript   bool    `json:"superscript"`
	Subscript     bool    `json:"subscript,omitempty"`
	StyleName     string  `json:"styleName,omitempty"`
	FontSize      float64 `json:"fontSize,omitempty"`
	FontFamily    string  `json:"fontFamily,omitempty"`
	Color         string  `json:"color,omitempty"`
	Highlight     string  `json:"highlight,omitempty"`
	Href          string  `json:"href,omitempty"`
	CommentID     string  `json:"commentId,omitempty"`
	FootnoteID    string  `json:"footnoteId,omitempty"`
	AnchorID      string  `json:"anchorId,omitempty"`
}

// serializedDocument is marshalDocument/unmarshalDocument's wire
// format: the run-length-encoded text plus the per-line block kinds
// (which, since BlockMeta.ColumnCount lives on each block, is also
// where per-block column markers round-trip -- no separate top-level
// field needed for them). ColumnFrames/PageFrames round-trip Design
// mode's frame overrides -- see frames.go's serializedColumnFrame/
// serializedPageFrame for why they need their own wrapper types rather
// than marshaling document's own maps directly (a struct map key, like
// frameKey, isn't valid JSON).
type serializedDocument struct {
	Runs         []Run                   `json:"runs"`
	Blocks       []BlockMeta             `json:"blocks"`
	ColumnFrames []serializedColumnFrame `json:"columnFrames,omitempty"`
	PageFrames   []serializedPageFrame   `json:"pageFrames,omitempty"`
	// Styles holds only user-defined/-modified styles (see styles.go's
	// Style/document.Styles doc comments) -- a document that never
	// touched the built-in defaults has an empty map here, and
	// resolveStyle falls back to the built-in table for any name not
	// present. Unlike ColumnFrames/PageFrames, this needs no wrapper
	// type: it's already keyed by a plain string, valid JSON as-is.
	Styles map[string]Style `json:"styles,omitempty"`
	// BulletSymbols round-trips document.BulletSymbols -- see its own
	// doc comment. Omitted entirely for a document that's never opened
	// the Bullet List Editor, so older saves load unchanged.
	BulletSymbols []string `json:"bulletSymbols,omitempty"`
	// Pageless round-trips the paged-vs-continuous view choice (see
	// document.Pageless) -- omitted entirely for the default paged
	// view, so older saves (and documents that never touched the
	// toggle) load unchanged.
	Pageless bool `json:"pageless,omitempty"`
	// PageSize/PageW/PageH round-trip the page-size choice (see
	// document.PageSize) -- omitted for the default Letter size, so
	// older saves load unchanged.
	PageSize string  `json:"pageSize,omitempty"`
	PageW    float64 `json:"pageW,omitempty"`
	PageH    float64 `json:"pageH,omitempty"`
	// Comments round-trips document.Comments (task #80) -- omitted
	// entirely for a document with none, so older saves load
	// unchanged. Each comment's own anchor range round-trips
	// implicitly, via the CommentID already carried on the relevant
	// Runs entries above -- no separate lo/hi needs saving here.
	Comments []Comment `json:"comments,omitempty"`
	// Footnotes round-trips document.Footnotes (task #84/footnote.go)
	// -- omitted entirely for a document with none, so older saves load
	// unchanged. Each footnote's own reference-mark position round-trips
	// implicitly too, the same way -- via the FootnoteID already carried
	// on the relevant Runs entries above.
	Footnotes []Footnote `json:"footnotes,omitempty"`
	// Anchors round-trips document.Anchors (anchor.go) -- omitted
	// entirely for a document with none, so older saves load unchanged.
	// Each anchor's own range round-trips implicitly, via the AnchorID
	// already carried on the relevant Runs entries above -- the same
	// "no separate lo/hi needs saving here" shape Comments/Footnotes
	// already have.
	Anchors []Anchor `json:"anchors,omitempty"`
	// BackgroundMode/BackgroundImages round-trip document.BackgroundMode/
	// BackgroundImages (task #82) -- omitted entirely for a document
	// that's never opened the background image panel, so older saves
	// load unchanged.
	BackgroundMode   string   `json:"backgroundMode,omitempty"`
	BackgroundImages []string `json:"backgroundImages,omitempty"`
	// Tags round-trips document.Tags (task #83) -- omitted entirely
	// for a document with none, so older saves load unchanged. A
	// block's own Tag round-trips as part of Blocks above, already a
	// direct pass-through (BlockMeta has no separate serialized form
	// the way per-character Runs do) -- no extra wiring needed there.
	Tags []string `json:"tags,omitempty"`
	// Deleted/DeletedAt round-trip document.Deleted/DeletedAt (the
	// soft-delete/trash system) -- both omitted for a document that's
	// never been trashed, so older saves load unchanged.
	Deleted   bool   `json:"deleted,omitempty"`
	DeletedAt string `json:"deletedAt,omitempty"`
	// PageNumberPosition/PageNumberFormat/HeaderText/FooterText
	// round-trip task #84's own page elements -- each omitted for a
	// document that's never touched that particular field, so older
	// saves load unchanged.
	PageNumberPosition string `json:"pageNumberPosition,omitempty"`
	PageNumberFormat   string `json:"pageNumberFormat,omitempty"`
	HeaderText         string `json:"headerText,omitempty"`
	FooterText         string `json:"footerText,omitempty"`
	// MarginLeft/MarginTop/MarginRight/MarginBottom round-trip task
	// #85's own margin overrides -- each omitted for a document that
	// never touched that particular one, so older saves load
	// unchanged.
	MarginLeft   float64 `json:"marginLeft,omitempty"`
	MarginTop    float64 `json:"marginTop,omitempty"`
	MarginRight  float64 `json:"marginRight,omitempty"`
	MarginBottom float64 `json:"marginBottom,omitempty"`
	// Signatures round-trips document.Signatures (task #98) -- omitted
	// entirely for a document that's never been signed, so older saves
	// load unchanged.
	Signatures []Signature `json:"signatures,omitempty"`
	// IndexMarks round-trips document.IndexMarks (task #87) -- omitted
	// entirely for a document with no marked index entries, so older
	// saves load unchanged.
	IndexMarks []IndexMark `json:"indexMarks,omitempty"`
}

// Runs merges d's per-character format into the fewest Runs that
// reproduce it exactly.
func (d *Document) Runs() []Run {
	var out []Run
	n := d.Len()
	for i := 0; i < n; i++ {
		c := d.buf.At(i)
		if m := len(out); m > 0 &&
			out[m-1].Bold == c.Fmt.Bold && out[m-1].Italic == c.Fmt.Italic &&
			out[m-1].Underline == c.Fmt.Underline && out[m-1].Strikethrough == c.Fmt.Strikethrough &&
			out[m-1].Superscript == c.Fmt.Superscript && out[m-1].Subscript == c.Fmt.Subscript &&
			out[m-1].StyleName == c.Fmt.StyleName &&
			out[m-1].FontSize == c.Fmt.FontSize && out[m-1].FontFamily == c.Fmt.FontFamily &&
			out[m-1].Color == c.Fmt.Color && out[m-1].Highlight == c.Fmt.Highlight &&
			out[m-1].Href == c.Fmt.Href && out[m-1].CommentID == c.Fmt.CommentID &&
			out[m-1].FootnoteID == c.Fmt.FootnoteID && out[m-1].AnchorID == c.Fmt.AnchorID {
			out[m-1].Text += string(c.Rune)
			continue
		}
		out = append(out, Run{
			Text: string(c.Rune), Bold: c.Fmt.Bold, Italic: c.Fmt.Italic,
			Underline: c.Fmt.Underline, Strikethrough: c.Fmt.Strikethrough, Superscript: c.Fmt.Superscript,
			Subscript: c.Fmt.Subscript,
			StyleName: c.Fmt.StyleName,
			FontSize:  c.Fmt.FontSize, FontFamily: c.Fmt.FontFamily,
			Color: c.Fmt.Color, Highlight: c.Fmt.Highlight, Href: c.Fmt.Href,
			CommentID:  c.Fmt.CommentID,
			FootnoteID: c.Fmt.FootnoteID,
			AnchorID:   c.Fmt.AnchorID,
		})
	}
	return out
}

// MarshalDocument serializes d to JSON via its run-length encoding
// plus its block kinds. Cursors (beyond the primary, which the caller
// resets on load anyway -- see loadDocument) aren't persisted; a
// reload always starts back at a single cursor.
func MarshalDocument(d *Document) (string, error) {
	b, err := json.Marshal(serializedDocument{
		Runs: d.Runs(), Blocks: d.Blocks,
		ColumnFrames:  serializeColumnFrames(d.ColumnFrames),
		PageFrames:    serializePageFrames(d.PageFrames),
		Styles:        d.Styles,
		BulletSymbols: d.BulletSymbols,
		Pageless:      d.Pageless,
		PageSize:      d.PageSize, PageW: d.PageW, PageH: d.PageH,
		Comments:           d.Comments,
		Footnotes:          d.Footnotes,
		Anchors:            d.Anchors,
		BackgroundMode:     d.BackgroundMode,
		BackgroundImages:   d.BackgroundImages,
		Tags:               d.Tags,
		Deleted:            d.Deleted,
		DeletedAt:          d.DeletedAt,
		PageNumberPosition: d.PageNumberPosition,
		PageNumberFormat:   d.PageNumberFormat,
		HeaderText:         d.HeaderText,
		FooterText:         d.FooterText,
		MarginLeft:         d.MarginLeft,
		MarginTop:          d.MarginTop,
		MarginRight:        d.MarginRight,
		MarginBottom:       d.MarginBottom,
		Signatures:         d.Signatures,
		IndexMarks:         d.IndexMarks,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// UnmarshalDocument rebuilds a document from marshalDocument's output,
// using replica as the restored document's block-ID/sync identity
// (see newDocumentWithReplica) -- pass a fresh one each reload
// (main.gox does), since reusing a previous session's replica ID
// isn't required for correctness and generating a new one is simpler
// than persisting and restoring the old one.
func UnmarshalDocument(data, replica string) (*Document, error) {
	var sd serializedDocument
	if err := json.Unmarshal([]byte(data), &sd); err != nil {
		return nil, err
	}
	d := NewDocumentWithReplica(replica)
	var items []Char
	for _, r := range sd.Runs {
		for _, ch := range r.Text {
			items = append(items, Char{Rune: ch, Fmt: CharFormat{
				Bold: r.Bold, Italic: r.Italic, Underline: r.Underline, Strikethrough: r.Strikethrough, Superscript: r.Superscript, Subscript: r.Subscript,
				StyleName: r.StyleName, FontSize: r.FontSize, FontFamily: r.FontFamily,
				Color: r.Color, Highlight: r.Highlight, Href: r.Href, CommentID: r.CommentID,
				FootnoteID: r.FootnoteID,
				AnchorID:   r.AnchorID,
			}})
		}
	}
	d.buf.InsertAt(0, items...)
	d.Styles = sd.Styles
	d.BulletSymbols = sd.BulletSymbols
	d.Pageless = sd.Pageless
	d.PageSize, d.PageW, d.PageH = sd.PageSize, sd.PageW, sd.PageH
	d.Comments = sd.Comments
	d.Footnotes = sd.Footnotes
	d.Anchors = sd.Anchors
	d.BackgroundMode = sd.BackgroundMode
	d.BackgroundImages = sd.BackgroundImages
	d.Tags = sd.Tags
	d.Deleted = sd.Deleted
	d.DeletedAt = sd.DeletedAt
	d.PageNumberPosition = sd.PageNumberPosition
	d.PageNumberFormat = sd.PageNumberFormat
	d.HeaderText = sd.HeaderText
	d.FooterText = sd.FooterText
	d.MarginLeft = sd.MarginLeft
	d.MarginTop = sd.MarginTop
	d.MarginRight = sd.MarginRight
	d.MarginBottom = sd.MarginBottom
	d.Signatures = sd.Signatures
	d.IndexMarks = sd.IndexMarks
	if len(sd.Blocks) > 0 {
		d.Blocks = sd.Blocks
	}
	d.ColumnFrames = deserializeColumnFrames(sd.ColumnFrames)
	d.PageFrames = deserializePageFrames(sd.PageFrames)
	// A save from before BlockMeta gained an ID field decodes those
	// entries with the zero value (""); assign each a real one now
	// rather than let an empty ID reach sync.go, which uses ID as a
	// gojiberry/crdt.Block's identity.
	for i := range d.Blocks {
		if d.Blocks[i].ID == "" {
			d.Blocks[i].ID = d.nextBlockID()
		}
	}
	// Guard against a corrupt/truncated save rather than panic on a
	// length mismatch later -- pad or trim Blocks back to invariant.
	want := len(d.LogicalLines())
	for len(d.Blocks) < want {
		d.Blocks = append(d.Blocks, BlockMeta{ID: d.nextBlockID(), Kind: BlockParagraph})
	}
	if len(d.Blocks) > want {
		d.Blocks = d.Blocks[:want]
	}
	return d, nil
}

// Uniform is selectionUniform/blockUniform's result: Value is only
// meaningful when OK is true. OK false is "mixed" -- Google Docs' own
// convention for a selection/span where the property differs
// somewhere within it, at which point a toolbar control shows blank/
// unpressed rather than any one of the differing values.
type Uniform[T comparable] struct {
	Value T
	OK    bool
}

// selectionUniform reports whether get returns the same value for
// every character in [lo, hi), returning that shared value (OK=true),
// or a "mixed" result (the zero value, OK=false) if it differs
// anywhere in the range or the range is empty.
func selectionUniform[T comparable](d *Document, lo, hi int, get func(CharFormat) T) Uniform[T] {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return Uniform[T]{}
	}
	first := get(d.FmtAt(lo))
	for i := lo + 1; i < hi; i++ {
		if get(d.FmtAt(i)) != first {
			return Uniform[T]{}
		}
	}
	return Uniform[T]{Value: first, OK: true}
}

// FormatState summarizes the character formatting the toolbar should
// reflect: the primary cursor's own selection, or -- with no selection
// -- the character immediately to its left (the same "typing inherits
// from the left" rule insert() itself applies at pos-1), matching what
// typing right now would produce. Each field is "mixed" (OK=false)
// when the selection spans more than one value, the same way Google
// Docs blanks a toolbar control rather than showing an arbitrary pick.
type FormatState struct {
	Bold          Uniform[bool]
	Italic        Uniform[bool]
	Underline     Uniform[bool]
	Strikethrough Uniform[bool]
	Superscript   Uniform[bool]
	Subscript     Uniform[bool]
	StyleName     Uniform[string]
	FontSize      Uniform[float64]
	FontFamily    Uniform[string]
	Color         Uniform[string]
	Highlight     Uniform[string]
}

// CurrentFormat computes formatState for d's primary cursor. See
// formatState's own doc comment for the no-selection fallback.
func (d *Document) CurrentFormat() FormatState {
	lo, hi := d.Selection()
	if hi <= lo {
		pos := d.Cursor - 1
		if pos < 0 || pos >= d.Len() {
			return FormatState{}
		}
		lo, hi = pos, pos+1
	}
	return FormatState{
		Bold:          selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Bold }),
		Italic:        selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Italic }),
		Underline:     selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Underline }),
		Strikethrough: selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Strikethrough }),
		Superscript:   selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Superscript }),
		Subscript:     selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Subscript }),
		StyleName:     selectionUniform(d, lo, hi, func(f CharFormat) string { return f.StyleName }),
		FontSize:      selectionUniform(d, lo, hi, func(f CharFormat) float64 { return f.FontSize }),
		FontFamily:    selectionUniform(d, lo, hi, func(f CharFormat) string { return f.FontFamily }),
		Color:         selectionUniform(d, lo, hi, func(f CharFormat) string { return f.Color }),
		Highlight:     selectionUniform(d, lo, hi, func(f CharFormat) string { return f.Highlight }),
	}
}
