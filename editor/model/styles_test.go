package model

import "testing"

func TestResolveStyleFallsBackFromOverrideToBuiltinToNormal(t *testing.T) {
	d := newDocument()

	// A built-in name with no override resolves to the built-in table.
	if got := d.ResolveStyle("Heading 1"); got != builtinStyles["Heading 1"] {
		t.Fatalf("resolveStyle(Heading 1) = %+v, want the built-in", got)
	}

	// An unrecognized name (never defined, no built-in) falls back to Normal.
	if got := d.ResolveStyle("Nonexistent Style"); got != NormalStyle() {
		t.Fatalf("resolveStyle(Nonexistent Style) = %+v, want Normal", got)
	}

	// A document-level override wins over the built-in of the same name.
	custom := Style{Name: "Heading 1", FontSizeMultiplier: 9}
	d.Styles = map[string]Style{"Heading 1": custom}
	if got := d.ResolveStyle("Heading 1"); got != custom {
		t.Fatalf("resolveStyle(Heading 1) after override = %+v, want %+v", got, custom)
	}
}

// TestBuiltinHeadingStylesHaveMatchingOutlineLevels guards the exact
// mapping Document.Outline()/GenerateTableOfContents depend on:
// "Heading N" always carries OutlineLevel N, and every non-heading
// built-in stays at 0 (invisible to Outline/TOC), the same "never
// touched this field" backward-compatible default every other newly
// added Style field already gets.
func TestBuiltinHeadingStylesHaveMatchingOutlineLevels(t *testing.T) {
	headingLevels := map[string]int{
		"Heading 1": 1, "Heading 2": 2, "Heading 3": 3,
		"Heading 4": 4, "Heading 5": 5, "Heading 6": 6,
	}
	for name, want := range headingLevels {
		if got := builtinStyles[name].OutlineLevel; got != want {
			t.Fatalf("builtinStyles[%q].OutlineLevel = %d, want %d", name, got, want)
		}
	}
	for _, name := range []string{"Normal", "Title", "Subtitle", "Link"} {
		if got := builtinStyles[name].OutlineLevel; got != 0 {
			t.Fatalf("builtinStyles[%q].OutlineLevel = %d, want 0 (not a heading)", name, got)
		}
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
		if got := DefaultStyleNameForKind(kind); got != want {
			t.Fatalf("defaultStyleNameForKind(%v) = %q, want %q", kind, got, want)
		}
	}
}

func TestStyleForBlockUsesExplicitNameOrKindDefault(t *testing.T) {
	d := newTestDoc("a\nb")
	d.Blocks[0].Kind = BlockHeading2 // no explicit StyleName -> defaults to "Heading 2"
	d.Blocks[1].StyleName = "Title"  // explicit, overriding whatever its Kind would imply

	if got := d.StyleForBlock(0); got != builtinStyles["Heading 2"] {
		t.Fatalf("styleForBlock(0) = %+v, want Heading 2 (from Kind, no explicit StyleName)", got)
	}
	if got := d.StyleForBlock(1); got != builtinStyles["Title"] {
		t.Fatalf("styleForBlock(1) = %+v, want Title (explicit StyleName)", got)
	}
}

func TestStyleForBlockOutOfRangeFallsBackToNormal(t *testing.T) {
	d := newDocument()
	if got := d.StyleForBlock(99); got != NormalStyle() {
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

	plain := d.EffectiveStyle(0, 0) // outside the Link run
	if plain.Underline {
		t.Fatalf("effectiveStyle outside the Link run should not be underlined, got %+v", plain)
	}
	if !plain.Bold {
		t.Fatalf("effectiveStyle should still carry the block style's own Bold, got %+v", plain)
	}

	linked := d.EffectiveStyle(0, 7) // inside the Link run
	if !linked.Underline {
		t.Fatalf("effectiveStyle inside the Link run should be underlined (cascaded from the Link character style), got %+v", linked)
	}
	if !linked.Bold {
		t.Fatalf("effectiveStyle inside the Link run should still carry the block style's own Bold (cascade, not replace), got %+v", linked)
	}
}

func TestEffectiveStyleCascadesLinkColorOntoBlockStyle(t *testing.T) {
	// Task: link/anchor preview ("Links should be blue like Google
	// Docs") -- EffectiveStyle's own Color merge, the analogous cascade
	// TestEffectiveStyleCascadesCharacterStyleOntoBlockStyle already
	// proves for Bold/Underline, exercised here for Color specifically
	// since it's a *replace* (block.Color = char.Color), not an *OR*
	// the way the boolean fields combine -- a distinct enough merge
	// rule to deserve its own test.
	d := newTestDoc("plain link text")
	c := d.buf.At(7) // inside "link"
	c.Fmt.StyleName = "Link"
	d.buf.Set(7, c)

	plain := d.EffectiveStyle(0, 0) // outside the Link run
	if plain.Color != "" {
		t.Fatalf("effectiveStyle outside the Link run should carry no color override, got %q", plain.Color)
	}

	linked := d.EffectiveStyle(0, 7) // inside the Link run
	if linked.Color != "#1a73e8" {
		t.Fatalf("effectiveStyle inside the Link run should carry the Link style's own color, got %q", linked.Color)
	}
}

func TestStylesRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("styled text")
	d.Blocks[0].StyleName = "Subtitle"
	d.Styles = map[string]Style{"Custom": {Name: "Custom", FontSizeMultiplier: 3, Bold: true}}
	c := d.buf.At(0)
	c.Fmt.StyleName = "Link"
	d.buf.Set(0, c)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-styles")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}

	if got.Blocks[0].StyleName != "Subtitle" {
		t.Fatalf("BlockMeta.StyleName didn't round-trip: got %q, want %q", got.Blocks[0].StyleName, "Subtitle")
	}
	if got.FmtAt(0).StyleName != "Link" {
		t.Fatalf("charFormat.StyleName didn't round-trip: got %q, want %q", got.FmtAt(0).StyleName, "Link")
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
		if got := d.FmtAt(i).StyleName; got != "Link" {
			t.Fatalf("fmtAt(%d).StyleName = %q after applying, want %q", i, got, "Link")
		}
	}
	if got := d.FmtAt(0).StyleName; got != "" {
		t.Fatalf("fmtAt(0).StyleName = %q, want empty (outside the selection)", got)
	}

	// Toggling again over the same (still-selected) range clears it.
	d.toggleCharacterStyleAllCursors("Link")
	for i := 6; i < 10; i++ {
		if got := d.FmtAt(i).StyleName; got != "" {
			t.Fatalf("fmtAt(%d).StyleName = %q after re-toggling, want empty", i, got)
		}
	}
}

