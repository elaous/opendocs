package model

import "testing"

func TestGrammarCheckRangesFindsRepeatedWord(t *testing.T) {
	text := "I saw the the dog."
	issues := GrammarCheckRanges(text)
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want exactly 1", issues)
	}
	got := issues[0]
	if got.Message != "Repeated word" {
		t.Fatalf("Message = %q, want %q", got.Message, "Repeated word")
	}
	if got.Suggestion != "" {
		t.Fatalf("Suggestion = %q, want empty (delete)", got.Suggestion)
	}
	runes := []rune(text)
	if got := string(runes[got.Range[0]:got.Range[1]]); got != " the" {
		t.Fatalf("flagged range = %q, want %q", got, " the")
	}
	fixed := string(runes[:got.Range[0]]) + got.Suggestion + string(runes[got.Range[1]:])
	if fixed != "I saw the dog." {
		t.Fatalf("applying the fix = %q, want %q", fixed, "I saw the dog.")
	}
}

func TestGrammarCheckRangesRepeatedWordIsCaseInsensitiveButNotAcrossPunctuationOrNewline(t *testing.T) {
	if issues := GrammarCheckRanges("The The dog barked."); len(issues) != 1 {
		t.Fatalf("case-insensitive repeat: issues = %+v, want exactly 1", issues)
	}
	if issues := GrammarCheckRanges("wait, wait for me"); len(issues) != 0 {
		t.Fatalf("comma between repeats should block the rule: issues = %+v, want none", issues)
	}
	if issues := GrammarCheckRanges("end of one.\nStart of next."); len(issues) != 0 {
		t.Fatalf("unrelated words across a paragraph break: issues = %+v, want none", issues)
	}
	if issues := GrammarCheckRanges("the them dog"); len(issues) != 0 {
		t.Fatalf("different words should not be flagged: issues = %+v, want none", issues)
	}
}

func TestGrammarCheckRangesFindsDoubleSpace(t *testing.T) {
	text := "hello  world"
	issues := GrammarCheckRanges(text)
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want exactly 1", issues)
	}
	got := issues[0]
	if got.Message != "Extra spaces" || got.Suggestion != " " {
		t.Fatalf("got = %+v, want Extra spaces / single-space suggestion", got)
	}
	if got.Range != ([2]int{5, 7}) {
		t.Fatalf("Range = %v, want [5 7]", got.Range)
	}

	if issues := GrammarCheckRanges("hello world"); len(issues) != 0 {
		t.Fatalf("a single space should not be flagged: issues = %+v", issues)
	}
	if issues := GrammarCheckRanges("hello\tworld"); len(issues) != 0 {
		t.Fatalf("a tab should not be flagged: issues = %+v", issues)
	}
}

func TestGrammarCheckRangesFindsMissingCapitalization(t *testing.T) {
	text := "Hello world. this is wrong."
	issues := GrammarCheckRanges(text)
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want exactly 1", issues)
	}
	got := issues[0]
	if got.Message != "Sentence should start with a capital letter" {
		t.Fatalf("Message = %q", got.Message)
	}
	if got.Suggestion != "T" {
		t.Fatalf("Suggestion = %q, want T", got.Suggestion)
	}
	runes := []rune(text)
	if runes[got.Range[0]] != 't' {
		t.Fatalf("flagged rune = %q, want 't'", runes[got.Range[0]])
	}
}

func TestGrammarCheckRangesSkipsShortAbbreviationsBeforeCapitalizationCheck(t *testing.T) {
	// "e.g." -- the word right before each '.' is a single letter, so
	// this known, documented heuristic skips it rather than flagging
	// "hello" as needing capitalization.
	if issues := GrammarCheckRanges("see e.g. hello there"); len(issues) != 0 {
		t.Fatalf("e.g. should be treated as an abbreviation: issues = %+v, want none", issues)
	}
	// "Mr." -- two letters before the '.', also skipped.
	if issues := GrammarCheckRanges("ask Mr. smith"); len(issues) != 0 {
		t.Fatalf("Mr. should be treated as an abbreviation: issues = %+v, want none", issues)
	}
}

func TestGrammarCheckRangesDoesNotFlagAlreadyCapitalizedOrNoSpaceOrEndOfText(t *testing.T) {
	if issues := GrammarCheckRanges("Hello world. This is fine."); len(issues) != 0 {
		t.Fatalf("already-capitalized sentence: issues = %+v, want none", issues)
	}
	if issues := GrammarCheckRanges("3.14 is pi"); len(issues) != 0 {
		t.Fatalf("a decimal number should not be flagged: issues = %+v, want none", issues)
	}
	if issues := GrammarCheckRanges("Hello world."); len(issues) != 0 {
		t.Fatalf("nothing after the final period: issues = %+v, want none", issues)
	}
}

func TestGrammarCheckRangesEmptyTextHasNoIssues(t *testing.T) {
	if issues := GrammarCheckRanges(""); len(issues) != 0 {
		t.Fatalf("issues = %+v, want none", issues)
	}
}

func TestGrammarCheckRangesOrdersIssuesByStart(t *testing.T) {
	// "hello  world. this the the end" -- extra spaces, a missing
	// capital, and a repeated word, in that left-to-right order.
	text := "hello  world. this the the end"
	issues := GrammarCheckRanges(text)
	if len(issues) != 3 {
		t.Fatalf("issues = %+v, want exactly 3", issues)
	}
	for i := 1; i < len(issues); i++ {
		if issues[i-1].Range[0] > issues[i].Range[0] {
			t.Fatalf("issues out of order: %+v", issues)
		}
	}
}
