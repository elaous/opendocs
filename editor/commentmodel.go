// commentmodel.go is task #80's own "collaboration review" slice --
// inline comments anchored to a text range, the first (and most
// self-contained) of the three pieces docs/ROADMAP.md's own
// "Collaboration beyond live sync" entry describes (comments, track
// changes, revision history). A comment's own anchor lives on the
// characters it covers (charFormat.CommentID, see its own doc
// comment on model.go) rather than a separately-tracked [lo,hi) pair,
// the same trick a Link's own href already uses -- so a comment
// survives ordinary editing (typing inside it grows it, deleting from
// it shrinks it) with no extra position-rebasing logic anywhere
// insert/deleteRange/backspace/delete already don't need for Bold or
// Href either.
//
// Track changes (insertions/deletions shown, not applied, until
// accepted/rejected) and revision history/restore are still open --
// see docs/ROADMAP.md's own entry for why neither is attempted here:
// track changes needs the edit pipeline itself (insert/backspace/
// delete) to record a pending change instead of applying it outright,
// a materially bigger, riskier surgery than a self-contained anchor
// mechanism layered on top of the existing one; revision history
// needs persisted snapshots over time, storage-layer work this
// package doesn't touch at all.
package editor

import (
	"strconv"
	"time"
)

// Comment is one review comment's own content -- author, text,
// resolved state, and when it was made. Its anchor range is derived,
// not stored here (see commentRange): every character it covers
// carries this Comment's own ID via charFormat.CommentID.
type Comment struct {
	ID        string
	Author    string
	Text      string
	Resolved  bool
	CreatedAt string
}

// nextCommentID returns a fresh, never-repeated comment ID for this
// document -- the same shape nextBlockID gives block IDs, just its
// own counter (commentSeq) so the two ID spaces never need to agree
// with each other (they're never compared).
func (d *document) nextCommentID() string {
	id := d.replica + "-c" + strconv.Itoa(d.commentSeq)
	d.commentSeq++
	return id
}

// AddComment anchors a new comment to the primary cursor's own
// selection -- a no-op (returns "") with none, since a comment needs
// a real range to attach to. Every character in the selection gets
// the new comment's own ID (collapsing multi-cursor state first: like
// insertLink, a comment's own text is chosen once through a single
// dialog, not a per-cursor operation, so there's no well-defined
// per-cursor result for a bystander cursor to rebase against).
// Overlapping comments aren't supported -- a character already
// carrying another comment's ID is simply reassigned to the new one,
// the same "last write wins" rule every other per-character format
// field here already has (Bold, Highlight, ...); Word/Docs-style
// multiple simultaneous comments on one run is out of scope for v1.
func (d *document) AddComment(text, author string) string {
	d.CollapseCursors()
	lo, hi := d.Selection()
	if hi <= lo {
		return ""
	}
	id := d.nextCommentID()
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.CommentID = id
		d.SetFmtAt(i, f)
	}
	d.Comments = append(d.Comments, Comment{
		ID: id, Author: author, Text: text, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	return id
}

// CommentIndex returns the index into d.Comments of the comment with
// the given id, or -1 if none matches.
func (d *document) CommentIndex(id string) int {
	for i, c := range d.Comments {
		if c.ID == id {
			return i
		}
	}
	return -1
}

// SetCommentResolved sets the Resolved field of comment id -- the
// comments panel's own Resolve/Reopen buttons' effect. A no-op for an
// unknown id. Resolving deliberately leaves the anchor (charFormat.CommentID)
// in place rather than clearing it: a resolved comment's own
// highlight staying visible (just styled differently, see main.gox's
// own rendering) is what lets a reader see what text a resolved
// discussion was actually about, the same way Word/Google Docs keep a
// resolved comment's own highlight around instead of erasing it.
func (d *document) SetCommentResolved(id string, resolved bool) {
	i := d.CommentIndex(id)
	if i < 0 {
		return
	}
	d.Comments[i].Resolved = resolved
}

// SetCommentText overwrites comment id's own Text -- the comments
// panel's own Edit action (comment.go's editComment). A no-op for an
// unknown id or an empty text (editComment's own Prompt dialog already
// treats an empty/cancelled result as "no change", the same posture
// tag.go's openBlockTagPrompt takes for its own Prompt).
func (d *document) SetCommentText(id, text string) {
	i := d.CommentIndex(id)
	if i < 0 || text == "" {
		return
	}
	d.Comments[i].Text = text
}

// DeleteComment removes comment id entirely -- both its own entry in
// d.Comments and every character's anchor to it (cleared back to "",
// the same "no comment" zero value every other character starts
// with). A no-op for an unknown id.
func (d *document) DeleteComment(id string) {
	i := d.CommentIndex(id)
	if i < 0 {
		return
	}
	d.Comments = append(d.Comments[:i], d.Comments[i+1:]...)
	n := d.Len()
	for j := 0; j < n; j++ {
		f := d.FmtAt(j)
		if f.CommentID == id {
			f.CommentID = ""
			d.SetFmtAt(j, f)
		}
	}
}

// CommentRange returns the first and last character position
// currently anchored to comment id (a linear scan) -- the comments
// panel's own "jump to this comment" action, and main.gox's own
// hover/click detection. ok is false for an id with no anchored
// characters left at all (every one deleted out from under it,
// leaving the comment orphaned in d.Comments -- still listed, just
// with nothing to highlight or jump to). A comment whose own
// characters aren't contiguous (the user deleted text from the
// middle of it, splitting it in two) still reports its outermost
// span, not each disjoint piece -- rendering highlights every
// matching character regardless, so the visual result is still
// correct; only "jump to" cares about a single representative
// position, and the first character is exactly that.
func (d *document) CommentRange(id string) (lo, hi int, ok bool) {
	n := d.Len()
	lo, hi = -1, -1
	for i := 0; i < n; i++ {
		if d.FmtAt(i).CommentID == id {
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

// CommentAt reports the comment ID anchored to the character
// immediately before pos, if any -- the same "immediately before"
// convention linkAt already uses for a hover/click position, since a
// click lands *between* two characters and the one just typed/visible
// to its left is the one a cursor at pos would actually be editing.
func (d *document) CommentAt(pos int) (id string, ok bool) {
	if pos <= 0 || pos > d.Len() {
		return "", false
	}
	f := d.FmtAt(pos - 1)
	if f.CommentID == "" {
		return "", false
	}
	return f.CommentID, true
}
