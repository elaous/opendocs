package editor

import "testing"

func TestCurrentFormatNoSelectionEmptyDocument(t *testing.T) {
	d := newTestDoc("")
	got := d.currentFormat()
	if got.Bold.OK || got.FontFamily.OK || got.Color.OK {
		t.Fatalf("currentFormat() on an empty document = %+v, want every field mixed/unset", got)
	}
}

func TestCurrentFormatNoSelectionReflectsCharacterToTheLeft(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, formatBold) // "hello" bold
	d.Anchor, d.Cursor = 5, 5                 // no selection, cursor right after "hello"

	got := d.currentFormat()
	if !got.Bold.OK || !got.Bold.Value {
		t.Fatalf("currentFormat().Bold = %+v, want OK true Value true (typing here inherits from the left)", got.Bold)
	}

	d.Anchor, d.Cursor = 6, 6 // cursor after the space, before "world" (not bold)
	got = d.currentFormat()
	if !got.Bold.OK || got.Bold.Value {
		t.Fatalf("currentFormat().Bold at pos 6 = %+v, want OK true Value false", got.Bold)
	}
}

func TestCurrentFormatUniformSelection(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, formatBold) // "hello" bold
	d.Anchor, d.Cursor = 0, 5

	got := d.currentFormat()
	if !got.Bold.OK || !got.Bold.Value {
		t.Fatalf("currentFormat().Bold = %+v, want OK true Value true", got.Bold)
	}
	if !got.Italic.OK || got.Italic.Value {
		t.Fatalf("currentFormat().Italic = %+v, want OK true Value false (uniformly off)", got.Italic)
	}
}

func TestCurrentFormatMixedSelectionIsBlank(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, formatBold) // only "hello" is bold
	d.Anchor, d.Cursor = 0, 11                // whole string: mixed Bold

	got := d.currentFormat()
	if got.Bold.OK {
		t.Fatalf("currentFormat().Bold over a mixed selection = %+v, want OK false", got.Bold)
	}
	if got.Bold.Value != false {
		t.Fatalf("currentFormat().Bold.Value for a mixed result = %v, want the zero value", got.Bold.Value)
	}
}

func TestCurrentFormatColorFontFamilyMixedAndUniform(t *testing.T) {
	d := newTestDoc("abcd")
	d.setSelectionColor(0, 2, "#ff0000")
	d.setSelectionFontFamily(0, 4, "Georgia")

	d.Anchor, d.Cursor = 0, 2
	got := d.currentFormat()
	if !got.Color.OK || got.Color.Value != "#ff0000" {
		t.Fatalf("currentFormat().Color over uniform \"ab\" = %+v, want OK true Value #ff0000", got.Color)
	}
	if !got.FontFamily.OK || got.FontFamily.Value != "Georgia" {
		t.Fatalf("currentFormat().FontFamily over uniform \"ab\" = %+v, want OK true Value Georgia", got.FontFamily)
	}

	d.Anchor, d.Cursor = 0, 4
	got = d.currentFormat()
	if got.Color.OK {
		t.Fatalf("currentFormat().Color over \"abcd\" (only \"ab\" colored) = %+v, want OK false (mixed)", got.Color)
	}
	if !got.FontFamily.OK || got.FontFamily.Value != "Georgia" {
		t.Fatalf("currentFormat().FontFamily over \"abcd\" (all Georgia) = %+v, want OK true Value Georgia", got.FontFamily)
	}
}

func TestCurrentBlockFormatUniformAcrossOneBlock(t *testing.T) {
	d := newTestDoc("hello")
	d.Anchor, d.Cursor = 0, 0
	d.SetBlockLineHeightMultiplier(1.5)

	got := d.currentBlockFormat()
	if !got.LineHeightMultiplier.OK || got.LineHeightMultiplier.Value != 1.5 {
		t.Fatalf("currentBlockFormat().LineHeightMultiplier = %+v, want OK true Value 1.5", got.LineHeightMultiplier)
	}
	if !got.StyleName.OK || got.StyleName.Value != "Normal" {
		t.Fatalf("currentBlockFormat().StyleName = %+v, want OK true Value Normal (resolved default)", got.StyleName)
	}
}

func TestCurrentBlockFormatMixedAcrossDifferingBlocks(t *testing.T) {
	d := newTestDoc("first\nsecond")
	// "first" is line 0, "second" is line 1 -- give them different
	// styles so a selection spanning both is mixed.
	d.Anchor, d.Cursor = 0, 0
	d.SetBlockStyle("Heading 1")
	d.Anchor, d.Cursor = len("first")+1, len("first")+1
	d.SetBlockStyle("Normal")

	d.Anchor, d.Cursor = 0, d.Len() // selection spans both blocks
	got := d.currentBlockFormat()
	if got.StyleName.OK {
		t.Fatalf("currentBlockFormat().StyleName across differing blocks = %+v, want OK false (mixed)", got.StyleName)
	}
}

func TestCurrentBlockFormatResolvesDefaultStyleNameForKind(t *testing.T) {
	d := newTestDoc("heading text")
	d.Anchor, d.Cursor = 0, 0
	d.Blocks[0].Kind = BlockHeading2 // raw StyleName left "" -- resolves via Kind

	got := d.currentBlockFormat()
	if !got.StyleName.OK || got.StyleName.Value != "Heading 2" {
		t.Fatalf("currentBlockFormat().StyleName for an unstyled BlockHeading2 = %+v, want OK true Value \"Heading 2\"", got.StyleName)
	}
}

func TestSpannedBlockRangeDoesNotCollapseExtraCursors(t *testing.T) {
	d := newTestDoc("hello world")
	d.ExtraCursors = []cursor{{Anchor: 6, Pos: 6}}

	d.currentBlockFormat() // must not mutate cursor state

	if len(d.ExtraCursors) != 1 {
		t.Fatalf("ExtraCursors after currentBlockFormat() = %d, want 1 (unchanged -- spannedBlockRange must not collapse cursors)", len(d.ExtraCursors))
	}
}
