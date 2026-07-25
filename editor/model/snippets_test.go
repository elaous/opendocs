package model

import "testing"

func TestInsertSnippetConvertsAnEmptyParagraphInPlace(t *testing.T) {
	s, ok := SnippetByID("block-quote")
	if !ok {
		t.Fatal(`SnippetByID("block-quote") not found`)
	}
	d := newDocument() // one empty paragraph block
	InsertSnippet(d, s)

	// 2 snippet lines + trailing paragraph.
	if got, want := len(d.Blocks), len(s.Lines)+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	for i, l := range s.Lines {
		if got := d.Blocks[i].Kind; got != l.Kind {
			t.Errorf("Blocks[%d].Kind = %v, want %v", i, got, l.Kind)
		}
	}
	if got := d.Blocks[len(s.Lines)].Kind; got != BlockParagraph {
		t.Fatalf("trailing block Kind = %v, want BlockParagraph", got)
	}
	lines := d.LogicalLines()
	if got, want := len(lines), len(s.Lines)+1; got != want {
		t.Fatalf("len(logical lines) = %d, want %d", got, want)
	}
	if got, want := d.TextRange(lines[0].Start, lines[0].End), s.Lines[0].Text; got != want {
		t.Errorf("first line text = %q, want %q", got, want)
	}
	if got, want := d.TextRange(lines[1].Start, lines[1].End), s.Lines[1].Text; got != want {
		t.Errorf("second line text = %q, want %q", got, want)
	}
	if got := d.TextRange(lines[2].Start, lines[2].End); got != "" {
		t.Errorf("trailing line text = %q, want empty", got)
	}
	assertBlocksInvariant(t, d)
}

func TestInsertSnippetSplitsANonEmptyLine(t *testing.T) {
	s, ok := SnippetByID("dictionary-entry")
	if !ok {
		t.Fatal(`SnippetByID("dictionary-entry") not found`)
	}
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // between "hello" and " world"
	InsertSnippet(d, s)

	// blocks: 0="hello" (unchanged), 1,2=snippet lines, 3=" world" (unchanged).
	// No separate trailing paragraph here -- the suffix itself already
	// provides continuation content, exactly matching InsertTable's own
	// TestInsertTableSplitsANonEmptyLine shape.
	if got, want := len(d.Blocks), 1+len(s.Lines)+1; got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("first block Kind = %v, want BlockParagraph", d.Blocks[0].Kind)
	}
	for i, l := range s.Lines {
		if got := d.Blocks[1+i].Kind; got != l.Kind {
			t.Errorf("Blocks[%d].Kind = %v, want %v", 1+i, got, l.Kind)
		}
	}
	lastIdx := 1 + len(s.Lines)
	if d.Blocks[lastIdx].Kind != BlockParagraph {
		t.Fatalf("last block Kind = %v, want BlockParagraph", d.Blocks[lastIdx].Kind)
	}
	lines := d.LogicalLines()
	if got, want := d.TextRange(lines[0].Start, lines[0].End), "hello"; got != want {
		t.Fatalf("first block text = %q, want %q", got, want)
	}
	if got, want := d.TextRange(lines[1].Start, lines[1].End), s.Lines[0].Text; got != want {
		t.Fatalf("first snippet line text = %q, want %q", got, want)
	}
	if got, want := d.TextRange(lines[2].Start, lines[2].End), s.Lines[1].Text; got != want {
		t.Fatalf("second snippet line text = %q, want %q", got, want)
	}
	if got, want := d.TextRange(lines[lastIdx].Start, lines[lastIdx].End), " world"; got != want {
		t.Fatalf("last block text = %q, want %q (preserved, not merged into snippet)", got, want)
	}
	assertBlocksInvariant(t, d)
}

func TestInsertSnippetEveryBuiltinSnippetRoundTrips(t *testing.T) {
	for _, s := range BuiltinSnippets {
		s := s
		t.Run(s.ID, func(t *testing.T) {
			if s.Name == "" {
				t.Fatal("snippet has no Name")
			}
			if len(s.Lines) == 0 {
				t.Fatal("snippet has no Lines")
			}
			d := newTestDoc("hello world")
			d.Cursor, d.Anchor = 5, 5
			InsertSnippet(d, s)
			if got, want := len(d.Blocks), 1+len(s.Lines)+1; got != want {
				t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
			}
			if got, want := len(d.LogicalLines()), len(d.Blocks); got != want {
				t.Fatalf("len(logical lines) = %d, want %d", got, want)
			}
			assertBlocksInvariant(t, d)
		})
	}
}

func TestSnippetByIDUnknownReturnsFalse(t *testing.T) {
	if _, ok := SnippetByID("does-not-exist"); ok {
		t.Fatal(`SnippetByID("does-not-exist") returned ok=true`)
	}
}
