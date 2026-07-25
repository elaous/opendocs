package model

import "testing"

func TestDescribeCursorContextWithNoSelectionReturnsTheCurrentBlockText(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("first line")
	d.NewlineSmart()
	d.Insert("second line")
	// Cursor is at the end of "second line"; move it back into "first line".
	d.Cursor, d.Anchor = 3, 3

	if got, want := d.DescribeCursorContext(), "first line"; got != want {
		t.Fatalf("DescribeCursorContext() = %q, want %q", got, want)
	}
}

func TestDescribeCursorContextWithASelectionSummarizesItsLength(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	if got, want := d.DescribeCursorContext(), "5 characters selected: hello"; got != want {
		t.Fatalf("DescribeCursorContext() = %q, want %q", got, want)
	}
}

func TestDescribeCursorContextSingularForOneCharacterSelected(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("hello")
	d.Anchor, d.Cursor = 0, 1 // "h"

	if got, want := d.DescribeCursorContext(), "1 character selected: h"; got != want {
		t.Fatalf("DescribeCursorContext() = %q, want %q", got, want)
	}
}

func TestDescribeCursorContextOnAnEmptyDocument(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	if got, want := d.DescribeCursorContext(), ""; got != want {
		t.Fatalf("DescribeCursorContext() on an empty document = %q, want %q", got, want)
	}
}
