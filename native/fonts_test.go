package native

import (
	"bytes"
	"image"
	"testing"

	"gioui.org/font"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"
)

// TestEmbeddedFontCollectionReturnsAllThreeLoraFaces proves
// EmbeddedFontCollection's own real shape: exactly the three Lora faces
// fonts.go's own doc comment describes (normal, bold, italic -- no
// bold-italic, mirroring the web build's own real gap), all under the
// same "Lora" Typeface a document's real FontFamily field would name --
// filtered out of the collection's own fourth, non-Lora face (Material
// Symbols Outlined, task #107's own later addition), which this test
// isn't about.
func TestEmbeddedFontCollectionReturnsAllThreeLoraFaces(t *testing.T) {
	var faces []font.FontFace
	for _, f := range EmbeddedFontCollection() {
		if f.Font.Typeface == loraTypeface {
			faces = append(faces, f)
		}
	}
	if len(faces) != 3 {
		t.Fatalf("EmbeddedFontCollection() returned %d Lora faces, want 3", len(faces))
	}
	seen := map[[2]bool]bool{} // [bold, italic]
	for _, f := range faces {
		if f.Face == nil {
			t.Fatal("face has a nil Face")
		}
		seen[[2]bool{f.Font.Weight == font.Bold, f.Font.Style == font.Italic}] = true
	}
	for _, want := range [][2]bool{{false, false}, {true, false}, {false, true}} {
		if !seen[want] {
			t.Errorf("no face found for bold=%v italic=%v", want[0], want[1])
		}
	}
	if seen[[2]bool{true, true}] {
		t.Error("a bold-italic face exists -- fonts.go's own doc comment says this is deliberately not embedded")
	}
}

// TestEmbeddedFontCollectionIncludesMaterialSymbols proves the fourth
// face (task #107's own icon-font gap fix) is actually present and
// distinct from the three Lora faces above.
func TestEmbeddedFontCollectionIncludesMaterialSymbols(t *testing.T) {
	var found bool
	for _, f := range EmbeddedFontCollection() {
		if f.Font.Typeface == materialSymbolsTypeface {
			found = true
			if f.Face == nil {
				t.Fatal("Material Symbols face has a nil Face")
			}
		}
	}
	if !found {
		t.Fatalf("no face found for Typeface %q", materialSymbolsTypeface)
	}
}

// TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback
// proves the embedded collection is actually reachable end to end
// (SetFont -> giofont -> a real gioui.org/text.Shaper), not just
// parseable in isolation: rendering the same "Lora"-family text
// through a shaper carrying EmbeddedFontCollection() paints
// genuinely different ink than the identical call through a shaper
// with no collection at all (which falls through entirely to
// whatever real system font -- confirmed present in this environment,
// e.g. DejaVu/URW -- Gio's own fontscan happens to substitute for an
// unrecognized "Lora" typeface name). If both painted identically,
// the embedded collection would not actually be reaching real
// rendering -- this is the same "prove the pixels actually differ,
// not just that nothing crashed" rigor every other squiggle/overlay
// test in this package already applies.
func TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback(t *testing.T) {
	w, err := headless.NewWindow(400, 100)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	frame := func(shaper *text.Shaper) *image.RGBA {
		canvas := NewGioCanvas(shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(400, 100)}}
		canvas.Begin(gtx)
		canvas.SetFillStyle("rgb(255, 255, 255)")
		canvas.ClearRect(0, 0, 400, 100)
		canvas.SetFillStyle("rgb(0, 0, 0)")
		canvas.SetFont("24px Lora")
		canvas.FillText("Hello native", 10, 50)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 400, 100))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	th := material.NewTheme() // th.Shaper: no collection, fontscan-only fallback
	withoutLora := frame(th.Shaper)
	withLora := frame(text.NewShaper(text.WithCollection(EmbeddedFontCollection())))

	if _, ok := nonWhiteBounds(withoutLora); !ok {
		t.Fatal("fontscan-fallback frame painted nothing at all -- test setup is broken, not just non-Lora")
	}
	if _, ok := nonWhiteBounds(withLora); !ok {
		t.Fatal("embedded-Lora frame painted nothing at all -- EmbeddedFontCollection isn't reaching real rendering")
	}
	if bytes.Equal(withoutLora.Pix, withLora.Pix) {
		t.Fatal("embedded-Lora frame painted identically to the fontscan-fallback frame -- EmbeddedFontCollection isn't actually being used for \"Lora\"-family text")
	}
}
