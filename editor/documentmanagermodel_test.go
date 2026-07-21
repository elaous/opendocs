package editor

import (
	"strings"
	"testing"

	"github.com/elaous/OnDesign/editor/storage"
)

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
	meta := storage.Meta{ID: "abc", UpdatedAt: "2026-01-01T00:00:00Z", Size: len(data)}
	got := summarizeDocument(meta, []byte(data))
	want := documentSummary{ID: "abc", Title: "My Document", Preview: "My Document", UpdatedAt: "2026-01-01T00:00:00Z", Size: len(data)}
	// documentSummary carries a []string (Tags) since task #83, no
	// longer comparable with != -- compare the fields individually
	// instead (want.Tags is nil here, matched by got.Tags == nil below).
	if got.ID != want.ID || got.Title != want.Title || got.Preview != want.Preview ||
		got.UpdatedAt != want.UpdatedAt || got.Size != want.Size || len(got.Tags) != 0 {
		t.Fatalf("summarizeDocument() = %+v, want %+v", got, want)
	}
}

func TestSummarizeDocumentCorruptDataFallsBackToUntitled(t *testing.T) {
	meta := storage.Meta{ID: "bad", Size: 3}
	got := summarizeDocument(meta, []byte("not json"))
	if got.Title != "Untitled" {
		t.Fatalf("summarizeDocument().Title = %q, want %q", got.Title, "Untitled")
	}
	if got.ID != "bad" {
		t.Fatalf("summarizeDocument().ID = %q, want %q", got.ID, "bad")
	}
}

func TestSortDocumentSummariesByModifiedOrdersNewestFirst(t *testing.T) {
	summaries := []documentSummary{
		{ID: "b", UpdatedAt: "2026-01-01T00:00:00Z"},
		{ID: "a", UpdatedAt: "2026-06-01T00:00:00Z"},
		{ID: "c", UpdatedAt: ""},
	}
	sortDocumentSummariesByModified(summaries)
	want := []string{"a", "b", "c"}
	for i, id := range want {
		if summaries[i].ID != id {
			t.Fatalf("sortDocumentSummariesByModified()[%d].ID = %q, want %q (full: %+v)", i, summaries[i].ID, id, summaries)
		}
	}
}

func TestSortDocumentSummariesByModifiedTiesFallBackToID(t *testing.T) {
	summaries := []documentSummary{
		{ID: "z", UpdatedAt: ""},
		{ID: "a", UpdatedAt: ""},
		{ID: "m", UpdatedAt: ""},
	}
	sortDocumentSummariesByModified(summaries)
	want := []string{"a", "m", "z"}
	for i, id := range want {
		if summaries[i].ID != id {
			t.Fatalf("sortDocumentSummariesByModified()[%d].ID = %q, want %q", i, summaries[i].ID, id)
		}
	}
}

func TestSortDocumentSummariesByNameIsCaseInsensitive(t *testing.T) {
	summaries := []documentSummary{
		{ID: "1", Title: "Banana"},
		{ID: "2", Title: "apple"},
		{ID: "3", Title: "Cherry"},
	}
	sortDocumentSummariesByName(summaries)
	want := []string{"apple", "Banana", "Cherry"}
	for i, title := range want {
		if summaries[i].Title != title {
			t.Fatalf("sortDocumentSummariesByName()[%d].Title = %q, want %q (full: %+v)", i, summaries[i].Title, title, summaries)
		}
	}
}

