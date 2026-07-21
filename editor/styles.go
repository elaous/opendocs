// styles.go implements named paragraph/character styles: a document-
// level style sheet a block (BlockMeta.StyleName) or a character run
// (charFormat.StyleName) references instead of picking raw font
// size/weight/indent directly -- the way real word processors and
// InDesign separate "what role does this text play" from "what does
// that role look like". Ships with built-in defaults (Normal, Title,
// Subtitle, Heading 1-6, Link) that fontFor/indentFor/lineHeightFor
// (layoutmodel.go) resolve through instead of switching on BlockKind
// directly, so adding or changing a style is a data change, not a
// code change.
//
// Deliberately not a replacement for BlockKind: Kind still governs
// structural/behavioral things (list continuation, Markdown
// shortcuts, Enter's exit-the-list-on-empty-item rule) that have
// nothing to do with how a paragraph looks, while Style governs the
// visual side. This split is what lets "Heading 4" through
// "Heading 6" exist as styles at all -- only "#"/"##"/"###" have
// Markdown shortcuts and only three heading Kinds exist, but a
// block's Kind can stay BlockParagraph while its Style is
// "Heading 5", the same way a real word processor lets you apply any
// paragraph style regardless of how the paragraph happens to be
// structured.
package editor

import "sort"

// Style is a named, reusable set of formatting -- paragraph-level
// (IndentExtra/LineHeightMultiplier/SpaceBefore/SpaceAfter) for a
// style a BlockMeta.StyleName references, or character-level
// (Bold/Italic/Underline, CharacterStyle true) for one a
// charFormat.StyleName references instead. FontSizeMultiplier/Bold/
// Italic/Underline apply either way -- fontFor cascades a resolved
// character style's Bold/Italic/Underline on top of the block
// style's own (see effectiveStyle), the same "more specific wins"
// rule CSS's own cascade uses.
type Style struct {
	Name               string
	CharacterStyle     bool // true only for character-scoped styles (Link); false for paragraph-scoped ones
	FontSizeMultiplier float64
	// FontFamily is a style-level font-family override, "" meaning
	// "no opinion" -- fontFor falls back to it only after the block
	// Kind's own intrinsic default (BlockCode's monospace) and before
	// a character's own explicit charFormat.FontFamily, which still
	// wins outright as the cascade's most specific layer. Set via the
	// style editor's font picker (styleeditor.go); every built-in
	// style ships with this empty, so a document that's never touched
	// the style editor renders identically to before this field
	// existed.
	FontFamily  string
	Bold        bool
	Italic      bool
	Underline   bool
	IndentExtra float64 // extra left margin, added on top of gutterIndentFor's own per-Kind gutter reservation
	// IndentRight is IndentExtra's mirror image: extra *right* margin, a
	// paragraph indented from the right edge independently of its own
	// left indent (a block quote nested within another, say) -- unlike
	// IndentExtra, it has no gutterIndentFor-style intrinsic-per-Kind
	// component to add on top of, since no BlockKind reserves its own
	// gutter on the right side the way a bullet/numbered/quote/code
	// block's marker does on the left.
	IndentRight          float64
	LineHeightMultiplier float64
	SpaceBefore          float64
	SpaceAfter           float64
	// FirstLineIndent is extra left margin for just a paragraph's first
	// visual row, added on top of IndentExtra (which -- unlike this --
	// applies to every row): 0 means the first row lines up with the
	// rest of the paragraph, positive is the traditional "indent the
	// first line" look, negative is a hanging indent (the first line
	// sticks out *left* of the body, as a bibliography/definition-list
	// entry does).
	FirstLineIndent float64
	// Alignment is a paragraph's own text alignment: "" (the zero
	// value, matching StyleName's own "not set" convention) means
	// alignLeft, so a style that's never touched this renders exactly
	// as before this field existed -- see layoutmodel.go's
	// normalizeAlignment/applyRowAlignment for how it actually shifts
	// a row's own laid-out characters.
	Alignment string
}

