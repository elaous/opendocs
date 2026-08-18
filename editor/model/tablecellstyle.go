package model

// BlockMeta.TableCellBackground/TableCellBorderColor identify one of a
// small, fixed set of built-in colors (the same "small fixed set of
// built-in schemes" posture TableScheme's own doc comment describes
// for the whole-table case) for a single cell's own fill/border,
// independent of the other. Both are plain strings, not a distinct
// named type, matching TableScheme/Alignment/StyleName's own
// convention, with three-way semantics rather than TableScheme's
// two-way one:
//
//   - "" (CellColorInherit, the Go zero value): this cell has no
//     manual override -- draws exactly whatever the table's own
//     TableScheme would have painted anyway (TableCellColors). A
//     document saved before this feature existed, or a cell nobody
//     has touched, renders identically to before.
//   - CellColorNone ("none"): an explicit "paint nothing here", even
//     under a scheme that would otherwise fill/stroke this cell --
//     the only way to opt a single cell out of its own table's
//     scheme without changing the scheme for every other cell too.
//   - Any other CellColorOptions key: this cell's own explicit color,
//     overriding the scheme the same way direct character formatting
//     already wins over a paragraph Style elsewhere in this package.
const (
	CellColorInherit = ""
	CellColorNone    = "none"
	CellColorGray    = "gray"
	CellColorBlue    = "blue"
	CellColorGreen   = "green"
	CellColorYellow  = "yellow"
	CellColorRed     = "red"
	CellColorPurple  = "purple"
)

// CellColorOption pairs one preset's own stored value with the label a
// picker shows for it and its literal CSS color, ready for
// Context2D.SetFillStyle/SetStrokeStyle directly -- the same color used
// whether this preset is chosen as a cell's own background or its own
// border, so there's one palette to learn, not two.
type CellColorOption struct {
	Key   string
	Label string
	CSS   string
}

// CellColorOptions is every preset a per-cell background/border picker
// offers, in display order, CellColorNone included (its own CSS is
// unused -- callers branch on the key itself, see TableCellOverride's
// own doc comment) so a single range over this slice can build either
// picker's full item list.
var CellColorOptions = []CellColorOption{
	{CellColorNone, "None", ""},
	{CellColorGray, "Gray", "rgb(229, 231, 235)"},
	{CellColorBlue, "Blue", "rgb(191, 219, 254)"},
	{CellColorGreen, "Green", "rgb(187, 247, 208)"},
	{CellColorYellow, "Yellow", "rgb(254, 240, 138)"},
	{CellColorRed, "Red", "rgb(254, 202, 202)"},
	{CellColorPurple, "Purple", "rgb(233, 213, 255)"},
}

// cellColorCSS looks up key's own CSS color among CellColorOptions --
// ok is false for CellColorInherit/CellColorNone (neither has a real
// color of its own to return) or an unrecognized key.
func cellColorCSS(key string) (css string, ok bool) {
	for _, opt := range CellColorOptions {
		if opt.Key == key && opt.Key != CellColorNone {
			return opt.CSS, true
		}
	}
	return "", false
}

// TableCellOverride resolves one cell's own final fill/border colors,
// starting from schemeFill/schemeBorder (TableCellColors' own result
// for this cell's table/row) and layering meta's own
// TableCellBackground/TableCellBorderColor on top -- CellColorInherit
// leaves the scheme's own color untouched, CellColorNone blanks it
// (returned as ""), and any other key substitutes that preset's own
// CSS color instead. Called from both editor/rendering.go and native's
// render_document.go so the two draw identically.
func TableCellOverride(meta BlockMeta, schemeFill, schemeBorder string) (fill, border string) {
	fill, border = schemeFill, schemeBorder
	switch meta.TableCellBackground {
	case CellColorInherit:
	case CellColorNone:
		fill = ""
	default:
		if css, ok := cellColorCSS(meta.TableCellBackground); ok {
			fill = css
		}
	}
	switch meta.TableCellBorderColor {
	case CellColorInherit:
	case CellColorNone:
		border = ""
	default:
		if css, ok := cellColorCSS(meta.TableCellBorderColor); ok {
			border = css
		}
	}
	return fill, border
}
