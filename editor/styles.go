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
package main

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
	Name                 string
	CharacterStyle       bool // true only for character-scoped styles (Link); false for paragraph-scoped ones
	FontSizeMultiplier   float64
	Bold                 bool
	Italic               bool
	Underline            bool
	IndentExtra          float64 // extra left margin, added on top of gutterIndentFor's own per-Kind gutter reservation
	LineHeightMultiplier float64
	SpaceBefore          float64
	SpaceAfter           float64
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
// by its Kind.
func (d *document) styleForBlock(li int) Style {
	if li < 0 || li >= len(d.Blocks) {
		return normalStyle()
	}
	b := d.Blocks[li]
	name := b.StyleName
	if name == "" {
		name = defaultStyleNameForKind(b.Kind)
	}
	return d.resolveStyle(name)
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
