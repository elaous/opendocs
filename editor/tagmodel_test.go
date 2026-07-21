package editor

import (
	"strings"
	"testing"
)

func TestAddDocumentTagDedupesTrimsAndSkipsEmpty(t *testing.T) {
	d := newTestDoc("x")
	d.AddDocumentTag("  Work  ")
	d.AddDocumentTag("Draft")
	d.AddDocumentTag("Work") // exact duplicate after trim -- no-op
	d.AddDocumentTag("   ")  // whitespace-only -- no-op
	d.AddDocumentTag("")     // empty -- no-op

	want := []string{"Work", "Draft"}
	if len(d.Tags) != len(want) {
		t.Fatalf("d.Tags = %v, want %v", d.Tags, want)
	}
	for i, w := range want {
		if d.Tags[i] != w {
			t.Fatalf("d.Tags = %v, want %v", d.Tags, want)
		}
	}
}

func TestRemoveDocumentTag(t *testing.T) {
	d := newTestDoc("x")
	d.AddDocumentTag("Work")
	d.AddDocumentTag("Draft")

	d.RemoveDocumentTag("Work")
	if len(d.Tags) != 1 || d.Tags[0] != "Draft" {
		t.Fatalf("d.Tags = %v, want [Draft]", d.Tags)
	}

	d.RemoveDocumentTag("NotThere") // no-op
	if len(d.Tags) != 1 || d.Tags[0] != "Draft" {
		t.Fatalf("removing an absent tag changed d.Tags: %v", d.Tags)
	}
}

func TestSetDocumentTagsParsesCommaSeparatedTrimmedDeduped(t *testing.T) {
	d := newTestDoc("x")
	d.SetDocumentTags(" Work ,Draft, Work,, 2026 ")
	want := []string{"Work", "Draft", "2026"}
	if len(d.Tags) != len(want) {
		t.Fatalf("d.Tags = %v, want %v", d.Tags, want)
	}
	for i, w := range want {
		if d.Tags[i] != w {
			t.Fatalf("d.Tags = %v, want %v", d.Tags, want)
		}
	}
}

func TestSetDocumentTagsEmptyStringClearsAll(t *testing.T) {
	d := newTestDoc("x")
	d.AddDocumentTag("Work")
	d.SetDocumentTags("")
	if len(d.Tags) != 0 {
		t.Fatalf("d.Tags = %v, want empty", d.Tags)
	}
}

func TestSetBlockTagAppliesAcrossSelectionSpan(t *testing.T) {
	d := newTestDoc("first\nsecond\nthird")
	// Select from inside "first" to inside "second", spanning blocks 0
	// and 1 but not block 2 ("third").
	d.Anchor, d.Cursor = 2, 8

	d.SetBlockTag("Chapter 1")
	if got := d.BlockTagAt(0); got != "Chapter 1" {
		t.Fatalf("blockTagAt(0) = %q, want %q", got, "Chapter 1")
	}
	if got := d.BlockTagAt(1); got != "Chapter 1" {
		t.Fatalf("blockTagAt(1) = %q, want %q", got, "Chapter 1")
	}
	if got := d.BlockTagAt(2); got != "" {
		t.Fatalf("blockTagAt(2) = %q, want empty (outside the selection span)", got)
	}
}

func TestSetBlockTagTrimsAndEmptyClears(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 0, 0

	d.SetBlockTag("  Notes  ")
	if got := d.BlockTagAt(0); got != "Notes" {
		t.Fatalf("blockTagAt(0) = %q, want %q", got, "Notes")
	}

	d.SetBlockTag("")
	if got := d.BlockTagAt(0); got != "" {
		t.Fatalf("blockTagAt(0) = %q, want empty after clearing", got)
	}
}

func TestClearBlockTagAndOutOfRangeNoOp(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 0, 0
	d.SetBlockTag("Notes")

	d.ClearBlockTag(0)
	if got := d.BlockTagAt(0); got != "" {
		t.Fatalf("blockTagAt(0) = %q, want empty after clearBlockTag", got)
	}

	d.ClearBlockTag(-1)            // no-op, must not panic
	d.ClearBlockTag(len(d.Blocks)) // no-op, must not panic
}

func TestBlockTagAtOutOfRangeReturnsEmpty(t *testing.T) {
	d := newTestDoc("hello")
	if got := d.BlockTagAt(-1); got != "" {
		t.Fatalf("blockTagAt(-1) = %q, want empty", got)
	}
	if got := d.BlockTagAt(len(d.Blocks)); got != "" {
		t.Fatalf("blockTagAt(len(Blocks)) = %q, want empty", got)
	}
}

func TestTagsRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello\nworld")
	d.AddDocumentTag("Work")
	d.AddDocumentTag("Draft")
	d.Cursor, d.Anchor = 0, 0
	d.SetBlockTag("Intro")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if !strings.Contains(data, `"tags":`) {
		t.Fatalf("marshaled output missing tags field: %s", data)
	}

	got, err := UnmarshalDocument(data, "replica")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "Work" || got.Tags[1] != "Draft" {
		t.Fatalf("got.Tags = %v, want [Work Draft]", got.Tags)
	}
	if got.BlockTagAt(0) != "Intro" {
		t.Fatalf("got.blockTagAt(0) = %q, want %q", got.BlockTagAt(0), "Intro")
	}
}

func TestTagsOmittedFromJSONWhenUnused(t *testing.T) {
	d := newTestDoc("just some plain text")
	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, `"tags":`) {
		t.Fatalf("marshaled output has a tags field for a document that never used one: %s", data)
	}
}