// builtinStyles seeds every document's style sheet: Normal (the
// default every other style is a variation of), Title/Subtitle (front-
// matter roles, not tied to any BlockKind), Heading 1-6 (six levels,
// even though only three have Markdown shortcuts -- see this file's
// own doc comment), and Link (the one character-scoped style).
// Heading 1-3's multipliers deliberately match layoutmodel.go's
// pre-styles hardcoded values exactly (1.6/1.35/1.15), so a document
// that's never touched styles renders identically to before this
// system existed.
var builtinStyles = map[string]Style{
	"Normal": {
		Name: "Normal", FontSizeMultiplier: 1, LineHeightMultiplier: 1,
	},
	"Title": {
		Name: "Title", FontSizeMultiplier: 2, Bold: true, LineHeightMultiplier: 2.2,
	},
	"Subtitle": {
		Name: "Subtitle", FontSizeMultiplier: 1.4, Italic: true, LineHeightMultiplier: 1.6,
	},
	"Heading 1": {
		Name: "Heading 1", FontSizeMultiplier: 1.6, Bold: true, LineHeightMultiplier: 1.6,
	},
	"Heading 2": {
		Name: "Heading 2", FontSizeMultiplier: 1.35, Bold: true, LineHeightMultiplier: 1.35,
	},
	"Heading 3": {
		Name: "Heading 3", FontSizeMultiplier: 1.15, Bold: true, LineHeightMultiplier: 1.15,
	},
	"Heading 4": {
		Name: "Heading 4", FontSizeMultiplier: 1.08, Bold: true, LineHeightMultiplier: 1.15,
	},
	"Heading 5": {
		Name: "Heading 5", FontSizeMultiplier: 1.04, Bold: true, Italic: true, LineHeightMultiplier: 1.1,
	},
	"Heading 6": {
		Name: "Heading 6", FontSizeMultiplier: 1, Bold: true, Italic: true, LineHeightMultiplier: 1.1,
	},
	"Link": {
		Name: "Link", CharacterStyle: true, FontSizeMultiplier: 1, Underline: true, LineHeightMultiplier: 1,
	},
}

// normalStyle is resolveStyle's ultimate fallback -- an unrecognized
// or empty style name (a stale save referencing a since-deleted
// custom style, say) degrades to plain Normal rather than a zero
// Style{} (whose FontSizeMultiplier/LineHeightMultiplier of 0 would
// collapse every font/row to nothing).
func normalStyle() Style { return builtinStyles["Normal"] }

// resolveStyle looks up name in d's own overrides first (a user can
// redefine a built-in or add a wholly new custom style, both stored
// the same way), falling back to the built-in table, and finally to
// Normal for a name neither has -- see this file's own doc comment
// for why an unrecognized name shouldn't error or panic.
func (d *document) resolveStyle(name string) Style {
	if s, ok := d.Styles[name]; ok {
		return s
	}
	if s, ok := builtinStyles[name]; ok {
		return s
	}
	return normalStyle()
}

// SetStyle adds a wholly new named style to d's own style sheet, or
// overwrites an existing one (built-in or already-custom) in place --
// resolveStyle checks d.Styles first, so this is the one write path
// both the style editor's "New Style" and "Save" actions go through.
// name always wins over s.Name, so a caller can't accidentally rename
// a style out from under the key it's stored at.
func (d *document) SetStyle(name string, s Style) {
	if d.Styles == nil {
		d.Styles = map[string]Style{}
	}
	s.Name = name
	d.Styles[name] = s
}

// DeleteStyle removes name from d's own overrides. For a built-in
// name (see styleOrder), this reverts it to its shipped default --
// resolveStyle falls through to builtinStyles once the override is
// gone. For a wholly custom name, this makes the style disappear from
// AllStyleNames entirely; any block or character still referencing it
// degrades to Normal the next time it's resolved, the same graceful
// fallback an unrecognized name already gets (see normalStyle's doc
// comment) -- deleting a style in use doesn't rewrite every reference
// to it, the same way removing a CSS class doesn't rewrite every
// element's class="" attribute.
func (d *document) DeleteStyle(name string) {
	delete(d.Styles, name)
}

// styleOrder is builtinStyles' own logical order, matching the
// original toolbar <select>'s hardcoded option order -- AllStyleNames
// sorts by this first, so the built-in styles a user already knows
// keep their familiar position instead of scrambling alphabetically
// the moment a custom style beginning with an early letter exists.
var styleOrder = []string{
	"Normal", "Title", "Subtitle",
	"Heading 1", "Heading 2", "Heading 3", "Heading 4", "Heading 5", "Heading 6",
	"Link",
}

