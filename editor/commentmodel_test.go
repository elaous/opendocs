package editor

import (
	"strings"
	"testing"
)

func TestAddCommentAnchorsToSelectionAndRecordsEntry(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	id := d.AddComment("nice greeting", "Alice")
	if id == "" {
		t.Fatalf("addComment returned empty id for a real selection")
	}
	if len(d.Comments) != 1 {
		t.Fatalf("len(d.Comments) = %d, want 1", len(d.Comments))
	}
	c := d.Comments[0]
	if c.ID != id || c.Author != "Alice" || c.Text != "nice greeting" || c.Resolved {
		t.Fatalf("d.Comments[0] = %+v, want ID=%q Author=Alice Text=%q Resolved=false", c, id, "nice greeting")
	}
	if c.CreatedAt == "" {
		t.Fatalf("CreatedAt is empty, want a timestamp")
	}

	lo, hi, ok := d.CommentRange(id)
	if !ok || lo != 0 || hi != 5 {
		t.Fatalf("commentRange(%q) = %d, %d, %v, want 0, 5, true", id, lo, hi, ok)
	}
	for i := 0; i < 5; i++ {
		if got := d.FmtAt(i).CommentID; got != id {
			t.Fatalf("fmtAt(%d).CommentID = %q, want %q", i, got, id)
		}
	}
	for i := 5; i < d.Len(); i++ {
		if got := d.FmtAt(i).CommentID; got != "" {
			t.Fatalf("fmtAt(%d).CommentID = %q, want empty (outside the selection)", i, got)
		}
	}
}

func TestAddCommentNoOpWithoutSelection(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 2, 2 // collapsed, no selection

	id := d.AddComment("text", "Bob")
	if id != "" {
		t.Fatalf("addComment returned %q, want empty (no selection to anchor to)", id)
	}
	if len(d.Comments) != 0 {
		t.Fatalf("len(d.Comments) = %d, want 0", len(d.Comments))
	}
}

func TestSetCommentTextOverwritesAndIgnoresEmpty(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddComment("original", "Alice")

	d.SetCommentText(id, "edited text")
	if d.Comments[0].Text != "edited text" {
		t.Fatalf("Comments[0].Text = %q, want %q", d.Comments[0].Text, "edited text")
	}

	d.SetCommentText(id, "") // no-op
	if d.Comments[0].Text != "edited text" {
		t.Fatalf("an empty text should not have changed Comments[0].Text, got %q", d.Comments[0].Text)
	}
}

func TestSetCommentTextNoOpForUnknownID(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	d.AddComment("original", "Alice")

	d.SetCommentText("bogus-id", "new text") // no-op, must not panic
	if d.Comments[0].Text != "original" {
		t.Fatalf("setCommentText with an unknown id changed Comments[0].Text: %q", d.Comments[0].Text)
	}
}

func TestCommentSurvivesTypingInsideItsOwnRange(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"
	id := d.AddComment("c", "A")

	// Typing in the middle of the commented range should inherit
	// CommentID the same way it inherits Bold -- insert()'s own
	// "formatted like the character immediately before" rule.
	d.Cursor, d.Anchor = 2, 2 // inside "hello"
	d.Insert("XX")

	lo, hi, ok := d.CommentRange(id)
	if !ok || lo != 0 || hi != 7 {
		t.Fatalf("commentRange(%q) after typing inside it = %d, %d, %v, want 0, 7, true (grew by 2)", id, lo, hi, ok)
	}
	if got := d.String(); got != "heXXllo world" {
		t.Fatalf("d.String() = %q, want %q", got, "heXXllo world")
	}
}

func TestCommentShrinksWhenTextDeletedFromItsRange(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"
	id := d.AddComment("c", "A")

	d.Cursor, d.Anchor = 3, 5 // "lo" at the end of the commented range
	d.Backspace()

	lo, hi, ok := d.CommentRange(id)
	if !ok || lo != 0 || hi != 3 {
		t.Fatalf("commentRange(%q) after deleting from it = %d, %d, %v, want 0, 3, true (shrunk by 2)", id, lo, hi, ok)
	}
}

func TestSetCommentResolvedTogglesFlagAndKeepsAnchor(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddComment("c", "A")

	d.SetCommentResolved(id, true)
	if !d.Comments[0].Resolved {
		t.Fatalf("Comments[0].Resolved = false, want true")
	}
	// Resolving must not clear the anchor -- the text should still
	// carry the comment's own ID.
	if got := d.FmtAt(0).CommentID; got != id {
		t.Fatalf("fmtAt(0).CommentID = %q after resolving, want %q (anchor stays)", got, id)
	}

	d.SetCommentResolved(id, false)
	if d.Comments[0].Resolved {
		t.Fatalf("Comments[0].Resolved = true after reopening, want false")
	}
}

