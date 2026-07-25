package model

import "testing"

func TestIsCombiningMark(t *testing.T) {
	cases := []struct {
		r    rune
		want bool
	}{
		{'e', false},
		{'0', false},
		{' ', false},
		{'́', true},  // combining acute accent (Mn)
		{'ี', true},  // Thai SARA II, vowel sign (Mn)
		{'่', true},  // Thai MAI EK, tone mark (Mn)
		{'ִ', true},  // Hebrew point hiriq (Mn)
		{'َ', true},  // Arabic fatha (Mn)
		{'क', false}, // Devanagari KA (base consonant, Lo)
		{'ा', true},  // Devanagari vowel sign AA (Mc)
	}
	for _, c := range cases {
		if got := IsCombiningMark(c.r); got != c.want {
			t.Errorf("IsCombiningMark(%q) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestNextGraphemeBoundarySkipsCombiningMarksAsOneUnit(t *testing.T) {
	// Thai "กี่" (base consonant ก + vowel sign ี + tone mark ่), three
	// codepoints forming one visual cluster, followed by a plain "x".
	d := newTestDoc("กี่x")
	if got, want := NextGraphemeBoundary(d, 0), 3; got != want {
		t.Errorf("NextGraphemeBoundary(0) = %d, want %d (past the whole cluster)", got, want)
	}
	if got, want := NextGraphemeBoundary(d, 3), 4; got != want {
		t.Errorf("NextGraphemeBoundary(3) = %d, want %d (past the plain x)", got, want)
	}
	if got, want := NextGraphemeBoundary(d, 4), 4; got != want {
		t.Errorf("NextGraphemeBoundary(4) at end of doc = %d, want %d (no-op)", got, want)
	}
}

func TestPrevGraphemeBoundarySkipsCombiningMarksAsOneUnit(t *testing.T) {
	d := newTestDoc("กี่x")
	if got, want := PrevGraphemeBoundary(d, 4), 3; got != want {
		t.Errorf("PrevGraphemeBoundary(4) = %d, want %d (past the plain x)", got, want)
	}
	if got, want := PrevGraphemeBoundary(d, 3), 0; got != want {
		t.Errorf("PrevGraphemeBoundary(3) = %d, want %d (past the whole cluster)", got, want)
	}
	if got, want := PrevGraphemeBoundary(d, 0), 0; got != want {
		t.Errorf("PrevGraphemeBoundary(0) at start of doc = %d, want %d (no-op)", got, want)
	}
}

func TestGraphemeBoundariesPlainLatinTextStepOneCodepointAtATime(t *testing.T) {
	d := newTestDoc("abc")
	if got, want := NextGraphemeBoundary(d, 0), 1; got != want {
		t.Errorf("NextGraphemeBoundary(0) = %d, want %d", got, want)
	}
	if got, want := PrevGraphemeBoundary(d, 3), 2; got != want {
		t.Errorf("PrevGraphemeBoundary(3) = %d, want %d", got, want)
	}
}