func TestSortDocumentSummariesByNameTiesFallBackToID(t *testing.T) {
	summaries := []documentSummary{
		{ID: "z", Title: "Same"},
		{ID: "a", Title: "Same"},
	}
	sortDocumentSummariesByName(summaries)
	if summaries[0].ID != "a" || summaries[1].ID != "z" {
		t.Fatalf("sortDocumentSummariesByName() = %+v, want ID a before z", summaries)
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

func TestDocumentPreviewJoinsMultipleLines(t *testing.T) {
	d := newDocument()
	d.insert("first line")
	d.newlineSmart()
	d.insert("second line")
	if got, want := documentPreview(d), "first line\nsecond line"; got != want {
		t.Fatalf("documentPreview() = %q, want %q", got, want)
	}
}

func TestDocumentPreviewSkipsBlankLinesAndMarksImages(t *testing.T) {
	d := newDocument()
	d.insert("first line")
	d.newlineSmart()
	d.newlineSmart() // a blank paragraph in between
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	if got, want := documentPreview(d), "first line\n[Image]"; got != want {
		t.Fatalf("documentPreview() = %q, want %q", got, want)
	}
}

func TestDocumentPreviewCapsLineCount(t *testing.T) {
	d := newDocument()
	for i := 0; i < documentPreviewMaxLines+5; i++ {
		if i > 0 {
			d.newlineSmart()
		}
		d.insert("line")
	}
	got := documentPreview(d)
	if got := len(strings.Split(got, "\n")); got != documentPreviewMaxLines {
		t.Fatalf("documentPreview() has %d lines, want %d", got, documentPreviewMaxLines)
	}
}

func TestDocumentPreviewTruncatesLongContent(t *testing.T) {
	long := ""
	for i := 0; i < documentPreviewMaxRunes+50; i++ {
		long += "a"
	}
	d := newTestDoc(long)
	got := documentPreview(d)
	gotRunes := []rune(got)
	if len(gotRunes) != documentPreviewMaxRunes+1 { // +1 for the trailing ellipsis
		t.Fatalf("documentPreview() length = %d, want %d", len(gotRunes), documentPreviewMaxRunes+1)
	}
	if gotRunes[len(gotRunes)-1] != '…' {
		t.Fatalf("documentPreview() = %q, want it to end with an ellipsis", got)
	}
}

func TestFilterDocumentSummariesMatchesCaseInsensitiveSubstring(t *testing.T) {
	summaries := []documentSummary{
		{ID: "1", Title: "Quarterly Report"},
		{ID: "2", Title: "Grocery List"},
		{ID: "3", Title: "Meeting notes"},
	}
	got := filterDocumentSummaries(summaries, "REPORT")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("filterDocumentSummaries() = %+v, want just the Quarterly Report entry", got)
	}
}

func TestFilterDocumentSummariesEmptyQueryReturnsEverything(t *testing.T) {
	summaries := []documentSummary{{ID: "1", Title: "A"}, {ID: "2", Title: "B"}}
	got := filterDocumentSummaries(summaries, "   ")
	if len(got) != 2 {
		t.Fatalf("filterDocumentSummaries() with a blank query = %+v, want both entries", got)
	}
}

func TestFilterDocumentSummariesNoMatchReturnsEmpty(t *testing.T) {
	summaries := []documentSummary{{ID: "1", Title: "A"}}
	got := filterDocumentSummaries(summaries, "zzz")
	if len(got) != 0 {
		t.Fatalf("filterDocumentSummaries() = %+v, want no matches", got)
	}
}

func TestFilterDocumentSummariesByTagMatchesExactly(t *testing.T) {
	summaries := []documentSummary{
		{ID: "1", Title: "A", Tags: []string{"Work", "Draft"}},
		{ID: "2", Title: "B", Tags: []string{"Personal"}},
		{ID: "3", Title: "C", Tags: nil},
	}
	got := filterDocumentSummariesByTag(summaries, "Work")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("filterDocumentSummariesByTag() = %+v, want just entry 1", got)
	}
}

func TestFilterDocumentSummariesByTagEmptyTagReturnsEverything(t *testing.T) {
	summaries := []documentSummary{{ID: "1", Tags: []string{"Work"}}, {ID: "2"}}
	got := filterDocumentSummariesByTag(summaries, "")
	if len(got) != 2 {
		t.Fatalf("filterDocumentSummariesByTag() with an empty tag = %+v, want both entries", got)
	}
}

func TestFilterDocumentSummariesByTagNoMatchReturnsEmpty(t *testing.T) {
	summaries := []documentSummary{{ID: "1", Tags: []string{"Work"}}}
	got := filterDocumentSummariesByTag(summaries, "Nope")
	if len(got) != 0 {
		t.Fatalf("filterDocumentSummariesByTag() = %+v, want no matches", got)
	}
}

func TestAllDocumentTagsDedupesAndSorts(t *testing.T) {
	summaries := []documentSummary{
		{ID: "1", Tags: []string{"Work", "Zeta"}},
		{ID: "2", Tags: []string{"Work", "Draft"}},
		{ID: "3", Tags: nil},
	}
	got := allDocumentTags(summaries)
	want := []string{"Draft", "Work", "Zeta"}
	if len(got) != len(want) {
		t.Fatalf("allDocumentTags() = %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("allDocumentTags() = %v, want %v", got, want)
		}
	}
}

func TestSummarizeDocumentPopulatesTags(t *testing.T) {
	d := newTestDoc("hello")
	d.AddDocumentTag("Work")
	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got := summarizeDocument(storage.Meta{ID: "abc"}, []byte(data))
	if len(got.Tags) != 1 || got.Tags[0] != "Work" {
		t.Fatalf("summarizeDocument().Tags = %v, want [Work]", got.Tags)
	}
}
