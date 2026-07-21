package editor

import "testing"

func TestMoveLineUpSwapsTextAndBlockKind(t *testing.T) {
	d := newTestDoc("# Heading\nplain text")
	d.Blocks[0].Kind = BlockHeading1
	d.Cursor, d.Anchor = 15, 15 // inside "plain text"

	d.moveLineUp()

	if got, want := d.String(), "plain text\n# Heading"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := d.Blocks[0].Kind, BlockParagraph; got != want {
		t.Fatalf("Blocks[0].Kind = %v, want %v (the moved-up line's own kind)", got, want)
	}
	if got, want := d.Blocks[1].Kind, BlockHeading1; got != want {
		t.Fatalf("Blocks[1].Kind = %v, want %v (the heading, now second)", got, want)
	}
}

func TestMoveLineUpIsNoOpOnFirstLine(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 2, 2 // inside "first", already the top line

	d.moveLineUp()

	if got, want := d.String(), "first\nsecond"; got != want {
		t.Fatalf("moveLineUp on the first line changed the text: got %q, want %q", got, want)
	}
}

func TestMoveLineDownIsNoOpOnLastLine(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 8, 8 // inside "second", already the bottom line

	d.moveLineDown()

	if got, want := d.String(), "first\nsecond"; got != want {
		t.Fatalf("moveLineDown on the last line changed the text: got %q, want %q", got, want)
	}
}

func TestMoveLineDownSwapsAdjacentLines(t *testing.T) {
	d := newTestDoc("first\nsecond\nthird")
	d.Cursor, d.Anchor = 2, 2 // inside "first"

	d.moveLineDown()

	if got, want := d.String(), "second\nfirst\nthird"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
}

func TestMoveLineUpCollapsesMultiCursor(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 8, 8
	d.ExtraCursors = []cursor{{Pos: 1, Anchor: 1}}

	d.moveLineUp()

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected moveLineUp to collapse ExtraCursors, got %+v", d.ExtraCursors)
	}
}

func TestDuplicateLineCopiesTextAndKindWithFreshID(t *testing.T) {
	d := newTestDoc("- item")
	d.Blocks[0].Kind = BlockBulletItem
	originalID := d.Blocks[0].ID
	d.Cursor, d.Anchor = 3, 3 // inside "- item"

	d.duplicateLine()

	if got, want := d.String(), "- item\n- item"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if len(d.Blocks) != 2 {
		t.Fatalf("len(Blocks) = %d, want 2", len(d.Blocks))
	}
	if d.Blocks[0].Kind != BlockBulletItem || d.Blocks[1].Kind != BlockBulletItem {
		t.Fatalf("both copies should keep BlockBulletItem, got %v, %v", d.Blocks[0].Kind, d.Blocks[1].Kind)
	}
	if d.Blocks[0].ID != originalID {
		t.Fatalf("the original line's own ID should be untouched, got %q, want %q", d.Blocks[0].ID, originalID)
	}
	if d.Blocks[1].ID == originalID || d.Blocks[1].ID == "" {
		t.Fatalf("the duplicate must get its own fresh, non-empty ID, got %q (original %q)", d.Blocks[1].ID, originalID)
	}
	if got, want := d.Cursor, 3+len("- item")+1; got != want {
		t.Fatalf("cursor = %d, want %d (same column, in the new copy)", got, want)
	}
}

func TestWordBoundaryForwardSkipsPunctuationThenWord(t *testing.T) {
	d := newTestDoc("hello, world!")
	// From index 0 ("hello, world!"), the next word is "hello", ending at 5.
	if got, want := wordBoundaryForward(d, 0), 5; got != want {
		t.Fatalf("wordBoundaryForward(0) = %d, want %d", got, want)
	}
	// From index 5 (right after "hello"), skips ", " then consumes "world", ending at 12.
	if got, want := wordBoundaryForward(d, 5), 12; got != want {
		t.Fatalf("wordBoundaryForward(5) = %d, want %d", got, want)
	}
	// From the very end, there's nothing left to consume.
	n := d.Len()
	if got := wordBoundaryForward(d, n); got != n {
		t.Fatalf("wordBoundaryForward(len) = %d, want %d (no-op at end of document)", got, n)
	}
}

func TestWordBoundaryBackwardSkipsPunctuationThenWord(t *testing.T) {
	d := newTestDoc("hello, world!")
	n := d.Len()
	// From the very end, skips "!" then consumes "world" (starting at
	// index 7: h-e-l-l-o-,-<space>-w...), landing at its start.
	if got, want := wordBoundaryBackward(d, n), 7; got != want {
		t.Fatalf("wordBoundaryBackward(len) = %d, want %d", got, want)
	}
	// From index 7 (start of "world"), skips ", " then consumes "hello", landing at 0.
	if got, want := wordBoundaryBackward(d, 7), 0; got != want {
		t.Fatalf("wordBoundaryBackward(7) = %d, want %d", got, want)
	}
	// From the very start, there's nothing left before it.
	if got := wordBoundaryBackward(d, 0); got != 0 {
		t.Fatalf("wordBoundaryBackward(0) = %d, want 0 (no-op at start of document)", got)
	}
}

func TestIsWordCharClassifiesLettersDigitsUnderscore(t *testing.T) {
	for _, r := range []rune{'a', 'Z', '5', '_'} {
		if !isWordChar(r) {
			t.Fatalf("isWordChar(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{' ', ',', '!', '\n'} {
		if isWordChar(r) {
			t.Fatalf("isWordChar(%q) = true, want false", r)
		}
	}
}
