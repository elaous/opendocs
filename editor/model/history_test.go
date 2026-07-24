package model

import (
	"strings"
	"testing"
)

func mustMarshal(t *testing.T, d *Document) string {
	t.Helper()
	s, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	return s
}

func TestDescribeChangeEmptyPrevIsStartedDocument(t *testing.T) {
	if got := DescribeChange("", "anything"); got != "Started document" {
		t.Fatalf("DescribeChange(\"\", ...) = %q, want %q", got, "Started document")
	}
}

func TestDescribeChangeInvalidJSONFallsBackGracefully(t *testing.T) {
	if got := DescribeChange("not json", "also not json"); got != "Edited document" {
		t.Fatalf("DescribeChange(invalid, invalid) = %q, want %q", got, "Edited document")
	}
}

func TestDescribeChangeTypedCharacters(t *testing.T) {
	d := newTestDoc("hello")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 5, 5
	d.Insert(" world")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Typed 6 characters"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeTypedSingleCharacterIsSingular(t *testing.T) {
	d := newTestDoc("hi")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 2, 2
	d.Insert("!")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Typed 1 character"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeDeletedCharacters(t *testing.T) {
	d := newTestDoc("hello world")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 5, 11
	d.Insert("")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Deleted 6 characters"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeReplacedTextSameLength(t *testing.T) {
	d := newTestDoc("cat")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 0, 3
	d.Insert("dog")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Replaced text"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeFormatToggle(t *testing.T) {
	d := newTestDoc("hello")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 0, 5
	d.ToggleSelectionFormatAllCursors(FormatBold)
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Applied Bold"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}

	// Toggling it back off should read as removed, not applied.
	prev, next = next, mustMarshal(t, d)
	d.ToggleSelectionFormatAllCursors(FormatBold)
	next = mustMarshal(t, d)
	if got, want := DescribeChange(prev, next), "Removed Bold"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeImageInsertedAndRemoved(t *testing.T) {
	d := newDocument()
	prev := mustMarshal(t, d)
	d.InsertImage("data:image/png;base64,AAAA", 100, 100)
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Inserted an image"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}

	prev = next
	d.Cursor, d.Anchor = 0, 0 // back onto the image block's own line
	d.DeleteImageBlock()
	next = mustMarshal(t, d)
	if got, want := DescribeChange(prev, next), "Removed an image"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeTableInserted(t *testing.T) {
	d := newDocument()
	prev := mustMarshal(t, d)
	d.InsertTable(2, 2)
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Inserted a table"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeBlockKindConversion(t *testing.T) {
	d := newTestDoc("Section")
	prev := mustMarshal(t, d)
	d.Cursor, d.Anchor = 0, 0
	d.Blocks[0].Kind = BlockHeading1
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Changed to a Heading 1"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangePageSizeSetting(t *testing.T) {
	d := newDocument()
	prev := mustMarshal(t, d)
	d.SetPageSize("a4")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Changed page size"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeTagAdded(t *testing.T) {
	d := newDocument()
	prev := mustMarshal(t, d)
	d.Tags = append(d.Tags, "draft")
	next := mustMarshal(t, d)

	if got, want := DescribeChange(prev, next), "Added a tag"; got != want {
		t.Fatalf("DescribeChange = %q, want %q", got, want)
	}
}

func TestDescribeChangeNoRealDifferenceFallsBack(t *testing.T) {
	d := newTestDoc("same")
	s := mustMarshal(t, d)
	if got, want := DescribeChange(s, s), "Edited document"; got != want {
		t.Fatalf("DescribeChange(identical, identical) = %q, want %q", got, want)
	}
}

func TestBlockKindLabelCoversEveryKind(t *testing.T) {
	kinds := []BlockKind{
		BlockParagraph, BlockHeading1, BlockHeading2, BlockHeading3,
		BlockBulletItem, BlockNumberedItem, BlockQuote, BlockCode,
		BlockImage, BlockTableCell,
	}
	for _, k := range kinds {
		if label := blockKindLabel(k); label == "" || !strings.HasPrefix(label, "a") {
			t.Fatalf("blockKindLabel(%v) = %q, want a non-empty \"a ...\"/\"an ...\" phrase", k, label)
		}
	}
}