func TestSetStyleAddsCustomAndOverridesBuiltin(t *testing.T) {
	d := newDocument()

	// A wholly new custom name.
	d.SetStyle("Pull Quote", Style{FontSizeMultiplier: 1.5, Italic: true})
	got := d.ResolveStyle("Pull Quote")
	want := Style{Name: "Pull Quote", FontSizeMultiplier: 1.5, Italic: true}
	if got != want {
		t.Fatalf("resolveStyle(Pull Quote) = %+v, want %+v", got, want)
	}

	// Overriding a built-in's name in place -- resolveStyle now returns
	// the override instead of builtinStyles' own entry.
	d.SetStyle("Heading 2", Style{FontSizeMultiplier: 3})
	got = d.ResolveStyle("Heading 2")
	want = Style{Name: "Heading 2", FontSizeMultiplier: 3}
	if got != want {
		t.Fatalf("resolveStyle(Heading 2) after override = %+v, want %+v", got, want)
	}
	if got == builtinStyles["Heading 2"] {
		t.Fatal("resolveStyle(Heading 2) still returned the untouched built-in after SetStyle overrode it")
	}
}

func TestSetStyleNamePassedInWinsOverStyleOwnName(t *testing.T) {
	d := newDocument()
	// A caller passing a mismatched s.Name shouldn't be able to store
	// the style under any key but the one explicitly given.
	d.SetStyle("Correct Name", Style{Name: "Wrong Name", FontSizeMultiplier: 1})
	if got := d.Styles["Correct Name"].Name; got != "Correct Name" {
		t.Fatalf("stored style's Name = %q, want it forced to match the SetStyle key %q", got, "Correct Name")
	}
}

func TestDeleteStyleRevertsBuiltinAndRemovesCustom(t *testing.T) {
	d := newDocument()

	d.SetStyle("Heading 3", Style{FontSizeMultiplier: 9})
	d.DeleteStyle("Heading 3")
	if got := d.ResolveStyle("Heading 3"); got != builtinStyles["Heading 3"] {
		t.Fatalf("resolveStyle(Heading 3) after DeleteStyle = %+v, want the built-in restored, got %+v", got, builtinStyles["Heading 3"])
	}

	d.SetStyle("Callout", Style{FontSizeMultiplier: 1.2})
	d.DeleteStyle("Callout")
	if got := d.ResolveStyle("Callout"); got != NormalStyle() {
		t.Fatalf("resolveStyle(Callout) after DeleteStyle = %+v, want Normal (the style no longer exists anywhere)", got)
	}
	for _, n := range d.AllStyleNames() {
		if n == "Callout" {
			t.Fatal("AllStyleNames still lists Callout after it was deleted")
		}
	}
}

func TestAllStyleNamesOrdersBuiltinsFirstThenCustomAlphabetical(t *testing.T) {
	d := newDocument()
	d.SetStyle("Zeta Style", Style{})
	d.SetStyle("Alpha Style", Style{})
	// Overriding a built-in must not duplicate or reorder it.
	d.SetStyle("Normal", Style{FontSizeMultiplier: 1})

	got := d.AllStyleNames()
	wantBuiltins := []string{"Normal", "Title", "Subtitle", "Heading 1", "Heading 2", "Heading 3", "Heading 4", "Heading 5", "Heading 6", "Link"}
	if len(got) != len(wantBuiltins)+2 {
		t.Fatalf("AllStyleNames() = %v, want %d built-ins plus 2 custom names", got, len(wantBuiltins))
	}
	for i, n := range wantBuiltins {
		if got[i] != n {
			t.Fatalf("AllStyleNames()[%d] = %q, want built-in %q in its fixed order", i, got[i], n)
		}
	}
	if got[len(wantBuiltins)] != "Alpha Style" || got[len(wantBuiltins)+1] != "Zeta Style" {
		t.Fatalf("custom names in AllStyleNames() = %v, want [Alpha Style, Zeta Style] (alphabetical)", got[len(wantBuiltins):])
	}
}

func TestIsBuiltinStyleName(t *testing.T) {
	for _, n := range StyleOrder {
		if !IsBuiltinStyleName(n) {
			t.Errorf("isBuiltinStyleName(%q) = false, want true (it's in styleOrder)", n)
		}
	}
	for _, n := range []string{"Pull Quote", "", "normal", "Heading 7"} {
		if IsBuiltinStyleName(n) {
			t.Errorf("isBuiltinStyleName(%q) = true, want false", n)
		}
	}
}

func TestStylesOmittedFromSaveWhenNeverCustomized(t *testing.T) {
	d := newTestDoc("plain document, no styles ever touched")

	data, err := MarshalDocument(d)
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
