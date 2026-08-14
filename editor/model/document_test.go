package model

import (
	"strings"
	"testing"
)

// newTestDoc returns a document with the given text inserted via a
// single primary cursor at the start -- a plain helper, not exercising
// multi-cursor or block-kind conversion itself.
func newTestDoc(text string) *Document {
	d := newDocument()
	d.Insert(text)
	d.Cursor, d.Anchor = 0, 0
	return d
}

func TestSingleCursorInsertStillWorks(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 5, 5
	d.Insert(" world")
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
	d.ExtraCursors = []Cursor{{Pos: 3, Anchor: 3}, {Pos: 5, Anchor: 5}}

	d.Insert("X")

	if got, want := d.String(), "aX-bX-cX"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	wantCursors := []Cursor{{2, 2}, {5, 5}, {8, 8}}
	assertCursors(t, d, wantCursors)
}

func TestMultiCursorBackspace(t *testing.T) {
	// "aXbXcX", cursors right after each X: backspacing all three at
	// once should remove each X, leaving "abc".
	d := newTestDoc("aXbXcX")
	d.Cursor, d.Anchor = 2, 2
	d.ExtraCursors = []Cursor{{Pos: 4, Anchor: 4}, {Pos: 6, Anchor: 6}}

	d.Backspace()

	if got, want := d.String(), "abc"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []Cursor{{1, 1}, {2, 2}, {3, 3}})
}

func TestMultiCursorDeleteForward(t *testing.T) {
	// "aXbXcX", cursors right *before* each X: forward-deleting all
	// three should remove each X, same result as the backspace case
	// but approached from the other side.
	d := newTestDoc("aXbXcX")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []Cursor{{Pos: 3, Anchor: 3}, {Pos: 5, Anchor: 5}}

	d.Delete()

	if got, want := d.String(), "abc"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []Cursor{{1, 1}, {2, 2}, {3, 3}})
}

// TestDeleteForwardOnNewlineMergesTheNextLine covers delete()'s other
// no-selection branch: forward-deleting the '\n' right at a line's own
// end merges it with the line after, removing that line's now-stale
// BlockMeta the same way backspace already does from the other side.
func TestDeleteForwardOnNewlineMergesTheNextLine(t *testing.T) {
	d := newTestDoc("first\nsecond")
	d.Blocks[1].Kind = BlockHeading1
	d.Cursor, d.Anchor = 5, 5 // right before the '\n'

	d.Delete()

	if got, want := d.String(), "firstsecond"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), 1; got != want {
		t.Fatalf("len(Blocks) = %d, want %d (the second line's BlockMeta merged away)", got, want)
	}
}

// TestDeleteForwardAtEndOfDocumentIsNoOp covers delete()'s pos>=Len()
// guard: there's nothing after the last character to remove.
func TestDeleteForwardAtEndOfDocumentIsNoOp(t *testing.T) {
	d := newTestDoc("abc")
	d.Cursor, d.Anchor = 3, 3

	d.Delete()

	if got, want := d.String(), "abc"; got != want {
		t.Fatalf("text: got %q, want %q (forward-delete at the end changed nothing)", got, want)
	}
}

// TestDeleteWithSelectionRemovesIt covers delete()'s hi>lo branch --
// with an active selection, delete (like backspace) removes the whole
// selection rather than just the next character.
func TestDeleteWithSelectionRemovesIt(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	d.Delete()

	if got, want := d.String(), " world"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if d.Cursor != 0 || d.Anchor != 0 {
		t.Fatalf("cursor = (%d, %d), want (0, 0) (collapsed to the selection's start)", d.Cursor, d.Anchor)
	}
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
	d.ExtraCursors = []Cursor{{Pos: 7, Anchor: 9}}

	d.Insert("X")

	if got, want := d.String(), "00X00X00"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []Cursor{{3, 3}, {6, 6}})
}

func TestAddCursorAtExistingPositionMerges(t *testing.T) {
	d := newTestDoc("ab")
	d.ResetCursorTo(1)
	d.AddCursorAt(1) // same position as the existing (only) cursor
	assertCursors(t, d, []Cursor{{1, 1}})

	d.Insert("X")
	if got, want := d.String(), "aXb"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	assertCursors(t, d, []Cursor{{2, 2}})
}

func TestAddCursorAndCollapse(t *testing.T) {
	d := newTestDoc("hello world")
	d.ResetCursorTo(5)
	assertCursors(t, d, []Cursor{{5, 5}})

	d.AddCursorAt(0)
	d.AddCursorAt(11)
	assertCursors(t, d, []Cursor{{0, 0}, {5, 5}, {11, 11}})

	// The primary is always the leftmost live cursor (see setCursors),
	// so adding one at 0 -- left of the original 5 -- made *that* the
	// new primary; collapsing keeps it, not "wherever the cursor
	// started out", since no per-cursor identity survives a sort.
	d.CollapseCursors()
	assertCursors(t, d, []Cursor{{0, 0}})
}

func TestSelectAllDropsExtraCursors(t *testing.T) {
	d := newTestDoc("hello")
	d.AddCursorAt(2)
	d.SelectAll()
	// Anchor at the start, Pos (the blinking caret) at the end --
	// matching where a real "select all" leaves the caret.
	assertCursors(t, d, []Cursor{{5, 0}})
}

func TestMoveCursorsIndependently(t *testing.T) {
	d := newTestDoc("0123456789")
	d.Cursor, d.Anchor = 3, 3
	d.ExtraCursors = []Cursor{{Pos: 7, Anchor: 7}}

	d.MoveCursors(func(pos int) int { return pos + 1 }, false)
	assertCursors(t, d, []Cursor{{4, 4}, {8, 8}})

	// Shift-extend: Anchor should stay put, only Pos moves.
	d.MoveCursors(func(pos int) int { return pos + 1 }, true)
	assertCursors(t, d, []Cursor{{5, 4}, {9, 8}})
}

func TestMoveCursorsClampsToDocumentBounds(t *testing.T) {
	d := newTestDoc("abc")
	d.Cursor, d.Anchor = 0, 0
	d.ExtraCursors = []Cursor{{Pos: 3, Anchor: 3}}

	d.MoveCursors(func(pos int) int { return pos - 10 }, false)
	assertCursors(t, d, []Cursor{{0, 0}}) // both clamp to 0 and merge

	d.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}
	d.Cursor, d.Anchor = 3, 3
	d.MoveCursors(func(pos int) int { return pos + 10 }, false)
	assertCursors(t, d, []Cursor{{3, 3}}) // both clamp to Len()=3 and merge
}

func TestToggleFormatAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2                      // selects "aa"
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 8}} // selects "cc"

	d.ToggleSelectionFormatAllCursors(FormatBold)

	for i := 0; i < 2; i++ {
		if !d.FmtAt(i).Bold {
			t.Errorf("index %d: expected Bold after toggling first selection", i)
		}
	}
	for i := 3; i < 5; i++ {
		if d.FmtAt(i).Bold {
			t.Errorf("index %d: unselected middle text should stay unbolded", i)
		}
	}
	for i := 6; i < 8; i++ {
		if !d.FmtAt(i).Bold {
			t.Errorf("index %d: expected Bold after toggling second selection", i)
		}
	}
}

func TestTransformCaseAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 8}}

	d.TransformSelectionCaseAllCursors(CaseUpper)

	if got, want := d.String(), "AAXbbXCC"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestToggleUnderlineAndSuperscriptAllCursors(t *testing.T) {
	d := newTestDoc("aaXbbXcc")
	d.Cursor, d.Anchor = 0, 2                      // selects "aa"
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 8}} // selects "cc"

	d.ToggleSelectionFormatAllCursors(FormatUnderline)
	d.ToggleSelectionFormatAllCursors(FormatSuperscript)

	for i := 0; i < 2; i++ {
		f := d.FmtAt(i)
		if !f.Underline || !f.Superscript {
			t.Errorf("index %d: expected Underline+Superscript, got %+v", i, f)
		}
	}
	for i := 3; i < 5; i++ {
		f := d.FmtAt(i)
		if f.Underline || f.Superscript {
			t.Errorf("index %d: unselected middle text should stay plain, got %+v", i, f)
		}
	}
	for i := 6; i < 8; i++ {
		f := d.FmtAt(i)
		if !f.Underline || !f.Superscript {
			t.Errorf("index %d: expected Underline+Superscript, got %+v", i, f)
		}
	}

	// Toggling again flips back off, same as Bold/Italic.
	d.ToggleSelectionFormatAllCursors(FormatUnderline)
	if d.FmtAt(0).Underline {
		t.Error("expected a second toggle to turn Underline back off")
	}
}

func TestSuperscriptAndSubscriptAreMutuallyExclusive(t *testing.T) {
	d := newTestDoc("aabbcc")
	d.Cursor, d.Anchor = 0, 2 // selects "aa"

	d.ToggleSelectionFormatAllCursors(FormatSuperscript)
	if f := d.FmtAt(0); !f.Superscript || f.Subscript {
		t.Fatalf("expected Superscript on, Subscript off, got %+v", f)
	}

	// Turning Subscript on should clear the pre-existing Superscript --
	// a glyph can't be simultaneously raised and lowered.
	d.ToggleSelectionFormatAllCursors(FormatSubscript)
	if f := d.FmtAt(0); f.Superscript || !f.Subscript {
		t.Fatalf("expected Subscript on, Superscript cleared, got %+v", f)
	}

	// And the reverse: turning Superscript back on clears Subscript.
	d.ToggleSelectionFormatAllCursors(FormatSuperscript)
	if f := d.FmtAt(0); !f.Superscript || f.Subscript {
		t.Fatalf("expected Superscript on, Subscript cleared, got %+v", f)
	}

	// Toggling Superscript back off leaves both clear, same as any
	// other format.
	d.ToggleSelectionFormatAllCursors(FormatSuperscript)
	if f := d.FmtAt(0); f.Superscript || f.Subscript {
		t.Fatalf("expected both off, got %+v", f)
	}
}

func TestTitleCaseCapitalizesEachWord(t *testing.T) {
	d := newTestDoc("the QUICK brown-FOX jumps")
	d.Cursor, d.Anchor = 0, d.Len()

	d.TransformSelectionCaseAllCursors(CaseTitle)

	if got, want := d.String(), "The Quick Brown-Fox Jumps"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSentenceCaseCapitalizesAfterTerminators(t *testing.T) {
	d := newTestDoc("hello WORLD. another SENTENCE! a third?")
	d.Cursor, d.Anchor = 0, d.Len()

	d.TransformSelectionCaseAllCursors(CaseSentence)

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
	d.ExtraCursors = []Cursor{{Pos: 3, Anchor: 3}}

	d.Insert(string(SoftLineBreak))

	if got, want := len(d.LogicalLines()), 1; got != want {
		t.Fatalf("expected a soft break to stay within a single logical line, got %d lines", got)
	}
	if got, want := len(d.Blocks), 1; got != want {
		t.Fatalf("expected a soft break not to grow Blocks, got %d", got)
	}
	if got := d.String(); len([]rune(got)) != 7 {
		t.Fatalf("expected both cursors' soft breaks inserted, got %q (len %d)", got, len([]rune(got)))
	}
	assertCursors(t, d, []Cursor{{2, 2}, {5, 5}})
}

func TestToggleListKindConvertsAndTogglesBack(t *testing.T) {
	d := newTestDoc("item one")
	d.Cursor, d.Anchor = 3, 3
	d.ExtraCursors = []Cursor{{Pos: 5, Anchor: 5}} // will be collapsed

	d.ToggleListKind(BlockBulletItem)

	if d.Blocks[0].Kind != BlockBulletItem {
		t.Fatalf("expected BlockBulletItem, got %v", d.Blocks[0].Kind)
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected toggleListKind to collapse multi-cursor state, got %+v", d.ExtraCursors)
	}

	// Toggling the same kind again reverts to Paragraph.
	d.ToggleListKind(BlockBulletItem)
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("expected a second toggle to revert to BlockParagraph, got %v", d.Blocks[0].Kind)
	}
}

func TestEffectiveColumnCountInheritsBackward(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnCount: 3}, {}, {ColumnCount: 1}, {}}
	want := []int{1, 1, 3, 3, 1, 1}
	for i, w := range want {
		if got := EffectiveColumnCount(blocks, i); got != w {
			t.Fatalf("effectiveColumnCount(blocks, %d) = %d, want %d", i, got, w)
		}
	}
}

