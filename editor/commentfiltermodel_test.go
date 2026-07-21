package editor

import "testing"

func testComments() []Comment {
	return []Comment{
		{ID: "c1", Author: "Alice", Text: "looks good", Resolved: false},
		{ID: "c2", Author: "Bob", Text: "please fix this", Resolved: true},
		{ID: "c3", Author: "Alice", Text: "hey @carol@example.com can you check?", Resolved: false},
		{ID: "c4", Author: "Carol", Text: "done, cc @alice@example.com", Resolved: true},
	}
}

func idsOf(comments []Comment) []string {
	ids := make([]string, len(comments))
	for i, c := range comments {
		ids[i] = c.ID
	}
	return ids
}

func TestFilterCommentsAll(t *testing.T) {
	got := idsOf(filterComments(testComments(), commentFilterAll, ""))
	want := []string{"c1", "c2", "c3", "c4"}
	if len(got) != len(want) {
		t.Fatalf("filterComments(all) = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filterComments(all) = %v, want %v", got, want)
		}
	}
}

func TestFilterCommentsResolved(t *testing.T) {
	got := idsOf(filterComments(testComments(), commentFilterResolved, ""))
	want := []string{"c2", "c4"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("filterComments(resolved) = %v, want %v", got, want)
	}
}

func TestFilterCommentsOpen(t *testing.T) {
	got := idsOf(filterComments(testComments(), commentFilterOpen, ""))
	want := []string{"c1", "c3"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("filterComments(open) = %v, want %v", got, want)
	}
}

func TestFilterCommentsToMe(t *testing.T) {
	got := idsOf(filterComments(testComments(), commentFilterToMe, "carol@example.com"))
	want := []string{"c3"}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("filterComments(tome, carol@example.com) = %v, want %v", got, want)
	}
}

func TestFilterCommentsToMeWithNoSignedInUser(t *testing.T) {
	got := filterComments(testComments(), commentFilterToMe, "")
	if len(got) != 0 {
		t.Fatalf("filterComments(tome, \"\") = %v, want empty (nobody signed in)", got)
	}
}

func TestFilterCommentsUnrecognizedFilterActsLikeAll(t *testing.T) {
	got := filterComments(testComments(), "bogus", "")
	if len(got) != 4 {
		t.Fatalf("filterComments(bogus) = %v, want all 4 comments", got)
	}
}

func TestFilterCommentsEmptyInput(t *testing.T) {
	got := filterComments(nil, commentFilterAll, "")
	if len(got) != 0 {
		t.Fatalf("filterComments(nil) = %v, want empty", got)
	}
}
