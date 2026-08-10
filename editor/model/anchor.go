// anchor.go is an in-document link *target*: a named range of text
// another link's own href can point at (href = "anchor:<id>"), created
// via canvascontextmenu.go's own "Add Anchor" action on a real
// selection. Replaces the old "link to any heading" picker
// (link.go's own renderLinkHeadingPicker, which resolved an
// href = "outline:<pos>" against a raw buffer position with no anchor
// of its own to survive edits above it) with something that behaves
// exactly like a Comment's own anchor: charFormat.AnchorID marks the
// covered characters (the same "attach metadata to the character
// itself, not a separately-tracked buffer position" trick CommentID
// already uses, so it survives ordinary insert/delete the same way),
// and AddAnchor below appends one Anchors entry recording only the
// anchor's own display Name (the anchored text's own literal content
// at creation time -- not kept in sync with later edits to that text,
// the same "recognized purely as text, no durable resync" posture
// mention.go's own #<N> comment cross-reference already takes for an
// analogous reason).
package model

import "strconv"

// Anchor is one named in-document link target's own metadata -- see
// this file's own package doc comment for why Name is a one-time
// snapshot, not kept in sync with the anchored text afterward.
type Anchor struct {
	ID   string
	Name string
}

// nextAnchorID returns a fresh, never-repeated anchor ID for this
// document -- the same shape nextCommentID/nextFootnoteID already give
// their own ID spaces (anchorSeq is its own counter, never compared
// against theirs).
func (d *Document) nextAnchorID() string {
	id := d.Replica + "-a" + strconv.Itoa(d.anchorSeq)
	d.anchorSeq++
	return id
}

// AddAnchor marks the primary cursor's own selection as a new named
// anchor, using the selected text itself as the anchor's own Name --
// a no-op ("") without a real selection, the same guard AddComment's
// own doc comment gives for the identical reason (an anchor needs a
// real range to attach to). Collapses multi-cursor state first, the
// same "one dialog-free action, no well-defined per-cursor result"
// reasoning AddComment's own doc comment gives (there's no dialog here
// at all, but the single-selection scope is the same). A character
// already carrying another anchor's own ID is simply reassigned to the
// new one, the same "last write wins" rule CommentID already has.
func (d *Document) AddAnchor() string {
	d.CollapseCursors()
	lo, hi := d.Selection()
	if hi <= lo {
		return ""
	}
	name := d.TextRange(lo, hi)
	id := d.nextAnchorID()
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.AnchorID = id
		d.SetFmtAt(i, f)
	}
	d.Anchors = append(d.Anchors, Anchor{ID: id, Name: name})
	return id
}

// AnchorIndex returns the index into d.Anchors of the anchor with the
// given id, or -1 if none matches.
func (d *Document) AnchorIndex(id string) int {
	for i, a := range d.Anchors {
		if a.ID == id {
			return i
		}
	}
	return -1
}

// AnchorRange returns the first and last character position currently
// carrying anchor id (a linear scan) -- link.go's own hover-preview
// text lookup and main.gox's own jump-on-click both need this, the
// same role CommentRange plays for a comment's own anchor. ok is false
// for an id with no anchored characters left at all (every one deleted
// out from under it, leaving the anchor orphaned in d.Anchors -- still
// listed as a link target in the Insert Link picker, just with nothing
// left to jump to or preview).
func (d *Document) AnchorRange(id string) (lo, hi int, ok bool) {
	n := d.Len()
	lo, hi = -1, -1
	for i := 0; i < n; i++ {
		if d.FmtAt(i).AnchorID == id {
			if lo < 0 {
				lo = i
			}
			hi = i + 1
		}
	}
	if lo < 0 {
		return 0, 0, false
	}
	return lo, hi, true
}

// AnchorAt reports the anchor ID carried by the character immediately
// before pos, if any -- the same "immediately before" convention
// CommentAt/LinkAt already use for a hover/click position (a click
// lands *between* two characters; the one just to its left is the one
// a cursor at pos would actually be editing).
func (d *Document) AnchorAt(pos int) (id string, ok bool) {
	if pos <= 0 || pos > d.Len() {
		return "", false
	}
	f := d.FmtAt(pos - 1)
	if f.AnchorID == "" {
		return "", false
	}
	return f.AnchorID, true
}
