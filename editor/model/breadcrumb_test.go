package model

import "testing"

func TestBreadcrumbEmptyDocumentIsEmpty(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	if path := d.Breadcrumb(); len(path) != 0 {
		t.Fatalf("Breadcrumb() on an empty document = %v, want empty", path)
	}
}

func TestBreadcrumbBeforeAnyHeadingIsEmpty(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("intro")
	d.Cursor = 0
	if path := d.Breadcrumb(); len(path) != 0 {
		t.Fatalf("Breadcrumb() with the cursor before any heading = %v, want empty", path)
	}
}

// TestBreadcrumbNestsThroughMultipleLevels is the exact "How to Write
// > Writing Prologue" scenario: an H1, then an H2 under it, then a
// paragraph the cursor sits in -- both headings should show, deepest
// last.
func TestBreadcrumbNestsThroughMultipleLevels(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("How to Write")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("Writing Prologue")
	d.Blocks[1].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("some body text")
	d.Cursor = d.Len()

	path := d.Breadcrumb()
	if len(path) != 2 {
		t.Fatalf("Breadcrumb() = %v, want 2 entries", path)
	}
	if path[0].Level != 1 || path[0].Text != "How to Write" {
		t.Fatalf("path[0] = %+v, want Level=1 Text=\"How to Write\"", path[0])
	}
	if path[1].Level != 2 || path[1].Text != "Writing Prologue" {
		t.Fatalf("path[1] = %+v, want Level=2 Text=\"Writing Prologue\"", path[1])
	}
}

// TestBreadcrumbPopsBackToASiblingLevel covers a same-or-shallower
// heading ending the previous heading's own scope: H1 > H2 > H2
// (sibling, not nested) should leave only [H1, second H2].
func TestBreadcrumbPopsBackToASiblingLevel(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Book")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("Chapter One")
	d.Blocks[1].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("chapter one text")
	d.NewlineSmart()
	d.Insert("Chapter Two")
	d.Blocks[3].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("chapter two text")
	d.Cursor = d.Len()

	path := d.Breadcrumb()
	if len(path) != 2 {
		t.Fatalf("Breadcrumb() = %v, want 2 entries", path)
	}
	if path[0].Text != "Book" || path[1].Text != "Chapter Two" {
		t.Fatalf("Breadcrumb() = %v, want [Book, Chapter Two] (Chapter One popped as a sibling, not an ancestor)", path)
	}
}

// TestBreadcrumbAtAHeadingItselfIncludesIt covers the cursor sitting
// inside the heading's own text, not just below it.
func TestBreadcrumbAtAHeadingItselfIncludesIt(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.Cursor = 2 // inside "Title" itself

	path := d.Breadcrumb()
	if len(path) != 1 || path[0].Text != "Title" {
		t.Fatalf("Breadcrumb() with the cursor inside the heading = %v, want [Title]", path)
	}
}

// TestBreadcrumbIgnoresExtraCursors confirms multi-cursor scoping: the
// path always reflects the primary Cursor, never ExtraCursors, the
// same "top cursor" precedent Cursors() itself documents (primary
// first, extras after).
func TestBreadcrumbIgnoresExtraCursors(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("intro")
	d.NewlineSmart()
	d.Insert("Title")
	d.Blocks[1].Kind = BlockHeading1
	d.Cursor = 2                                               // primary cursor stays in "intro", before the heading
	d.ExtraCursors = []Cursor{{Pos: d.Len(), Anchor: d.Len()}} // extra cursor sits inside the heading itself

	if path := d.Breadcrumb(); len(path) != 0 {
		t.Fatalf("Breadcrumb() = %v, want empty (ExtraCursors must not affect the path)", path)
	}
}
