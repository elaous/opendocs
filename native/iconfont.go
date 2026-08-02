// iconfont.go wires goxgio.IconFont (gojiberry, added alongside this
// file) into native's own Renderer: task #107's own toolbar icons
// previously painted as literal text (e.g. "format_bold") since
// iconSpan (editor/ui/toolbar.gox) renders an icon as
// <span class="material-symbols-outlined">iconName</span>, relying on
// the web build's own linked webfont's 'liga' GSUB feature to
// substitute the real glyph for that literal text once the font has
// loaded (task #173's own self-hosted rule) -- a mechanism Gio's own
// gioui.org/text.Shaper has no span/class-aware equivalent of.
//
// Rather than chase GSUB ligature support in Gio's own shaping engine,
// this translates by codepoint instead: every Material Symbols icon
// lives at one specific Unicode codepoint (Google's own distribution
// publishes a name-to-codepoint "codepoints" file alongside the
// ligature-name convenience the web build relies on), so painting that
// single rune in the icon font (fonts.go's own embedded
// materialSymbolsTypeface) produces the identical glyph a browser's own
// ligature substitution would, without needing GSUB support at all --
// see gojiberry/goxgio's own IconFont doc comment for the general
// mechanism this is an instance of.
package native

import "github.com/elaous/gojiberry/goxgio"

// materialSymbolsClass is the "class" attribute every icon span in
// editor/ui/*.gox carries (iconSpan's own gox.A("class", ...) call) --
// the one goxgio.IconFont.Class needs to recognize which spans are
// icons rather than prose.
const materialSymbolsClass = "material-symbols-outlined"

// IconGlyph looks up name (an icon's snake_case Material Symbols name,
// iconSpan's own span text) in materialSymbolsCodepoints, returning
// (0, false) for a name outside the vendored subset -- goxgio.IconFont
// falls back to painting the literal name as plain text in that case,
// the same graceful "still visible, just not iconified" degradation a
// browser gives an icon-font span before its own webfont has loaded.
func IconGlyph(name string) (rune, bool) {
	r, ok := materialSymbolsCodepoints[name]
	return r, ok
}

// NewMaterialSymbolsIconFont returns the goxgio.IconFont cmd/native/
// main.go's own run() assigns to renderer.IconFont, so every icon span
// goxgio.Renderer.Layout walks translates through IconGlyph into a real
// glyph from the embedded materialSymbolsTypeface instead of painting
// its own literal name.
func NewMaterialSymbolsIconFont() *goxgio.IconFont {
	return &goxgio.IconFont{
		Class:     materialSymbolsClass,
		Typeface:  materialSymbolsTypeface,
		Translate: IconGlyph,
	}
}
