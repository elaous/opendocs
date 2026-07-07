package main

import "testing"

func TestResolveStyleFallsBackFromOverrideToBuiltinToNormal(t *testing.T) {
	d := newDocument()

	// A built-in name with no override resolves to the built-in table.
	if got := d.resolveStyle("Heading 1"); got != builtinStyles["Heading 1"] {
		t.Fatalf("resolveStyle(Heading 1) = %+v, want the built-in", got)
	}

	// An unrecognized name (never defined, no built-in) falls back to Normal.
	if got := d.resolveStyle("Nonexistent Style"); got != normalStyle() {
		t.Fatalf("resolveStyle(Nonexistent Style) = %+v, want Normal", got)
	}

	// A document-level override wins over the built-in of the same name.
	custom := Style{Name: "Heading 1", FontSizeMultiplier: 9}
	d.Styles = map[string]Style{"Heading 1": custom}
	if got := d.resolveStyle("Heading 1"); got != custom {
		t.Fatalf("resolveStyle(Heading 1) after override = %+v, want %+v", got, custom)
	}
}

func TestDefaultStyleNameForKindMatchesHeadingsElseNormal(t *testing.T) {
	cases := map[BlockKind]string{
		BlockHeading1:     "Heading 1",
		BlockHeading2:     "Heading 2",
		BlockHeading3:     "Heading 3",
		BlockParagraph:    "Normal",
		BlockBulletItem:   "Normal",
		BlockNumberedItem: "Normal",
		BlockQuote:        "Normal",
		BlockCode:         "Normal",
	}
	for kind, want := range cases {
		if got := defaultStyleNameForKind(kind); got != want {
			t.Fatalf("defaultStyleNameForKind(%v) = %q, want %q", kind, got, want)
		}
	}
}

func TestStyleForBlockUsesExplicitNameOrKindDefault(t *testing.T) {
	d := newTestDoc("a\nb")
	d.Blocks[0].Kind = BlockHeading2 // no explicit StyleName -> defaults to "Heading 2"
	d.Blocks[1].StyleName = "Title"  // explicit, overriding whatever its Kind would imply

	if got := d.styleForBlock(0); got != builtinStyles["Heading 2"] {
		t.Fatalf("styleForBlock(0) = %+v, want Heading 2 (from Kind, no explicit StyleName)", got)
	}
	if got := d.styleForBlock(1); got != builtinStyles["Title"] {
		t.Fatalf("styleForBlock(1) = %+v, want Title (explicit StyleName)", got)
	}
}

func TestStyleForBlockOutOfRangeFallsBackToNormal(t *testing.T) {
	d := newDocument()
	if got := d.styleForBlock(99); got != normalStyle() {
		t.Fatalf("styleForBlock(99) (out of range) = %+v, want Normal", got)
	}
}

func TestEffectiveStyleCascadesCharacterStyleOntoBlockStyle(t *testing.T) {
	d := newTestDoc("plain link text")
	d.Blocks[0].StyleName = "Heading 2" // bold, from the block style
	// Apply the Link character style (underline) to "link", indices 6-9.
	c := d.buf.At(7)
	c.Fmt.StyleName = "Link"
	d.buf.Set(7, c)

	plain := d.effectiveStyle(0, 0) // outside the Link run
	if plain.Underline {
		t.Fatalf("effectiveStyle outside the Link run should not be underlined, got %+v", plain)
	}
	if !plain.Bold {
		t.Fatalf("effectiveStyle should still carry the block style's own Bold, got %+v", plain)
	}

	linked := d.effectiveStyle(0, 7) // inside the Link run
	if !linked.Underline {
		t.Fatalf("effectiveStyle inside the Link run should be underlined (cascaded from the Link character style), got %+v", linked)
	}
	if !linked.Bold {
		t.Fatalf("effectiveStyle inside the Link run should still carry the block style's own Bold (cascade, not replace), got %+v", linked)
	}
}

func TestStylesRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("styled text")
	d.Blocks[0].StyleName = "Subtitle"
	d.Styles = map[string]Style{"Custom": {Name: "Custom", FontSizeMultiplier: 3, Bold: true}}
	c := d.buf.At(0)
	c.Fmt.StyleName = "Link"
	d.buf.Set(0, c)

	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := unmarshalDocument(data, "replica-styles")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}

	if got.Blocks[0].StyleName != "Subtitle" {
		t.Fatalf("BlockMeta.StyleName didn't round-trip: got %q, want %q", got.Blocks[0].StyleName, "Subtitle")
	}
	if got.fmtAt(0).StyleName != "Link" {
		t.Fatalf("charFormat.StyleName didn't round-trip: got %q, want %q", got.fmtAt(0).StyleName, "Link")
	}
	if custom, ok := got.Styles["Custom"]; !ok || custom.FontSizeMultiplier != 3 || !custom.Bold {
		t.Fatalf("document.Styles didn't round-trip: got %+v, ok=%v", custom, ok)
	}
}

func TestSetBlockStyleNoSelectionAffectsOnlyCursorsBlock(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Cursor, d.Anchor = 5, 5 // inside "two", no selection

	d.SetBlockStyle("Heading 2")

	if got := d.Blocks[1].StyleName; got != "Heading 2" {
		t.Fatalf("Blocks[1].StyleName = %q, want %q (the block the cursor was in)", got, "Heading 2")
	}
	if got := d.Blocks[0].StyleName; got != "" {
		t.Fatalf("Blocks[0].StyleName = %q, want empty (untouched)", got)
	}
	if got := d.Blocks[2].StyleName; got != "" {
		t.Fatalf("Blocks[2].StyleName = %q, want empty (untouched)", got)
	}
}

func TestSetBlockStyleWithSelectionAppliesToEverySpannedBlockOnly(t *testing.T) {
	d := newTestDoc("one\ntwo\nthree")
	d.Anchor, d.Cursor = 0, 7 // spans "one" and "two", not "three"

	d.SetBlockStyle("Title")

	if got := d.Blocks[0].StyleName; got != "Title" {
		t.Fatalf("Blocks[0].StyleName = %q, want %q", got, "Title")
	}
	if got := d.Blocks[1].StyleName; got != "Title" {
		t.Fatalf("Blocks[1].StyleName = %q, want %q", got, "Title")
	}
	if got := d.Blocks[2].StyleName; got != "" {
		t.Fatalf("Blocks[2].StyleName = %q, want empty (outside the selection)", got)
	}
}

func TestToggleCharacterStyleAllCursorsAppliesThenClears(t *testing.T) {
	d := newTestDoc("plain link text")
	d.Anchor, d.Cursor = 6, 10 // "link"

	d.toggleCharacterStyleAllCursors("Link")
	for i := 6; i < 10; i++ {
		if got := d.fmtAt(i).StyleName; got != "Link" {
			t.Fatalf("fmtAt(%d).StyleName = %q after applying, want %q", i, got, "Link")
		}
	}
	if got := d.fmtAt(0).StyleName; got != "" {
		t.Fatalf("fmtAt(0).StyleName = %q, want empty (outside the selection)", got)
	}

	// Toggling again over the same (still-selected) range clears it.
	d.toggleCharacterStyleAllCursors("Link")
	for i := 6; i < 10; i++ {
		if got := d.fmtAt(i).StyleName; got != "" {
			t.Fatalf("fmtAt(%d).StyleName = %q after re-toggling, want empty", i, got)
		}
	}
}

func TestStylesOmittedFromSaveWhenNeverCustomized(t *testing.T) {
	d := newTestDoc("plain document, no styles ever touched")

	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if got := data; len(got) > 0 {
		for _, sub := range []string{`"styles"`, `"styleName"`} {
			if containsSubstring(got, sub) {
				t.Fatalf("marshalDocument output includes %s for a document that never touched styles: %s", sub, got)
			}
		}
	}
}
