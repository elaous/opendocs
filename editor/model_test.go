package main

import "testing"

// newTestDoc returns a document with the given text inserted via a
// single primary cursor at the start -- a plain helper, not exercising
// multi-cursor or block-kind conversion itself.
func newTestDoc(text string) *document {
	d := newDocument()
	d.insert(text)
	d.Cursor, d.Anchor = 0, 0
	return d
}

func TestSingleCursorInsertStillWorks(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 5, 5
	d.insert(" world")
	if got := d.String(); got != "hello world" {
		t.Fatalf("got %q, want %q", got, "hello world")
	}
	if d.Cursor != 11 || d.Anchor != 11 {
		t.Fatalf("cursor = (%d, %d), want (11, 11)", d.Cursor, d.Anchor)
	}
}

func TestMultiCursorInsertSameText(t *testing.T) {
	// "a-b-c", cursors after each letter (1, 3, 5): typing "X" at all
	// three should give "aX-bX-cX", each cursor landing right after its
	// own inserted X.
	d := newTestDoc("a-b-c")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []cursor{{Pos: 3, Anchor: 3}, {Pos: 5, Anchor: 5}}

	d.insert("X")

	if got, want := d.String(), "aX-bX-cX"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	wantCursors := []cursor{{2, 2}, {5, 5}, {8, 8}}
	assertCursors(t, d, wantCursors)
}

func TestMultiCursorBackspace(t *testing.T) {
	// "aXbXcX", cursors right after each X: backspacing all three at
	// once should remove each X, leaving "abc".
	d := newTestDoc("aXbXcX")
	d.Cursor, d.Anchor = 2, 2
	d.ExtraCursors = []cursor{{Pos: 4, Anchor: 4}, {Pos: 6, Anchor: 6}}

	d.backspace()

	if got, want := d.String(), "abc"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []cursor{{1, 1}, {2, 2}, {3, 3}})
}

func TestMultiCursorDeleteForward(t *testing.T) {
	// "aXbXcX", cursors right *before* each X: forward-deleting all
	// three should remove each X, same result as the backspace case
	// but approached from the other side.
	d := newTestDoc("aXbXcX")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []cursor{{Pos: 3, Anchor: 3}, {Pos: 5, Anchor: 5}}

	d.delete()

	if got, want := d.String(), "abc"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []cursor{{1, 1}, {2, 2}, {3, 3}})
}

// TestMultiCursorReplaceDifferentLengthSelections is the key
// rebasing-correctness test: two cursors each have their own
// *differently sized* selection (3 chars vs. 2 chars), and both are
// replaced with the same 1-char text in one batch. Processing in
// descending position order means cursor B's edit (entirely after A)
// never has to rebase A's already-known position -- if that
// assumption were wrong, A's final position would be off.
func TestMultiCursorReplaceDifferentLengthSelections(t *testing.T) {
	d := newTestDoc("00abc00de00")
	d.Cursor, d.Anchor = 2, 5
	d.ExtraCursors = []cursor{{Pos: 7, Anchor: 9}}

	d.insert("X")

	if got, want := d.String(), "00X00X00"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []cursor{{3, 3}, {6, 6}})
}

func TestAddCursorAtExistingPositionMerges(t *testing.T) {
	d := newTestDoc("ab")
	d.resetCursorTo(1)
	d.addCursorAt(1) // same position as the existing (only) cursor
	assertCursors(t, d, []cursor{{1, 1}})

	d.insert("X")
	if got, want := d.String(), "aXb"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []cursor{{2, 2}})
}

func TestAddCursorAndCollapse(t *testing.T) {
	d := newTestDoc("hello world")
	d.resetCursorTo(5)
	assertCursors(t, d, []cursor{{5, 5}})

	d.addCursorAt(0)
	d.addCursorAt(11)
	assertCursors(t, d, []cursor{{0, 0}, {5, 5}, {11, 11}})

	// The primary is always the leftmost live cursor (see setCursors),
	// so adding one at 0 -- left of the original 5 -- made *that* the
	// new primary; collapsing keeps it, not "wherever the cursor
	// started out", since no per-cursor identity survives a sort.
	d.collapseCursors()
	assertCursors(t, d, []cursor{{0, 0}})
}