func TestColumnCountsByLineMatchesEffectiveColumnCountForEveryLine(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnCount: 3}, {}, {ColumnCount: 1}, {}}
	got := ColumnCountsByLine(blocks)
	for i := range blocks {
		if want := EffectiveColumnCount(blocks, i); got[i] != want {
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
	if got := EffectiveColumnCount(d.Blocks, 2); got != 2 {
		t.Fatalf("effectiveColumnCount(Blocks, 2) = %d, want 2 (inherited from block 1's open-ended marker)", got)
	}
	if got := EffectiveColumnCount(d.Blocks, 0); got != 1 {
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
	d.Backspace()

	if got := d.Blocks[0].ColumnCount; got != 0 {
		t.Fatalf("Blocks[0].ColumnCount = %d, want 0 after deleting the whole document", got)
	}
}

// TestResetBlockIfEmptyDocClearsColumnGap mirrors
// TestResetBlockIfEmptyDocClearsColumnCount.
func TestResetBlockIfEmptyDocClearsColumnGap(t *testing.T) {
	d := newTestDoc("hello")
	d.SetColumnGap(48)
	d.Cursor, d.Anchor = 0, d.Len()
	d.Backspace()

	if got := d.Blocks[0].ColumnGap; got != 0 {
		t.Fatalf("Blocks[0].ColumnGap = %v, want 0 after deleting the whole document", got)
	}
}

// TestResetBlockIfEmptyDocClearsStyleName mirrors
// TestResetBlockIfEmptyDocClearsColumnCount: a named paragraph style
// (applied via the Style Editor) must not survive deleting the whole
// document either, the same "clean blank slate" reasoning the other
// fields here already get -- left alone, StyleForBlock would keep
// applying it to whatever gets typed next regardless of Kind having
// already reset to Paragraph. Found investigating task #216/OPE-63.
func TestResetBlockIfEmptyDocClearsStyleName(t *testing.T) {
	d := newTestDoc("hello")
	d.Blocks[0].StyleName = "Heading 1"
	d.Cursor, d.Anchor = 0, d.Len()
	d.Backspace()

	if got := d.Blocks[0].StyleName; got != "" {
		t.Fatalf("Blocks[0].StyleName = %q, want \"\" after deleting the whole document", got)
	}
}

// TestEffectiveColumnGapInheritsBackward mirrors
// TestEffectiveColumnCountInheritsBackward exactly, resolving
// ColumnGap (task #136) instead of ColumnCount.
func TestEffectiveColumnGapInheritsBackward(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnGap: 48}, {}, {ColumnGap: 12}, {}}
	want := []float64{DefaultColumnGap, DefaultColumnGap, 48, 48, 12, 12}
	for i, w := range want {
		if got := EffectiveColumnGap(blocks, i); got != w {
			t.Fatalf("EffectiveColumnGap(blocks, %d) = %v, want %v", i, got, w)
		}
	}
}

// TestColumnGapsByLineMatchesEffectiveColumnGapForEveryLine mirrors
// TestColumnCountsByLineMatchesEffectiveColumnCountForEveryLine.
func TestColumnGapsByLineMatchesEffectiveColumnGapForEveryLine(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnGap: 48}, {}, {ColumnGap: 12}, {}}
	got := ColumnGapsByLine(blocks)
	for i := range blocks {
		if want := EffectiveColumnGap(blocks, i); got[i] != want {
			t.Fatalf("ColumnGapsByLine(blocks)[%d] = %v, want %v (EffectiveColumnGap)", i, got[i], want)
		}
	}
}

// TestSetColumnGapNoSelectionIsOpenEnded mirrors
// TestSetColumnCountNoSelectionIsOpenEnded: a bare cursor writes an
// open-ended marker that every later block inherits.
func TestSetColumnGapNoSelectionIsOpenEnded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Cursor, d.Anchor = 5, 5 // inside "two", no selection

	d.SetColumnGap(48)

	if got := d.Blocks[1].ColumnGap; got != 48 {
		t.Fatalf("Blocks[1].ColumnGap = %v, want 48 (the block the cursor was in)", got)
	}
	if got := d.Blocks[2].ColumnGap; got != 0 {
		t.Fatalf("Blocks[2].ColumnGap = %v, want 0 (inherits forward, no marker of its own)", got)
	}
	if got := EffectiveColumnGap(d.Blocks, 2); got != 48 {
		t.Fatalf("EffectiveColumnGap(Blocks, 2) = %v, want 48 (inherited from block 1's open-ended marker)", got)
	}
	if got := EffectiveColumnGap(d.Blocks, 0); got != DefaultColumnGap {
		t.Fatalf("EffectiveColumnGap(Blocks, 0) = %v, want %v (before the marker, untouched)", got, DefaultColumnGap)
	}
}

// TestSetColumnGapWithSelectionIsBounded mirrors
// TestSetColumnCountWithSelectionIsBounded.
func TestSetColumnGapWithSelectionIsBounded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	lo, hi := 4, 7 // "two", the whole middle block
	d.Anchor, d.Cursor = lo, hi

	d.SetColumnGap(36)

	if got := d.Blocks[1].ColumnGap; got != 36 {
		t.Fatalf("Blocks[1].ColumnGap = %v, want 36 (the selected block)", got)
	}
	if got := d.Blocks[2].ColumnGap; got != DefaultColumnGap {
		t.Fatalf("Blocks[2].ColumnGap = %v, want %v (closing marker restoring the prior value right after the selection)", got, DefaultColumnGap)
	}
	if got := d.Blocks[0].ColumnGap; got != 0 {
		t.Fatalf("Blocks[0].ColumnGap = %v, want 0 (never touched)", got)
	}
}

// TestSetColumnGapClampsToMinAndMax checks SetColumnGap's own
// [minColumnGap, maxColumnGap] clamp, the same "clamp rather than
// reject" posture SetColumnCount's [1, 4] clamp already takes.
func TestSetColumnGapClampsToMinAndMax(t *testing.T) {
	d := newTestDoc("hello")

	d.SetColumnGap(-10)
	if got := d.Blocks[0].ColumnGap; got != minColumnGap {
		t.Fatalf("SetColumnGap(-10) = %v, want %v (clamped to the minimum)", got, minColumnGap)
	}

	d.SetColumnGap(9999)
	if got := d.Blocks[0].ColumnGap; got != maxColumnGap {
		t.Fatalf("SetColumnGap(9999) = %v, want %v (clamped to the maximum)", got, maxColumnGap)
	}
}

func floatSlicesEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestEffectiveColumnWidthsInheritsBackward mirrors
// TestEffectiveColumnGapInheritsBackward, resolving ColumnWidths
// (task #136's asymmetric-column sub-feature) instead of ColumnGap --
// nil is the "never set, even split" fallback in place of a numeric
// default.
func TestEffectiveColumnWidthsInheritsBackward(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnWidths: []float64{2, 1}}, {}, {ColumnWidths: []float64{1, 2}}, {}}
	want := [][]float64{nil, nil, {2, 1}, {2, 1}, {1, 2}, {1, 2}}
	for i, w := range want {
		if got := EffectiveColumnWidths(blocks, i); !floatSlicesEqual(got, w) {
			t.Fatalf("EffectiveColumnWidths(blocks, %d) = %v, want %v", i, got, w)
		}
	}
}

