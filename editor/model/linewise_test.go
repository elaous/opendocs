package model

import "testing"

func TestMoveLineUpSwapsTextAndBlockKind(t *testing.T) {
	d := newTestDoc("# Heading\nplain text")
	d.Blocks[0].Kind = BlockHeading1
	d.Cursor, d.Anchor = 15, 15 // inside "plain text"

	d.MoveLineUp()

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

	d.MoveLineUp()

	if got, want := d.String(), "first\nsecond"; got != want {
		t.Fatalf("moveLineUp on the first line changed the text: got %q, want %q", got, want)
	}
}

func TestMoveLineDownIsNoOpOnLastLine(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 8, 8 // inside "second", already the bottom line

	d.MoveLineDown()

	if got, want := d.String(), "first\nsecond"; got != want {
		t.Fatalf("moveLineDown on the last line changed the text: got %q, want %q", got, want)
	}
}

func TestMoveLineDownSwapsAdjacentLines(t *testing.T) {
	d := newTestDoc("first\nsecond\nthird")
	d.Cursor, d.Anchor = 2, 2 // inside "first"

	d.MoveLineDown()

	if got, want := d.String(), "second\nfirst\nthird"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
}

func TestMoveLineUpCollapsesMultiCursor(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 8, 8
	d.ExtraCursors = []Cursor{{Pos: 1, Anchor: 1}}

	d.MoveLineUp()

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected moveLineUp to collapse ExtraCursors, got %+v", d.ExtraCursors)
	}
}

func TestDuplicateLineCopiesTextAndKindWithFreshID(t *testing.T) {
	d := newTestDoc("- item")
	d.Blocks[0].Kind = BlockBulletItem
	originalID := d.Blocks[0].ID
	d.Cursor, d.Anchor = 3, 3 // inside "- item"

	d.DuplicateLine()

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

func TestAddCursorsToLineEndsPlacesOnePerSpannedLine(t *testing.T) {
	d := newTestDoc("first\nsecond\nthird")
	// Selects from inside "first" through inside "second" -- two lines.
	d.Anchor, d.Cursor = 2, 9

	d.AddCursorsToLineEnds()

	cursors := d.Cursors()
	if len(cursors) != 2 {
		t.Fatalf("len(Cursors()) = %d, want 2, got %+v", len(cursors), cursors)
	}
	want := []int{len("first"), len("first\nsecond")}
	for i, c := range cursors {
		if c.Pos != want[i] || c.Anchor != want[i] {
			t.Fatalf("cursor %d = %+v, want a collapsed cursor at %d (line %d's own end)", i, c, want[i], i)
		}
	}
	if d.Cursor != want[0] {
		t.Fatalf("primary cursor = %d, want %d (the first spanned line's own end)", d.Cursor, want[0])
	}
}

func TestAddCursorsToLineEndsSpansThreeLines(t *testing.T) {
	d := newTestDoc("aa\nbb\ncc\ndd")
	d.Anchor, d.Cursor = 0, len("aa\nbb\ncc") // spans lines 0, 1, 2 -- not "dd"

	d.AddCursorsToLineEnds()

	cursors := d.Cursors()
	want := []int{len("aa"), len("aa\nbb"), len("aa\nbb\ncc")}
	if len(cursors) != len(want) {
		t.Fatalf("len(Cursors()) = %d, want %d, got %+v", len(cursors), len(want), cursors)
	}
	for i, c := range cursors {
		if c.Pos != want[i] {
			t.Fatalf("cursor %d.Pos = %d, want %d", i, c.Pos, want[i])
		}
	}
}

func TestAddCursorsToLineEndsExcludesLineOnlyTouchedByBoundary(t *testing.T) {
	// Selection ends exactly at the start of "third" (its own trailing
	// '\n' is the last selected character) -- "third" itself has no
	// character actually selected, so it should get no cursor of its
	// own.
	d := newTestDoc("first\nsecond\nthird")
	d.Anchor, d.Cursor = 0, len("first\nsecond\n")

	d.AddCursorsToLineEnds()

	cursors := d.Cursors()
	want := []int{len("first"), len("first\nsecond")}
	if len(cursors) != len(want) {
		t.Fatalf("len(Cursors()) = %d, want %d (not \"third\"), got %+v", len(cursors), len(want), cursors)
	}
	for i, c := range cursors {
		if c.Pos != want[i] {
			t.Fatalf("cursor %d.Pos = %d, want %d", i, c.Pos, want[i])
		}
	}
}

func TestAddCursorsToLineEndsSingleLineCollapsesToItsEnd(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // selects "hello", one line

	d.AddCursorsToLineEnds()

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors = %+v, want none (only one line spanned)", d.ExtraCursors)
	}
	if d.Cursor != len("hello world") || d.Anchor != d.Cursor {
		t.Fatalf("cursor = %d/%d, want a collapsed cursor at %d (the line's own end)", d.Cursor, d.Anchor, len("hello world"))
	}
}

func TestAddCursorsToLineEndsNoOpWithoutSelection(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Cursor, d.Anchor = 2, 2 // no selection

	d.AddCursorsToLineEnds()

	if d.Cursor != 2 || d.Anchor != 2 || len(d.ExtraCursors) != 0 {
		t.Fatalf("expected a no-op with no selection, got cursor=%d anchor=%d extra=%+v", d.Cursor, d.Anchor, d.ExtraCursors)
	}
}

