package model

import "testing"

func TestAddFootnoteInsertsMarkAtCursorAndRecordsEntry(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // right after "hello"

	id := d.AddFootnote("a real note")
	if id == "" {
		t.Fatal("AddFootnote returned empty id")
	}
	if len(d.Footnotes) != 1 {
		t.Fatalf("len(d.Footnotes) = %d, want 1", len(d.Footnotes))
	}
	if got, want := d.Footnotes[0], (Footnote{ID: id, Text: "a real note"}); got != want {
		t.Fatalf("d.Footnotes[0] = %+v, want %+v", got, want)
	}
	if got, want := d.String(), "hello world"; got != want {
		t.Fatalf("d.String() = %q, want %q (FootnoteMark inserted right after \"hello\")", got, want)
	}
	if d.RuneAt(5) != FootnoteMark {
		t.Fatalf("RuneAt(5) = %q, want FootnoteMark", d.RuneAt(5))
	}
	if got := d.FmtAt(5).FootnoteID; got != id {
		t.Fatalf("FmtAt(5).FootnoteID = %q, want %q", got, id)
	}
	if d.Cursor != 6 || d.Anchor != 6 {
		t.Fatalf("Cursor/Anchor after AddFootnote = %d/%d, want both 6 (right after the inserted mark)", d.Cursor, d.Anchor)
	}
}

func TestAddFootnoteCollapsesAnExistingSelectionFirst(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello" selected

	d.AddFootnote("note")
	// CollapseCursors leaves the cursor at the primary position (Anchor
	// == Pos), not the selection's own start or end specifically -- this
	// test only needs the selection to no longer span text, and the mark
	// to have landed at wherever the collapsed cursor ended up.
	if d.HasSelection() {
		t.Fatal("selection still live after AddFootnote, want it collapsed first")
	}
	if got, want := d.Len(), len("hello world")+1; got != want {
		t.Fatalf("d.Len() = %d, want %d (original text plus one FootnoteMark)", got, want)
	}
}

func TestFootnoteIndexAndTextLookup(t *testing.T) {
	d := newTestDoc("x")
	id := d.AddFootnote("first note")

	if i := d.FootnoteIndex(id); i != 0 {
		t.Fatalf("FootnoteIndex(%q) = %d, want 0", id, i)
	}
	if i := d.FootnoteIndex("nonexistent"); i != -1 {
		t.Fatalf("FootnoteIndex(nonexistent) = %d, want -1", i)
	}
	text, ok := d.FootnoteText(id)
	if !ok || text != "first note" {
		t.Fatalf("FootnoteText(%q) = %q, %v, want %q, true", id, text, ok, "first note")
	}
	if _, ok := d.FootnoteText("nonexistent"); ok {
		t.Fatal("FootnoteText(nonexistent) reported ok=true")
	}
}

func TestSetFootnoteTextOverwritesButIgnoresEmpty(t *testing.T) {
	d := newTestDoc("x")
	id := d.AddFootnote("original")

	d.SetFootnoteText(id, "revised")
	if text, _ := d.FootnoteText(id); text != "revised" {
		t.Fatalf("FootnoteText after SetFootnoteText = %q, want %q", text, "revised")
	}

	d.SetFootnoteText(id, "")
	if text, _ := d.FootnoteText(id); text != "revised" {
		t.Fatalf("FootnoteText after an empty SetFootnoteText = %q, want unchanged %q", text, "revised")
	}

	d.SetFootnoteText("nonexistent", "should not panic")
}

func TestDeleteFootnoteRemovesEntryAndMarkCharacter(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5
	id := d.AddFootnote("note")
	before := d.String()

	d.DeleteFootnote(id)

	if len(d.Footnotes) != 0 {
		t.Fatalf("len(d.Footnotes) = %d, want 0 after DeleteFootnote", len(d.Footnotes))
	}
	if got, want := d.String(), "hello world"; got != want {
		t.Fatalf("d.String() = %q, want %q (FootnoteMark character removed too)", got, want)
	}
	if got, want := len(before)-len(d.String()), len(string(FootnoteMark)); got != want {
		t.Fatalf("removed %d bytes, want exactly the FootnoteMark's own %d UTF-8 bytes", got, want)
	}

	d.DeleteFootnote("nonexistent") // no-op, must not panic
}