func TestSelectAllDropsExtraCursors(t *testing.T) {
	d := newTestDoc("hello")
	d.addCursorAt(2)
	d.selectAll()
	// Anchor at the start, Pos (the blinking caret) at the end --
	// matching where a real "select all" leaves the caret.
	assertCursors(t, d, []cursor{{5, 0}})
}

func TestMoveCursorsIndependently(t *testing.T) {
	d := newTestDoc("0123456789")
	d.Cursor, d.Anchor = 3, 3
	d.ExtraCursors = []cursor{{Pos: 7, Anchor: 7}}

	d.moveCursors(func(pos int) int { return pos + 1 }, false)
	assertCursors(t, d, []cursor{{4, 4}, {8, 8}})

	// Shift-extend: Anchor should stay put, only Pos moves.
	d.moveCursors(func(pos int) int { return pos + 1 }, true)
	assertCursors(t, d, []cursor{{5, 4}, {9, 8}})
}

func TestMoveCursorsClampsToDocumentBounds(t *testing.T) {
	d := newTestDoc("abc")
	d.Cursor, d.Anchor = 0, 0
	d.ExtraCursors = []cursor{{Pos: 3, Anchor: 3}}

	d.moveCursors(func(pos int) int { return pos - 10 }, false)
	assertCursors(t, d, []cursor{{0, 0}}) // both clamp to 0 and merge

	d.ExtraCursors = []cursor{{Pos: 0, Anchor: 0}}
	d.Cursor, d.Anchor = 3, 3
	d.moveCursors(func(pos int) int { return pos + 10 }, false)
	assertCursors(t, d, []cursor{{3, 3}}) // both clamp to Len()=3 and merge
}

func TestToggleFormatAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2                      // selects "aa"
	d.ExtraCursors = []cursor{{Pos: 6, Anchor: 8}} // selects "cc"

	d.toggleSelectionFormatAllCursors(formatBold)

	for i := 0; i < 2; i++ {
		if !d.fmtAt(i).Bold {
			t.Errorf("index %d: expected Bold after toggling first selection", i)
		}
	}
	for i := 3; i < 5; i++ {
		if d.fmtAt(i).Bold {
			t.Errorf("index %d: unselected middle text should stay unbolded", i)
		}
	}
	for i := 6; i < 8; i++ {
		if !d.fmtAt(i).Bold {
			t.Errorf("index %d: expected Bold after toggling second selection", i)
		}
	}
}

func TestTransformCaseAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2
	d.ExtraCursors = []cursor{{Pos: 6, Anchor: 8}}

	d.transformSelectionCaseAllCursors(caseUpper)

	if got, want := d.String(), "AAXbbXCC"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestToggleUnderlineAndSuperscriptAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2                      // selects "aa"
	d.ExtraCursors = []cursor{{Pos: 6, Anchor: 8}} // selects "cc"

	d.toggleSelectionFormatAllCursors(formatUnderline)
	d.toggleSelectionFormatAllCursors(formatSuperscript)

	for i := 0; i < 2; i++ {
		f := d.fmtAt(i)
		if !f.Underline || !f.Superscript {
			t.Errorf("index %d: expected Underline+Superscript, got %+v", i, f)
		}
	}
	for i := 3; i < 5; i++ {
		f := d.fmtAt(i)
		if f.Underline || f.Superscript {
			t.Errorf("index %d: unselected middle text should stay plain, got %+v", i, f)
		}
	}
	for i := 6; i < 8; i++ {
		f := d.fmtAt(i)
		if !f.Underline || !f.Superscript {
			t.Errorf("index %d: expected Underline+Superscript, got %+v", i, f)
		}
	}

	// Toggling again flips back off, same as Bold/Italic.
	d.toggleSelectionFormatAllCursors(formatUnderline)
	if d.fmtAt(0).Underline {
		t.Error("expected a second toggle to turn Underline back off")
	}
}

