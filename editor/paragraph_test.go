package main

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

	if got := d.styleForBlock(0).LineHeightMultiplier; got != 1.2 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier = %v, want the style's own 1.2 with no override", got)
	}

	d.Blocks[0].LineHeightMultiplier = 3
	if got := d.styleForBlock(0).LineHeightMultiplier; got != 3 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier = %v, want the block's own override (3) to win over the style's 1.2", got)
	}

	d.Blocks[0].LineHeightMultiplier = 0
	if got := d.styleForBlock(0).LineHeightMultiplier; got != 1.2 {
		t.Fatalf("styleForBlock(0).LineHeightMultiplier after clearing = %v, want it to fall back to the style's own 1.2", got)
	}
}

func TestStyleForBlockMergesIndentExtraOverride(t *testing.T) {
	d := newTestDoc("one")
	if got := d.styleForBlock(0).IndentExtra; got != 0 {
		t.Fatalf("styleForBlock(0).IndentExtra = %v, want 0 (Normal has none)", got)
	}
	d.Blocks[0].IndentExtra = 40
	if got := d.styleForBlock(0).IndentExtra; got != 40 {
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

	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := unmarshalDocument(data, "replica-para")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].LineHeightMultiplier != 1.5 || got.Blocks[0].IndentExtra != 40 {
		t.Fatalf("Blocks[0] after round trip = %+v, want LineHeightMultiplier 1.5, IndentExtra 40", got.Blocks[0])
	}
	if got.Blocks[1].LineHeightMultiplier != 0 || got.Blocks[1].IndentExtra != 0 {
		t.Fatalf("Blocks[1] after round trip = %+v, want both overrides at their zero value", got.Blocks[1])
	}
}