// TestColumnWidthsByLineMatchesEffectiveColumnWidthsForEveryLine
// mirrors TestColumnGapsByLineMatchesEffectiveColumnGapForEveryLine.
func TestColumnWidthsByLineMatchesEffectiveColumnWidthsForEveryLine(t *testing.T) {
	blocks := []BlockMeta{{}, {}, {ColumnWidths: []float64{2, 1}}, {}, {ColumnWidths: []float64{1, 2}}, {}}
	got := ColumnWidthsByLine(blocks)
	for i := range blocks {
		if want := EffectiveColumnWidths(blocks, i); !floatSlicesEqual(got[i], want) {
			t.Fatalf("ColumnWidthsByLine(blocks)[%d] = %v, want %v (EffectiveColumnWidths)", i, got[i], want)
		}
	}
}

// TestSetColumnWidthsNoSelectionIsOpenEnded mirrors
// TestSetColumnGapNoSelectionIsOpenEnded: a bare cursor writes an
// open-ended ColumnCount+ColumnWidths marker together, inherited
// forward by every later block.
func TestSetColumnWidthsNoSelectionIsOpenEnded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Cursor, d.Anchor = 5, 5 // inside "two", no selection

	d.SetColumnWidths([]float64{2, 1})

	if got := d.Blocks[1].ColumnCount; got != 2 {
		t.Fatalf("Blocks[1].ColumnCount = %d, want 2 (len(weights))", got)
	}
	if got := d.Blocks[1].ColumnWidths; !floatSlicesEqual(got, []float64{2, 1}) {
		t.Fatalf("Blocks[1].ColumnWidths = %v, want [2 1]", got)
	}
	if got := d.Blocks[2].ColumnCount; got != 0 {
		t.Fatalf("Blocks[2].ColumnCount = %d, want 0 (inherits forward, no marker of its own)", got)
	}
	if got := EffectiveColumnCount(d.Blocks, 2); got != 2 {
		t.Fatalf("EffectiveColumnCount(Blocks, 2) = %d, want 2 (inherited)", got)
	}
	if got := EffectiveColumnWidths(d.Blocks, 2); !floatSlicesEqual(got, []float64{2, 1}) {
		t.Fatalf("EffectiveColumnWidths(Blocks, 2) = %v, want [2 1] (inherited)", got)
	}
	if got := EffectiveColumnWidths(d.Blocks, 0); got != nil {
		t.Fatalf("EffectiveColumnWidths(Blocks, 0) = %v, want nil (before the marker, untouched)", got)
	}
}

// TestSetColumnWidthsWithSelectionIsBounded mirrors
// TestSetColumnGapWithSelectionIsBounded.
func TestSetColumnWidthsWithSelectionIsBounded(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	lo, hi := 4, 7 // "two", the whole middle block
	d.Anchor, d.Cursor = lo, hi

	d.SetColumnWidths([]float64{1, 2})

	if got := d.Blocks[1].ColumnWidths; !floatSlicesEqual(got, []float64{1, 2}) {
		t.Fatalf("Blocks[1].ColumnWidths = %v, want [1 2] (the selected block)", got)
	}
	if got := d.Blocks[2].ColumnCount; got != 1 {
		t.Fatalf("Blocks[2].ColumnCount = %d, want 1 (closing marker restoring the prior value -- the default, since none was ever set)", got)
	}
	if got := d.Blocks[2].ColumnWidths; got != nil {
		t.Fatalf("Blocks[2].ColumnWidths = %v, want nil (closing marker restoring the prior value right after the selection)", got)
	}
	if got := d.Blocks[0].ColumnWidths; got != nil {
		t.Fatalf("Blocks[0].ColumnWidths = %v, want nil (never touched)", got)
	}
}

// TestSetColumnCountClearsColumnWidths checks that picking a plain
// N-column layout (SetColumnCount) clears any "2+1"/"1+2" override
// the same block previously carried, rather than leaving a stale
// weight list behind it (see BlockMeta.ColumnWidths' own doc comment).
func TestSetColumnCountClearsColumnWidths(t *testing.T) {
	d := newTestDoc("hello")
	d.SetColumnWidths([]float64{2, 1})
	if got := d.Blocks[0].ColumnWidths; !floatSlicesEqual(got, []float64{2, 1}) {
		t.Fatalf("setup: Blocks[0].ColumnWidths = %v, want [2 1]", got)
	}

	d.SetColumnCount(3)

	if got := d.Blocks[0].ColumnWidths; got != nil {
		t.Fatalf("Blocks[0].ColumnWidths = %v, want nil after SetColumnCount", got)
	}
}

// TestResetBlockIfEmptyDocClearsColumnWidths mirrors
// TestResetBlockIfEmptyDocClearsColumnGap.
func TestResetBlockIfEmptyDocClearsColumnWidths(t *testing.T) {
	d := newTestDoc("hello")
	d.SetColumnWidths([]float64{2, 1})
	d.Cursor, d.Anchor = 0, d.Len()
	d.Backspace()

	if got := d.Blocks[0].ColumnWidths; got != nil {
		t.Fatalf("Blocks[0].ColumnWidths = %v, want nil after deleting the whole document", got)
	}
}

// TestColumnWidthAtHonorsWeightsAndFallsBackWhenMismatched checks
// model/layout.go's ColumnWidthAt/ColumnLeftAt: an asymmetric [2, 1]
// weight list gives column 0 twice column 1's own width, both
// narrower than an even 2-way split, and a mismatched-length weights
// list falls back to the plain even split rather than panicking or
// producing nonsense geometry.
func TestColumnWidthAtHonorsWeightsAndFallsBackWhenMismatched(t *testing.T) {
	d := newDocument()
	gap := DefaultColumnGap
	even := d.ColumnContentWidth(2, gap)

	w0 := d.ColumnWidthAt(2, 0, gap, []float64{2, 1})
	w1 := d.ColumnWidthAt(2, 1, gap, []float64{2, 1})
	if w0 <= even || w1 >= even {
		t.Fatalf("ColumnWidthAt(2, 0/1, gap, [2,1]) = %v/%v, want column 0 wider and column 1 narrower than the even split %v", w0, w1, even)
	}
	if got, want := w0, 2*w1; got != want {
		t.Fatalf("ColumnWidthAt(2, 0, ..., [2,1]) = %v, want exactly twice column 1's width (%v)", got, want)
	}

	pw, _ := d.PageDimensions()
	total := pw - d.EffectiveMarginLeft() - d.EffectiveMarginRight() - gap
	if got, want := w0+w1, total; got != want {
		t.Fatalf("w0+w1 = %v, want %v (the two columns still fill the whole content width minus one gap)", got, want)
	}

	col1Left := d.ColumnLeftAt(2, 1, gap, []float64{2, 1})
	if got, want := col1Left, d.EffectiveMarginLeft()+w0+gap; got != want {
		t.Fatalf("ColumnLeftAt(2, 1, ..., [2,1]) = %v, want marginLeft+w0+gap = %v", got, want)
	}

	// A mismatched-length weights list (2 columns in effect, a 3-entry
	// weights list left over from a since-changed layout) falls back
	// to the plain even split rather than indexing out of range.
	if got := d.ColumnWidthAt(2, 0, gap, []float64{1, 1, 1}); got != even {
		t.Fatalf("ColumnWidthAt with a mismatched weights length = %v, want the even split %v", got, even)
	}
	if got := d.ColumnLeftAt(2, 1, gap, []float64{1, 1, 1}); got != d.ColumnLeft(2, 1, gap) {
		t.Fatalf("ColumnLeftAt with a mismatched weights length = %v, want ColumnLeft's own even-split value %v", got, d.ColumnLeft(2, 1, gap))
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
	d.ExtraCursors = []Cursor{{Pos: 4, Anchor: 4}} // between "BB" and "CC"

	d.Insert("\n")

	if got, want := d.String(), "AA\nBB\nCC"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), len(d.LogicalLines()); got != want {
		t.Fatalf("len(Blocks) = %d, want %d (== len(logicalLines()))", got, want)
	}
	for i, b := range d.Blocks {
		if b.Kind != BlockParagraph {
			t.Errorf("Blocks[%d].Kind = %v, want BlockParagraph", i, b.Kind)
		}
	}
	assertCursors(t, d, []Cursor{{3, 3}, {6, 6}})
}