func TestTitleCaseCapitalizesEachWord(t *testing.T) {
	d := newTestDoc("the QUICK brown-FOX jumps")
	d.Cursor, d.Anchor = 0, d.Len()

	d.transformSelectionCaseAllCursors(caseTitle)

	if got, want := d.String(), "The Quick Brown-Fox Jumps"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSentenceCaseCapitalizesAfterTerminators(t *testing.T) {
	d := newTestDoc("hello WORLD. another SENTENCE! a third?")
	d.Cursor, d.Anchor = 0, d.Len()

	d.transformSelectionCaseAllCursors(caseSentence)

	if got, want := d.String(), "Hello world. Another sentence! A third?"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestSoftLineBreakStaysWithinOneBlock is the key distinction from a
// plain '\n': a soft break must wrap visually without growing Blocks
// or splitting the logical line, and -- unlike newlineSmart, which
// collapses multi-cursor state first -- must fan out across every
// live cursor, since it never touches Blocks at all.
func TestSoftLineBreakStaysWithinOneBlock(t *testing.T) {
	d := newTestDoc("a-b-c")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []cursor{{Pos: 3, Anchor: 3}}

	d.insert(string(softLineBreak))

	if got, want := len(d.logicalLines()), 1; got != want {
		t.Fatalf("expected a soft break to stay within a single logical line, got %d lines", got)
	}
	if got, want := len(d.Blocks), 1; got != want {
		t.Fatalf("expected a soft break not to grow Blocks, got %d", got)
	}
	if got := d.String(); len([]rune(got)) != 7 {
		t.Fatalf("expected both cursors' soft breaks inserted, got %q (len %d)", got, len([]rune(got)))
	}
	assertCursors(t, d, []cursor{{2, 2}, {5, 5}})
}

func TestToggleListKindConvertsAndTogglesBack(t *testing.T) {
	d := newTestDoc("item one")
	d.Cursor, d.Anchor = 3, 3
	d.ExtraCursors = []cursor{{Pos: 5, Anchor: 5}} // will be collapsed

	d.toggleListKind(BlockBulletItem)

	if d.Blocks[0].Kind != BlockBulletItem {
		t.Fatalf("expected BlockBulletItem, got %v", d.Blocks[0].Kind)
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected toggleListKind to collapse multi-cursor state, got %+v", d.ExtraCursors)
	}

	// Toggling the same kind again reverts to Paragraph.
	d.toggleListKind(BlockBulletItem)
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("expected a second toggle to revert to BlockParagraph, got %v", d.Blocks[0].Kind)
	}
}

func TestEffectiveColumnCountInheritsBackward(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnCount: 3}, {}, {ColumnCount: 1}, {}}
	want := []int{1, 1, 3, 3, 1, 1}
	for i, w := range want {
		if got := effectiveColumnCount(blocks, i); got != w {
			t.Fatalf("effectiveColumnCount(blocks, %d) = %d, want %d", i, got, w)
		}
	}
}

func TestColumnCountsByLineMatchesEffectiveColumnCountForEveryLine(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnCount: 3}, {}, {ColumnCount: 1}, {}}
	got := columnCountsByLine(blocks)
	for i := range blocks {
		if want := effectiveColumnCount(blocks, i); got[i] != want {
			t.Fatalf("columnCountsByLine(blocks)[%d] = %d, want %d (effectiveColumnCount)", i, got[i], want)
		}
	}
}

// TestSetColumnCountNoSelectionIsOpenEnded covers the "mode switch"
// case: setting a column count with just a cursor (no selection)
// writes a marker on that one block and leaves every later block
// alone, relying on effectiveColumnCount's backward inheritance to
// make the new value the default for everything that follows --
// matching "set it once, it stays in effect until changed".
func TestSetColumnCountNoSelectionIsOpenEnded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Cursor, d.Anchor = 5, 5 // inside "two", no selection

	d.SetColumnCount(2)

	if got := d.Blocks[1].ColumnCount; got != 2 {
		t.Fatalf("Blocks[1].ColumnCount = %d, want 2 (the block the cursor was in)", got)
	}
	if got := d.Blocks[2].ColumnCount; got != 0 {
		t.Fatalf("Blocks[2].ColumnCount = %d, want 0 (inherits forward, no marker of its own)", got)
	}
	if got := effectiveColumnCount(d.Blocks, 2); got != 2 {
		t.Fatalf("effectiveColumnCount(Blocks, 2) = %d, want 2 (inherited from block 1's open-ended marker)", got)
	}
	if got := effectiveColumnCount(d.Blocks, 0); got != 1 {
		t.Fatalf("effectiveColumnCount(Blocks, 0) = %d, want 1 (before the marker, untouched)", got)
	}
}

