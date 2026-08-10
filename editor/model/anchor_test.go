package model

import (
	"strings"
	"testing"
)

func TestAddAnchorMarksSelectionAndRecordsEntryNamedFromItsOwnText(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	id := d.AddAnchor()
	if id == "" {
		t.Fatalf("AddAnchor returned empty id for a real selection")
	}
	if len(d.Anchors) != 1 {
		t.Fatalf("len(d.Anchors) = %d, want 1", len(d.Anchors))
	}
	a := d.Anchors[0]
	if a.ID != id || a.Name != "hello" {
		t.Fatalf("d.Anchors[0] = %+v, want ID=%q Name=%q", a, id, "hello")
	}

	lo, hi, ok := d.AnchorRange(id)
	if !ok || lo != 0 || hi != 5 {
		t.Fatalf("AnchorRange(%q) = %d, %d, %v, want 0, 5, true", id, lo, hi, ok)
	}
	for i := 0; i < 5; i++ {
		if got := d.FmtAt(i).AnchorID; got != id {
			t.Fatalf("FmtAt(%d).AnchorID = %q, want %q", i, got, id)
		}
	}
	for i := 5; i < d.Len(); i++ {
		if got := d.FmtAt(i).AnchorID; got != "" {
			t.Fatalf("FmtAt(%d).AnchorID = %q, want empty (outside the selection)", i, got)
		}
	}
}

func TestAddAnchorNoOpWithoutSelection(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 2, 2 // collapsed, no selection

	id := d.AddAnchor()
	if id != "" {
		t.Fatalf("AddAnchor returned %q, want empty (no selection to anchor to)", id)
	}
	if len(d.Anchors) != 0 {
		t.Fatalf("len(d.Anchors) = %d, want 0", len(d.Anchors))
	}
}

func TestAddAnchorCollapsesMultiCursorState(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 11}}

	d.AddAnchor()
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors = %v, want none (AddAnchor collapses to the primary first)", d.ExtraCursors)
	}
}

func TestAnchorSurvivesTypingInsideItsOwnRange(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"
	id := d.AddAnchor()

	d.Cursor, d.Anchor = 2, 2 // inside "hello"
	d.Insert("XX")

	lo, hi, ok := d.AnchorRange(id)
	if !ok || lo != 0 || hi != 7 {
		t.Fatalf("AnchorRange(%q) after typing inside it = %d, %d, %v, want 0, 7, true (grew by 2)", id, lo, hi, ok)
	}
	if got := d.String(); got != "heXXllo world" {
		t.Fatalf("d.String() = %q, want %q", got, "heXXllo world")
	}
}

func TestAnchorShrinksWhenTextDeletedFromItsRange(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"
	id := d.AddAnchor()

	d.Cursor, d.Anchor = 3, 5 // "lo" at the end of the anchored range
	d.Backspace()

	lo, hi, ok := d.AnchorRange(id)
	if !ok || lo != 0 || hi != 3 {
		t.Fatalf("AnchorRange(%q) after deleting from it = %d, %d, %v, want 0, 3, true (shrunk by 2)", id, lo, hi, ok)
	}
}

func TestAnchorAtDetectsAnchoredCharacterImmediatelyBefore(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddAnchor()

	if got, ok := d.AnchorAt(3); !ok || got != id {
		t.Fatalf("AnchorAt(3) = %q, %v, want %q, true", got, ok, id)
	}
	if _, ok := d.AnchorAt(0); ok {
		t.Fatalf("AnchorAt(0) should report false: pos 0 has no character before it")
	}
	if _, ok := d.AnchorAt(8); ok {
		t.Fatalf("AnchorAt(8) should report false: outside the anchored range")
	}
}

func TestTwoOverlappingAnchorsLastWriteWins(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	first := d.AddAnchor()
	d.Anchor, d.Cursor = 2, 8 // overlaps [0,5) partially
	second := d.AddAnchor()

	if got := d.FmtAt(3).AnchorID; got != second {
		t.Fatalf("FmtAt(3).AnchorID = %q, want %q (the later anchor wins the overlap)", got, second)
	}
	if got := d.FmtAt(0).AnchorID; got != first {
		t.Fatalf("FmtAt(0).AnchorID = %q, want %q (outside the overlap)", got, first)
	}
	firstLo, firstHi, ok := d.AnchorRange(first)
	if !ok || firstLo != 0 || firstHi != 2 {
		t.Fatalf("AnchorRange(first) = %d, %d, %v, want 0, 2, true", firstLo, firstHi, ok)
	}
}

func TestAnchorRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	id := d.AddAnchor()

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("MarshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-anchor")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if len(got.Anchors) != 1 {
		t.Fatalf("len(got.Anchors) = %d, want 1", len(got.Anchors))
	}
	a := got.Anchors[0]
	if a.ID != id || a.Name != "hello" {
		t.Fatalf("got.Anchors[0] = %+v, want ID=%q Name=%q", a, id, "hello")
	}
	lo, hi, ok := got.AnchorRange(id)
	if !ok || lo != 0 || hi != 5 {
		t.Fatalf("AnchorRange(%q) after round trip = %d, %d, %v, want 0, 5, true", id, lo, hi, ok)
	}

	plain := newTestDoc("just some plain text")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("MarshalDocument: %v", err)
	}
	if strings.Contains(data, `"anchors":`) || strings.Contains(data, "anchorId") {
		t.Fatalf("MarshalDocument output includes anchor fields for a document that never used them: %s", data)
	}
}

func TestAnchorIndexReturnsMinusOneForUnknownID(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5
	d.AddAnchor()

	if got := d.AnchorIndex("bogus-id"); got != -1 {
		t.Fatalf("AnchorIndex(bogus) = %d, want -1", got)
	}
}