// TestMultiCursorBackspaceMergingLinesKeepsBlocksInvariant is
// TestMultiCursorBackspace's block-aware sibling: two simultaneous
// backspaces, each deleting a '\n' and merging two lines, fully
// collapse a 3-line document back to one -- Blocks must shrink right
// along with logicalLines(), not just the character buffer.
func TestMultiCursorBackspaceMergingLinesKeepsBlocksInvariant(t *testing.T) {
	d := newTestDoc("AA\nBB\nCC")                  // 3 lines, Blocks == [P, P, P]
	d.Cursor, d.Anchor = 3, 3                      // right after the first '\n' (start of "BB")
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 6}} // right after the second '\n' (start of "CC")

	d.Backspace()

	if got, want := d.String(), "AABBCC"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := len(d.Blocks), 1; got != want {
		t.Fatalf("len(Blocks) = %d, want %d", got, want)
	}
	assertCursors(t, d, []Cursor{{2, 2}, {4, 4}})
}

// TestMarkdownShortcutCollapsesCursorsOnlyWhenItFires checks
// tryMarkdownShortcut's documented compromise: converting a line's
// Kind is a single-cursor operation, so it collapses ExtraCursors --
// but only when a shortcut actually matches, leaving ordinary
// multi-cursor typing (that never happens to match a trigger)
// unaffected.
func TestMarkdownShortcutCollapsesCursorsOnlyWhenItFires(t *testing.T) {
	d := newDocument()
	d.Insert("# hello") // "# hello": prefix "#" before the cursor triggers heading1
	d.Cursor, d.Anchor = 2, 2
	d.ExtraCursors = []Cursor{{Pos: 5, Anchor: 5}}

	if fired := d.TryMarkdownShortcut(' '); !fired {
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
	d2.Insert("xy ") // no recognized prefix -- should not match
	d2.Cursor, d2.Anchor = 3, 3
	d2.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}

	if fired := d2.TryMarkdownShortcut(' '); fired {
		t.Fatal("expected no shortcut to fire for an unrecognized prefix")
	}
	if len(d2.ExtraCursors) != 1 {
		t.Fatalf("expected ExtraCursors to survive when no shortcut fires, got %+v", d2.ExtraCursors)
	}
}

func TestMarkdownShortcutBacktickConvertsToCodeBlock(t *testing.T) {
	d := newDocument()
	d.Insert("```") // the triggering rune must already be inserted (see tryMarkdownShortcut's doc comment)
	d.Cursor, d.Anchor = 3, 3

	if fired := d.TryMarkdownShortcut('`'); !fired {
		t.Fatal("expected \"```\" to fire the code-block shortcut")
	}
	if got, want := d.String(), ""; got != want {
		t.Fatalf("text: got %q, want %q (the ``` trigger consumes itself)", got, want)
	}
	if d.Blocks[0].Kind != BlockCode {
		t.Fatalf("Blocks[0].Kind = %v, want BlockCode", d.Blocks[0].Kind)
	}
}

// TestMarkdownShortcutClearsAStaleExplicitStyleName covers a real bug
// found while adding Style-driven Outline()/TOC detection: a line that
// already carries an explicit StyleName (e.g. "Normal", written
// literally by an earlier SetBlockStyle call rather than left "") kept
// that StyleName even after a later Markdown shortcut converted its own
// Kind -- so a freshly-typed "# " heading could still resolve to
// whatever style was already sitting on that line, StyleForBlock's own
// "explicit StyleName always wins over Kind's default" rule (styles.go)
// silently overriding the shortcut's own visual/structural intent. Both
// the space-triggered and backtick-triggered paths must clear it.
func TestMarkdownShortcutClearsAStaleExplicitStyleName(t *testing.T) {
	d := newDocument()
	d.Insert("# hello")
	d.Cursor, d.Anchor = 2, 2
	d.Blocks[0].StyleName = "Normal" // simulates an earlier explicit style pick

	if fired := d.TryMarkdownShortcut(' '); !fired {
		t.Fatal("expected the \"# \" shortcut to fire")
	}
	if d.Blocks[0].Kind != BlockHeading1 {
		t.Fatalf("Blocks[0].Kind = %v, want BlockHeading1", d.Blocks[0].Kind)
	}
	if d.Blocks[0].StyleName != "" {
		t.Fatalf("Blocks[0].StyleName = %q, want \"\" (cleared, so StyleForBlock falls through to Heading 1)", d.Blocks[0].StyleName)
	}
	if got := d.StyleForBlock(0).OutlineLevel; got != 1 {
		t.Fatalf("StyleForBlock(0).OutlineLevel = %d, want 1 (Heading 1's own default)", got)
	}

	d2 := newDocument()
	d2.Insert("```")
	d2.Cursor, d2.Anchor = 3, 3
	d2.Blocks[0].StyleName = "Normal"

	if fired := d2.TryMarkdownShortcut('`'); !fired {
		t.Fatal("expected \"```\" to fire the code-block shortcut")
	}
	if d2.Blocks[0].StyleName != "" {
		t.Fatalf("Blocks[0].StyleName = %q, want \"\" after the backtick shortcut too", d2.Blocks[0].StyleName)
	}
}

