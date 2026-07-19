package main

import "testing"

func TestSpellCheckRangesFlagsOnlyUnknownWords(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	ranges := spellCheckRanges("the qwikk brown fox", dict, custom)
	if len(ranges) != 1 {
		t.Fatalf("spellCheckRanges = %v, want exactly one range (qwikk)", ranges)
	}
	lo, hi := ranges[0][0], ranges[0][1]
	if got, want := "the qwikk brown fox"[lo:hi], "qwikk"; got != want {
		t.Fatalf("flagged range = %q, want %q", got, want)
	}
}

func TestSpellCheckRangesAcceptsContractionsAndPossessives(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	for _, text := range []string{
		"don't worry",
		"it's the dog's bone",
		"we're here",
		"the editor's settings",
	} {
		if ranges := spellCheckRanges(text, dict, custom); len(ranges) != 0 {
			t.Fatalf("spellCheckRanges(%q) = %v, want no flagged words", text, ranges)
		}
	}
}

func TestSpellCheckRangesIsCaseInsensitive(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	if ranges := spellCheckRanges("Hello WORLD", dict, custom); len(ranges) != 0 {
		t.Fatalf("spellCheckRanges(Hello WORLD) = %v, want no flagged words", ranges)
	}
}

func TestSpellCheckRangesHonorsCustomDictionary(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{"gojiberry": {}}

	if ranges := spellCheckRanges("gojiberry is great", dict, custom); len(ranges) != 0 {
		t.Fatalf("spellCheckRanges with custom word = %v, want no flagged words", ranges)
	}
	if ranges := spellCheckRanges("gojiberry is great", dict, map[string]struct{}{}); len(ranges) != 1 {
		t.Fatalf("spellCheckRanges without custom word = %v, want gojiberry flagged", ranges)
	}
}

func TestIsKnownWord(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	if !isKnownWord("hello", dict, custom) {
		t.Fatalf("isKnownWord(hello) = false, want true")
	}
	if isKnownWord("qwikk", dict, custom) {
		t.Fatalf("isKnownWord(qwikk) = true, want false")
	}
	if !isKnownWord("dog's", dict, custom) {
		t.Fatalf("isKnownWord(dog's) = false, want true (generic possessive strip)")
	}
}

func TestSpellSuggestionsFindsClassicTypos(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	cases := map[string]string{
		"teh":    "the",
		"wrold":  "world",
		"helllo": "hello",
	}
	for typo, want := range cases {
		// max is generous here -- editDistance1 also turns up short,
		// alphabetically-earlier real words (interjections, letter
		// names) that would otherwise crowd the intended correction
		// out of a small cap; ranking by frequency isn't available
		// (see spellSuggestions' own doc comment), so this only
		// asserts membership, not position.
		suggestions := spellSuggestions(typo, dict, custom, 50)
		found := false
		for _, s := range suggestions {
			if s == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("spellSuggestions(%q) = %v, want it to contain %q", typo, suggestions, want)
		}
	}
}

func TestSpellSuggestionsIsSortedAndCapped(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	suggestions := spellSuggestions("teh", dict, custom, 2)
	if len(suggestions) > 2 {
		t.Fatalf("spellSuggestions with max=2 returned %d suggestions, want at most 2", len(suggestions))
	}
	for i := 1; i < len(suggestions); i++ {
		if suggestions[i-1] > suggestions[i] {
			t.Fatalf("spellSuggestions = %v, want sorted order", suggestions)
		}
	}
}
