// footnote.go is task #84's own third, previously-deferred slice --
// see pageelements.go's own doc comment for exactly why footnotes
// needed a separate follow-up: unlike a page number or running
// header/footer (a fixed-position draw call over an otherwise
// unaffected layout), a footnote's own note text has to render at the
// bottom of whichever page its reference mark lands on, which means
// LayoutDocument itself has to know about footnote heights mid-flow
// and shrink that page's own available content height to make room.
//
// A footnote's own reference mark is a single real character --
// FootnoteMark, inserted once by AddFootnote at the cursor position it
// was called from -- carrying charFormat.FootnoteID the same
// "attach metadata to the character itself" trick CommentID already
// uses for comment anchors (see that field's own doc comment,
// document.go). Unlike a comment, though, a footnote's own mark isn't
// applied to a range of text already there: it's new inline content
// (a small drawn superscript number), so AddFootnote inserts one fresh
// character rather than anchoring to a selection the way AddComment
// does.
//
// FootnoteMark is never drawn literally: rendering.go (wasm) and
// native/render_document.go both special-case it, drawing the
// footnote's own current ordinal (FootnoteNumbers, below) instead of
// the rune itself -- recomputed fresh every redraw from each
// FootnoteMark's own document position, never stored as a literal
// digit, the same "never stale" property NumberedItemIndex
// (blocks.go) already gives numbered-list markers: deleting an earlier
// footnote renumbers every later one automatically, with no
// per-footnote position-rebasing logic needed anywhere.
package model

import (
	"fmt"
	"strconv"
	"strings"
)

// FootnoteMark (U+E000, the first code point of the Unicode Private
// Use Area, so it can never collide with real typed/pasted text) is a
// footnote's own inline reference-mark character. Ordinary insert/
// backspace/delete need no special-casing for it at all -- it's just
// another rune as far as the buffer and every cursor-fan-out method
// are concerned, the same footing SoftLineBreak/ColumnBreak already
// establish (document.go); only layout (reserving room for its own
// footnote text) and rendering (drawing its ordinal instead of the
// rune itself) treat it specially.
const FootnoteMark = ''

// Footnote is one footnote's own content -- just its text, unlike
// Comment there's no author/resolved/timestamp (a footnote is
// document content, not a review annotation). Its own reference-mark
// position is derived, not stored here (see FootnotePos): the single
// FootnoteMark character carrying this Footnote's own ID via
// charFormat.FootnoteID.
type Footnote struct {
	ID   string
	Text string
}

// nextFootnoteID returns a fresh, never-repeated footnote ID for this
// document -- the same shape nextCommentID gives comment IDs, its own
// counter (footnoteSeq) so the ID spaces never need to agree with each
// other.
func (d *Document) nextFootnoteID() string {
	id := d.Replica + "-f" + strconv.Itoa(d.footnoteSeq)
	d.footnoteSeq++
	return id
}

// AddFootnote inserts a new FootnoteMark character at the primary
// cursor's own collapsed position (CollapseCursors first, the same
// "one dialog picks the text once, no well-defined per-cursor result
// for a bystander cursor to rebase against" reasoning AddComment's own
// doc comment gives) and appends a new Footnote holding text. Returns
// the new footnote's own ID. The mark's own CharFormat.Superscript is
// set true deliberately: a footnote's own reference number is real
// superscript typography (small and raised above the baseline, exactly
// the real word-processor convention), and setting it gets both
// FontFor's existing 0.65x size shrink and rendering's existing
// raised-glyphY offset for free -- LayoutDocument's own width
// measurement and the eventual drawn glyph agree on both how much room
// the mark takes and where it sits with no new font-sizing or
// baseline-offset logic of its own, see render_document.go's own
// per-character loop (native) and rendering.go's own counterpart
// (wasm) for where that offset already lives.