// TestSetColumnCountWithSelectionIsBounded covers "half a page in two
// columns, the rest in one": a selection's column-count change must
// not leak past the selection's own end.
func TestSetColumnCountWithSelectionIsBounded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	lo, hi := 4, 7 // "two", the whole middle block
	d.Anchor, d.Cursor = lo, hi

	d.SetColumnCount(3)

	if got := d.Blocks[1].ColumnCount; got != 3 {
		t.Fatalf("Blocks[1].ColumnCount = %d, want 3 (the selected block)", got)
	}
	if got := d.Blocks[2].ColumnCount; got != 1 {
		t.Fatalf("Blocks[2].ColumnCount = %d, want 1 (closing marker restoring the prior value right after the selection)", got)
	}
	if got := d.Blocks[0].ColumnCount; got != 0 {
		t.Fatalf("Blocks[0].ColumnCount = %d, want 0 (never touched)", got)
	}
}

// TestSetColumnCountWithSelectionSkipsExistingClosingMarker checks
// that a bounded SetColumnCount never overwrites a later block's own
// explicit marker -- that marker already correctly bounds the change,
// so clobbering it would silently extend (or shrink) a later,
// unrelated region the caller never touched.
func TestSetColumnCountWithSelectionSkipsExistingClosingMarker(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Blocks[2].ColumnCount = 4 // "three" already has its own explicit marker
	d.Anchor, d.Cursor = 4, 7   // select "two"

	d.SetColumnCount(2)

	if got := d.Blocks[2].ColumnCount; got != 4 {
		t.Fatalf("Blocks[2].ColumnCount = %d, want 4 (an existing marker must not be overwritten)", got)
	}
}

// TestResetBlockIfEmptyDocClearsColumnCount checks that ColumnCount
// resets the same way Kind does once the whole document is deleted --
// an empty document should be a clean blank slate, not carry forward
// a page-layout mode left over from content that no longer exists.
func TestResetBlockIfEmptyDocClearsColumnCount(t *testing.T) {
	d := newTestDoc("hello")
	d.SetColumnCount(3)
	d.Cursor, d.Anchor = 0, d.Len()
	d.backspace()

	if got := d.Blocks[0].ColumnCount; got != 0 {
		t.Fatalf("Blocks[0].ColumnCount = %d, want 0 after deleting the whole document", got)
	}
}

// TestMultiCursorInsertNewlinesKeepsBlocksInvariant is the block-model
// analog of TestMultiCursorReplaceDifferentLengthSelections: two
// cursors each insert a '\n' (splitting their own line in two)
// simultaneously. len(Blocks) must end up matching
// len(logicalLines()) exactly, and each cursor must land right after
// its own inserted '\n' -- not at a stale offset that ignores the
// other cursor's line-splitting edit.
func TestMultiCursorInsertNewlinesKeepsBlocksInvariant(t *testing.T) {
	d := newTestDoc("AABBCC")                      // single line, Blocks == [Paragraph]
	d.Cursor, d.Anchor = 2, 2                      // between "AA" and "BB"
	d.ExtraCursors = []cursor{{Pos: 4, Anchor: 4}} // between "BB" and "CC"

	d.insert("\n")

	if got, want := d.String(), "AA\nBB\nCC"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), len(d.logicalLines()); got != want {
		t.Fatalf("len(Blocks) = %d, want %d (== len(logicalLines()))", got, want)
	}
	for i, b := range d.Blocks {
		if b.Kind != BlockParagraph {
			t.Errorf("Blocks[%d].Kind = %v, want BlockParagraph", i, b.Kind)
		}
	}
	assertCursors(t, d, []cursor{{3, 3}, {6, 6}})
}

