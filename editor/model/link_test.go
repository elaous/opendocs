package model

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

func TestLooksLikeURL(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"https://example.com", true},
		{"http://example.com", true},
		{"example.com", false},
		{"ftp://example.com", false},
		{"", false},
		{"see https://example.com", false}, // must be a prefix, not just contained
	}
	for _, tc := range cases {
		if got := LooksLikeURL(tc.s); got != tc.want {
			t.Fatalf("LooksLikeURL(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}

// TestTryLinkShortcutConvertsAWellFormedSpan covers task #162's own
// "[label](url)" typing shortcut, converting the moment the closing
// ')' is typed.
func TestTryLinkShortcutConvertsAWellFormedSpan(t *testing.T) {
	d := newDocument()
	d.Insert("see [gojiberry](https://example.com)") // the ')' just typed

	if fired := d.TryLinkShortcut(')'); !fired {
		t.Fatal("expected \"[gojiberry](https://example.com)\" to fire the link shortcut")
	}
	if got, want := d.String(), "see gojiberry"; got != want {
		t.Fatalf("text: got %q, want %q (brackets/parens/url consumed)", got, want)
	}
	href, ok := d.LinkAt(len(d.String()))
	if !ok || href != "https://example.com" {
		t.Fatalf("linkAt(end) = (%q, %v), want (https://example.com, true)", href, ok)
	}
	if d.Cursor != d.Len() || d.Anchor != d.Len() {
		t.Fatalf("cursor = %d/%d, want %d/%d (right after the converted label)", d.Cursor, d.Anchor, d.Len(), d.Len())
	}
}

func TestTryLinkShortcutDoesNotFireForANonURLDestination(t *testing.T) {
	d := newDocument()
	text := "[label](not a url)"
	d.Insert(text)

	if fired := d.TryLinkShortcut(')'); fired {
		t.Fatal("expected a non-URL destination to not fire")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryLinkShortcutDoesNotFireWithoutBrackets(t *testing.T) {
	d := newDocument()
	text := "just (https://example.com)"
	d.Insert(text)

	if fired := d.TryLinkShortcut(')'); fired {
		t.Fatal("expected a bare parenthesized URL with no [label] to not fire")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryLinkShortcutRequiresNoGapBetweenBracketAndParen(t *testing.T) {
	d := newDocument()
	text := "[label] (https://example.com)"
	d.Insert(text)

	if fired := d.TryLinkShortcut(')'); fired {
		t.Fatal("expected a space between ']' and '(' to not fire (not valid Markdown link syntax)")
	}
	if got := d.String(); got != text {
		t.Fatalf("text should be untouched, got %q, want %q", got, text)
	}
}

func TestTryLinkShortcutDoesNotFireForAnEmptyLabelOrURL(t *testing.T) {
	for _, text := range []string{"[](https://example.com)", "[label]()"} {
		d := newDocument()
		d.Insert(text)
		if fired := d.TryLinkShortcut(')'); fired {
			t.Fatalf("expected %q (empty label or url) to not fire", text)
		}
		if got := d.String(); got != text {
			t.Fatalf("text should be untouched, got %q, want %q", got, text)
		}
	}
}

func TestTryLinkShortcutCollapsesCursorsOnlyWhenItFires(t *testing.T) {
	d := newDocument()
	d.Insert("[a](https://example.com)")
	d.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}

	if fired := d.TryLinkShortcut(')'); !fired {
		t.Fatal("expected the shortcut to fire")
	}
	if len(d.ExtraCursors) != 0 {
		t.Fatalf("expected ExtraCursors to be dropped once the shortcut fired, got %+v", d.ExtraCursors)
	}

	d2 := newDocument()
	d2.Insert("[a](not a url)")
	d2.ExtraCursors = []Cursor{{Pos: 0, Anchor: 0}}

	if fired := d2.TryLinkShortcut(')'); fired {
		t.Fatal("expected no shortcut to fire for a non-URL destination")
	}
	if len(d2.ExtraCursors) != 1 {
		t.Fatalf("expected ExtraCursors to survive when no shortcut fires, got %+v", d2.ExtraCursors)
	}
}

func TestTryLinkShortcutWorksInsideATableCell(t *testing.T) {
	// Like TryScriptShortcut, this only ever touches CharFormat, never
	// a block's own Kind, so a table cell needs no guard at all.
	d := newDocument()
	d.InsertTable(1, 1) // leaves the cursor at the new cell's own start
	d.Insert("[a](https://example.com)")

	if fired := d.TryLinkShortcut(')'); !fired {
		t.Fatal("expected the link shortcut to fire inside a table cell")
	}
}

func TestTryLinkShortcutIgnoresAnEarlierUnrelatedParenPair(t *testing.T) {
	// A plain "(hi)" earlier on the line must not be mistaken for the
	// URL half of a later, unrelated "(" -- the backward scan aborts
	// on the first unmatched ')' it meets rather than skipping past it.
	d := newDocument()
	text := "(hi) [a](https://example.com)"
	d.Insert(text)

	if fired := d.TryLinkShortcut(')'); !fired {
		t.Fatal("expected the real link span to still fire despite the earlier unrelated parens")
	}
	if got, want := d.String(), "(hi) a"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
}
