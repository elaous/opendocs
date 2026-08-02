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
// The three Lora files are plain TrueType (not the web build's own
// WOFF2) since Gio's own font/opentype.Parse reads raw sfnt data, not a
// WOFF2 container -- gioui.org/font/opentype's own doc comment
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
//
// A fourth embedded file, material-symbols-outlined.ttf, closes a
// separate, later-discovered gap (task #107's Phase 47 own writeup
// flagged it as "arguably a more visibly broken gap than Lora's own
// subtle substitution", left open at the time): iconSpan (toolbar.gox)
// renders an icon as a <span class="material-symbols-outlined"> whose
// own literal text is the icon's snake_case name (e.g. "format_bold"),
// relying on the web build's own linked webfont's 'liga' GSUB feature
// to substitute the real glyph for that text once the font has loaded.
// Gio has no such span/class-aware ligature substitution of its own
// (gioui.org/text.Shaper applies whatever GSUB features its shaping
// engine defaults to, not an app-chosen opt-in keyed to a specific
// span), so without this, every toolbar icon on native painted as
// literal text instead. Fixed via a different, codepoint-based
// mechanism instead of ligature substitution -- see iconfont.go's own
// doc comment for the full design and why it doesn't need GSUB support
// at all. Sourced from Google's own material-design-icons repo
// (Apache-2.0), the same variable font family the web build's own
// vendored subset (task #173) was cut from, subset via fonttools'
// pyftsubset down to just the ~90 codepoints
// materialsymbols_codepoints.go actually maps a name to (15KB, not the
// upstream variable font's own several-MB size) and instantiated at
// its default axis values (FILL 0, GRAD 0, opsz 24, wght 400 -- the
// same default look task #173's own CSS rule renders, since it sets no
// font-variation-settings override of its own) so opentype.Parse reads
// a plain static TrueType face, the same shape the three Lora files
// above already take.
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

// materialSymbolsTypeface is the font.Typeface name embedded Material
// Symbols Outlined registers under -- iconfont.go's own
// goxgio.IconFont.Typeface field is set to exactly this string so a
// translated icon glyph actually resolves to this face rather than
// falling through to fontscan (which has no Material Symbols icon font
// installed system-wide to fall back to at all, unlike Lora's own
// "close enough" serif fallback). See iconfont.go's own doc comment for
// the wider gap this closes (task #107's own toolbar icons previously
// rendering as literal text like "format_bold") and where the embedded
// file itself came from.
const materialSymbolsTypeface font.Typeface = "Material Symbols Outlined"

// loadEmbeddedFontFace parses one embedded TTF via embeddedFontFiles,
// panicking on failure -- these files are checked into this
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
// text.WithCollection) to render Lora and Material Symbols Outlined
// from these embedded files instead of fontscan -- called once from
// cmd/native/main.go's own run(), not per-frame (opentype.Parse's own doc comment recommends
// constructing a Face once and reusing it, the same "parse once,
// shape many times" footing th.Shaper itself already takes across
// every frame this package renders).
func EmbeddedFontCollection() []font.FontFace {
	return []font.FontFace{
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Normal, Style: font.Regular}, Face: loadEmbeddedFontFace("lora-regular.ttf")},
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Bold, Style: font.Regular}, Face: loadEmbeddedFontFace("lora-bold.ttf")},
		{Font: font.Font{Typeface: loraTypeface, Weight: font.Normal, Style: font.Italic}, Face: loadEmbeddedFontFace("lora-italic.ttf")},
		{Font: font.Font{Typeface: materialSymbolsTypeface, Weight: font.Normal, Style: font.Regular}, Face: loadEmbeddedFontFace("material-symbols-outlined.ttf")},
	}
}