func TestAddCursorsToLineEndsCollapsesPreexistingMultiCursor(t *testing.T) {
	d := newTestDoc("first\nsecond\nthird")
	d.Anchor, d.Cursor = 0, 5 // primary selects "first"
	d.ExtraCursors = []Cursor{{Pos: 15, Anchor: 15}}

	d.AddCursorsToLineEnds()

	cursors := d.Cursors()
	if len(cursors) != 1 || cursors[0].Pos != len("first") {
		t.Fatalf("expected the pre-existing extra cursor dropped and just one cursor at %d, got %+v", len("first"), cursors)
	}
}

func TestWordBoundaryForwardSkipsPunctuationThenWord(t *testing.T) {
	d := newTestDoc("hello, world!")
	// From index 0 ("hello, world!"), the next word is "hello", ending at 5.
	if got, want := WordBoundaryForward(d, 0), 5; got != want {
		t.Fatalf("wordBoundaryForward(0) = %d, want %d", got, want)
	}
	// From index 5 (right after "hello"), skips ", " then consumes "world", ending at 12.
	if got, want := WordBoundaryForward(d, 5), 12; got != want {
		t.Fatalf("wordBoundaryForward(5) = %d, want %d", got, want)
	}
	// From the very end, there's nothing left to consume.
	n := d.Len()
	if got := WordBoundaryForward(d, n); got != n {
		t.Fatalf("wordBoundaryForward(len) = %d, want %d (no-op at end of document)", got, n)
	}
}

func TestWordBoundaryBackwardSkipsPunctuationThenWord(t *testing.T) {
	d := newTestDoc("hello, world!")
	n := d.Len()
	// From the very end, skips "!" then consumes "world" (starting at
	// index 7: h-e-l-l-o-,-<space>-w...), landing at its start.
	if got, want := WordBoundaryBackward(d, n), 7; got != want {
		t.Fatalf("wordBoundaryBackward(len) = %d, want %d", got, want)
	}
	// From index 7 (start of "world"), skips ", " then consumes "hello", landing at 0.
	if got, want := WordBoundaryBackward(d, 7), 0; got != want {
		t.Fatalf("wordBoundaryBackward(7) = %d, want %d", got, want)
	}
	// From the very start, there's nothing left before it.
	if got := WordBoundaryBackward(d, 0); got != 0 {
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

func TestIsWordCharIncludesCombiningMarks(t *testing.T) {
	// Thai tone mark and Devanagari vowel sign -- see IsCombiningMark's
	// own doc comment for why these count as part of the word they
	// attach to for Ctrl+Left/Right word-boundary jumps.
	for _, r := range []rune{'่', 'ा'} {
		if !isWordChar(r) {
			t.Fatalf("isWordChar(%q) = false, want true (a combining mark)", r)
		}
	}
}

func TestWordRangeAtSelectsWordUnderOrAfterIdx(t *testing.T) {
	d := newTestDoc("hello, world!")
	for _, tc := range []struct {
		name        string
		idx, lo, hi int
	}{
		{"start of hello", 0, 0, 5},
		{"middle of hello", 2, 0, 5},
		{"end of hello (idx right after 'o')", 5, 0, 5},
		{"start of world", 7, 7, 12},
		{"middle of world", 9, 7, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lo, hi := WordRangeAt(d, tc.idx)
			if lo != tc.lo || hi != tc.hi {
				t.Fatalf("WordRangeAt(%d) = (%d, %d), want (%d, %d)", tc.idx, lo, hi, tc.lo, tc.hi)
			}
		})
	}
}

func TestWordRangeAtOnPunctuationSelectsThePunctuationRun(t *testing.T) {
	d := newTestDoc("hello, world!")
	// idx 5 is ambiguous (right after "hello", right before ","), and
	// is covered by the word case above (prefers the preceding word).
	// idx 6 (the space after the comma) isn't touching any word at
	// all -- both neighboring runes are punctuation/space -- so this
	// should fall back to the ", " run itself: [5, 7).
	lo, hi := WordRangeAt(d, 6)
	if lo != 5 || hi != 7 {
		t.Fatalf("WordRangeAt(6) = (%d, %d), want (5, 7)", lo, hi)
	}
}

func TestSentenceRangeAtSelectsSentenceUpToTerminator(t *testing.T) {
	full := "First one. Second one! Third?"
	d := newTestDoc(full)
	for _, tc := range []struct {
		name    string
		idx     int
		wantSub string
	}{
		{"inside first sentence", 3, "First one."},
		{"inside second sentence", 15, "Second one!"},
		{"inside third sentence", 27, "Third?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lo, hi := SentenceRangeAt(d, tc.idx)
			if got := d.String()[lo:hi]; got != tc.wantSub {
				t.Fatalf("SentenceRangeAt(%d) = %q, want %q", tc.idx, got, tc.wantSub)
			}
		})
	}
}

func TestSentenceRangeAtWithNoTerminatorSelectsWholeLine(t *testing.T) {
	d := newTestDoc("no terminator here")
	lo, hi := SentenceRangeAt(d, 5)
	if lo != 0 || hi != d.Len() {
		t.Fatalf("SentenceRangeAt(5) = (%d, %d), want (0, %d)", lo, hi, d.Len())
	}
}

func TestSentenceRangeAtIncludesTrailingClosingQuote(t *testing.T) {
	d := newTestDoc(`She said "hello." Then left.`)
	lo, hi := SentenceRangeAt(d, 3)
	want := `She said "hello."`
	if got := d.String()[lo:hi]; got != want {
		t.Fatalf("SentenceRangeAt(3) = %q, want %q", got, want)
	}
}
