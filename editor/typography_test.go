package editor

import (
	"strings"
	"testing"
)

func TestFontForExplicitSizeOverridesStyleSize(t *testing.T) {
	// A per-character FontSize replaces the style-derived size outright
	// -- 24px means 24px even inside a Heading 1 (whose style would say
	// fontSize*1.6 = 25.6px).
	got := fontFor(BlockHeading1, builtinStyles["Heading 1"], charFormat{FontSize: 24})
	if !strings.Contains(got, px(24)) {
		t.Fatalf("fontFor(heading1, Heading 1, {FontSize: 24}) = %q, want the explicit 24px, not the style-derived size", got)
	}

	// Superscript's shrink applies on top of the explicit size, same as
	// it does on top of a style-derived one.
	sup := fontFor(BlockParagraph, normalStyle(), charFormat{FontSize: 20, Superscript: true})
	if !strings.Contains(sup, px(20*0.65)) {
		t.Fatalf("fontFor with FontSize 20 + Superscript = %q, want %vpx", sup, 20*0.65)
	}
}

func TestFontForExplicitFamilyWinsOverDefaultsAndCode(t *testing.T) {
	got := fontFor(BlockParagraph, normalStyle(), charFormat{FontFamily: "serif"})
	if !strings.Contains(got, "serif") || strings.Contains(got, "sans-serif") {
		t.Fatalf("fontFor(paragraph, Normal, {FontFamily: serif}) = %q, want serif instead of the sans-serif default", got)
	}

	// Most-specific wins: an explicit family overrides even BlockCode's
	// Kind-intrinsic monospace.
	code := fontFor(BlockCode, normalStyle(), charFormat{FontFamily: "serif"})
	if !strings.Contains(code, "serif") || strings.Contains(code, "monospace") {
		t.Fatalf("fontFor(code, Normal, {FontFamily: serif}) = %q, want the explicit family to win over code's monospace", code)
	}

	// With no explicit family, code keeps its monospace.
	plainCode := fontFor(BlockCode, normalStyle(), charFormat{})
	if !strings.Contains(plainCode, "monospace") {
		t.Fatalf("fontFor(code, Normal, {}) = %q, want monospace", plainCode)
	}
}

func TestCSSFontFamilyQuotesNamesWithSpaces(t *testing.T) {
	if got := cssFontFamily("Lora"); got != "Lora" {
		t.Fatalf("cssFontFamily(Lora) = %q, want it bare", got)
	}
	if got := cssFontFamily("sans-serif"); got != "sans-serif" {
		t.Fatalf("cssFontFamily(sans-serif) = %q, generic families must stay unquoted", got)
	}
	if got := cssFontFamily("Source Serif"); got != `"Source Serif"` {
		t.Fatalf("cssFontFamily(Source Serif) = %q, want it quoted", got)
	}
}

func TestRowHeightForLineGrowsWithOversizedRunsOnly(t *testing.T) {
	normal := normalStyle()
	if got, want := rowHeightForLine(normal, 0), lineHeight; got != want {
		t.Fatalf("rowHeightForLine(Normal, no overrides) = %v, want plain %v", got, want)
	}
	// A larger explicit size grows the row proportionally
	// (lineHeight/fontSize keeps the default height-to-size ratio).
	if got, want := rowHeightForLine(normal, 32), 32*(lineHeight/fontSize); got != want {
		t.Fatalf("rowHeightForLine(Normal, 32) = %v, want %v", got, want)
	}
	// A smaller one never shrinks the row below the style's own height.
	if got, want := rowHeightForLine(normal, 10), lineHeight; got != want {
		t.Fatalf("rowHeightForLine(Normal, 10) = %v, want the style height %v (never shrink)", got, want)
	}
	// A heading whose style height already exceeds the scaled override
	// keeps the style height.
	h1 := builtinStyles["Heading 1"]
	if got, want := rowHeightForLine(h1, 20), lineHeightFor(h1); got != want {
		t.Fatalf("rowHeightForLine(Heading 1, 20) = %v, want the style's own %v", got, want)
	}
}

func TestMaxFontSizeByLineScansEachLineIndependently(t *testing.T) {
	d := newTestDoc("small\nbig\nplain")
	// Give one character of "big" (line 1) an explicit 32px.
	d.setSelectionFontSize(7, 8, 32)
	// And "small" (line 0) a 12px run.
	d.setSelectionFontSize(0, 5, 12)

	got := d.maxFontSizeByLine()
	if len(got) != 3 {
		t.Fatalf("maxFontSizeByLine returned %d entries, want 3", len(got))
	}
	if got[0] != 12 || got[1] != 32 || got[2] != 0 {
		t.Fatalf("maxFontSizeByLine = %v, want [12 32 0]", got)
	}
}

func TestSetSelectionFontSizeAndFamilySetAndClear(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	d.setSelectionFontSizeAllCursors(24)
	d.setSelectionFontFamilyAllCursors("Lora")
	if f := d.fmtAt(0); f.FontSize != 24 || f.FontFamily != "Lora" {
		t.Fatalf("fmtAt(0) after set = %+v, want FontSize 24, FontFamily Lora", f)
	}
	if f := d.fmtAt(6); f.FontSize != 0 || f.FontFamily != "" {
		t.Fatalf("fmtAt(6) outside the selection = %+v, want untouched", f)
	}

	// Zero/empty clear the overrides -- a set, not a toggle.
	d.setSelectionFontSizeAllCursors(0)
	d.setSelectionFontFamilyAllCursors("")
	if f := d.fmtAt(0); f.FontSize != 0 || f.FontFamily != "" {
		t.Fatalf("fmtAt(0) after clear = %+v, want both overrides gone", f)
	}
}

func TestFontSizeAndFamilyRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("typography")
	d.setSelectionFontSize(0, 4, 24)
	d.setSelectionFontFamily(0, 4, "Lora")

	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := unmarshalDocument(data, "replica-typo")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if f := got.fmtAt(0); f.FontSize != 24 || f.FontFamily != "Lora" {
		t.Fatalf("fmtAt(0) after round trip = %+v, want FontSize 24, FontFamily Lora", f)
	}
	if f := got.fmtAt(5); f.FontSize != 0 || f.FontFamily != "" {
		t.Fatalf("fmtAt(5) after round trip = %+v, want no overrides", f)
	}

	// A document that never used the overrides omits them from the JSON
	// entirely, keeping older saves byte-compatible.
	plain := newTestDoc("no typography here")
	data, err = marshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, "fontSize") || strings.Contains(data, "fontFamily") {
		t.Fatalf("marshalDocument output includes font override fields for a document that never used them: %s", data)
	}
}

func TestRowHeightAtReflectsOversizedRun(t *testing.T) {
	d := newTestDoc("normal line\nbig line")
	d.setSelectionFontSize(12, 15, 32) // "big"

	if got, want := d.rowHeightAt(0), lineHeight; got != want {
		t.Fatalf("rowHeightAt(0) = %v, want the plain %v", got, want)
	}
	if got, want := d.rowHeightAt(13), 32*(lineHeight/fontSize); got != want {
		t.Fatalf("rowHeightAt(13) = %v, want the grown %v", got, want)
	}
}