// TestMultiCursorBackspaceMergingLinesKeepsBlocksInvariant is
// TestMultiCursorBackspace's block-aware sibling: two simultaneous
// backspaces, each deleting a '\n' and merging two lines, fully
// collapse a 3-line document back to one -- Blocks must shrink right
// along with logicalLines(), not just the character buffer.
func TestMultiCursorBackspaceMergingLinesKeepsBlocksInvariant(t *testing.T) {
	d := newTestDoc("AA\nBB\nCC")                  // 3 lines, Blocks == [P, P, P]
	d.Cursor, d.Anchor = 3, 3                      // right after the first '\n' (start of "BB")
	d.ExtraCursors = []cursor{{Pos: 6, Anchor: 6}} // right after the second '\n' (start of "CC")

	d.backspace()

	if got, want := d.String(), "AABBCC"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), 1; got != want {
		t.Fatalf("len(Blocks) = %d, want %d", got, want)
	}
	assertCursors(t, d, []cursor{{2, 2}, {4, 4}})
}

// TestMarkdownShortcutCollapsesCursorsOnlyWhenItFires checks
// tryMarkdownShortcut's documented compromise: converting a line's
// Kind is a single-cursor operation, so it collapses ExtraCursors --
// but only when a shortcut actually matches, leaving ordinary
// multi-cursor typing (that never happens to match a trigger)
// unaffected.
func TestMarkdownShortcutCollapsesCursorsOnlyWhenItFires(t *testing.T) {
	d := newDocument()
	d.insert("# hello") // "# hello": prefix "#" before the cursor triggers heading1
	d.Cursor, d.Anchor = 2, 2
	d.ExtraCursors = []cursor{{Pos: 5, Anchor: 5}}

	if fired := d.tryMarkdownShortcut(' '); !fired {
		t.Fatal("expected the \"# \" shortcut to fire")
	}
	if got, want := d.String(), "hello"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if d.Blocks[0].Kind != BlockHeading1 {
		t.Fatalf("Blocks[0].Kind = %v, want BlockHeading1", d.Blocks[0].Kind)
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected ExtraCursors to be dropped once the shortcut fired, got %+v", d.ExtraCursors)
	}

	d2 := newDocument()
	d2.insert("xy ") // no recognized prefix -- should not match
	d2.Cursor, d2.Anchor = 3, 3
	d2.ExtraCursors = []cursor{{Pos: 0, Anchor: 0}}

	if fired := d2.tryMarkdownShortcut(' '); fired {
		t.Fatal("expected no shortcut to fire for an unrecognized prefix")
	}
	if len(d2.ExtraCursors) != 1 {
		t.Fatalf("expected ExtraCursors to survive when no shortcut fires, got %+v", d2.ExtraCursors)
	}
}

// TestNewlineSmartCollapsesCursors checks that Enter's list-continuation
// logic -- a per-line, primary-cursor-specific decision -- collapses
// any active multi-cursor state first (see newlineSmart's doc
// comment), rather than leave other cursors pointing at stale offsets.
func TestNewlineSmartCollapsesCursors(t *testing.T) {
	d := newTestDoc("ab")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []cursor{{Pos: 2, Anchor: 2}}

	d.newlineSmart()

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected newlineSmart to collapse ExtraCursors, got %+v", d.ExtraCursors)
	}
	if got, want := d.String(), "a\nb"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), 2; got != want {
		t.Fatalf("len(Blocks) = %d, want %d", got, want)
	}
}

// assertCursors checks d's live cursors (primary + ExtraCursors,
// sorted ascending -- setCursors' own invariant) exactly match want.
func assertCursors(t *testing.T, d *document, want []cursor) {
	t.Helper()
	got := d.cursors()
	if len(got) != len(want) {
		t.Fatalf("cursor count = %d, want %d (got %+v, want %+v)", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cursor %d = %+v, want %+v (full: got %+v, want %+v)", i, got[i], want[i], got, want)
		}
	}
}