func TestSetCommentResolvedNoOpForUnknownID(t *testing.T) {
	d := newTestDoc("hello")
	d.SetCommentResolved("nonexistent", true) // must not panic
}

func TestDeleteCommentRemovesEntryAndClearsAnchor(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddComment("c", "A")

	d.DeleteComment(id)
	if len(d.Comments) != 0 {
		t.Fatalf("len(d.Comments) = %d, want 0 after delete", len(d.Comments))
	}
	for i := 0; i < 5; i++ {
		if got := d.FmtAt(i).CommentID; got != "" {
			t.Fatalf("fmtAt(%d).CommentID = %q after deleteComment, want empty", i, got)
		}
	}
	if _, _, ok := d.CommentRange(id); ok {
		t.Fatalf("commentRange(%q) still reports ok=true after delete", id)
	}
}

func TestDeleteCommentNoOpForUnknownID(t *testing.T) {
	d := newTestDoc("hello")
	d.DeleteComment("nonexistent") // must not panic
}

func TestCommentAtDetectsAnchoredCharacterImmediatelyBefore(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddComment("c", "A")

	if got, ok := d.CommentAt(3); !ok || got != id {
		t.Fatalf("commentAt(3) = %q, %v, want %q, true", got, ok, id)
	}
	if got, ok := d.CommentAt(0); ok {
		t.Fatalf("commentAt(0) = %q, %v, want ok=false (position 0 has no character before it)", got, ok)
	}
	if got, ok := d.CommentAt(8); ok {
		t.Fatalf("commentAt(8) = %q, %v, want ok=false (position 8 is outside the commented range)", got, ok)
	}
}

func TestTwoOverlappingCommentsLastWriteWins(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	first := d.AddComment("first", "A")
	d.Anchor, d.Cursor = 2, 8 // overlaps [0,5) partially
	second := d.AddComment("second", "B")

	// The overlap region [2,5) now belongs to the second comment
	// (last write wins, see addComment's own doc comment).
	if got := d.FmtAt(3).CommentID; got != second {
		t.Fatalf("fmtAt(3).CommentID = %q, want %q (the later comment wins the overlap)", got, second)
	}
	// [0,2) still belongs to the first comment, untouched.
	if got := d.FmtAt(0).CommentID; got != first {
		t.Fatalf("fmtAt(0).CommentID = %q, want %q (outside the overlap)", got, first)
	}
	firstLo, firstHi, ok := d.CommentRange(first)
	if !ok || firstLo != 0 || firstHi != 2 {
		t.Fatalf("commentRange(first) = %d, %d, %v, want 0, 2, true", firstLo, firstHi, ok)
	}
}

func TestCommentRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddComment("nice greeting", "Alice")
	d.SetCommentResolved(id, true)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-comment")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if len(got.Comments) != 1 {
		t.Fatalf("len(got.Comments) = %d, want 1", len(got.Comments))
	}
	c := got.Comments[0]
	if c.ID != id || c.Author != "Alice" || c.Text != "nice greeting" || !c.Resolved {
		t.Fatalf("got.Comments[0] = %+v, want ID=%q Author=Alice Text=%q Resolved=true", c, id, "nice greeting")
	}
	lo, hi, ok := got.CommentRange(id)
	if !ok || lo != 0 || hi != 5 {
		t.Fatalf("commentRange(%q) after round trip = %d, %d, %v, want 0, 5, true", id, lo, hi, ok)
	}

	// A document that never added a comment omits Comments from the
	// JSON entirely, the same "no override, no field" footing every
	// other optional document-level field here already takes. Plain
	// text unrelated to the feature itself, so this can't false-
	// positive on its own document content the way "no comments here"
	// would (that string's own "comments" substring would trip up a
	// naive Contains check against the *key*, not the text).
	plain := newTestDoc("just some plain text")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, `"comments":`) || strings.Contains(data, "commentId") {
		t.Fatalf("marshalDocument output includes comment fields for a document that never used them: %s", data)
	}
}

func TestAddCommentCollapsesMultiCursorState(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 11}}

	d.AddComment("c", "A")
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors = %v, want none (addComment collapses to the primary first)", d.ExtraCursors)
	}
}