func (d *Document) AddFootnote(text string) string {
	d.CollapseCursors()
	pos := d.Cursor
	id := d.nextFootnoteID()
	d.buf.InsertAt(pos, Char{Rune: FootnoteMark, Fmt: CharFormat{FootnoteID: id, Superscript: true}})
	d.Cursor, d.Anchor = pos+1, pos+1
	d.ExtraCursors = nil
	d.Footnotes = append(d.Footnotes, Footnote{ID: id, Text: text})
	return id
}

// FootnoteIndex returns the index into d.Footnotes of the footnote
// with the given id, or -1 if none matches.
func (d *Document) FootnoteIndex(id string) int {
	for i, f := range d.Footnotes {
		if f.ID == id {
			return i
		}
	}
	return -1
}

// SetFootnoteText overwrites footnote id's own Text. A no-op for an
// unknown id or an empty text, the same guard SetCommentText's own doc
// comment explains (an empty/cancelled edit prompt is "no change", not
// "erase the note").
func (d *Document) SetFootnoteText(id, text string) {
	i := d.FootnoteIndex(id)
	if i < 0 || text == "" {
		return
	}
	d.Footnotes[i].Text = text
}

// DeleteFootnote removes footnote id entirely -- both its own entry in
// d.Footnotes and every FootnoteMark character anchored to it (unlike
// DeleteComment, which only clears the anchor and leaves the
// surrounding text in place, this actually deletes the marker
// character too: a footnote's own mark has no meaning or content of
// its own once orphaned, where a comment's underlying text obviously
// still does). A no-op for an unknown id. Deletes back-to-front so
// each removal's own index shift never invalidates an earlier one
// still to come.
func (d *Document) DeleteFootnote(id string) {
	i := d.FootnoteIndex(id)
	if i < 0 {
		return
	}
	d.Footnotes = append(d.Footnotes[:i], d.Footnotes[i+1:]...)
	for j := d.Len() - 1; j >= 0; j-- {
		if d.RuneAt(j) == FootnoteMark && d.FmtAt(j).FootnoteID == id {
			d.deleteRange(j, j+1)
		}
	}
}

// FootnotePos returns the document position of footnote id's own
// FootnoteMark character, if it still has one -- the "jump to this
// footnote" action's own target position, CommentRange's single-point
// counterpart (a footnote's own mark is always exactly one character,
// never a range). ok is false for an id whose mark was deleted out
// from under it directly (bypassing DeleteFootnote, e.g. plain
// Backspace over it), leaving the footnote orphaned in d.Footnotes the
// same way CommentRange's own doc comment describes for a comment.
func (d *Document) FootnotePos(id string) (pos int, ok bool) {
	n := d.Len()
	for i := 0; i < n; i++ {
		if d.RuneAt(i) == FootnoteMark && d.FmtAt(i).FootnoteID == id {
			return i, true
		}
	}
	return 0, false
}

// FootnoteAt reports the footnote ID anchored to the character
// immediately before pos, if it's a real FootnoteMark -- the same
// "immediately before" convention CommentAt/LinkAt already use for a
// hover/click position (main.gox's own click-to-open handling).
func (d *Document) FootnoteAt(pos int) (id string, ok bool) {
	if pos <= 0 || pos > d.Len() {
		return "", false
	}
	if d.RuneAt(pos-1) != FootnoteMark {
		return "", false
	}
	f := d.FmtAt(pos - 1)
	if f.FootnoteID == "" {
		return "", false
	}
	return f.FootnoteID, true
}

// FootnoteText returns footnote id's own Text, the note-content lookup
// FootnoteAt's own id result needs next (commentTextByID's own
// counterpart, comment.go). ok is false for an id with no matching
// entry in d.Footnotes.
func (d *Document) FootnoteText(id string) (string, bool) {
	i := d.FootnoteIndex(id)
	if i < 0 {
		return "", false
	}
	return d.Footnotes[i].Text, true
}