func TestFootnotePosAndAtRoundTrip(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5
	id := d.AddFootnote("note")

	pos, ok := d.FootnotePos(id)
	if !ok || pos != 5 {
		t.Fatalf("FootnotePos(%q) = %d, %v, want 5, true", id, pos, ok)
	}

	gotID, ok := d.FootnoteAt(6) // immediately after the mark at position 5
	if !ok || gotID != id {
		t.Fatalf("FootnoteAt(6) = %q, %v, want %q, true", gotID, ok, id)
	}

	if _, ok := d.FootnoteAt(5); ok {
		t.Fatal("FootnoteAt(5) reported ok=true -- the character immediately before position 5 is 'o', not the mark")
	}
	if _, ok := d.FootnoteAt(0); ok {
		t.Fatal("FootnoteAt(0) reported ok=true, want false (pos<=0 guard)")
	}

	d.DeleteFootnote(id)
	if _, ok := d.FootnotePos(id); ok {
		t.Fatal("FootnotePos still ok=true after DeleteFootnote removed the mark")
	}
}

func TestFootnoteNumbersReflectsDocumentOrderNotInsertionOrder(t *testing.T) {
	d := newTestDoc("")
	d.Cursor, d.Anchor = 0, 0
	idB := d.AddFootnote("B")
	d.Cursor, d.Anchor = 0, 0 // back to the very start
	idA := d.AddFootnote("A")

	nums := FootnoteNumbers(d)
	if nums[idA] != 1 {
		t.Fatalf("FootnoteNumbers[idA] = %d, want 1 (A's own mark sits earlier in the document than B's, despite being added second)", nums[idA])
	}
	if nums[idB] != 2 {
		t.Fatalf("FootnoteNumbers[idB] = %d, want 2", nums[idB])
	}
}

func TestFootnoteNumbersRenumberAfterAnEarlierDeletion(t *testing.T) {
	d := newTestDoc("")
	d.Cursor, d.Anchor = 0, 0
	id1 := d.AddFootnote("one")
	id2 := d.AddFootnote("two")
	id3 := d.AddFootnote("three")

	nums := FootnoteNumbers(d)
	if nums[id1] != 1 || nums[id2] != 2 || nums[id3] != 3 {
		t.Fatalf("initial FootnoteNumbers = %+v, want 1/2/3 in insertion order", nums)
	}

	d.DeleteFootnote(id2)

	nums = FootnoteNumbers(d)
	if _, present := nums[id2]; present {
		t.Fatal("deleted footnote id2 still present in FootnoteNumbers")
	}
	if nums[id1] != 1 {
		t.Fatalf("FootnoteNumbers[id1] = %d, want 1 (unaffected)", nums[id1])
	}
	if nums[id3] != 2 {
		t.Fatalf("FootnoteNumbers[id3] = %d, want 2 (renumbered down after id2's own deletion, not stale at 3)", nums[id3])
	}
}

func TestFootnoteNumbersEmptyForNoFootnotes(t *testing.T) {
	d := newTestDoc("plain text, no footnotes")
	nums := FootnoteNumbers(d)
	if len(nums) != 0 {
		t.Fatalf("FootnoteNumbers = %+v, want empty map", nums)
	}
}

func TestWrapPlainTextBreaksAtWordBoundaries(t *testing.T) {
	m := &fixedWidthMeasurer{charWidth: 10}
	// Each word is 20 wide, each space 10: "aa bb" is exactly 50, still
	// fits a width of 55, but "aa bb cc" (80) doesn't -- so width 55
	// packs exactly two words per line.
	lines := WrapPlainText(m, "aa bb cc dd", 55)
	want := []string{"aa bb", "cc dd"}
	if len(lines) != len(want) {
		t.Fatalf("WrapPlainText = %+v, want %+v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("WrapPlainText = %+v, want %+v", lines, want)
		}
	}
}

func TestWrapPlainTextNeverSplitsAWordWiderThanWidth(t *testing.T) {
	m := &fixedWidthMeasurer{charWidth: 10}
	lines := WrapPlainText(m, "supercalifragilistic short", 50)
	if len(lines) != 2 {
		t.Fatalf("WrapPlainText = %+v, want 2 lines (the long word alone, then \"short\")", lines)
	}
	if lines[0] != "supercalifragilistic" {
		t.Fatalf("lines[0] = %q, want the long word placed whole despite exceeding width", lines[0])
	}
}

func TestWrapPlainTextEmptyReturnsNil(t *testing.T) {
	m := &fixedWidthMeasurer{charWidth: 10}
	if lines := WrapPlainText(m, "", 100); lines != nil {
		t.Fatalf("WrapPlainText(\"\") = %+v, want nil", lines)
	}
}

func TestFootnoteBodyFontUsesTheReducedSize(t *testing.T) {
	got := FootnoteBodyFont()
	want := "12.8px sans-serif" // FontSize (16) * 0.8
	if got != want {
		t.Fatalf("FootnoteBodyFont() = %q, want %q", got, want)
	}
}