func TestMarkdownShortcutBacktickDoesNotFireForJustOneBacktick(t *testing.T) {
	d := newDocument()
	d.Insert("`")
	d.Cursor, d.Anchor = 1, 1

	if fired := d.TryMarkdownShortcut('`'); fired {
		t.Fatal("expected a single backtick to not fire the code-block shortcut yet")
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("Blocks[0].Kind = %v, want BlockParagraph (unchanged)", d.Blocks[0].Kind)
	}
}

func TestTryScriptShortcutSuperscriptClosingCaret(t *testing.T) {
	d := newDocument()
	d.Insert("x^2^") // the second '^' is the just-typed trigger
	d.Cursor, d.Anchor = 4, 4

	if fired := d.TryScriptShortcut('^'); !fired {
		t.Fatal("expected \"x^2^\" to fire the Superscript shortcut")
	}
	if got, want := d.String(), "x2"; got != want {
		t.Fatalf("text: got %q, want %q (both carets consumed)", got, want)
	}
	if got := d.FmtAt(0).Superscript; got {
		t.Fatal("expected \"x\" to stay plain")
	}
	if got := d.FmtAt(1).Superscript; !got {
		t.Fatal("expected \"2\" to be Superscript")
	}
	if d.Cursor != 2 || d.Anchor != 2 {
		t.Fatalf("cursor = %d/%d, want 2/2 (right after the converted span)", d.Cursor, d.Anchor)
	}
}

func TestTryScriptShortcutSubscriptClosingUnderscore(t *testing.T) {
	d := newDocument()
	d.Insert("CO_2_")
	d.Cursor, d.Anchor = 5, 5

	if fired := d.TryScriptShortcut('_'); !fired {
		t.Fatal("expected \"CO_2_\" to fire the Subscript shortcut")
	}
	if got, want := d.String(), "CO2"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got := d.FmtAt(2).Subscript; !got {
		t.Fatal("expected \"2\" to be Subscript")
	}
	if got := d.FmtAt(0).Subscript || d.FmtAt(1).Subscript; got {
		t.Fatal("expected \"C\"/\"O\" to stay plain")
	}
}

func TestTryScriptShortcutHandlesAMultiCharacterSpan(t *testing.T) {
	d := newDocument()
	d.Insert("10^23^") // Avogadro's number -- the whole "23" must convert, not just the character right before the caret
	d.Cursor, d.Anchor = 6, 6

	if fired := d.TryScriptShortcut('^'); !fired {
		t.Fatal("expected \"10^23^\" to fire")
	}
	if got, want := d.String(), "1023"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if !d.FmtAt(2).Superscript || !d.FmtAt(3).Superscript {
		t.Fatal("expected both \"2\" and \"3\" to be Superscript")
	}
}

func TestTryScriptShortcutDoesNotFireWithoutAnOpeningDelimiter(t *testing.T) {
	d := newDocument()
	d.Insert("just a caret ^ here")
	d.Cursor, d.Anchor = 14, 14 // right after the lone '^'

	if fired := d.TryScriptShortcut('^'); fired {
		t.Fatal("expected no shortcut to fire with only one '^' typed")
	}
	if got, want := d.String(), "just a caret ^ here"; got != want {
		t.Fatalf("text should be untouched, got %q, want %q", got, want)
	}
}

func TestTryScriptShortcutDoesNotFireForAnEmptySpan(t *testing.T) {
	d := newDocument()
	d.Insert("x^^") // nothing between the two carets

	if fired := d.TryScriptShortcut('^'); fired {
		t.Fatal("expected an empty \"^^\" span to not fire")
	}
	if got, want := d.String(), "x^^"; got != want {
		t.Fatalf("text should be untouched, got %q, want %q", got, want)
	}
}

func TestTryScriptShortcutCollapsesCursorsOnlyWhenItFires(t *testing.T) {
	d := newDocument()
	d.Insert("x^2^")
	d.Cursor, d.Anchor = 4, 4
	d.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}

	if fired := d.TryScriptShortcut('^'); !fired {
		t.Fatal("expected the shortcut to fire")
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected ExtraCursors to be dropped once the shortcut fired, got %+v", d.ExtraCursors)
	}

	d2 := newDocument()
	d2.Insert("x^") // no closing delimiter yet -- should not match
	d2.Cursor, d2.Anchor = 2, 2
	d2.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}

	if fired := d2.TryScriptShortcut('^'); fired {
		t.Fatal("expected no shortcut to fire with a single '^'")
	}
	if len(d2.ExtraCursors) != 1 {
		t.Fatalf("expected ExtraCursors to survive when no shortcut fires, got %+v", d2.ExtraCursors)
	}
}

func TestTryScriptShortcutWorksInsideATableCell(t *testing.T) {
	// Unlike TryMarkdownShortcut, this only ever touches CharFormat,
	// never a block's own Kind, so a table cell needs no guard at all.
	d := newDocument()
	d.InsertTable(1, 1) // leaves the cursor at the new cell's own start
	d.Insert("x^2^")

	if fired := d.TryScriptShortcut('^'); !fired {
		t.Fatal("expected the Superscript shortcut to fire inside a table cell")
	}
}

