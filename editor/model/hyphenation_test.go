package model

import (
	"reflect"
	"testing"
)

func TestIsHyphenWordChar(t *testing.T) {
	for _, r := range []rune{'a', 'Z', 'é', '\''} {
		if !IsHyphenWordChar(r) {
			t.Errorf("IsHyphenWordChar(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{' ', '\n', '-', '.', '3', ','} {
		if IsHyphenWordChar(r) {
			t.Errorf("IsHyphenWordChar(%q) = true, want false", r)
		}
	}
}

func TestHyphenatePositionsRealWords(t *testing.T) {
	// "developers" -> [5 7] and "computer" -> [3 6] are the library's
	// own README examples ([2 5 7 9]/[3 6] unconstrained), narrowed by
	// this package's own Leftmin=2/Rightmin=2 -- confirms both the
	// embedded hyph-en-us pattern data loaded correctly and the
	// constraint is actually being applied, not just the raw Liang
	// algorithm's unconstrained output.
	cases := map[string][]int{
		"developers": {5, 7},
		"computer":   {3, 6},
	}
	for word, want := range cases {
		got := HyphenatePositions(word)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("HyphenatePositions(%q) = %v, want %v", word, got, want)
		}
	}
}

func TestHyphenatePositionsShortOrUnknownWordsAreEmpty(t *testing.T) {
	for _, word := range []string{"the", "cat", "a", ""} {
		if got := HyphenatePositions(word); len(got) != 0 {
			t.Errorf("HyphenatePositions(%q) = %v, want no candidates (too short for Leftmin/Rightmin=2)", word, got)
		}
	}
}

func TestHyphenationBreakPicksTheLatestFittingOffset(t *testing.T) {
	// "developers", positions [5 7] -- one rune of width 10 each, so
	// offset 5 costs 50, offset 7 costs 70, plus a hyphen of width 5.
	runeWidths := []float64{10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
	positions := []int{5, 7}

	offset, ok := HyphenationBreak(runeWidths, positions, 76, 5)
	if !ok || offset != 7 {
		t.Fatalf("HyphenationBreak(avail=76) = (%d, %v), want (7, true) -- 70+5=75 fits, 50+5=55 also fits but 7 is later", offset, ok)
	}

	offset, ok = HyphenationBreak(runeWidths, positions, 74, 5)
	if !ok || offset != 5 {
		t.Fatalf("HyphenationBreak(avail=74) = (%d, %v), want (5, true) -- 70+5=75 no longer fits, falls back to offset 5 (50+5=55 fits)", offset, ok)
	}

	_, ok = HyphenationBreak(runeWidths, positions, 10, 5)
	if ok {
		t.Fatalf("HyphenationBreak(avail=10) ok = true, want false -- not even the earliest candidate (50+5=55) fits")
	}
}

func TestHyphenationBreakNoCandidatesIsNotOK(t *testing.T) {
	if _, ok := HyphenationBreak([]float64{10, 10, 10}, nil, 1000, 5); ok {
		t.Fatalf("HyphenationBreak with no candidate positions ok = true, want false")
	}
}

func TestHyphenationBreakNegativeAvailWidthIsNotOK(t *testing.T) {
	// hyphenWidth alone already exceeds availWidth -- even placing
	// nothing but the hyphen itself wouldn't fit.
	if _, ok := HyphenationBreak([]float64{10, 10, 10}, []int{1}, 2, 5); ok {
		t.Fatalf("HyphenationBreak with hyphenWidth > availWidth ok = true, want false")
	}
}