// FootnoteNumbers returns a map from each FootnoteID actually present
// in the document to its own 1-based ordinal in document order -- the
// number both a footnote's own reference mark and its own note text
// show, computed fresh in one linear pass every time (never stored),
// so deleting or reordering an earlier footnote renumbers every later
// one automatically -- see this file's own package doc comment for why
// that's the same "never stale" property NumberedItemIndex already
// gives numbered-list markers. Meant to be called once per redraw (the
// same "once per frame, not once per character" cost Phase 38's own
// commentResolved lookup already established for the comment-wash
// case, native/render_document.go), not once per character: a caller's
// own per-character render loop looks up FootnoteNumbers(d)[id] for
// O(1) per character instead of rescanning the whole document for
// every mark it draws. An id with no FootnoteMark character left
// anywhere in the document (orphaned, see FootnotePos's own doc
// comment) simply never appears in the returned map.
func FootnoteNumbers(d *Document) map[string]int {
	out := make(map[string]int)
	n := d.Len()
	next := 1
	for i := 0; i < n; i++ {
		if d.RuneAt(i) != FootnoteMark {
			continue
		}
		id := d.FmtAt(i).FootnoteID
		if id == "" {
			continue
		}
		if _, seen := out[id]; seen {
			continue
		}
		out[id] = next
		next++
	}
	return out
}

// FootnoteBodyFontSize is the font size a footnote's own note text (the
// block LayoutDocument reserves room for at the bottom of whichever
// page its reference mark lands on) renders at -- smaller than body
// text, the same reduced-size convention a real word processor's own
// footnote area already follows.
const FootnoteBodyFontSize = FontSize * 0.8

// FootnoteLineHeight is one wrapped line of footnote body text's own
// vertical extent -- LineHeight scaled down by the identical 0.8 ratio
// FootnoteBodyFontSize already scales FontSize by, so a footnote area's
// own line spacing looks proportionate to its smaller text instead of
// inheriting the body text's own wider LineHeight unchanged.
const FootnoteLineHeight = LineHeight * 0.8

// FootnoteBodyFont returns the CSS font string
// (Context2D.SetFont/TextMeasurer.SetFont) footnote body text renders
// in -- shared by both LayoutDocument's own reservation-height
// measurement and rendering.go/native/render_document.go's own draw
// pass, so the two can never disagree about how tall a given
// footnote's own wrapped text is (the exact mismatch that would let
// rendered footnote text silently overflow the room layout reserved
// for it).
func FootnoteBodyFont() string {
	return fmt.Sprintf("%gpx sans-serif", FootnoteBodyFontSize)
}

// WrapPlainText greedily word-wraps text against width (measured under
// whatever font ctx.SetFont was last called with) into whole lines --
// a footnote's own note-text wrap, deliberately simpler than
// LayoutDocument's own per-character document flow: no hyphenation,
// alignment, multi-column awareness, or per-character CharLayout
// output, since a footnote area is always a plain, single-column,
// left-aligned strip at the bottom of a page, never part of the
// document's own selectable/editable text. A single word wider than
// width on its own still gets its own line rather than being split
// mid-word, the same "a run wider than the available interval still
// places anyway" floor LayoutDocument's own per-character overflow
// check already accepts. Empty text returns a nil slice, not a slice
// holding one empty string, so a caller's own len(lines) directly
// gives "how many lines of room to reserve/draw" with no extra
// zero-lines guard needed.
func WrapPlainText(ctx TextMeasurer, text string, width float64) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	spaceWidth := ctx.MeasureTextWidth(" ")
	lines := make([]string, 0, 1)
	cur := words[0]
	curWidth := ctx.MeasureTextWidth(cur)
	for _, w := range words[1:] {
		ww := ctx.MeasureTextWidth(w)
		if curWidth+spaceWidth+ww > width {
			lines = append(lines, cur)
			cur, curWidth = w, ww
			continue
		}
		cur += " " + w
		curWidth += spaceWidth + ww
	}
	return append(lines, cur)
}
