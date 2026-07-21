// Package main implements OnDesign's canvas-rendered block editor:
// the "Google Docs meets Notion" generic block model (paragraph,
// heading, bullet/numbered list, quote, code), ported from
// gojiberry/examples/canvas-editor-app and generalized from flat rich
// text into typed blocks. model.go holds the document itself
// (independent of rendering); blocks.go adds block-kind tracking and
// Markdown-style shortcuts on top of it; linewise.go adds
// VSCode-style line/word commands; layout.go does word-wrap/
// hit-testing, kind-aware (a heading is bigger, a list item is
// indented); main.gox wires it all to a real canvas, a hidden input
// for keyboard capture, and a formatting toolbar. model.go/blocks.go/
// linewise.go carry no js/wasm-only dependency, so they -- and
// native_stub.go's no-op func main -- build and unit-test natively via
// a plain `go test`, fast and without a browser; editor_test.go
// separately drives the real, GOOS=js GOARCH=wasm-built binary through
// Playwright for true end-to-end coverage.
package editor

import (
	"encoding/json"
	"sort"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/elaous/gojiberry/buffer"
)

// softLineBreak (U+2028 LINE SEPARATOR) is Shift+Enter's character: a
// forced visual line wrap that, unlike '\n', does not start a new
// logical line or BlockMeta -- still the same paragraph/heading/list
// item, just wrapped onto its own row. Ordinary insert/backspace/
// delete need no special-casing for it at all: it's just another rune
// as far as the buffer and every cursor-fan-out method are concerned
// (countRune's own '\n' count, which drives Blocks growth, simply
// never matches it); only layout.go's layoutDocument (word-wrap) and
// main.gox's render loop treat it specially, forcing a row break
// without incrementing the logical line index.
const softLineBreak = ' '

// charFormat is the formatting applied to a single character.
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
type charFormat struct {
	Bold          bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Superscript   bool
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
	// linkmodel.go's insertLink) -- "" alongside StyleName == "Link"
	// is reachable (the pre-existing toolbar Link button only ever
	// toggled StyleName, with no href of its own) but a hover preview
	// has nothing to show in that case.
	Href string
	// CommentID marks a character as anchored to one of document.Comments'
	// own entries (task #80, commentmodel.go) -- the same "attach
	// metadata to the character itself, not a separately-tracked buffer
	// position" trick Href already uses, so a comment's own anchor
	// range survives ordinary insert/delete without any extra
	// position-rebasing logic: text typed in the middle of a commented
	// run inherits CommentID the same way it inherits Bold, and text
	// deleted from it just shrinks the run. "" means no comment. A
	// character carries at most one CommentID -- overlapping comments
	// (Word/Docs support several on the same run) aren't modeled, a
	// deliberate v1 scope cut (commentmodel.go's own doc comment).
	CommentID string
}

// char pairs a rune with its own format in a single buffer.GapBuffer
// element -- deliberately one buffer, not two parallel ones, since two
// structures that must always agree on length and index is a real,
// avoidable bug class; one struct per position can't drift out of sync
// with itself.
type char struct {
	Rune rune
	Fmt  charFormat
}

// cursor is one caret plus its selection anchor (Anchor == Pos means
// no selection).
type cursor struct {
	Pos, Anchor int
}

