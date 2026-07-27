package model

import "testing"

// fixedWidthMeasurer is a fake TextMeasurer for testing
// LayoutDocument without a real canvas: every character measures
// charWidth wide regardless of font -- SetFont is a no-op, just
// recorded so a test can confirm LayoutDocument actually calls it
// (the real font metrics come from there in a genuine backend, but
// this fake doesn't need to vary width by font to prove the layout
// algorithm itself is portable and correct).
type fixedWidthMeasurer struct {
	charWidth float64
	fontCalls int
	lastFont  string
}

func (m *fixedWidthMeasurer) SetFont(font string) {
	m.fontCalls++
	m.lastFont = font
}

func (m *fixedWidthMeasurer) MeasureTextWidth(text string) float64 {
	return float64(len([]rune(text))) * m.charWidth
}

// TestLayoutDocumentPlacesFirstCharacterAtTheContentOrigin proves
// LayoutDocument -- moved here from editor/layout.go in task #107's
// Phase 16 specifically so it's callable without a real wasm Canvas2D
// -- genuinely runs against a portable TextMeasurer, not just that it
// compiles: a fresh document's very first character lands at the
// page's own top-left content origin (EffectiveMarginLeft/Top), on
// page 0.
func TestLayoutDocumentPlacesFirstCharacterAtTheContentOrigin(t *testing.T) {
	d := NewDocumentWithReplica("layout-test")
	d.Insert("Hi")

	m := &fixedWidthMeasurer{charWidth: 10}
	lay := LayoutDocument(m, d)

	if m.fontCalls == 0 {
		t.Fatal("LayoutDocument never called SetFont -- it should measure every character's real font")
	}
	if len(lay.Chars) != d.Len()+1 {
		t.Fatalf("len(lay.Chars) = %d, want %d (one per character plus the trailing caret position)", len(lay.Chars), d.Len()+1)
	}

	first := lay.Chars[0]
	wantX, wantY := d.EffectiveMarginLeft(), d.EffectiveMarginTop()
	if first.Page != 0 {
		t.Fatalf("first character's Page = %d, want 0", first.Page)
	}
	if first.X != wantX {
		t.Fatalf("first character's X = %v, want the page's own left margin %v", first.X, wantX)
	}
	// The document's very first row is an ordinary text row (rh <=
	// LineHeight), the case FrameTopBaseline returns frameY unchanged
	// for (task #159) -- so the baseline itself, not just its row box,
	// should land exactly on the page's own top margin.
	if first.Y != wantY {
		t.Fatalf("first character's Y (baseline) = %v, want the page's own top margin %v", first.Y, wantY)
	}

	second := lay.Chars[1]
	if second.X <= first.X {
		t.Fatalf("second character's X = %v, want strictly greater than the first's %v (fixedWidthMeasurer reports non-zero width)", second.X, first.X)
	}
}

// TestLayoutDocumentWrapsOntoANewRowWhenTextOverflowsTheColumn proves
// the real word-wrap logic runs against a portable TextMeasurer: text
// wide enough to overflow the page's own content width lands on more
// than one visual Line.
func TestLayoutDocumentWrapsOntoANewRowWhenTextOverflowsTheColumn(t *testing.T) {
	d := NewDocumentWithReplica("layout-wrap-test")
	w, _ := d.PageDimensions()
	contentWidth := w - d.EffectiveMarginLeft() - d.EffectiveMarginRight()

	// A single unbroken run of "word " repeated enough times to exceed
	// contentWidth at 10px/char (fixedWidthMeasurer below) -- wide
	// enough to force at least one wrap regardless of the page's own
	// real dimensions.
	charsToOverflow := int(contentWidth/10) + 20
	text := ""
	for len(text) < charsToOverflow {
		text += "word "
	}
	d.Insert(text)

	lay := LayoutDocument(&fixedWidthMeasurer{charWidth: 10}, d)
	if lay.Lines < 2 {
		t.Fatalf("Lines = %d, want at least 2 (the inserted text should have wrapped onto a new row)", lay.Lines)
	}
}