// TestNewlineSmartCollapsesCursors checks that Enter's list-continuation
// logic -- a per-line, primary-cursor-specific decision -- collapses
// any active multi-cursor state first (see newlineSmart's doc
// comment), rather than leave other cursors pointing at stale offsets.
func TestNewlineSmartCollapsesCursors(t *testing.T) {
	d := newTestDoc("ab")
	d.Cursor, d.Anchor = 1, 1
	d.ExtraCursors = []Cursor{{Pos: 2, Anchor: 2}}

	d.NewlineSmart()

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

func TestBlockKindStringAndParseBlockKindRoundTrip(t *testing.T) {
	kinds := []BlockKind{
		BlockParagraph, BlockHeading1, BlockHeading2, BlockHeading3,
		BlockBulletItem, BlockNumberedItem, BlockQuote, BlockCode,
	}
	for _, k := range kinds {
		s := k.String()
		if got := parseBlockKind(s); got != k {
			t.Fatalf("parseBlockKind(%q) = %v, want %v (round-tripping %v.String())", s, got, k, k)
		}
	}
}

func TestParseBlockKindFallsBackToParagraphForUnknownStrings(t *testing.T) {
	for _, s := range []string{"", "bogus", "Heading1"} {
		if got := parseBlockKind(s); got != BlockParagraph {
			t.Fatalf("parseBlockKind(%q) = %v, want BlockParagraph (unrecognized strings must degrade gracefully)", s, got)
		}
	}
}

func TestNumberedItemIndexCountsConsecutiveRunAndResets(t *testing.T) {
	blocks := []BlockMeta{
		{Kind: BlockNumberedItem},
		{Kind: BlockNumberedItem},
		{Kind: BlockNumberedItem},
		{Kind: BlockParagraph}, // interrupts the run
		{Kind: BlockNumberedItem},
	}
	want := []int{1, 2, 3, 0 /* unused: not a numbered item */, 1}
	for i, w := range want {
		if blocks[i].Kind != BlockNumberedItem {
			continue
		}
		if got := NumberedItemIndex(blocks, i); got != w {
			t.Fatalf("numberedItemIndex(blocks, %d) = %d, want %d", i, got, w)
		}
	}
}

func TestRowHeightAtUsesTheContainingLinesBlockKind(t *testing.T) {
	d := newTestDoc("# Heading\nplain")
	d.Blocks[0].Kind = BlockHeading1

	if got, want := d.RowHeightAt(2), LineHeightFor(builtinStyles["Heading 1"]); got != want {
		t.Fatalf("rowHeightAt(2) = %v, want %v (heading row)", got, want)
	}
	if got, want := d.RowHeightAt(d.Len()-1), LineHeightFor(NormalStyle()); got != want {
		t.Fatalf("rowHeightAt(end) = %v, want %v (plain paragraph row)", got, want)
	}
}

func TestMoveCursorClampsAndExtends(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 3, 3

	d.MoveCursor(1000, false)
	if d.Cursor != d.Len() || d.Anchor != d.Len() {
		t.Fatalf("moveCursor(1000, false) = (%d, %d), want both clamped to %d", d.Cursor, d.Anchor, d.Len())
	}

	d.Cursor, d.Anchor = 3, 3
	d.MoveCursor(7, true)
	if d.Cursor != 7 || d.Anchor != 3 {
		t.Fatalf("moveCursor(7, true) = (%d, %d), want Cursor=7 Anchor=3 (extends, doesn't collapse)", d.Cursor, d.Anchor)
	}

	d.MoveCursor(-5, false)
	if d.Cursor != 0 || d.Anchor != 0 {
		t.Fatalf("moveCursor(-5, false) = (%d, %d), want both clamped to 0", d.Cursor, d.Anchor)
	}
}

// TestMarshalUnmarshalRoundTrip covers marshalDocument/unmarshalDocument
// together, since a document is only ever saved to be loaded back:
// text, per-character formatting (via the run-length encoding),
// block kinds, and per-block column-count markers must all survive
// intact.
func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	d := newTestDoc("Bold word\nnormal line")
	d.Blocks[0].Kind = BlockHeading1
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].ColumnCount = 3
	// Make "Bold" (the first 4 characters) actually bold.
	d.Anchor, d.Cursor = 0, 4
	d.ToggleSelectionFormatAllCursors(FormatBold)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}

	got, err := UnmarshalDocument(data, "replica-x")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}

	if got.String() != d.String() {
		t.Fatalf("text: got %q, want %q", got.String(), d.String())
	}
	if !got.FmtAt(0).Bold {
		t.Fatalf("expected the first character's Bold formatting to survive the round trip")
	}
	if got.FmtAt(5).Bold {
		t.Fatalf("expected formatting outside the bold range to stay false, got Bold=true at index 5")
	}
	if got.Blocks[0].Kind != BlockHeading1 {
		t.Fatalf("Blocks[0].Kind = %v, want BlockHeading1", got.Blocks[0].Kind)
	}
	if got.Blocks[1].Kind != BlockBulletItem {
		t.Fatalf("Blocks[1].Kind = %v, want BlockBulletItem", got.Blocks[1].Kind)
	}
	if got.Blocks[1].ColumnCount != 3 {
		t.Fatalf("Blocks[1].ColumnCount = %d, want 3 (column markers must round-trip too)", got.Blocks[1].ColumnCount)
	}
	if len(got.Blocks) != len(got.LogicalLines()) {
		t.Fatalf("len(Blocks) = %d, want %d (== len(logicalLines()), the invariant every load must restore)", len(got.Blocks), len(got.LogicalLines()))
	}
}

func TestIndexMarksRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("some text")
	d.MarkForIndex(0, "some")
	d.MarkForIndex(5, "text")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-x")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if len(got.IndexMarks) != 2 {
		t.Fatalf("IndexMarks after round trip = %v, want 2 entries", got.IndexMarks)
	}
	if got.IndexMarks[0] != (IndexMark{Term: "some", Pos: 0}) {
		t.Fatalf("IndexMarks[0] = %+v, want {Term: some, Pos: 0}", got.IndexMarks[0])
	}
	if got.IndexMarks[1] != (IndexMark{Term: "text", Pos: 5}) {
		t.Fatalf("IndexMarks[1] = %+v, want {Term: text, Pos: 5}", got.IndexMarks[1])
	}
}

func TestRunsMergesAdjacentCharactersWithIdenticalFormat(t *testing.T) {
	d := newTestDoc("abcdef")
	d.Anchor, d.Cursor = 0, 3 // "abc"
	d.ToggleSelectionFormatAllCursors(FormatBold)

	runs := d.Runs()
	if len(runs) != 2 {
		t.Fatalf("runs() produced %d runs, want 2 (one bold, one not): %+v", len(runs), runs)
	}
	if runs[0].Text != "abc" || !runs[0].Bold {
		t.Fatalf("runs[0] = %+v, want Text=%q Bold=true", runs[0], "abc")
	}
	if runs[1].Text != "def" || runs[1].Bold {
		t.Fatalf("runs[1] = %+v, want Text=%q Bold=false", runs[1], "def")
	}
}

// TestUnmarshalDocumentAssignsMissingBlockIDs covers loading a save
// from before BlockMeta gained an ID field: every block must come out
// with a real, non-empty ID (sync.go keys a gojiberry/crdt.Block by
// it, so an empty ID would corrupt collaboration for that line).
func TestUnmarshalDocumentAssignsMissingBlockIDs(t *testing.T) {
	data := `{"runs":[{"text":"hi"}],"blocks":[{"kind":0}]}`

	got, err := UnmarshalDocument(data, "replica-y")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].ID == "" {
		t.Fatalf("expected a fresh ID to be assigned to a block loaded with none")
	}
}

