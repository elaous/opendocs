package model

import (
	"strings"
	"testing"
)

func TestMarkdownShortcutDollarDollarConvertsToFormula(t *testing.T) {
	d := newDocument()
	d.Insert("$$ ") // the triggering space must already be inserted (see TryMarkdownShortcut's own doc comment)
	d.Cursor, d.Anchor = 3, 3

	if !d.TryMarkdownShortcut(' ') {
		t.Fatalf("TryMarkdownShortcut should fire for the \"$$\" prefix")
	}
	if got := d.Blocks[0].Kind; got != BlockFormula {
		t.Fatalf("Blocks[0].Kind = %v, want BlockFormula", got)
	}
	if got := d.String(); got != "" {
		t.Fatalf("the \"$$ \" trigger text should be consumed, got text = %q", got)
	}
}

func TestMarkdownShortcutDollarDollarDoesNotFireMidLine(t *testing.T) {
	d := newDocument()
	d.Insert("x = $$ ")
	d.Cursor, d.Anchor = d.Len(), d.Len()

	if d.TryMarkdownShortcut(' ') {
		t.Fatalf("TryMarkdownShortcut should not fire when \"$$\" isn't the whole line so far")
	}
	if got := d.Blocks[0].Kind; got != BlockParagraph {
		t.Fatalf("Blocks[0].Kind = %v, want unchanged BlockParagraph", got)
	}
}

func TestInsertFormulaConvertsTheCursorsCurrentLine(t *testing.T) {
	d := newTestDoc("E = mc^2")
	d.Cursor, d.Anchor = 4, 4

	d.InsertFormula()

	if got := d.Blocks[0].Kind; got != BlockFormula {
		t.Fatalf("Blocks[0].Kind = %v, want BlockFormula", got)
	}
	if got := d.String(); got != "E = mc^2" {
		t.Fatalf("InsertFormula should leave the line's own text untouched, got %q", got)
	}
	if got := len(d.Blocks); got != 1 {
		t.Fatalf("InsertFormula should not split the line or add a trailing paragraph, got %d blocks", got)
	}
	if got := len(d.LogicalLines()); got != len(d.Blocks) {
		t.Fatalf("len(logicalLines()) = %d != len(Blocks) = %d, the invariant must hold", got, len(d.Blocks))
	}
}

func TestInsertFormulaIsANoOpOnATableCell(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	d.Cursor, d.Anchor = 0, 0 // inside the one cell

	d.InsertFormula()

	if got := d.Blocks[0].Kind; got != BlockTableCell {
		t.Fatalf("InsertFormula should not convert a table cell, got Kind = %v", got)
	}
}

func TestBlockFormulaStringAndParseRoundTrip(t *testing.T) {
	if got := BlockFormula.String(); got != "formula" {
		t.Fatalf("BlockFormula.String() = %q, want %q", got, "formula")
	}
	if got := parseBlockKind("formula"); got != BlockFormula {
		t.Fatalf("parseBlockKind(formula) = %v, want BlockFormula", got)
	}
}

func TestFontForBlockFormulaIsItalicSerif(t *testing.T) {
	font := FontFor(BlockFormula, NormalStyle(), CharFormat{})
	if !containsAll(font, "italic", "serif") {
		t.Fatalf("FontFor(BlockFormula, ...) = %q, want it to mention both italic and serif", font)
	}
	// Explicit character formatting still wins the family, the same
	// cascade every other BlockKind's own intrinsic default respects.
	overridden := FontFor(BlockFormula, NormalStyle(), CharFormat{FontFamily: "Georgia"})
	if !strings.Contains(overridden, "Georgia") {
		t.Fatalf("FontFor(BlockFormula, ... FontFamily: Georgia) = %q, want the explicit family to win", overridden)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}
