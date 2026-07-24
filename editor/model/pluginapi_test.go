package model

import "testing"

func TestParseFormatKindRecognizesEveryName(t *testing.T) {
	cases := map[string]formatKind{
		"bold":          FormatBold,
		"italic":        FormatItalic,
		"underline":     FormatUnderline,
		"strikethrough": FormatStrikethrough,
		"superscript":   FormatSuperscript,
		"subscript":     FormatSubscript,
	}
	for name, want := range cases {
		got, ok := ParseFormatKind(name)
		if !ok || got != want {
			t.Fatalf("parseFormatKind(%q) = (%v, %v), want (%v, true)", name, got, ok, want)
		}
	}
}

func TestParseFormatKindRejectsUnknownName(t *testing.T) {
	if _, ok := ParseFormatKind("not-a-real-kind"); ok {
		t.Fatalf("parseFormatKind(\"not-a-real-kind\") ok = true, want false")
	}
}

func TestParseCaseKindRecognizesEveryName(t *testing.T) {
	cases := map[string]caseKind{
		"upper":    CaseUpper,
		"lower":    CaseLower,
		"title":    CaseTitle,
		"sentence": CaseSentence,
	}
	for name, want := range cases {
		got, ok := ParseCaseKind(name)
		if !ok || got != want {
			t.Fatalf("parseCaseKind(%q) = (%v, %v), want (%v, true)", name, got, ok, want)
		}
	}
}

func TestParseCaseKindRejectsUnknownName(t *testing.T) {
	if _, ok := ParseCaseKind("not-a-real-kind"); ok {
		t.Fatalf("parseCaseKind(\"not-a-real-kind\") ok = true, want false")
	}
}

func TestRebasePositionBeforeMatchUnaffected(t *testing.T) {
	if got := rebasePosition(3, 10, 5, 2); got != 3 {
		t.Fatalf("rebasePosition(3, matchStart=10, ...) = %v, want 3 (unaffected, before the match)", got)
	}
}

func TestRebasePositionAfterMatchShiftsByDelta(t *testing.T) {
	// old "hello" (5) replaced by "hi" (2): delta -3.
	if got := rebasePosition(20, 10, 5, 2); got != 17 {
		t.Fatalf("rebasePosition(20, matchStart=10, oldLen=5, newLen=2) = %v, want 17", got)
	}
	// old "hi" (2) replaced by "hello" (5): delta +3.
	if got := rebasePosition(20, 10, 2, 5); got != 23 {
		t.Fatalf("rebasePosition(20, matchStart=10, oldLen=2, newLen=5) = %v, want 23", got)
	}
}

func TestRebasePositionInsideMatchSnapsToStart(t *testing.T) {
	if got := rebasePosition(12, 10, 5, 2); got != 10 {
		t.Fatalf("rebasePosition(12, matchStart=10, oldLen=5, ...) = %v, want 10 (snapped to matchStart)", got)
	}
}

func TestIndexRunesFindsAndAdvances(t *testing.T) {
	haystack := []rune("the cat sat on the mat")
	needle := []rune("at")
	first := indexRunes(haystack, needle, 0)
	if first != 5 {
		t.Fatalf("indexRunes first match = %v, want 5 (\"cat\"'s \"at\")", first)
	}
	second := indexRunes(haystack, needle, first+len(needle))
	if second != 9 {
		t.Fatalf("indexRunes second match = %v, want 9 (\"sat\"'s \"at\")", second)
	}
}

func TestIndexRunesNoMatchReturnsNegativeOne(t *testing.T) {
	if got := indexRunes([]rune("hello"), []rune("xyz"), 0); got != -1 {
		t.Fatalf("indexRunes with no match = %v, want -1", got)
	}
}

func TestFindReplaceCountsAndAppliesEveryMatch(t *testing.T) {
	d := newTestDoc("the cat sat on the mat")
	n := d.FindReplace("at", "og")
	if n != 3 {
		t.Fatalf("findReplace count = %v, want 3", n)
	}
	if got := d.String(); got != "the cog sog on the mog" {
		t.Fatalf("findReplace result = %q, want %q", got, "the cog sog on the mog")
	}
}

func TestFindReplaceNoMatchIsNoOp(t *testing.T) {
	d := newTestDoc("hello world")
	if n := d.FindReplace("xyz", "abc"); n != 0 {
		t.Fatalf("findReplace count = %v, want 0", n)
	}
	if got := d.String(); got != "hello world" {
		t.Fatalf("findReplace with no match mutated the document: %q", got)
	}
}

func TestFindReplaceEmptyOldIsNoOp(t *testing.T) {
	d := newTestDoc("hello")
	if n := d.FindReplace("", "x"); n != 0 {
		t.Fatalf("findReplace(\"\", ...) count = %v, want 0", n)
	}
}

func TestFindReplaceRejectsNewlinesInOldOrNew(t *testing.T) {
	d := newTestDoc("hello\nworld")
	if n := d.FindReplace("hello\nworld", "x"); n != 0 {
		t.Fatalf("findReplace with a newline in old = %v, want 0 (rejected)", n)
	}
	if n := d.FindReplace("hello", "a\nb"); n != 0 {
		t.Fatalf("findReplace with a newline in new = %v, want 0 (rejected)", n)
	}
}

func TestFindReplaceHandlesGrowingReplacementWithoutInfiniteLoop(t *testing.T) {
	d := newTestDoc("a a a")
	n := d.FindReplace("a", "aa")
	if n != 3 {
		t.Fatalf("findReplace count = %v, want 3 (growing replacement must not re-match its own output)", n)
	}
	if got := d.String(); got != "aa aa aa" {
		t.Fatalf("findReplace result = %q, want %q", got, "aa aa aa")
	}
}

func TestFindReplacePreservesFormatOfFirstReplacedCharacter(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, FormatBold) // "hello" bold
	d.FindReplace("hello", "hi")
	if f := d.FmtAt(0); !f.Bold {
		t.Fatalf("fmtAt(0) after replacing bold text = %+v, want Bold true (inherited from the first replaced character)", f)
	}
}

func TestFindReplaceRebasesCursorsAfterAndInsideMatches(t *testing.T) {
	d := newTestDoc("the cat sat")
	// Cursor sits right at the end of the document, after both matches.
	d.Cursor, d.Anchor = len("the cat sat"), len("the cat sat")
	// "cat"'s own "at" match is at [5, 7) (t-h-e-space-c-a-t); index 6
	// ('t') is strictly inside it.
	d.ExtraCursors = []Cursor{{Pos: 6, Anchor: 6}}

	n := d.FindReplace("at", "og")
	if n != 2 {
		t.Fatalf("findReplace count = %v, want 2", n)
	}
	// setCursors (called at the end of findReplace) re-sorts by Pos
	// ascending and makes the lowest-Pos survivor primary -- the same
	// re-ranking every other multi-cursor edit in this package already
	// goes through, not something specific to findReplace. The cursor
	// that was inside the "at" match (snapped to that match's start, 5)
	// is now the lowest, so it becomes primary; the one that started at
	// the end of the document (unaffected by the same-length 2->2
	// replacement) becomes the sole ExtraCursor.
	if d.Cursor != 5 {
		t.Fatalf("primary cursor after findReplace = %v, want 5 (the cursor snapped to the match it was inside, now the lowest position)", d.Cursor)
	}
	if got := d.Cursors()[1].Pos; got != len("the cog sog") {
		t.Fatalf("second cursor after findReplace = %v, want %v (the original end-of-document cursor, unaffected by the same-length replacement)", got, len("the cog sog"))
	}
}
