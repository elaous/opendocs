package storage

import (
	"testing"
	"time"
)

func TestFormatVersionIDIsFixedWidthAndSortableChronologically(t *testing.T) {
	earlier := time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC)
	later := time.Date(2026, 7, 24, 10, 0, 0, 500, time.UTC)
	a, b := formatVersionID(earlier), formatVersionID(later)
	if len(a) != len(b) {
		t.Fatalf("formatVersionID results have different lengths: %q (%d) vs %q (%d)", a, len(a), b, len(b))
	}
	if !(a < b) {
		t.Fatalf("formatVersionID(earlier) = %q, formatVersionID(later) = %q; want earlier < later lexicographically", a, b)
	}
}

func TestVersionKeyDisambiguatesDocuments(t *testing.T) {
	k1 := versionKey("doc1", "v1")
	k2 := versionKey("doc2", "v1")
	if k1 == k2 {
		t.Fatalf("versionKey(%q, %q) == versionKey(%q, %q); want distinct keys per docID", "doc1", "v1", "doc2", "v1")
	}
}

func TestSortVersionsNewestFirst(t *testing.T) {
	metas := []VersionMeta{
		{ID: "20260724T100000.000000000Z"},
		{ID: "20260724T120000.000000000Z"},
		{ID: "20260724T110000.000000000Z"},
	}
	sortVersionsNewestFirst(metas)
	want := []string{
		"20260724T120000.000000000Z",
		"20260724T110000.000000000Z",
		"20260724T100000.000000000Z",
	}
	for i, m := range metas {
		if m.ID != want[i] {
			t.Fatalf("metas[%d].ID = %q, want %q", i, m.ID, want[i])
		}
	}
}