// document is the whole editor buffer: a buffer.GapBuffer of char
// (rune + per-character format together), one or more simultaneous
// cursors, and one BlockMeta per logical line (see blocks.go). A
// GapBuffer here (rather than a plain []rune/[]charFormat pair) is
// what makes typing in a large document cheap -- see buffer.GapBuffer's
// own doc comment for why a flat slice's O(n)-shift-per-keystroke
// doesn't scale to "500+ pages without dropping below 60fps".
// document's zero value (buf's own zero value is an empty,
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
type document struct {
	buf    buffer.GapBuffer[char]
	Blocks []BlockMeta

	Cursor, Anchor int
	ExtraCursors   []cursor

	// replica prefixes every block ID this document generates
	// (nextBlockID), and is also the identity sync.go's docSync
	// registers with gojiberry/crdt -- one identity per document
	// instance, shared by both, so two independent documents (e.g. two
	// browser tabs) can never generate colliding IDs for genuinely
	// different lines they each create while offline. blockSeq is the
	// per-document counter that, combined with replica, makes each
	// generated ID unique; it never resets or reuses a value, even
	// across a deleted line, since a block ID must stay a stable,
	// never-recycled identity for as long as the document exists (see
	// BlockMeta's doc comment).
	replica  string
	blockSeq int
	// commentSeq is nextCommentID's own counter, the same
	// never-reused-per-document shape blockSeq gives nextBlockID --
	// see commentmodel.go.
	commentSeq int

	// Comments holds every review comment ever added (task #80,
	// commentmodel.go) -- both open and resolved, so a document keeps
	// its own comment history rather than losing a resolved comment's
	// own text/author the moment it's dealt with. Each entry's own
	// anchor range lives on the characters it covers (charFormat.CommentID),
	// not here -- see that field's own doc comment for why.
	Comments []Comment

	// ColumnFrames/PageFrames hold Design mode's explicit frame
	// overrides -- see frames.go's own doc comment for the template-
	// vs-page-override distinction. Both nil (the zero value) for any
	// document that's never used Design mode, so the common case pays
	// nothing beyond the two nil map headers.
	ColumnFrames map[int][]Frame
	PageFrames   map[frameKey][]Frame

	// Styles holds only the named styles this document has explicitly
	// added or modified -- see styles.go's own doc comment for the
	// full built-in-table-vs-override design and why resolveStyle
	// never needs this map to be populated to resolve every built-in
	// name correctly.
	Styles map[string]Style

	// BulletSymbols holds this document's own per-nesting-level bullet
	// glyph overrides, indexed by BlockMeta.Level (index 0 is level 0,
	// and so on) -- see bulletlistmodel.go's own doc comment for the
	// built-in fallback a nil/short slice (or an empty entry within it)
	// degrades to. Absent entirely for any document that's never
	// opened the Bullet List Editor, the same "only the override, not
	// every level" footing Styles takes for named styles.
	BulletSymbols []string

	// contours caches each distinct ImageSrc's alpha-channel shape (see
	// alphaBand) for contour text wrap. Runtime render data, not
	// document content: unexported so it never serializes, rebuilt by
	// the editor's own alpha scan whenever an image decodes (main.gox's
	// scanAlphaBands) -- which is also why it lives on the document at
	// all: layoutDocument takes only (ctx, d), and the bands must reach
	// its float handling. Native tests populate it directly.
	contours map[string][]alphaBand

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
	// background image (backgroundmodel.go) -- a per-document setting
	// like PageSize/Pageless, not a transient UI preference, since
	// collaborators should see the same background. BackgroundMode
	// empty means "none" (BackgroundImages ignored entirely even if
	// non-empty, the same "the mode gates the data" relationship
	// StorageBackend/StorageRemoteURL have in appConfig).
	BackgroundMode   string
	BackgroundImages []string

	// Tags holds this document's own free-text labels (task #83's Tag
	// system, tagmodel.go) -- a set, unlike a block's own singular Tag
	// (BlockMeta.Tag above), consumed by the document manager's own
	// tag filter (documentmanagermodel.go's filterDocumentSummariesByTag).
	// Nil for a document that's never used it, so an older save's
	// "no tags" state round-trips unchanged.
	Tags []string

	// PageNumberPosition/PageNumberFormat and HeaderText/FooterText
	// are task #84's own page elements (pageelementsmodel.go) -- a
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
	// per-document page margin overrides (marginsmodel.go), in the
	// same CSS-px units every other page-geometry field here uses. 0
	// means "use the default" (marginLeft/marginTop/marginRight/
	// marginBottom resolve that), the same footing PageW/PageH
	// already take for a custom page size.
	MarginLeft   float64
	MarginTop    float64
	MarginRight  float64
	MarginBottom float64
}

// newDocument returns an empty document with the single BlockMeta a
// zero-length buffer's one (empty) logical line always needs, using a
// process-local replica identity -- fine for tests and any document
// that never goes through sync.go's docSync, but not for two
// independent documents that might actually sync with each other (see
// newDocumentWithReplica).
func newDocument() *document {
	return newDocumentWithReplica(nextLocalReplica())
}

