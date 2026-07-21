package editor

import "testing"

func TestBulletSymbolForLevelFallsBackToConfigDefaultAtLevelZero(t *testing.T) {
	d := newTestDoc("- item")
	cfg := AppConfig{DefaultBulletSymbol: "-"}
	if got, want := BulletSymbolForLevel(d, cfg, 0), "-"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 0, no override) = %q, want %q (the config default)", got, want)
	}
}

func TestBulletSymbolForLevelCyclesBuiltinsPastLevelZero(t *testing.T) {
	d := newTestDoc("- item")
	cfg := DefaultConfig()
	if got, want := BulletSymbolForLevel(d, cfg, 1), "◦"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 1, no override) = %q, want %q", got, want)
	}
	if got, want := BulletSymbolForLevel(d, cfg, 2), "▪"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 2, no override) = %q, want %q", got, want)
	}
	// Level 3 wraps back around to the hollow bullet (level 1's own
	// glyph), not "•" (level 0's, which nesting never reuses) and not
	// an out-of-range index.
	if got, want := BulletSymbolForLevel(d, cfg, 3), "◦"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 3, no override) = %q, want %q (wraps back to level 1's own glyph)", got, want)
	}
}

func TestBulletSymbolForLevelPrefersDocumentOverride(t *testing.T) {
	d := newTestDoc("- item")
	d.BulletSymbols = []string{"1)", "", "*"}
	cfg := DefaultConfig()
	if got, want := BulletSymbolForLevel(d, cfg, 0), "1)"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 0, custom override) = %q, want %q", got, want)
	}
	// An empty entry (never customized, or explicitly cleared) falls
	// through to the same default an absent entry would.
	if got, want := BulletSymbolForLevel(d, cfg, 1), "◦"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 1, empty override) = %q, want %q (falls back to the built-in)", got, want)
	}
	if got, want := BulletSymbolForLevel(d, cfg, 2), "*"; got != want {
		t.Fatalf("bulletSymbolForLevel(level 2, custom override) = %q, want %q", got, want)
	}
}

func TestIncreaseDecreaseBulletLevelOnlyAffectBulletItems(t *testing.T) {
	d := newTestDoc("- one\ntwo")
	d.Blocks[0].Kind = BlockBulletItem
	d.Cursor, d.Anchor = 0, d.Len() // spans both blocks

	d.IncreaseBulletLevel()
	if got := d.Blocks[0].Level; got != 1 {
		t.Fatalf("Blocks[0].Level after Increase = %v, want 1", got)
	}
	if got := d.Blocks[1].Level; got != 0 {
		t.Fatalf("Blocks[1].Level (a plain paragraph) after Increase = %v, want 0 (untouched)", got)
	}

	d.IncreaseBulletLevel()
	if got := d.Blocks[0].Level; got != 2 {
		t.Fatalf("Blocks[0].Level after a second Increase = %v, want 2 (compounds)", got)
	}

	d.DecreaseBulletLevel()
	if got := d.Blocks[0].Level; got != 1 {
		t.Fatalf("Blocks[0].Level after Decrease = %v, want 1", got)
	}
}

func TestDecreaseBulletLevelClampsAtZero(t *testing.T) {
	d := newTestDoc("- item")
	d.Blocks[0].Kind = BlockBulletItem
	d.DecreaseBulletLevel()
	if got := d.Blocks[0].Level; got != 0 {
		t.Fatalf("Blocks[0].Level after Decrease from 0 = %v, want 0 (clamped, not negative)", got)
	}
}

func TestIncreaseBulletLevelClampsAtMax(t *testing.T) {
	d := newTestDoc("- item")
	d.Blocks[0].Kind = BlockBulletItem
	d.Blocks[0].Level = MaxBulletLevel
	d.IncreaseBulletLevel()
	if got := d.Blocks[0].Level; got != MaxBulletLevel {
		t.Fatalf("Blocks[0].Level after Increase from maxBulletLevel = %v, want %v (clamped)", got, MaxBulletLevel)
	}
}

func TestBulletLevelAndSymbolsRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("one\ntwo")
	d.Blocks[0].Kind = BlockBulletItem
	d.Blocks[0].Level = 2
	d.BulletSymbols = []string{"1)", "", "*"}

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-bullet")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].Level != 2 {
		t.Fatalf("Blocks[0].Level after round trip = %v, want 2", got.Blocks[0].Level)
	}
	if got.Blocks[1].Level != 0 {
		t.Fatalf("Blocks[1].Level after round trip = %v, want 0 (untouched)", got.Blocks[1].Level)
	}
	if len(got.BulletSymbols) != 3 || got.BulletSymbols[0] != "1)" || got.BulletSymbols[1] != "" || got.BulletSymbols[2] != "*" {
		t.Fatalf("BulletSymbols after round trip = %v, want [1) \"\" *]", got.BulletSymbols)
	}
}
