package model

import (
	"reflect"
	"testing"
)

func TestParseMentionsEmpty(t *testing.T) {
	if got := parseMentions("no mentions here"); len(got) != 0 {
		t.Fatalf("parseMentions = %v, want empty", got)
	}
}

func TestParseMentionsSingle(t *testing.T) {
	got := parseMentions("hey @alice@example.com, take a look")
	want := []string{"alice@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMentions = %v, want %v", got, want)
	}
}

func TestParseMentionsMultipleInOrder(t *testing.T) {
	got := parseMentions("@bob@example.com and @alice@example.com should both see this")
	want := []string{"bob@example.com", "alice@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMentions = %v, want %v", got, want)
	}
}

func TestParseMentionsDedupesAndLowercases(t *testing.T) {
	got := parseMentions("@Alice@Example.com please review, cc @alice@example.com")
	want := []string{"alice@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMentions = %v, want %v", got, want)
	}
}

func TestParseMentionsIgnoresNonEmailAt(t *testing.T) {
	got := parseMentions("the meeting @ 3pm, see @handle for details")
	if len(got) != 0 {
		t.Fatalf("parseMentions = %v, want empty (no real email present)", got)
	}
}

func TestMentionsUser(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		email string
		want  bool
	}{
		{"real match", "hey @alice@example.com", "alice@example.com", true},
		{"case insensitive", "hey @Alice@Example.com", "alice@example.com", true},
		{"no match", "hey @bob@example.com", "alice@example.com", false},
		{"empty email never matches", "hey @alice@example.com", "", false},
		{"no mentions at all", "just some text", "alice@example.com", false},
	}
	for _, tt := range tests {
		if got := MentionsUser(tt.text, tt.email); got != tt.want {
			t.Errorf("%s: mentionsUser(%q, %q) = %v, want %v", tt.name, tt.text, tt.email, got, tt.want)
		}
	}
}

func TestCommentSegmentsNoMentions(t *testing.T) {
	got := CommentSegments("plain text, nothing special", nil)
	want := []CommentSegment{{Text: "plain text, nothing special"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsSingleMentionMidText(t *testing.T) {
	got := CommentSegments("hey @alice@example.com take a look", nil)
	want := []CommentSegment{
		{Text: "hey "},
		{Text: "@alice@example.com", Kind: SegMentionEmail},
		{Text: " take a look"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsMentionAtStartAndEnd(t *testing.T) {
	got := CommentSegments("@alice@example.com and @bob@example.com", nil)
	want := []CommentSegment{
		{Text: "@alice@example.com", Kind: SegMentionEmail},
		{Text: " and "},
		{Text: "@bob@example.com", Kind: SegMentionEmail},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsEmptyText(t *testing.T) {
	got := CommentSegments("", nil)
	want := []CommentSegment{{Text: ""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsMeAndHere(t *testing.T) {
	got := CommentSegments("cc @me and @here please", nil)
	want := []CommentSegment{
		{Text: "cc "},
		{Text: "@me", Kind: SegMentionMe},
		{Text: " and "},
		{Text: "@here", Kind: SegMentionHere},
		{Text: " please"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsMeDoesNotMisfireInsideALongerWord(t *testing.T) {
	got := CommentSegments("see you at the @meeting", nil)
	want := []CommentSegment{{Text: "see you at the @meeting"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v (no false @me match inside @meeting)", got, want)
	}
}

func TestCommentSegmentsEmailWinsOverMeWhenBothCouldMatch(t *testing.T) {
	// "@me@example.com" is a real email mention (local part "me"), not
	// "@me" followed by literal text "@example.com" -- richPattern's
	// own doc comment explains why listing the email alternative first
	// makes this the actual outcome.
	got := CommentSegments("ping @me@example.com", nil)
	want := []CommentSegment{
		{Text: "ping "},
		{Text: "@me@example.com", Kind: SegMentionEmail},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsRefResolvesAgainstOneBasedCommentPosition(t *testing.T) {
	comments := []Comment{{ID: "c1"}, {ID: "c2"}, {ID: "c3"}}
	got := CommentSegments("see #2 for context", comments)
	want := []CommentSegment{
		{Text: "see "},
		{Text: "#2", Kind: SegRef, RefTarget: "c2"},
		{Text: " for context"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsRefOutOfRangeFallsBackToPlainText(t *testing.T) {
	// Falls back to a plain (Kind: SegPlain) segment carrying the
	// original "#99" text, same as any other unresolved construct in
	// this file -- still split from its neighbors at the regex match's
	// own boundaries (three segments, not one merged "see #99 for
	// context"), since adjacent plain-Kind segments render identically
	// either way and CommentSegments doesn't bother re-merging them.
	comments := []Comment{{ID: "c1"}}
	got := CommentSegments("see #99 for context", comments)
	want := []CommentSegment{
		{Text: "see "},
		{Text: "#99"},
		{Text: " for context"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsRefWithNilCommentsFallsBackToPlainText(t *testing.T) {
	got := CommentSegments("see #1 for context", nil)
	want := []CommentSegment{
		{Text: "see "},
		{Text: "#1"},
		{Text: " for context"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsBoldItalicStrikethrough(t *testing.T) {
	got := CommentSegments("this is **bold**, this is _italic_, this is ~~struck~~", nil)
	want := []CommentSegment{
		{Text: "this is "},
		{Text: "bold", Kind: SegBold},
		{Text: ", this is "},
		{Text: "italic", Kind: SegItalic},
		{Text: ", this is "},
		{Text: "struck", Kind: SegStrike},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsMarkdownLink(t *testing.T) {
	got := CommentSegments("see [the spec](https://example.com/spec) for details", nil)
	want := []CommentSegment{
		{Text: "see "},
		{Text: "the spec", Kind: SegLink, Href: "https://example.com/spec"},
		{Text: " for details"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsBareURLAutoLinksAndTrimsTrailingPunctuation(t *testing.T) {
	got := CommentSegments("visit https://example.com/path. thanks", nil)
	want := []CommentSegment{
		{Text: "visit "},
		{Text: "https://example.com/path", Kind: SegLink, Href: "https://example.com/path"},
		{Text: ". thanks"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestMentionsUserMatchesMeAndHereForAnySignedInViewer(t *testing.T) {
	if !MentionsUser("cc @me", "alice@example.com") {
		t.Fatalf("@me should mention any signed-in viewer")
	}
	if !MentionsUser("cc @here", "bob@example.com") {
		t.Fatalf("@here should mention any signed-in viewer")
	}
	if MentionsUser("cc @me", "") {
		t.Fatalf("@me should never match with nobody signed in")
	}
}
