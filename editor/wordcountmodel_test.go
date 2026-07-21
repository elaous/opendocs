package editor

import "testing"

func TestCountWordsEmpty(t *testing.T) {
	if n := countWords(""); n != 0 {
		t.Fatalf("countWords(\"\") = %d, want 0", n)
	}
}

func TestCountWordsSingleWord(t *testing.T) {
	if n := countWords("hello"); n != 1 {
		t.Fatalf("countWords(\"hello\") = %d, want 1", n)
	}
}

func TestCountWordsPlainSentence(t *testing.T) {
	if n := countWords("the quick brown fox"); n != 4 {
		t.Fatalf("countWords = %d, want 4", n)
	}
}

func TestCountWordsCollapsesRepeatedWhitespace(t *testing.T) {
	if n := countWords("hello    world   "); n != 2 {
		t.Fatalf("countWords(repeated whitespace) = %d, want 2", n)
	}
}

func TestCountWordsAcrossBlockSeparators(t *testing.T) {
	// '\n' separates blocks in document.String()'s own flat text --
	// words on either side of it must still count separately, not
	// merge into one.
	if n := countWords("first\nsecond"); n != 2 {
		t.Fatalf("countWords(across a block boundary) = %d, want 2", n)
	}
}

func TestCountWordsAcrossSoftLineBreak(t *testing.T) {
	if n := countWords("first" + string(softLineBreak) + "second"); n != 2 {
		t.Fatalf("countWords(across a soft line break) = %d, want 2", n)
	}
}

func TestCountWordsAllWhitespaceIsZero(t *testing.T) {
	if n := countWords("   \n  " + string(softLineBreak)); n != 0 {
		t.Fatalf("countWords(all whitespace) = %d, want 0", n)
	}
}

func TestCountCharactersEmpty(t *testing.T) {
	if n := countCharacters(""); n != 0 {
		t.Fatalf("countCharacters(\"\") = %d, want 0", n)
	}
}

func TestCountCharactersIncludesSpaces(t *testing.T) {
	if n := countCharacters("a b"); n != 3 {
		t.Fatalf("countCharacters(\"a b\") = %d, want 3 (spaces count)", n)
	}
}

func TestCountCharactersExcludesBlockSeparatorsAndSoftBreaks(t *testing.T) {
	s := "ab\ncd" + string(softLineBreak) + "ef"
	if n := countCharacters(s); n != 6 {
		t.Fatalf("countCharacters(with \\n and soft break) = %d, want 6 (excluding the 2 separators)", n)
	}
}

func TestCountCharactersCountsMultibyteRunesAsOne(t *testing.T) {
	if n := countCharacters("café"); n != 4 {
		t.Fatalf("countCharacters(\"café\") = %d, want 4", n)
	}
}