// newDocumentWithReplica is newDocument's sync-aware sibling: replica
// must be unique across every document this one might ever sync with
// (e.g. a fresh random string generated once per browser session) --
// see document.replica's doc comment.
func newDocumentWithReplica(replica string) *document {
	d := &document{replica: replica, contours: map[string][]alphaBand{}}
	d.Blocks = []BlockMeta{{ID: d.nextBlockID(), Kind: BlockParagraph}}
	return d
}

// nextBlockID returns a fresh, never-repeated block ID for this
// document.
func (d *document) nextBlockID() string {
	id := d.replica + "-" + strconv.Itoa(d.blockSeq)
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
func (d *document) Len() int { return d.buf.Len() }

// runeAt returns the rune at index i (0 <= i < Len()).
func (d *document) runeAt(i int) rune { return d.buf.At(i).Rune }

// fmtAt returns the format at index i (0 <= i < Len()).
func (d *document) fmtAt(i int) charFormat { return d.buf.At(i).Fmt }

// setFmtAt overwrites the format at index i (0 <= i < Len()).
func (d *document) setFmtAt(i int, f charFormat) {
	c := d.buf.At(i)
	c.Fmt = f
	d.buf.Set(i, c)
}

// String returns the document's full text.
func (d *document) String() string {
	n := d.buf.Len()
	runes := make([]rune, n)
	for i := 0; i < n; i++ {
		runes[i] = d.runeAt(i)
	}
	return string(runes)
}

// textRange returns the text of buf[lo:hi) -- used by blocks.go's
// Markdown-shortcut matching, which needs an actual string to compare
// against its trigger-prefix map.
func (d *document) textRange(lo, hi int) string {
	chars := d.buf.Slice(lo, hi)
	runes := make([]rune, len(chars))
	for i, c := range chars {
		runes[i] = c.Rune
	}
	return string(runes)
}

// countNewlines counts '\n' runes in buf[lo:hi).
func (d *document) countNewlines(lo, hi int) int {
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
func (d *document) deleteRange(lo, hi int) {
	if hi <= lo {
		return
	}
	if removedLines := d.countNewlines(lo, hi); removedLines > 0 {
		start := lineContaining(d.logicalLines(), lo) + 1
		d.Blocks = append(d.Blocks[:start], d.Blocks[start+removedLines:]...)
	}
	d.buf.DeleteAt(lo, hi-lo)
}

// resetBlockIfEmptyDoc resets the document's one remaining (empty)
// block back to Paragraph, with no column-count marker of its own,
// once every character has been deleted -- matching Google Docs:
// deleting everything, including a heading, leaves plain "Normal
// text" behind rather than an empty heading. ColumnCount resets for
// the same reason Kind does: an empty document should start as a
// clean blank slate, not carry forward a page-layout mode left over
// from content that no longer exists. Called once after insert/
// backspace/delete fan out across every cursor, rather than per-
// cursor, since only the *document's* final emptiness matters, not
// any single cursor's edit.
func (d *document) resetBlockIfEmptyDoc() {
	if d.Len() == 0 && len(d.Blocks) > 0 {
		d.Blocks[0].Kind = BlockParagraph
		d.Blocks[0].ColumnCount = 0
		d.Blocks[0].ImageSrc, d.Blocks[0].ImageW, d.Blocks[0].ImageH = "", 0, 0
	}
}

// selection returns the primary cursor's selection as an ordered
// [lo, hi) range (possibly empty, when Anchor == Cursor).
func (d *document) selection() (lo, hi int) {
	if d.Anchor < d.Cursor {
		return d.Anchor, d.Cursor
	}
	return d.Cursor, d.Anchor
}

// hasSelection reports whether the primary cursor has a non-empty
// selection.
func (d *document) hasSelection() bool {
	lo, hi := d.selection()
	return hi > lo
}

// cursors returns every live cursor (primary first, then
// ExtraCursors) as a fresh slice -- mutate freely and pass to
// setCursors to write changes back.
func (d *document) cursors() []cursor {
	out := make([]cursor, 0, 1+len(d.ExtraCursors))
	out = append(out, cursor{Pos: d.Cursor, Anchor: d.Anchor})
	out = append(out, d.ExtraCursors...)
	return out
}

// setCursors replaces every live cursor with cs (in any order),
// sorting by Pos ascending and merging any two that land at the exact
// same Pos (the common outcome of two cursors' edits ending up in the
// same place) down to one. The lowest-Pos survivor becomes the
// primary Cursor/Anchor; the rest become ExtraCursors.
func (d *document) setCursors(cs []cursor) {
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
		d.ExtraCursors = append([]cursor{}, merged[1:]...)
	} else {
		d.ExtraCursors = nil
	}
}

// addCursorAt appends a new, unselected cursor at pos (clamped into
// range) -- Alt+Click's effect.
func (d *document) addCursorAt(pos int) {
	pos = clamp(pos, 0, d.Len())
	d.setCursors(append(d.cursors(), cursor{Pos: pos, Anchor: pos}))
}

// resetCursorTo collapses every cursor to a single one at pos, with no
// selection -- a plain (non-modifier) click's effect.
func (d *document) resetCursorTo(pos int) {
	pos = clamp(pos, 0, d.Len())
	d.Cursor, d.Anchor = pos, pos
	d.ExtraCursors = nil
}

// collapseCursors drops every ExtraCursor, keeping only the primary
// (always the leftmost live cursor -- see setCursors) where it already
// is -- Escape's effect, and the first step of any structurally
// complex per-line command that isn't multi-cursor aware (see
// blocks.go/linewise.go).
func (d *document) collapseCursors() {
	d.ExtraCursors = nil
}

// selectAll collapses to a single cursor selecting the whole document
// -- Ctrl/Cmd+A's effect. Matches most editors in discarding any
// additional cursors rather than selecting everything under each one.
func (d *document) selectAll() {
	d.Anchor, d.Cursor = 0, d.Len()
	d.ExtraCursors = nil
}

// moveCursor sets the *primary* cursor to idx (clamped in range),
// extending its selection instead of collapsing it when extend is
// true. Used only for mouse-drag selection, which can only ever follow
// one pointer path and so only ever extends the primary regardless of
// how many other cursors are active -- everywhere else (arrow keys,
// word jumps, Home/End) uses moveCursors instead, to move every live
// cursor at once.
func (d *document) moveCursor(idx int, extend bool) {
	idx = clamp(idx, 0, d.Len())
	d.Cursor = idx
	if !extend {
		d.Anchor = idx
	}
}

// moveCursors moves every live cursor to newPos(currentPos), extending
// each one's own selection instead of collapsing it when extend is
// true -- moveCursor's single-cursor rule, applied independently to
// every cursor. No buffer mutation happens here, so (unlike insert/
// backspace/delete) cursors never need processing in any particular
// order relative to each other.
func (d *document) moveCursors(newPos func(pos int) int, extend bool) {
	cs := d.cursors()
	for i := range cs {
		p := clamp(newPos(cs[i].Pos), 0, d.Len())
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
func (d *document) forEachCursorDescending(edit func(pos, anchor int) (int, int)) {
	cs := d.cursors()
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

func clamp(v, lo, hi int) int {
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

// insert inserts text at every live cursor (replacing each one's own
// selection first, if any), formatted like the character immediately
// before each insertion point (or unformatted, at the very start of
// the document). Any '\n' within text grows Blocks with a new,
// default-Paragraph entry per new line at each cursor's own insertion
// point, keeping document's invariant intact even for a plain
// multi-line paste -- newlineSmart (blocks.go) is the dedicated
// Enter-key path that overrides this default with real
// list-continuation behavior.
func (d *document) insert(text string) {
	d.insertText(text, true)
}

// insertPlain is insert's counterpart for text that should never
// inherit whatever formatting already sits at the cursor -- always a
// blank charFormat{} instead. "Paste as text"/"paste without styles"'s
// own entry point: there's no *rich* clipboard format for this app to
// strip (the system clipboard only ever gives back plain text -- see
// browser.ReadClipboardText's own doc comment), so the only formatting
// a "without styles" paste can meaningfully strip is exactly this
// inherited-from-the-cursor default plain typing/insert already apply.
func (d *document) insertPlain(text string) {
	d.insertText(text, false)
}

// insertText is insert/insertPlain's shared body; inherit selects
// which of their two format rules applies -- see each one's own doc
// comment.
func (d *document) insertText(text string, inherit bool) {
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
		format := charFormat{}
		if inherit && pos > 0 {
			format = d.fmtAt(pos - 1)
		}
		li := lineContaining(d.logicalLines(), pos)

		items := make([]char, 0, utf8.RuneCountInString(text))
		for _, r := range text {
			items = append(items, char{Rune: r, Fmt: format})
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
}

// replaceRange replaces buf[lo:hi) with replacement's own runes,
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
func (d *document) replaceRange(lo, hi int, replacement string) {
	if hi > lo {
		d.deleteRange(lo, hi)
	}
	format := charFormat{}
	if lo > 0 {
		format = d.fmtAt(lo - 1)
	}
	runes := []rune(replacement)
	items := make([]char, len(runes))
	for i, r := range runes {
		items[i] = char{Rune: r, Fmt: format}
	}
	d.buf.InsertAt(lo, items...)
	d.Cursor, d.Anchor = lo+len(runes), lo+len(runes)
	d.ExtraCursors = nil
}

// backspace deletes, at every live cursor, that cursor's own selection
// -- or the character before it if it has none -- removing the
// BlockMeta for any line that gets merged away when that character is
// a '\n'.
func (d *document) backspace() {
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
		if d.runeAt(pos-1) == '\n' {
			li := lineContaining(d.logicalLines(), pos)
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
}

// delete deletes, at every live cursor, that cursor's own selection --
// or the character after it if it has none -- removing the BlockMeta
// for any line that gets merged away when that character is a '\n'.
func (d *document) delete() {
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
		if d.runeAt(pos) == '\n' {
			li := lineContaining(d.logicalLines(), pos+1)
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
}

// formatKind selects which field toggleSelectionFormat flips.
type formatKind int

const (
	formatBold formatKind = iota
	formatItalic
	formatUnderline
	formatSuperscript
	formatStrikethrough
)

// fieldOf returns a pointer to the field kind selects within f, so
// toggleSelectionFormat/toggleSelectionFormatAllCursors can read and
// flip it generically instead of an if/else chain repeated per kind.
func (kind formatKind) fieldOf(f *charFormat) *bool {
	switch kind {
	case formatBold:
		return &f.Bold
	case formatItalic:
		return &f.Italic
	case formatUnderline:
		return &f.Underline
	case formatStrikethrough:
		return &f.Strikethrough
	default:
		return &f.Superscript
	}
}

// toggleSelectionFormat flips the field kind selects across every
// character in [lo, hi). The new value is based on the *first*
// selected character, so selecting mixed formatting and clicking Bold
// makes the whole selection bold (rather than an inconsistent
// per-char toggle).
func (d *document) toggleSelectionFormat(lo, hi int, kind formatKind) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	first := d.fmtAt(lo)
	target := !*kind.fieldOf(&first)
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		*kind.fieldOf(&f) = target
		d.setFmtAt(i, f)
	}
}

// toggleSelectionFormatAllCursors flips the field kind selects across
// every live cursor's own selection (a no-op for any cursor with
// none) -- the toolbar Bold/Italic/Underline/Superscript buttons'
// effect.
func (d *document) toggleSelectionFormatAllCursors(kind formatKind) {
	for _, c := range d.cursors() {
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
func (d *document) toggleCharacterStyle(lo, hi int, name string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	target := name
	if d.fmtAt(lo).StyleName == name {
		target = ""
	}
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		f.StyleName = target
		d.setFmtAt(i, f)
	}
}

// toggleCharacterStyleAllCursors applies toggleCharacterStyle across
// every live cursor's own selection (a no-op for any cursor with none)
// -- the toolbar Link button's effect.
func (d *document) toggleCharacterStyleAllCursors(name string) {
	for _, c := range d.cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.toggleCharacterStyle(lo, hi, name)
	}
}

// setSelectionFontSize sets (not toggles) charFormat.FontSize across
// every character in [lo, hi) -- px 0 clears the override back to
// "inherit from the block style" (see charFormat's own doc comment).
// A set, unlike Bold's toggle, because a size picker names a target
// state, not a flip: picking "24" twice should still mean 24.
func (d *document) setSelectionFontSize(lo, hi int, px float64) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		f.FontSize = px
		d.setFmtAt(i, f)
	}
}

// setSelectionFontSizeAllCursors applies setSelectionFontSize across
// every live cursor's own selection -- the toolbar font-size picker's
// effect.
func (d *document) setSelectionFontSizeAllCursors(px float64) {
	for _, c := range d.cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionFontSize(lo, hi, px)
	}
}

// setSelectionFontFamily sets charFormat.FontFamily across every
// character in [lo, hi) -- family "" clears the override back to the
// default (sans-serif, or BlockCode's own monospace). Same
// set-not-toggle reasoning as setSelectionFontSize.
func (d *document) setSelectionFontFamily(lo, hi int, family string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		f.FontFamily = family
		d.setFmtAt(i, f)
	}
}

// setSelectionFontFamilyAllCursors applies setSelectionFontFamily
// across every live cursor's own selection -- the toolbar font-family
// picker's effect.
func (d *document) setSelectionFontFamilyAllCursors(family string) {
	for _, c := range d.cursors() {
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
func (d *document) setSelectionColor(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		f.Color = color
		d.setFmtAt(i, f)
	}
}

// setSelectionColorAllCursors applies setSelectionColor across every
// live cursor's own selection -- the toolbar text-color picker's
// effect.
func (d *document) setSelectionColorAllCursors(color string) {
	for _, c := range d.cursors() {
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
func (d *document) setSelectionHighlight(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.fmtAt(i)
		f.Highlight = color
		d.setFmtAt(i, f)
	}
}

// setSelectionHighlightAllCursors applies setSelectionHighlight across
// every live cursor's own selection -- the toolbar highlight-color
// picker's effect.
func (d *document) setSelectionHighlightAllCursors(color string) {
	for _, c := range d.cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionHighlight(lo, hi, color)
	}
}

// caseKind selects which text-case transform transformCaseRange
// applies.
type caseKind int

const (
	caseUpper caseKind = iota
	caseLower
	caseTitle
	caseSentence
)

// transformCaseRange transforms buf[lo:hi) in place per kind: caseUpper
// /caseLower are a flat per-character transform; caseTitle capitalizes
// the first letter of every word (defined the same way linewise.go's
// isWordChar does) and lowercases the rest; caseSentence capitalizes
// the first letter of the range and of every sentence following a
// '.', '!', or '?', lowercasing everything else -- the same
// "Capitalize Each Word"/"Sentence case" transforms most word
// processors offer alongside plain upper/lowercase.
func (d *document) transformCaseRange(lo, hi int, kind caseKind) {
	switch kind {
	case caseUpper, caseLower:
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			if kind == caseUpper {
				c.Rune = unicode.ToUpper(c.Rune)
			} else {
				c.Rune = unicode.ToLower(c.Rune)
			}
			d.buf.Set(i, c)
		}
	case caseTitle:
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
	case caseSentence:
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

// transformSelectionCaseAllCursors applies kind's case transform to
// every live cursor's own selection in place (a no-op for any cursor
// with none).
func (d *document) transformSelectionCaseAllCursors(kind caseKind) {
	for _, c := range d.cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.transformCaseRange(lo, hi, kind)
	}
}

// run is a maximal span of consecutive characters sharing the same
// format -- the unit a document (de)serializes to/from, and the unit
// layout.go measures/draws in one font-switch instead of
// per-character.
type run struct {
	Text          string  `json:"text"`
	Bold          bool    `json:"bold"`
	Italic        bool    `json:"italic"`
	Underline     bool    `json:"underline"`
	Strikethrough bool    `json:"strikethrough,omitempty"`
	Superscript   bool    `json:"superscript"`
	StyleName     string  `json:"styleName,omitempty"`
	FontSize      float64 `json:"fontSize,omitempty"`
	FontFamily    string  `json:"fontFamily,omitempty"`
	Color         string  `json:"color,omitempty"`
	Highlight     string  `json:"highlight,omitempty"`
	Href          string  `json:"href,omitempty"`
	CommentID     string  `json:"commentId,omitempty"`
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
	Runs         []run                   `json:"runs"`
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
}

// runs merges d's per-character format into the fewest runs that
// reproduce it exactly.
func (d *document) runs() []run {
	var out []run
	n := d.Len()
	for i := 0; i < n; i++ {
		c := d.buf.At(i)
		if m := len(out); m > 0 &&
			out[m-1].Bold == c.Fmt.Bold && out[m-1].Italic == c.Fmt.Italic &&
			out[m-1].Underline == c.Fmt.Underline && out[m-1].Strikethrough == c.Fmt.Strikethrough &&
			out[m-1].Superscript == c.Fmt.Superscript &&
			out[m-1].StyleName == c.Fmt.StyleName &&
			out[m-1].FontSize == c.Fmt.FontSize && out[m-1].FontFamily == c.Fmt.FontFamily &&
			out[m-1].Color == c.Fmt.Color && out[m-1].Highlight == c.Fmt.Highlight &&
			out[m-1].Href == c.Fmt.Href && out[m-1].CommentID == c.Fmt.CommentID {
			out[m-1].Text += string(c.Rune)
			continue
		}
		out = append(out, run{
			Text: string(c.Rune), Bold: c.Fmt.Bold, Italic: c.Fmt.Italic,
			Underline: c.Fmt.Underline, Strikethrough: c.Fmt.Strikethrough, Superscript: c.Fmt.Superscript,
			StyleName: c.Fmt.StyleName,
			FontSize:  c.Fmt.FontSize, FontFamily: c.Fmt.FontFamily,
			Color: c.Fmt.Color, Highlight: c.Fmt.Highlight, Href: c.Fmt.Href,
			CommentID: c.Fmt.CommentID,
		})
	}
	return out
}

// marshalDocument serializes d to JSON via its run-length encoding
// plus its block kinds. Cursors (beyond the primary, which the caller
// resets on load anyway -- see loadDocument) aren't persisted; a
// reload always starts back at a single cursor.
func marshalDocument(d *document) (string, error) {
	b, err := json.Marshal(serializedDocument{
		Runs: d.runs(), Blocks: d.Blocks,
		ColumnFrames:  serializeColumnFrames(d.ColumnFrames),
		PageFrames:    serializePageFrames(d.PageFrames),
		Styles:        d.Styles,
		BulletSymbols: d.BulletSymbols,
		Pageless:      d.Pageless,
		PageSize:      d.PageSize, PageW: d.PageW, PageH: d.PageH,
		Comments:           d.Comments,
		BackgroundMode:     d.BackgroundMode,
		BackgroundImages:   d.BackgroundImages,
		Tags:               d.Tags,
		PageNumberPosition: d.PageNumberPosition,
		PageNumberFormat:   d.PageNumberFormat,
		HeaderText:         d.HeaderText,
		FooterText:         d.FooterText,
		MarginLeft:         d.MarginLeft,
		MarginTop:          d.MarginTop,
		MarginRight:        d.MarginRight,
		MarginBottom:       d.MarginBottom,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// unmarshalDocument rebuilds a document from marshalDocument's output,
// using replica as the restored document's block-ID/sync identity
// (see newDocumentWithReplica) -- pass a fresh one each reload
// (main.gox does), since reusing a previous session's replica ID
// isn't required for correctness and generating a new one is simpler
// than persisting and restoring the old one.
func unmarshalDocument(data, replica string) (*document, error) {
	var sd serializedDocument
	if err := json.Unmarshal([]byte(data), &sd); err != nil {
		return nil, err
	}
	d := newDocumentWithReplica(replica)
	var items []char
	for _, r := range sd.Runs {
		for _, ch := range r.Text {
			items = append(items, char{Rune: ch, Fmt: charFormat{
				Bold: r.Bold, Italic: r.Italic, Underline: r.Underline, Strikethrough: r.Strikethrough, Superscript: r.Superscript,
				StyleName: r.StyleName, FontSize: r.FontSize, FontFamily: r.FontFamily,
				Color: r.Color, Highlight: r.Highlight, Href: r.Href, CommentID: r.CommentID,
			}})
		}
	}
	d.buf.InsertAt(0, items...)
	d.Styles = sd.Styles
	d.BulletSymbols = sd.BulletSymbols
	d.Pageless = sd.Pageless
	d.PageSize, d.PageW, d.PageH = sd.PageSize, sd.PageW, sd.PageH
	d.Comments = sd.Comments
	d.BackgroundMode = sd.BackgroundMode
	d.BackgroundImages = sd.BackgroundImages
	d.Tags = sd.Tags
	d.PageNumberPosition = sd.PageNumberPosition
	d.PageNumberFormat = sd.PageNumberFormat
	d.HeaderText = sd.HeaderText
	d.FooterText = sd.FooterText
	d.MarginLeft = sd.MarginLeft
	d.MarginTop = sd.MarginTop
	d.MarginRight = sd.MarginRight
	d.MarginBottom = sd.MarginBottom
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
	want := len(d.logicalLines())
	for len(d.Blocks) < want {
		d.Blocks = append(d.Blocks, BlockMeta{ID: d.nextBlockID(), Kind: BlockParagraph})
	}
	if len(d.Blocks) > want {
		d.Blocks = d.Blocks[:want]
	}
	return d, nil
}

// uniform is selectionUniform/blockUniform's result: Value is only
// meaningful when OK is true. OK false is "mixed" -- Google Docs' own
// convention for a selection/span where the property differs
// somewhere within it, at which point a toolbar control shows blank/
// unpressed rather than any one of the differing values.
type uniform[T comparable] struct {
	Value T
	OK    bool
}

// selectionUniform reports whether get returns the same value for
// every character in [lo, hi), returning that shared value (OK=true),
// or a "mixed" result (the zero value, OK=false) if it differs
// anywhere in the range or the range is empty.
func selectionUniform[T comparable](d *document, lo, hi int, get func(charFormat) T) uniform[T] {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return uniform[T]{}
	}
	first := get(d.fmtAt(lo))
	for i := lo + 1; i < hi; i++ {
		if get(d.fmtAt(i)) != first {
			return uniform[T]{}
		}
	}
	return uniform[T]{Value: first, OK: true}
}

// formatState summarizes the character formatting the toolbar should
// reflect: the primary cursor's own selection, or -- with no selection
// -- the character immediately to its left (the same "typing inherits
// from the left" rule insert() itself applies at pos-1), matching what
// typing right now would produce. Each field is "mixed" (OK=false)
// when the selection spans more than one value, the same way Google
// Docs blanks a toolbar control rather than showing an arbitrary pick.
type formatState struct {
	Bold          uniform[bool]
	Italic        uniform[bool]
	Underline     uniform[bool]
	Strikethrough uniform[bool]
	Superscript   uniform[bool]
	StyleName     uniform[string]
	FontSize      uniform[float64]
	FontFamily    uniform[string]
	Color         uniform[string]
	Highlight     uniform[string]
}

// currentFormat computes formatState for d's primary cursor. See
// formatState's own doc comment for the no-selection fallback.
func (d *document) currentFormat() formatState {
	lo, hi := d.selection()
	if hi <= lo {
		pos := d.Cursor - 1
		if pos < 0 || pos >= d.Len() {
			return formatState{}
		}
		lo, hi = pos, pos+1
	}
	return formatState{
		Bold:          selectionUniform(d, lo, hi, func(f charFormat) bool { return f.Bold }),
		Italic:        selectionUniform(d, lo, hi, func(f charFormat) bool { return f.Italic }),
		Underline:     selectionUniform(d, lo, hi, func(f charFormat) bool { return f.Underline }),
		Strikethrough: selectionUniform(d, lo, hi, func(f charFormat) bool { return f.Strikethrough }),
		Superscript:   selectionUniform(d, lo, hi, func(f charFormat) bool { return f.Superscript }),
		StyleName:     selectionUniform(d, lo, hi, func(f charFormat) string { return f.StyleName }),
		FontSize:      selectionUniform(d, lo, hi, func(f charFormat) float64 { return f.FontSize }),
		FontFamily:    selectionUniform(d, lo, hi, func(f charFormat) string { return f.FontFamily }),
		Color:         selectionUniform(d, lo, hi, func(f charFormat) string { return f.Color }),
		Highlight:     selectionUniform(d, lo, hi, func(f charFormat) string { return f.Highlight }),
	}
}
