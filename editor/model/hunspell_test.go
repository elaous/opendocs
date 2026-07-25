package model

import "testing"

// A small, hand-written .aff/.dic pair exercising every rule shape
// this package's own doc comment claims to support -- default-mode
// flags, a suffix and a prefix class each with a real condition, and
// the ONLYINCOMPOUND flag -- without pulling in a real 79,000-stem
// dictionary for every assertion.
const testAff = `SET UTF-8
# a comment line, and a blank line above/below should both be ignored

ONLYINCOMPOUND c

PFX U Y 1
PFX U   0     un         .

SFX D Y 4
SFX D   0     d          e
SFX D   y     ied        [^aeiou]y
SFX D   0     ed         [aeiou]y
SFX D   0     ed         [^ey]

SFX M Y 1
SFX M   0     's         .
`

const testDic = `4
happy/UD
hope/DM
1th/c
cry/D
`

func TestExpandHunspellDictionaryBasicForms(t *testing.T) {
	set := ExpandHunspellDictionary(testDic, testAff)

	// "happied" (not "happyd"): stem "happy" matches SFX D's own
	// "[^aeiou]y" rule (consonant + y -> strip "y", add "ied"), the
	// same rule "cry" -> "cried" below goes through.
	want := []string{"happy", "unhappy", "happied", "hope", "hoped", "hope's", "cry", "cried"}
	for _, w := range want {
		if _, ok := set[w]; !ok {
			t.Errorf("ExpandHunspellDictionary: missing %q, got %v", w, set)
		}
	}
}

func TestExpandHunspellDictionaryOnlyInCompoundNotAddedBare(t *testing.T) {
	set := ExpandHunspellDictionary(testDic, testAff)
	if _, ok := set["1th"]; ok {
		t.Errorf(`ExpandHunspellDictionary: "1th" is ONLYINCOMPOUND-flagged, want it excluded as a standalone word`)
	}
}

func TestExpandHunspellDictionaryNonWordishFiltered(t *testing.T) {
	// "1th" above also proves this path (a digit-containing stem),
	// but check directly too: isHunspellWordish itself.
	if isHunspellWordish("1th") {
		t.Errorf("isHunspellWordish(1th) = true, want false (contains a digit)")
	}
	if !isHunspellWordish("don't") {
		t.Errorf("isHunspellWordish(don't) = false, want true (letters + apostrophe)")
	}
	if isHunspellWordish("") {
		t.Errorf("isHunspellWordish(\"\") = true, want false")
	}
}

func TestExpandHunspellDictionaryUnflaggedStemHasNoDerivedForms(t *testing.T) {
	set := ExpandHunspellDictionary(testDic, testAff)
	// "cry" only carries flag D (no U, no M) -- "uncry"/"cry's" should
	// never appear.
	for _, absent := range []string{"uncry", "cry's"} {
		if _, ok := set[absent]; ok {
			t.Errorf("ExpandHunspellDictionary: %q present, want absent (stem never carried that flag)", absent)
		}
	}
}

func TestParseHunspellConditionDotMatchesAnyNonEmptyStem(t *testing.T) {
	cond := parseHunspellCondition(".")
	if !matchHunspellCondition([]rune("x"), cond, true) {
		t.Errorf(`condition "." should match a one-rune stem`)
	}
	if matchHunspellCondition(nil, cond, true) {
		t.Errorf(`condition "." should not match an empty stem`)
	}
}

func TestParseHunspellConditionCharClassAndNegation(t *testing.T) {
	pos := parseHunspellCondition("[aeiou]")
	if !matchHunspellCondition([]rune("a"), pos, true) {
		t.Errorf(`"[aeiou]" should match "a"`)
	}
	if matchHunspellCondition([]rune("b"), pos, true) {
		t.Errorf(`"[aeiou]" should not match "b"`)
	}

	neg := parseHunspellCondition("[^aeiou]")
	if matchHunspellCondition([]rune("a"), neg, true) {
		t.Errorf(`"[^aeiou]" should not match "a"`)
	}
	if !matchHunspellCondition([]rune("b"), neg, true) {
		t.Errorf(`"[^aeiou]" should match "b"`)
	}
}

func TestParseHunspellConditionMultiCharAnchorsAtCorrectEnd(t *testing.T) {
	cond := parseHunspellCondition("[aeiou]y") // vowel then literal 'y'
	if !matchHunspellCondition([]rune("play"), cond, true) {
		t.Errorf(`"[aeiou]y" should match the end of "play"`)
	}
	if matchHunspellCondition([]rune("cry"), cond, true) {
		t.Errorf(`"[aeiou]y" should not match the end of "cry" ('r' isn't a vowel)`)
	}
	// Same matcher, prefix side: should anchor at the *start* instead.
	if !matchHunspellCondition([]rune("ayz"), cond, false) {
		t.Errorf(`"[aeiou]y" should match the start of "ayz" when checked as a prefix condition`)
	}
}

func TestParseHunspellConditionZeroAndEmptyMeanUnconditional(t *testing.T) {
	for _, raw := range []string{"0", ""} {
		cond := parseHunspellCondition(raw)
		if cond != nil {
			t.Errorf("parseHunspellCondition(%q) = %v, want nil (unconditional)", raw, cond)
		}
	}
}