// AllStyleNames returns every name resolveStyle can resolve for d --
// every built-in (in styleOrder's fixed order), plus d's own wholly
// custom style names (alphabetical, appended after) -- the list the
// style editor's own picker and the toolbar's style <select> (see
// main.gox's refreshStyleOptions) both render from, so a newly
// created custom style becomes choosable everywhere a style name is
// picked, not just inside the editor that created it.
func (d *document) AllStyleNames() []string {
	names := make([]string, len(styleOrder))
	copy(names, styleOrder)
	seen := make(map[string]bool, len(styleOrder))
	for _, n := range styleOrder {
		seen[n] = true
	}
	custom := make([]string, 0, len(d.Styles))
	for n := range d.Styles {
		if !seen[n] {
			custom = append(custom, n)
		}
	}
	sort.Strings(custom)
	return append(names, custom...)
}

// isBuiltinStyleName reports whether name is one of the shipped
// defaults (styleOrder) -- the style editor uses this to decide
// whether its Delete action means "reset to shipped default" or
// "remove this wholly custom style entirely" (see DeleteStyle's own
// doc comment for why the underlying operation is identical either
// way; only the button's label and the user's expectation differ).
func isBuiltinStyleName(name string) bool {
	for _, n := range styleOrder {
		if n == name {
			return true
		}
	}
	return false
}

// defaultStyleNameForKind is the Style a block resolves to when its
// own StyleName is empty -- Heading 1/2/3 for the matching BlockKind
// (so typing "# " visually looks like Heading 1 immediately, with no
// separate style-picker step required), Normal for everything else.
func defaultStyleNameForKind(k BlockKind) string {
	switch k {
	case BlockHeading1:
		return "Heading 1"
	case BlockHeading2:
		return "Heading 2"
	case BlockHeading3:
		return "Heading 3"
	default:
		return "Normal"
	}
}

// styleForBlock resolves the Style in effect for logical line li:
// its own explicit StyleName if it set one, else the default implied
// by its Kind -- with the block's own direct LineHeightMultiplier/
// IndentExtra/SpaceBefore/FirstLineIndent overrides (see BlockMeta's
// doc comment) applied on top, the paragraph-formatting cascade's most
// specific layer. Every caller of styleForBlock (indentFor/
// lineHeightFor/rowHeightForLine via layoutDocument,
// drawBlockDecorations, effectiveStyle, ...) picks this up for free,
// the same way they already pick up a StyleName change with no
// changes of their own -- SpaceAfter has no BlockMeta override (not
// asked for; the Style Editor's own field remains its only source),
// but is still returned as part of the resolved Style unchanged, so
// layoutDocument reads it here too.
func (d *document) styleForBlock(li int) Style {
	if li < 0 || li >= len(d.Blocks) {
		return normalStyle()
	}
	b := d.Blocks[li]
	name := b.StyleName
	if name == "" {
		name = defaultStyleNameForKind(b.Kind)
	}
	style := d.resolveStyle(name)
	if b.LineHeightMultiplier != 0 {
		style.LineHeightMultiplier = b.LineHeightMultiplier
	}
	if b.IndentExtra != 0 {
		style.IndentExtra = b.IndentExtra
	}
	if b.IndentRight != 0 {
		style.IndentRight = b.IndentRight
	}
	if b.SpaceBefore != 0 {
		style.SpaceBefore = b.SpaceBefore
	}
	if b.FirstLineIndent != 0 {
		style.FirstLineIndent = b.FirstLineIndent
	}
	if b.Alignment != "" {
		style.Alignment = b.Alignment
	}
	return style
}

// effectiveStyle resolves the Style actually in effect for character
// i within logical line li: block's own paragraph style, cascaded
// with a character style (Link, currently the only built-in one) if
// that specific character's charFormat references one. A character
// style only ever contributes Bold/Italic/Underline (ORed onto the
// block style's own, "more specific wins"); paragraph-level
// properties (IndentExtra/LineHeightMultiplier/SpaceBefore/
// SpaceAfter) always come from the block style alone, since those
// describe the whole paragraph's layout, not one run within it.
func (d *document) effectiveStyle(li, i int) Style {
	block := d.styleForBlock(li)
	styleName := d.fmtAt(i).StyleName
	if styleName == "" {
		return block
	}
	char := d.resolveStyle(styleName)
	block.Bold = block.Bold || char.Bold
	block.Italic = block.Italic || char.Italic
	block.Underline = block.Underline || char.Underline
	return block
}
