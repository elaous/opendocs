package editor

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestSpellCheckRangesFlagsOnlyUnknownWords(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	ranges := SpellCheckRanges("the qwikk brown fox", dict, custom)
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
		if ranges := SpellCheckRanges(text, dict, custom); len(ranges) != 0 {
			t.Fatalf("spellCheckRanges(%q) = %v, want no flagged words", text, ranges)
		}
	}
}

func TestSpellCheckRangesIsCaseInsensitive(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	if ranges := SpellCheckRanges("Hello WORLD", dict, custom); len(ranges) != 0 {
		t.Fatalf("spellCheckRanges(Hello WORLD) = %v, want no flagged words", ranges)
	}
}

func TestSpellCheckRangesHonorsCustomDictionary(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{"gojiberry": {}}

	if ranges := SpellCheckRanges("gojiberry is great", dict, custom); len(ranges) != 0 {
		t.Fatalf("spellCheckRanges with custom word = %v, want no flagged words", ranges)
	}
	if ranges := SpellCheckRanges("gojiberry is great", dict, map[string]struct{}{}); len(ranges) != 1 {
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
		suggestions := SpellSuggestions(typo, dict, custom, 50)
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

	suggestions := SpellSuggestions("teh", dict, custom, 2)
	if len(suggestions) > 2 {
		t.Fatalf("spellSuggestions with max=2 returned %d suggestions, want at most 2", len(suggestions))
	}
	for i := 1; i < len(suggestions); i++ {
		if suggestions[i-1] > suggestions[i] {
			t.Fatalf("spellSuggestions = %v, want sorted order", suggestions)
		}
	}
}

func TestWordBeforeCursor(t *testing.T) {
	cases := []struct {
		text      string
		pos       int
		wantStart int
		wantWord  string
		wantOK    bool
	}{
		{"hello world", 5, 0, "hello", true},
		{"hello world", 11, 6, "world", true},
		{"hello world", 6, 0, "", false}, // right after the space
		{"", 0, 0, "", false},            // empty document
		{"hello", 0, 0, "", false},       // at the very start
		{"don't", 5, 0, "don't", true},   // internal apostrophe stays part of the word
		{"say \"hi", 7, 5, "hi", true},   // 2 letters -- wordBeforeCursor itself has no length threshold, that's tryAutocomplete's own job
	}
	for _, c := range cases {
		start, word, ok := WordBeforeCursor([]rune(c.text), c.pos)
		if ok != c.wantOK {
			t.Fatalf("wordBeforeCursor(%q, %d) ok = %v, want %v", c.text, c.pos, ok, c.wantOK)
		}
		if !ok {
			continue
		}
		if start != c.wantStart || word != c.wantWord {
			t.Fatalf("wordBeforeCursor(%q, %d) = (%d, %q), want (%d, %q)", c.text, c.pos, start, word, c.wantStart, c.wantWord)
		}
	}
}

func TestCompletionForReturnsAlphabeticallyFirstLongerMatch(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	word, ok := CompletionFor("hel", dict, custom)
	if !ok {
		t.Fatalf("completionFor(hel) = ok=false, want a match")
	}
	if !strings.HasPrefix(word, "hel") || len(word) <= 3 {
		t.Fatalf("completionFor(hel) = %q, want a real word starting with hel and longer than it", word)
	}
}

func TestCompletionForCaseInsensitiveAndNoExactMatch(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{}

	// "hello" itself is a real word, but completionFor should never
	// return the prefix unchanged -- only a strictly longer word.
	if word, ok := CompletionFor("Hel", dict, custom); ok {
		if word == "hel" {
			t.Fatalf("completionFor should never return the prefix itself, got %q", word)
		}
	}

	if _, ok := CompletionFor("zzzznotarealprefix", dict, custom); ok {
		t.Fatalf("completionFor(zzzznotarealprefix) = ok=true, want no match")
	}
}

func TestCompletionForHonorsCustomDictionary(t *testing.T) {
	dict := loadSpellDictionary()
	custom := map[string]struct{}{"gojiberryish": {}}

	word, ok := CompletionFor("gojiber", dict, custom)
	if !ok || word != "gojiberryish" {
		t.Fatalf("completionFor(gojiber) with custom word = (%q, %v), want (gojiberryish, true)", word, ok)
	}
}

func TestDictForEnglishAlwaysAvailable(t *testing.T) {
	if _, ok := DictFor("en"); !ok {
		t.Fatalf("dictFor(en) ok = false, want true (always available)")
	}
	if _, ok := DictFor(""); !ok {
		t.Fatalf("dictFor(\"\") ok = false, want true (defaults to English)")
	}
}

func TestDictForUnloadedLanguageNotOK(t *testing.T) {
	if _, ok := DictFor("xx-not-a-real-unloaded-language"); ok {
		t.Fatalf("dictFor(unloaded) ok = true, want false")
	}
}

func TestLoadLanguageDictTextThenDictFor(t *testing.T) {
	const testLang = "xx-test-lang"
	LoadLanguageDictText(testLang, "bonjour\nmerci\nchat\n")

	dict, ok := DictFor(testLang)
	if !ok {
		t.Fatalf("dictFor(%q) after loadLanguageDictText = ok=false, want true", testLang)
	}
	for _, w := range []string{"bonjour", "merci", "chat"} {
		if _, ok := dict[w]; !ok {
			t.Fatalf("dictFor(%q) missing word %q", testLang, w)
		}
	}
	if _, ok := dict["hello"]; ok {
		t.Fatalf("dictFor(%q) unexpectedly contains an English word", testLang)
	}
}

func TestGunzipToStringRoundTrips(t *testing.T) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte("one\ntwo\nthree\n")); err != nil {
		t.Fatalf("gzip.Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("gzip.Close: %v", err)
	}

	text, err := GunzipToString(buf.Bytes())
	if err != nil {
		t.Fatalf("gunzipToString: %v", err)
	}
	if text != "one\ntwo\nthree\n" {
		t.Fatalf("gunzipToString = %q, want %q", text, "one\ntwo\nthree\n")
	}
}

func TestLanguagePackByCode(t *testing.T) {
	if p, ok := LanguagePackByCode("es"); !ok || p.Name == "" {
		t.Fatalf("languagePackByCode(es) = (%+v, %v), want a real entry", p, ok)
	}
	if _, ok := LanguagePackByCode("not-a-real-code"); ok {
		t.Fatalf("languagePackByCode(not-a-real-code) ok = true, want false")
	}
}
