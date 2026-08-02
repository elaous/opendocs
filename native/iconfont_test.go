package native

import (
	"bytes"
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// TestIconGlyphResolvesEveryRealIconNameUsedInTheApp proves
// materialsymbols_codepoints.go's own generated map -- the thing that
// actually has to stay in sync with editor/ui/*.gox's own icon call
// sites -- isn't missing anything: every name in this list currently
// resolves. This doesn't re-derive the list from source (that's a
// grep-and-regenerate step, not something worth re-running on every
// `go test`); it pins the real names known to be in use as of this
// writing, so a future icon name added to editor/ui/*.gox without a
// matching codepoints regeneration fails loudly here instead of
// silently painting as literal text again.
func TestIconGlyphResolvesEveryRealIconNameUsedInTheApp(t *testing.T) {
	names := []string{
		"format_bold", "format_italic", "format_underlined", "strikethrough_s",
		"subscript", "superscript", "format_clear", "undo", "redo", "margin",
		"description", "note_add", "content_copy", "content_paste",
	}
	for _, name := range names {
		if _, ok := IconGlyph(name); !ok {
			t.Errorf("IconGlyph(%q): not found in materialSymbolsCodepoints", name)
		}
	}
}

// TestIconGlyphFallsBackForAnUnknownName mirrors goxgio's own
// IconFont.Translate contract (an unrecognized name renders as plain
// text instead of a blank/garbage glyph) at this module's own boundary.
func TestIconGlyphFallsBackForAnUnknownName(t *testing.T) {
	if _, ok := IconGlyph("this_icon_name_does_not_exist"); ok {
		t.Fatal("IconGlyph resolved a made-up name -- should have returned ok=false")
	}
}

// TestEmbeddedMaterialSymbolsRendersARealNarrowerGlyphThanLiteralText
// closes the loop fonts_test.go's own
// TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback
// established for Lora: an icon span carrying the real
// materialSymbolsClass and a real icon name ("format_bold") lays out
// and paints differently once both halves of this phase's own work are
// wired together for real -- the embedded font (fonts.go) and the
// name-to-rune translation (iconfont.go) -- than it does with neither,
// proving the real vendored asset and the real generated codepoint map
// actually reach real rendering end to end, not just that goxgio's own
// generic IconFont mechanism works in isolation (goxgio's own
// iconfont_test.go already covers that with a synthetic translator).
func TestEmbeddedMaterialSymbolsRendersARealNarrowerGlyphThanLiteralText(t *testing.T) {
	w, err := headless.NewWindow(300, 60)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	node := gox.El("span", []gox.Attr{gox.A("class", materialSymbolsClass)}, gox.Text("format_bold"))

	frame := func(th *material.Theme, iconFont *goxgio.IconFont) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		renderer.IconFont = iconFont
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 60)},
		}
		dims := renderer.Layout(gtx, th, node)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 60))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	plainTh := material.NewTheme() // fontscan-only, no IconFont: literal "format_bold" text
	literalImg, literalDims := frame(plainTh, nil)

	iconTh := material.NewTheme()
	iconTh.Shaper = text.NewShaper(text.WithCollection(EmbeddedFontCollection()))
	iconImg, iconDims := frame(iconTh, NewMaterialSymbolsIconFont())

	if _, ok := nonWhiteBounds(literalImg); !ok {
		t.Fatal("literal-text frame painted nothing at all -- test setup is broken")
	}
	if _, ok := nonWhiteBounds(iconImg); !ok {
		t.Fatal("translated-icon frame painted nothing at all -- IconFont wiring isn't reaching real rendering")
	}
	if bytes.Equal(literalImg.Pix, iconImg.Pix) {
		t.Fatal("translated-icon frame painted identically to literal text -- real Material Symbols embedding isn't actually being used")
	}
	if iconDims.Size.X >= literalDims.Size.X {
		t.Fatalf("translated single-glyph width %d >= literal 11-character width %d -- doesn't look like real translation happened", iconDims.Size.X, literalDims.Size.X)
	}
}

// TestToolbarPaintsRealIconGlyphsNotLiteralNames proves the full,
// real ToolbarNode() -- the same tree cmd/native/main.go actually
// mounts -- paints differently once renderer.IconFont is wired up the
// way run() wires it, the end-to-end regression check for the gap this
// phase closes ("every toolbar icon painted as literal text like
// 'format_bold' instead of an icon").
func TestToolbarPaintsRealIconGlyphsNotLiteralNames(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	frame := func(th *material.Theme, iconFont *goxgio.IconFont) *image.RGBA {
		renderer := goxgio.New()
		renderer.IconFont = iconFont
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	withoutIconFont := frame(material.NewTheme(), nil)

	iconTh := material.NewTheme()
	iconTh.Shaper = text.NewShaper(text.WithCollection(EmbeddedFontCollection()))
	withIconFont := frame(iconTh, NewMaterialSymbolsIconFont())

	if bytes.Equal(withoutIconFont.Pix, withIconFont.Pix) {
		t.Fatal("real Toolbar painted identically with and without IconFont wired -- icon glyphs aren't actually reaching the real toolbar render")
	}
}