func TestApplyHunspellAffixSuffixStripAndCondition(t *testing.T) {
	rule := parseHunspellAffixRule("y", "ied", "[^aeiou]y")
	got, ok := applyHunspellAffix([]rune("cry"), rule, true)
	if !ok || got != "cried" {
		t.Errorf(`applyHunspellAffix(cry, SFX y->ied/[^aeiou]y) = (%q, %v), want ("cried", true)`, got, ok)
	}
	// Condition fails for a stem not ending in consonant+y.
	if _, ok := applyHunspellAffix([]rune("boy"), rule, true); ok {
		t.Errorf("applyHunspellAffix(boy, ...) = ok, want condition to reject it")
	}
}

func TestApplyHunspellAffixPrefixNoStrip(t *testing.T) {
	rule := parseHunspellAffixRule("0", "un", ".")
	got, ok := applyHunspellAffix([]rune("happy"), rule, false)
	if !ok || got != "unhappy" {
		t.Errorf(`applyHunspellAffix(happy, PFX 0->un/.) = (%q, %v), want ("unhappy", true)`, got, ok)
	}
}

func TestSplitHunspellFlagsDefaultMode(t *testing.T) {
	got := splitHunspellFlags("URTP", hunspellFlagDefault)
	want := []string{"U", "R", "T", "P"}
	if len(got) != len(want) {
		t.Fatalf("splitHunspellFlags(URTP, default) = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitHunspellFlags(URTP, default) = %v, want %v", got, want)
		}
	}
}

func TestSplitHunspellFlagsUTF8Mode(t *testing.T) {
	// A flag string mixing an ASCII and a non-ASCII (2-byte) flag --
	// UTF-8 mode must split by rune, not by byte, or the accented
	// flag's own second byte would be misread as its own bogus flag.
	got := splitHunspellFlags("aá", hunspellFlagUTF8)
	want := []string{"a", "á"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("splitHunspellFlags(aá, UTF8) = %v, want %v", got, want)
	}
}

func TestSplitHunspellFlagsLongMode(t *testing.T) {
	got := splitHunspellFlags("L'AB", hunspellFlagLong)
	want := []string{"L'", "AB"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("splitHunspellFlags(L'AB, long) = %v, want %v", got, want)
	}
}

func TestParseHunspellAffixFlagModeDirective(t *testing.T) {
	aff := parseHunspellAffix("FLAG long\nPFX AB Y 1\nPFX AB 0 re .\n")
	if aff.Mode != hunspellFlagLong {
		t.Errorf("parseHunspellAffix FLAG long: Mode = %v, want hunspellFlagLong", aff.Mode)
	}
	if _, ok := aff.Classes["AB"]; !ok {
		t.Errorf(`parseHunspellAffix: expected a class keyed "AB" (the 2-char long-mode flag), got %v`, aff.Classes)
	}
}

func TestParseHunspellDicSkipsHeaderAndBlankLines(t *testing.T) {
	entries := parseHunspellDic("3\nhope/DM\n\ncry/D\n")
	if len(entries) != 2 {
		t.Fatalf("parseHunspellDic: got %d entries, want 2 (header + blank line skipped): %v", len(entries), entries)
	}
	if entries[0].Stem != "hope" || entries[0].RawFlags != "DM" {
		t.Errorf("parseHunspellDic entries[0] = %+v, want {hope DM}", entries[0])
	}
	if entries[1].Stem != "cry" || entries[1].RawFlags != "D" {
		t.Errorf("parseHunspellDic entries[1] = %+v, want {cry D}", entries[1])
	}
}

func TestParseHunspellDicEntryWithNoFlags(t *testing.T) {
	entries := parseHunspellDic("1\nstandalone\n")
	if len(entries) != 1 || entries[0].Stem != "standalone" || entries[0].RawFlags != "" {
		t.Fatalf("parseHunspellDic(no flags) = %+v, want a single {standalone \"\"} entry", entries)
	}
}

// TestExpandHunspellDictionaryRealEnglishData runs the exact
// production pipeline (GunzipToString + ExpandHunspellDictionary)
// against the real embedded en_US.aff.gz/en_US.dic.gz -- the same
// bytes loadSpellDictionary itself decompresses -- confirming actual
// real-world Hunspell affix data expands correctly, not just the
// small hand-written fixture above. Loads through loadSpellDictionary
// itself (already exercised by TestIsKnownWord and friends elsewhere
// in this package) rather than duplicating the embed directives here.
func TestExpandHunspellDictionaryRealEnglishData(t *testing.T) {
	dict := loadSpellDictionary()

	present := []string{
		"hello", "the", "world", "dog's", // bare stems / SFX M possessive
		"unhappy",         // PFX U
		"cried", "walked", // SFX D past tense, two different conditions
		"cats", "flies", // SFX S regular/consonant+y plural
		"hopeful", "hopefulness", // a stem (hopeful) that is itself SFX-derived-eligible
	}
	for _, w := range present {
		if _, ok := dict[w]; !ok {
			t.Errorf("real en_US Hunspell expansion: missing %q", w)
		}
	}
	if _, ok := dict["qwikkxyznotaword"]; ok {
		t.Errorf("real en_US Hunspell expansion: unexpectedly contains a nonsense string")
	}
	// A sanity floor, not an exact count (the real dictionary can grow
	// across a Debian package update) -- catches a parser regression
	// that silently expanded almost nothing.
	if len(dict) < 100000 {
		t.Errorf("real en_US Hunspell expansion produced only %d words, want at least 100,000", len(dict))
	}
}
