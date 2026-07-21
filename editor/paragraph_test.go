package editor

import "testing"

func TestSetBlockLineHeightMultiplierSpansSelectionOnly(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Anchor, d.Cursor = 0, 7 // spans "one" and "two", not "three"

	d.SetBlockLineHeightMultiplier(2)

	if got := d.Blocks[0].LineHeightMultiplier; got != 2 {
		t.Fatalf("Blocks[0].LineHeightMultiplier = %v, want 2", got)
	}
	if got := d.Blocks[1].LineHeightMultiplier; got != 2 {
		t.Fatalf("Blocks[1].LineHeightMultiplier = %v, want 2", got)
	}
	if got := d.Blocks[2].LineHeightMultiplier; got != 0 {
		t.Fatalf("Blocks[2].LineHeightMultiplier = %v, want 0 (outside the selection)", got)
	}
}

func TestSetBlockLineHeightMultiplierNoSelectionAffectsOnlyCursorsBlock(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Cursor, d.Anchor = 5, 5 // inside "two", no selection

	d.SetBlockLineHeightMultiplier(1.5)

	if got := d.Blocks[1].LineHeightMultiplier; got != 1.5 {
		t.Fatalf("Blocks[1].LineHeightMultiplier = %v, want 1.5 (the block the cursor was in)", got)
	}
	if got := d.Blocks[0].LineHeightMultiplier; got != 0 {
		t.Fatalf("Blocks[0].LineHeightMultiplier = %v, want 0 (untouched)", got)
	}
}

func TestStyleForBlockMergesLineHeightMultiplierOverride(t *testing.T) {
	d := newTestDoc("one\ntwo")
	// A custom style with its own line-height multiplier.
	d.SetStyle("Wide", Style{FontSizeMultiplier: 1, LineHeightMultiplier: 1.2})
	d.Blocks[0].StyleName = "Wide"

	if got := d.StyleForBlock(0).LineHeightMultiplier; got != 1.2 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier = %v, want the style's own 1.2 with no override", got)
	}

	d.Blocks[0].LineHeightMultiplier = 3
	if got := d.StyleForBlock(0).LineHeightMultiplier; got != 3 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier = %v, want the block's own override (3) to win over the style's 1.2", got)
	}

	d.Blocks[0].LineHeightMultiplier = 0
	if got := d.StyleForBlock(0).LineHeightMultiplier; got != 1.2 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier after clearing = %v, want it to fall back to the style's own 1.2", got)
	}
}

func TestStyleForBlockMergesIndentExtraOverride(t *testing.T) {
	d := newTestDoc("one")
	if got := d.StyleForBlock(0).IndentExtra; got != 0 {
		t.Fatalf("styleForBlock(0).IndentExtra = %v, want 0 (Normal has none)", got)
	}
	d.Blocks[0].IndentExtra = 40
	if got := d.StyleForBlock(0).IndentExtra; got != 40 {
		t.Fatalf("styleForBlock(0).IndentExtra = %v, want the block's own override (40)", got)
	}
}

func TestIncreaseDecreaseBlockIndentStepFromCurrentEffectiveValue(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Cursor, d.Anchor = 0, 0 // inside "one"

	d.IncreaseBlockIndent()
	if got := d.Blocks[0].IndentExtra; got != indentStepPx {
		t.Fatalf("Blocks[0].IndentExtra after one Increase = %v, want %v", got, indentStepPx)
	}
	d.IncreaseBlockIndent()
	if got := d.Blocks[0].IndentExtra; got != 2*indentStepPx {
		t.Fatalf("Blocks[0].IndentExtra after two Increases = %v, want %v (stepping compounds)", got, 2*indentStepPx)
	}
	if got := d.Blocks[1].IndentExtra; got != 0 {
		t.Fatalf("Blocks[1].IndentExtra = %v, want 0 (untouched, cursor was in block 0)", got)
	}

	d.DecreaseBlockIndent()
	if got := d.Blocks[0].IndentExtra; got != indentStepPx {
		t.Fatalf("Blocks[0].IndentExtra after Decrease = %v, want %v", got, indentStepPx)
	}
}

func TestDecreaseBlockIndentClampsAtZero(t *testing.T) {
	d := newTestDoc("one")
	d.DecreaseBlockIndent()
	if got := d.Blocks[0].IndentExtra; got != 0 {
		t.Fatalf("Blocks[0].IndentExtra after Decrease from 0 = %v, want 0 (clamped, not negative)", got)
	}
}

func TestBlockParagraphOverridesRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Blocks[0].LineHeightMultiplier = 1.5
	d.Blocks[0].IndentExtra = 40
	d.Blocks[0].IndentRight = 30
	d.Blocks[0].SpaceBefore = 16
	d.Blocks[0].FirstLineIndent = 24

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-para")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].LineHeightMultiplier != 1.5 || got.Blocks[0].IndentExtra != 40 || got.Blocks[0].IndentRight != 30 ||
		got.Blocks[0].SpaceBefore != 16 || got.Blocks[0].FirstLineIndent != 24 {
		t.Fatalf("Blocks[0] after round trip = %+v, want LineHeightMultiplier 1.5, IndentExtra 40, IndentRight 30, SpaceBefore 16, FirstLineIndent 24", got.Blocks[0])
	}
	if got.Blocks[1].LineHeightMultiplier != 0 || got.Blocks[1].IndentExtra != 0 || got.Blocks[1].IndentRight != 0 ||
		got.Blocks[1].SpaceBefore != 0 || got.Blocks[1].FirstLineIndent != 0 {
		t.Fatalf("Blocks[1] after round trip = %+v, want every override at its zero value", got.Blocks[1])
	}
}

func TestStyleForBlockMergesIndentRightOverride(t *testing.T) {
	d := newTestDoc("one")
	if got := d.StyleForBlock(0).IndentRight; got != 0 {
		t.Fatalf("styleForBlock(0).IndentRight = %v, want 0 (Normal has none)", got)
	}
	d.Blocks[0].IndentRight = 40
	if got := d.StyleForBlock(0).IndentRight; got != 40 {
		t.Fatalf("styleForBlock(0).IndentRight = %v, want the block's own override (40)", got)
	}
}

func TestIncreaseDecreaseBlockIndentRightStepFromCurrentEffectiveValue(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Cursor, d.Anchor = 0, 0 // inside "one"

	d.IncreaseBlockIndentRight()
	if got := d.Blocks[0].IndentRight; got != indentStepPx {
		t.Fatalf("Blocks[0].IndentRight after one Increase = %v, want %v", got, indentStepPx)
	}
	d.IncreaseBlockIndentRight()
	if got := d.Blocks[0].IndentRight; got != 2*indentStepPx {
		t.Fatalf("Blocks[0].IndentRight after two Increases = %v, want %v (stepping compounds)", got, 2*indentStepPx)
	}
	if got := d.Blocks[1].IndentRight; got != 0 {
		t.Fatalf("Blocks[1].IndentRight = %v, want 0 (untouched, cursor was in block 0)", got)
	}

	d.DecreaseBlockIndentRight()
	if got := d.Blocks[0].IndentRight; got != indentStepPx {
		t.Fatalf("Blocks[0].IndentRight after Decrease = %v, want %v", got, indentStepPx)
	}
}

func TestDecreaseBlockIndentRightClampsAtZero(t *testing.T) {
	d := newTestDoc("one")
	d.DecreaseBlockIndentRight()
	if got := d.Blocks[0].IndentRight; got != 0 {
		t.Fatalf("Blocks[0].IndentRight after Decrease from 0 = %v, want 0 (clamped, not negative)", got)
	}
}

func TestCurrentBlockFormatReflectsIndentRight(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Anchor, d.Cursor = 0, 0
	d.IncreaseBlockIndentRight()

	got := d.CurrentBlockFormat()
	if !got.IndentRight.OK || got.IndentRight.Value != indentStepPx {
		t.Fatalf("currentBlockFormat().IndentRight = %+v, want OK true Value %v", got.IndentRight, indentStepPx)
	}

	d.Anchor, d.Cursor = 0, d.Len() // spans both blocks -- block 1 never got the override
	got = d.CurrentBlockFormat()
	if got.IndentRight.OK {
		t.Fatalf("currentBlockFormat().IndentRight across differing blocks = %+v, want OK false (mixed)", got.IndentRight)
	}
}

func TestSetBlockSpaceBeforeSpansSelectionOnly(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Anchor, d.Cursor = 0, 7 // spans "one" and "two", not "three"

	d.SetBlockSpaceBefore(16)

	if got := d.Blocks[0].SpaceBefore; got != 16 {
		t.Fatalf("Blocks[0].SpaceBefore = %v, want 16", got)
	}
	if got := d.Blocks[1].SpaceBefore; got != 16 {
		t.Fatalf("Blocks[1].SpaceBefore = %v, want 16", got)
	}
	if got := d.Blocks[2].SpaceBefore; got != 0 {
		t.Fatalf("Blocks[2].SpaceBefore = %v, want 0 (outside the selection)", got)
	}

	d.SetBlockSpaceBefore(0)
	if got := d.Blocks[0].SpaceBefore; got != 0 {
		t.Fatalf("Blocks[0].SpaceBefore after clearing = %v, want 0", got)
	}
}

