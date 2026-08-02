// fonts.go closes MOBILE.md's own Tier C item 9 ("font matching
// parity"): native's document canvas previously relied entirely on
// Gio's own system-font fallback (fontscan, gioui.org/text.Shaper's
// zero-value/no-collection behavior) rather than the self-hosted Lora
// font the web build embeds for task #173's own privacy-by-default
// reasons (no CDN font request, works offline, identical rendering
// regardless of what's installed on the viewer's own system).
//
// Only "Lora" specifically is embedded here, not every family the web
// build could theoretically resolve to: model.FontFor's own default
// body family is the CSS generic keyword "sans-serif" (Gio's fontscan
// already resolves generic sans-serif/serif/monospace keywords to
// *some* real system font reasonably close to a browser's own
// default, so there's no self-hosting gap specific to those --
// "the same generic family looks slightly different across two
// different operating systems' own default fonts" is expected, not a
// self-hosting regression). "Lora" is different: it's a real, named,
// deliberately-chosen family a document's own Style/CharFormat can set
// (editor/fontpicker.go's own always-available "builtin" choice), and
// with no self-hosted equivalent, native would silently substitute
// whatever serif-ish font fontscan happens to find locally --
// invisible to `go build`/`go vet`, but a real visual mismatch the
// moment a document actually asks for Lora specifically.
//
// The three embedded files are plain TrueType (not the web build's
// own WOFF2) since Gio's own font/opentype.Parse reads raw sfnt data,
// not a WOFF2 container -- gioui.org/font/opentype's own doc comment
// (mirrored in gojiberry/fontserver/repo.go's own Scan, which
// deliberately skips woff/woff2 files for the identical reason) is
// explicit that WOFF2 wraps the same sfnt tables in a compressed
// container this parser doesn't unpack. These three were sourced from
// Google Fonts' own v37 build of Lora (SIL Open Font License 1.1, the
// same font family and license task #173's own web assets embed,
// just re-packaged from WOFF/TTF delivery instead of re-deriving
// WOFF2's own brotli-compressed tables, which would need a WOFF2
// decoder this module doesn't otherwise depend on) -- normal 400,
// bold 700, and italic 400. No bold-italic file is embedded, mirroring
// a real, pre-existing gap in the web build's own asset set (its own
// index.html only ever declares italic *400*, not a separate bold-
// italic face -- editor/index.html has no bold-italic @font-face rule
// either), so Gio's own weight/style matching (the shaper picks the
// closest available FontFace when an exact Weight+Style match isn't
// registered) synthesizes bold-italic from whichever of the two comes
// closer, the same fallback behavior a browser applies for the
// identical gap on the web build.
package native

import (
	"embed"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

//go:embed assets/fonts/*.ttf
var embeddedFontFiles embed.FS

// loraTypeface is the font.Typeface name embedded Lora registers
// under -- giofont() (canvas.go) only ever needs to request exactly
// this string for SetFont's own "Lora" family (from
// model.cssFontFamily("Lora"), bare/unquoted since it's a single
// word) to reach these faces instead of falling through to fontscan.
const loraTypeface font.Typeface = "Lora"

// loadEmbeddedFontFace parses one embedded TTF via embeddedFontFiles,
// panicking on failure -- these three files are checked into this
// module (not user input, not something a caller can make invalid at
// runtime), so a parse failure here can only mean a corrupted
// checked-in asset, the same "this can't happen from real input, so a
// panic surfaces it immediately rather than degrading silently" logic
// every other embed-at-init-time asset in this codebase already
// applies (compare model.DictFor's own embedded dictionary loading).
func loadEmbeddedFontFace(name string) opentype.Face {
	data, err := embeddedFontFiles.ReadFile("assets/fonts/" + name)
	if err != nil {
		panic("native: embedded font " + name + ": " + err.Error())
	}
	face, err := opentype.Parse(data)
	if err != nil {
		panic("native: parsing embedded font " + name + ": " + err.Error())
	}
	return face
}

// EmbeddedFontCollection returns the real gioui.org/font.FontFace
// entries a real gioui.org/text.Shaper needs (via
// text.WithCollection) to render Lora from these embedded files
// instead of fontscan -- called once from cmd/native/main.go's own
// run(), not per-frame (opentype.Parse's own doc comment recommends
// constructing a Face once and reusing it, the same "parse once,
// shape many times" footing th.Shaper itself already takes across
// every frame this package renders).
func EmbeddedFontCollection() []font.FontFace {
	return []font.FontFace{
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Normal, Style: font.Regular}, Face: loadEmbeddedFontFace("lora-regular.ttf")},
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Bold, Style: font.Regular}, Face: loadEmbeddedFontFace("lora-bold.ttf")},
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Normal, Style: font.Italic}, Face: loadEmbeddedFontFace("lora-italic.ttf")},
	}
}
