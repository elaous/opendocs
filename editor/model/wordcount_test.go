package model

import "testing"

func TestCountWordsEmpty(t *testing.T) {
	if n := CountWords(""); n != 0 {
		t.Fatalf("countWords(\"\") = %d, want 0", n)
	}
}

func TestCountWordsSingleWord(t *testing.T) {
	if n := CountWords("hello"); n != 1 {
		t.Fatalf("countWords(\"hello\") = %d, want 1", n)
	}
}

func TestCountWordsPlainSentence(t *testing.T) {
	if n := CountWords("the quick brown fox"); n != 4 {
		t.Fatalf("countWords = %d, want 4", n)
	}
}

func TestCountWordsCollapsesRepeatedWhitespace(t *testing.T) {
	if n := CountWords("hello    world   "); n != 2 {
		t.Fatalf("countWords(repeated whitespace) = %d, want 2", n)
	}
}

func TestCountWordsAcrossBlockSeparators(t *testing.T) {
	// '\n' separates blocks in document.String()'s own flat text --
	// words on either side of it must still count separately, not
	// merge into one.
	if n := CountWords("first\nsecond"); n != 2 {
		t.Fatalf("countWords(across a block boundary) = %d, want 2", n)
	}
}

func TestCountWordsAcrossSoftLineBreak(t *testing.T) {
	if n := CountWords("first" + string(SoftLineBreak) + "second"); n != 2 {
		t.Fatalf("countWords(across a soft line break) = %d, want 2", n)
	}
}

func TestCountWordsAllWhitespaceIsZero(t *testing.T) {
	if n := CountWords("   \n  " + string(SoftLineBreak)); n != 0 {
		t.Fatalf("countWords(all whitespace) = %d, want 0", n)
	}
}

func TestCountWordsAcrossColumnBreak(t *testing.T) {
	if n := CountWords("first" + string(ColumnBreak) + "second"); n != 2 {
		t.Fatalf("countWords(across a column break) = %d, want 2", n)
	}
}

func TestCountCharactersEmpty(t *testing.T) {
	if n := CountCharacters(""); n != 0 {
		t.Fatalf("countCharacters(\"\") = %d, want 0", n)
	}
}

func TestCountCharactersIncludesSpaces(t *testing.T) {
	if n := CountCharacters("a b"); n != 3 {
		t.Fatalf("countCharacters(\"a b\") = %d, want 3 (spaces count)", n)
	}
}

func TestCountCharactersExcludesBlockSeparatorsAndSoftBreaks(t *testing.T) {
	s := "ab\ncd" + string(SoftLineBreak) + "ef"
	if n := CountCharacters(s); n != 6 {
		t.Fatalf("countCharacters(with \\n and soft break) = %d, want 6 (excluding the 2 separators)", n)
	}
}

func TestCountCharactersExcludesColumnBreaks(t *testing.T) {
	s := "ab\ncd" + string(ColumnBreak) + "ef"
	if n := CountCharacters(s); n != 6 {
		t.Fatalf("countCharacters(with \\n and column break) = %d, want 6 (excluding the 2 separators)", n)
	}
}

func TestCountCharactersCountsMultibyteRunesAsOne(t *testing.T) {
	if n := CountCharacters("café"); n != 4 {
		t.Fatalf("countCharacters(\"café\") = %d, want 4", n)
	}
}