func TestSetBlockFirstLineIndentSetsAndClears(t *testing.T) {
	d := newTestDoc("one")
	d.SetBlockFirstLineIndent(24)
	if got := d.Blocks[0].FirstLineIndent; got != 24 {
		t.Fatalf("Blocks[0].FirstLineIndent = %v, want 24", got)
	}
	// Negative -- a hanging indent -- is a legitimate, explicitly
	// supported value, not something that should get clamped to 0 the
	// way IndentExtra's own Increase/Decrease buttons clamp.
	d.SetBlockFirstLineIndent(-24)
	if got := d.Blocks[0].FirstLineIndent; got != -24 {
		t.Fatalf("Blocks[0].FirstLineIndent = %v, want -24 (hanging indent)", got)
	}
	d.SetBlockFirstLineIndent(0)
	if got := d.Blocks[0].FirstLineIndent; got != 0 {
		t.Fatalf("Blocks[0].FirstLineIndent after clearing = %v, want 0", got)
	}
}

func TestStyleForBlockMergesSpaceBeforeAndFirstLineIndentOverrides(t *testing.T) {
	d := newTestDoc("one")
	d.SetStyle("Boxed", Style{FontSizeMultiplier: 1, LineHeightMultiplier: 1, SpaceBefore: 10, FirstLineIndent: 5})
	d.Blocks[0].StyleName = "Boxed"

	if got := d.StyleForBlock(0).SpaceBefore; got != 10 {
		t.Fatalf("styleForBlock(0).SpaceBefore = %v, want the style's own 10 with no override", got)
	}
	if got := d.StyleForBlock(0).FirstLineIndent; got != 5 {
		t.Fatalf("styleForBlock(0).FirstLineIndent = %v, want the style's own 5 with no override", got)
	}

	d.Blocks[0].SpaceBefore = 30
	d.Blocks[0].FirstLineIndent = -15
	if got := d.StyleForBlock(0).SpaceBefore; got != 30 {
		t.Fatalf("styleForBlock(0).SpaceBefore = %v, want the block's own override (30) to win over the style's 10", got)
	}
	if got := d.StyleForBlock(0).FirstLineIndent; got != -15 {
		t.Fatalf("styleForBlock(0).FirstLineIndent = %v, want the block's own override (-15) to win over the style's 5", got)
	}

	d.Blocks[0].SpaceBefore = 0
	d.Blocks[0].FirstLineIndent = 0
	if got := d.StyleForBlock(0).SpaceBefore; got != 10 {
		t.Fatalf("styleForBlock(0).SpaceBefore after clearing = %v, want it to fall back to the style's own 10", got)
	}
	if got := d.StyleForBlock(0).FirstLineIndent; got != 5 {
		t.Fatalf("styleForBlock(0).FirstLineIndent after clearing = %v, want it to fall back to the style's own 5", got)
	}
}

func TestCurrentBlockFormatReflectsSpaceBeforeAndFirstLineIndent(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Anchor, d.Cursor = 0, 0
	d.SetBlockSpaceBefore(16)
	d.SetBlockFirstLineIndent(24)

	got := d.CurrentBlockFormat()
	if !got.SpaceBefore.OK || got.SpaceBefore.Value != 16 {
		t.Fatalf("currentBlockFormat().SpaceBefore = %+v, want OK true Value 16", got.SpaceBefore)
	}
	if !got.FirstLineIndent.OK || got.FirstLineIndent.Value != 24 {
		t.Fatalf("currentBlockFormat().FirstLineIndent = %+v, want OK true Value 24", got.FirstLineIndent)
	}

	d.Anchor, d.Cursor = 0, d.Len() // spans both blocks -- block 1 never got either override
	got = d.CurrentBlockFormat()
	if got.SpaceBefore.OK {
		t.Fatalf("currentBlockFormat().SpaceBefore across differing blocks = %+v, want OK false (mixed)", got.SpaceBefore)
	}
	if got.FirstLineIndent.OK {
		t.Fatalf("currentBlockFormat().FirstLineIndent across differing blocks = %+v, want OK false (mixed)", got.FirstLineIndent)
	}
}