// TestUnmarshalDocumentPadsTruncatedBlocks covers a corrupt/truncated
// save whose Blocks array is shorter than its actual line count:
// unmarshalDocument must pad it back to the len(Blocks) ==
// len(logicalLines()) invariant rather than leave a mismatch that
// panics later.
func TestUnmarshalDocumentPadsTruncatedBlocks(t *testing.T) {
	data := `{"runs":[{"text":"one\ntwo\nthree"}],"blocks":[{"id":"a","kind":0}]}`

	got, err := UnmarshalDocument(data, "replica-z")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if want := len(got.LogicalLines()); len(got.Blocks) != want {
		t.Fatalf("len(Blocks) = %d, want %d (padded to match logicalLines())", len(got.Blocks), want)
	}
}

// assertCursors checks d's live cursors (primary + ExtraCursors,
// sorted ascending -- setCursors' own invariant) exactly match want.
func assertCursors(t *testing.T, d *Document, want []Cursor) {
	t.Helper()
	got := d.Cursors()
	if len(got) != len(want) {
		t.Fatalf("cursor count = %d, want %d (got %+v, want %+v)", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cursor %d = %+v, want %+v (full: got %+v, want %+v)", i, got[i], want[i], got, want)
		}
	}
}

func TestPagelessRoundTripsAndIsOmittedWhenOff(t *testing.T) {
	d := newTestDoc("continuous document")
	d.Pageless = true

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-pageless")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if !got.Pageless {
		t.Fatalf("Pageless didn't round-trip: got %v, want true", got.Pageless)
	}

	// The default paged view serializes without the field at all, so
	// older saves stay byte-identical to before the field existed.
	d.Pageless = false
	data, err = MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, `"pageless"`) {
		t.Fatalf("marshalDocument output includes pageless for a default paged document: %s", data)
	}
}

func TestSetPageSizeSwitchesNamedPresets(t *testing.T) {
	d := newDocument()
	d.SetPageSize("a4")
	if d.PageSize != "a4" {
		t.Fatalf("PageSize = %q, want a4", d.PageSize)
	}
	w, h := d.PageDimensions()
	if want := pageSizePresets[pageSizeA4]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions() after SetPageSize(a4) = %vx%v, want %vx%v", w, h, want[0], want[1])
	}

	d.SetPageSize("bogus")
	if d.PageSize != string(pageSizeLetter) {
		t.Fatalf("SetPageSize(bogus) = %q, want it to degrade to letter", d.PageSize)
	}
}

func TestSetPageSizeLeavesCustomDimensionsUntouched(t *testing.T) {
	d := newDocument()
	d.SetCustomPageSize(500, 700)
	d.SetPageSize("a4")     // switch away from custom...
	d.SetPageSize("custom") // ...and back
	if w, h := d.PageDimensions(); w != 500 || h != 700 {
		t.Fatalf("pageDimensions() after switching back to custom = %vx%v, want the preserved 500x700", w, h)
	}
}

func TestSetCustomPageSizeRejectsNonPositiveDimensions(t *testing.T) {
	d := newDocument()
	d.SetCustomPageSize(0, 700)
	if d.PageSize == string(pageSizeCustom) {
		t.Fatalf("SetCustomPageSize(0, 700) set PageSize to custom, want the invalid call rejected")
	}
	d.SetCustomPageSize(500, -1)
	if d.PageSize == string(pageSizeCustom) {
		t.Fatalf("SetCustomPageSize(500, -1) set PageSize to custom, want the invalid call rejected")
	}
	d.SetCustomPageSize(500, 700)
	if d.PageSize != string(pageSizeCustom) {
		t.Fatalf("SetCustomPageSize(500, 700) didn't set PageSize to custom")
	}
}

func TestPageSizeRoundTripsThroughMarshalUnmarshalAndIsOmittedForLetter(t *testing.T) {
	d := newTestDoc("sized document")
	d.SetCustomPageSize(500, 700)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-pagesize")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.PageSize != string(pageSizeCustom) || got.PageW != 500 || got.PageH != 700 {
		t.Fatalf("page size didn't round-trip: PageSize=%q PageW=%v PageH=%v", got.PageSize, got.PageW, got.PageH)
	}

	plain := newTestDoc("plain letter document")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, "pageSize") || strings.Contains(data, "pageW") {
		t.Fatalf("marshalDocument output includes page-size fields for a default Letter document: %s", data)
	}
}

// TestInsertInheritsFormatButInsertPlainDoesNot is task #133's own
// "Paste as text" distinction (clipboard.go's pasteAsText): with the
// cursor sitting right after bold text, insert() should pick up Bold
// (typing's own "inherit from the left" rule), while insertPlain()
// should not, regardless of what's to its left.
func TestInsertInheritsFormatButInsertPlainDoesNot(t *testing.T) {
	d := newTestDoc("bold")
	for i := 0; i < d.Len(); i++ {
		f := d.FmtAt(i)
		f.Bold = true
		d.SetFmtAt(i, f)
	}
	d.Cursor, d.Anchor = d.Len(), d.Len()

	d.Insert(" inherited")
	for i := 4; i < d.Len(); i++ {
		if f := d.FmtAt(i); !f.Bold {
			t.Fatalf("insert() at pos %d: Bold = false, want true (inherited from the left)", i)
		}
	}

	plainStart := d.Len()
	d.InsertPlain(" plain")
	for i := plainStart; i < d.Len(); i++ {
		if f := d.FmtAt(i); f.Bold {
			t.Fatalf("insertPlain() at pos %d: Bold = true, want false (never inherits)", i)
		}
	}

	if got, want := d.String(), "bold inherited plain"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
}

func TestReplaceRangeReplacesTextAndCollapsesCursor(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("hello world")

	d.ReplaceRange(6, 11, "there")

	if got, want := d.String(), "hello there"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
	if d.Cursor != 11 || d.Anchor != 11 {
		t.Fatalf("cursor after replaceRange = %d/%d, want 11/11 (right after the replacement)", d.Cursor, d.Anchor)
	}
}

func TestReplaceRangeInheritsFormatFromBeforeLo(t *testing.T) {
	d := newTestDoc("bold rest")
	for i := 0; i < 4; i++ { // "bold"
		f := d.FmtAt(i)
		f.Bold = true
		d.SetFmtAt(i, f)
	}

	d.ReplaceRange(5, 9, "changed") // replaces "rest"

	for i := 5; i < d.Len(); i++ {
		if f := d.FmtAt(i); f.Bold {
			t.Fatalf("replaceRange at pos %d: Bold = true, want false (inherits from the space before it, not \"bold\")", i)
		}
	}
	if got, want := d.String(), "bold changed"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}
}

func TestReplaceRangeCollapsesAwayAnyOtherLiveCursors(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("aaa bbb ccc")
	d.Cursor, d.Anchor = 0, 3
	d.AddCursorAt(8)

	d.ReplaceRange(0, 3, "xyz")

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors = %v, want none (a single-range replace discards every other live cursor)", d.ExtraCursors)
	}
}
