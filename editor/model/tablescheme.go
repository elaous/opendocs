package model

// BlockMeta.TableScheme identifies one of a small, fixed set of
// built-in table color schemes (task #153) -- "" (TableSchemeDefault)
// is every existing table's own zero-value, the same ""-means-default
// convention Alignment/StyleName already use, so a document saved
// before this feature existed renders exactly as it always did. A
// scheme is a whole-*table* choice (SetTableScheme), a layer above any
// future per-cell manual background/border override (still open, see
// docs/ROADMAP.md's own Tables entry) the same way a paragraph Style
// is one click for a block's whole look while direct per-run
// formatting still wins over it -- no per-cell override exists yet,
// so there's nothing for a scheme to lose to today. Plain string, not
// a distinct named type, matching Alignment/StyleName/Tag's own
// convention.
const (
	TableSchemeDefault  = ""
	TableSchemeBanded   = "banded"
	TableSchemeBordered = "bordered"
)

// TableSchemeOption pairs a scheme's own stored value with the label a
// picker shows for it.
type TableSchemeOption struct {
	Scheme string
	Label  string
}

// TableSchemeOptions is every scheme a table color picker offers, in
// display order -- the "small fixed set of built-in schemes" the
// ROADMAP entry for this task calls for; no user-authored custom
// schemes yet (the same follow-on the Style Editor was for named
// paragraph/character styles).
var TableSchemeOptions = []TableSchemeOption{
	{TableSchemeDefault, "Default"},
	{TableSchemeBanded, "Banded Rows"},
	{TableSchemeBordered, "Bordered"},
}

// TableCellColors is the fill/border color a table cell should draw
// with under scheme, given its own zero-based row (row 0 is always
// the header row, regardless of how many header rows a real table
// convention might otherwise recognize -- this app's tables have no
// separate "is this a header" flag of their own, so row 0 doing double
// duty is the simplest rule that still lets a scheme visually set the
// header row apart). Fill/Border are literal CSS color strings ready
// for Context2D.SetFillStyle/SetStrokeStyle directly; either can be ""
// to mean "don't paint that part at all" (TableSchemeBordered has no
// fill; a row can have no distinct border under a scheme that doesn't
// define one, though none of today's built-ins actually do that).
func TableCellColors(scheme string, row int) (fill, border string) {
	switch scheme {
	case TableSchemeBanded:
		if row == 0 {
			return "rgb(219, 234, 254)", "rgb(147, 197, 253)"
		}
		if row%2 == 0 {
			return "rgb(243, 244, 246)", "rgb(209, 213, 219)"
		}
		return "rgb(255, 255, 255)", "rgb(209, 213, 219)"
	case TableSchemeBordered:
		if row == 0 {
			return "", "rgb(55, 65, 81)"
		}
		return "", "rgb(107, 114, 128)"
	default:
		// TableSchemeDefault, and any unrecognized value (a future
		// version's scheme opened in an older build, say) -- the exact
		// fixed look every table cell drew with before this task, so
		// falling back here is never visually distinguishable from
		// "no scheme feature at all".
		return "rgb(249, 250, 251)", "rgb(209, 213, 219)"
	}
}
