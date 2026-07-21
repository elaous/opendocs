package editor

import "testing"

func TestInsertLinkAtCollapsedCursorInsertsLabelWithHref(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("hello  world")
	d.Cursor, d.Anchor = 6, 6 // between the two spaces

	d.InsertLink("there", "https://example.com")

	if got, want := d.String(), "hello there world"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	href, ok := d.LinkAt(11) // just after "there"
	if !ok || href != "https://example.com" {
		t.Fatalf("linkAt(11) = (%q, %v), want (https://example.com, true)", href, ok)
	}
	if d.Cursor != 11 || d.Anchor != 11 {
		t.Fatalf("cursor after insertLink = %d/%d, want 11/11 (right after the inserted label)", d.Cursor, d.Anchor)
	}
}

func TestInsertLinkReplacesAnExistingSelection(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("see this page")
	d.Anchor, d.Cursor = 4, 8 // "this"

	d.InsertLink("that", "https://example.com/that")

	if got, want := d.String(), "see that page"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	href, ok := d.LinkAt(8) // just after "that"
	if !ok || href != "https://example.com/that" {
		t.Fatalf("linkAt(8) = (%q, %v), want (https://example.com/that, true)", href, ok)
	}
}

func TestInsertLinkCollapsesAwayAnyOtherLiveCursors(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("aa bb cc")
	// Primary cursor selects "bb"; an extra cursor sits collapsed at "cc"'s own start (position 6).
	d.Anchor, d.Cursor = 3, 5
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 6}}

	d.InsertLink("bbbb", "https://example.com")

	if got, want := d.String(), "aa bbbb cc"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors after insertLink = %+v, want none (a single-target dialog action collapses to one cursor)", d.ExtraCursors)
	}
	if d.Cursor != 7 || d.Anchor != 7 {
		t.Fatalf("cursor after insertLink = %d/%d, want 7/7 (right after the inserted label)", d.Cursor, d.Anchor)
	}
}

func TestLinkAtIsFalseOutsideAnyLinkRun(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("plain text")
	if _, ok := d.LinkAt(5); ok {
		t.Fatalf("linkAt(5) on plain text = ok, want false")
	}
	if _, ok := d.LinkAt(0); ok {
		t.Fatalf("linkAt(0) (before the very first character) = ok, want false")
	}
}
