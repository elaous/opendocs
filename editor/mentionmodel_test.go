package editor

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
	got := CommentSegments("plain text, nothing special")
	want := []commentSegment{{Text: "plain text, nothing special"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsSingleMentionMidText(t *testing.T) {
	got := CommentSegments("hey @alice@example.com take a look")
	want := []commentSegment{
		{Text: "hey "},
		{Text: "@alice@example.com", IsMention: true},
		{Text: " take a look"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsMentionAtStartAndEnd(t *testing.T) {
	got := CommentSegments("@alice@example.com and @bob@example.com")
	want := []commentSegment{
		{Text: "@alice@example.com", IsMention: true},
		{Text: " and "},
		{Text: "@bob@example.com", IsMention: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}

func TestCommentSegmentsEmptyText(t *testing.T) {
	got := CommentSegments("")
	want := []commentSegment{{Text: ""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commentSegments = %+v, want %+v", got, want)
	}
}
