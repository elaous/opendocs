package main

import "testing"

func TestDocumentTitleUsesFirstNonEmptyLine(t *testing.T) {
	d := newDocument()
	d.newlineSmart() // blank first line
	d.insert("  Hello there  ")
	if got, want := documentTitle(d), "Hello there"; got != want {
		t.Fatalf("documentTitle() = %q, want %q", got, want)
	}
}

func TestDocumentTitleEmptyDocumentIsUntitled(t *testing.T) {
	d := newDocument()
	if got, want := documentTitle(d), "Untitled"; got != want {
		t.Fatalf("documentTitle() = %q, want %q", got, want)
	}
}

func TestDocumentTitleWhitespaceOnlyIsUntitled(t *testing.T) {
	d := newDocument()
	d.insert("   ")
	if got, want := documentTitle(d), "Untitled"; got != want {
		t.Fatalf("documentTitle() = %q, want %q", got, want)
	}
}

func TestDocumentTitleTruncatesLongFirstLine(t *testing.T) {
	long := ""
	for i := 0; i < documentTitleMaxRunes+20; i++ {
		long += "a"
	}
	d := newTestDoc(long)
	got := documentTitle(d)
	gotRunes := []rune(got)
	if len(gotRunes) != documentTitleMaxRunes+1 { // +1 for the trailing ellipsis
		t.Fatalf("documentTitle() length = %d, want %d", len(gotRunes), documentTitleMaxRunes+1)
	}
	if gotRunes[len(gotRunes)-1] != '…' {
		t.Fatalf("documentTitle() = %q, want it to end with an ellipsis", got)
	}
}

func TestSummarizeDocumentParsesTitleFromSavedBytes(t *testing.T) {
	d := newTestDoc("My Document")
	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	meta := StorageMeta{ID: "abc", UpdatedAt: "2026-01-01T00:00:00Z", Size: len(data)}
	got := summarizeDocument(meta, []byte(data))
	want := documentSummary{ID: "abc", Title: "My Document", UpdatedAt: "2026-01-01T00:00:00Z", Size: len(data)}
	if got != want {
		t.Fatalf("summarizeDocument() = %+v, want %+v", got, want)
	}
}

func TestSummarizeDocumentCorruptDataFallsBackToUntitled(t *testing.T) {
	meta := StorageMeta{ID: "bad", Size: 3}
	got := summarizeDocument(meta, []byte("not json"))
	if got.Title != "Untitled" {
		t.Fatalf("summarizeDocument().Title = %q, want %q", got.Title, "Untitled")
	}
	if got.ID != "bad" {
		t.Fatalf("summarizeDocument().ID = %q, want %q", got.ID, "bad")
	}
}

func TestSortDocumentSummariesOrdersNewestFirst(t *testing.T) {
	summaries := []documentSummary{
		{ID: "b", UpdatedAt: "2026-01-01T00:00:00Z"},
		{ID: "a", UpdatedAt: "2026-06-01T00:00:00Z"},
		{ID: "c", UpdatedAt: ""},
	}
	sortDocumentSummaries(summaries)
	want := []string{"a", "b", "c"}
	for i, id := range want {
		if summaries[i].ID != id {
			t.Fatalf("sortDocumentSummaries()[%d].ID = %q, want %q (full: %+v)", i, summaries[i].ID, id, summaries)
		}
	}
}

func TestSortDocumentSummariesTiesFallBackToID(t *testing.T) {
	summaries := []documentSummary{
		{ID: "z", UpdatedAt: ""},
		{ID: "a", UpdatedAt: ""},
		{ID: "m", UpdatedAt: ""},
	}
	sortDocumentSummaries(summaries)
	want := []string{"a", "m", "z"}
	for i, id := range want {
		if summaries[i].ID != id {
			t.Fatalf("sortDocumentSummaries()[%d].ID = %q, want %q", i, summaries[i].ID, id)
		}
	}
}

func TestNewDocumentIDIsUniqueAndPrefixed(t *testing.T) {
	a, b := newDocumentID(), newDocumentID()
	if a == b {
		t.Fatalf("newDocumentID() returned the same ID twice: %q", a)
	}
	for _, id := range []string{a, b} {
		if len(id) < 4 || id[:3] != "doc" {
			t.Fatalf("newDocumentID() = %q, want it prefixed with %q", id, "doc")
		}
	}
}

func TestFormatByteSize(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
	}
	for _, c := range cases {
		if got := formatByteSize(c.n); got != c.want {
			t.Errorf("formatByteSize(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestDocumentManagerMetaText(t *testing.T) {
	if got, want := documentManagerMetaText(documentSummary{Size: 512}), "512 B"; got != want {
		t.Fatalf("documentManagerMetaText() = %q, want %q", got, want)
	}
	s := documentSummary{Size: 2048, UpdatedAt: "2026-01-01T00:00:00Z"}
	if got, want := documentManagerMetaText(s), "2026-01-01T00:00:00Z · 2.0 KB"; got != want {
		t.Fatalf("documentManagerMetaText() = %q, want %q", got, want)
	}
}
