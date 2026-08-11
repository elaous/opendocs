// blockformat.go holds blocks.go's own per-block paragraph-formatting
// setters (style/indent/space-before/first-line-indent/alignment) and
// the toolbar's blockFormatState query -- split out of blocks.go
// alongside blockshortcuts.go/blockcolumns.go/blockimages.go/
// blocktables.go.
package model

// SetBlockStyle sets StyleName to name on every block spanned by the
// current selection (or just the primary cursor's own block, with no
// selection) -- the toolbar's paragraph-style picker's effect. Unlike
// SetColumnCount's open-ended "from here on" default, a paragraph style
// is a direct per-block property: applying "Heading 2" to a selection
// spanning three blocks makes exactly those three blocks Heading 2,
// with no effect on anything before or after the selection. Collapses
// any active multi-cursor state first, same reasoning as
// toggleListKind/SetColumnCount: which blocks a selection spans is a
// single, primary-cursor-specific notion.
func (d *Document) SetBlockStyle(name string) {
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	if d.HasSelection() {
		last = LineContaining(lines, hi)
	}
	for li := first; li <= last; li++ {
		d.Blocks[li].StyleName = name
	}
}

// spannedBlocks resolves which blocks a paragraph-format command
// applies to -- the current selection's own blocks, or just the
// primary cursor's, with no selection -- the same span SetBlockStyle
// resolves, factored out since SetBlockLineHeightMultiplier and
// Increase/DecreaseBlockIndent below all need it identically.
// Collapses any active multi-cursor state first, same reasoning as
// SetBlockStyle: which blocks a selection spans is a single,
// primary-cursor-specific notion. currentBlockFormat needs the same
// span but must not mutate state on every redraw, so it calls
// spannedBlockRange directly instead.
func (d *Document) spannedBlocks() (first, last int) {
	d.CollapseCursors()
	return d.SpannedBlockRange()
}

// SpannedBlockRange is spannedBlocks without the collapseCursors call
// -- safe to call from a read-only query (currentBlockFormat) that
// runs on every redraw and must not discard extra cursors as a side
// effect.
func (d *Document) SpannedBlockRange() (first, last int) {
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first = LineContaining(lines, lo)
	last = first
	if d.HasSelection() {
		last = LineContaining(lines, hi)
	}
	return first, last
}

// SetBlockLineHeightMultiplier sets BlockMeta.LineHeightMultiplier
// directly on every block the selection spans -- 0 clears the
// override back to "inherit from the block's own Style" (see
// BlockMeta's own doc comment), the toolbar's Line Spacing picker's
// effect.
func (d *Document) SetBlockLineHeightMultiplier(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].LineHeightMultiplier = v
	}
}

// SetBlockSpaceBefore sets BlockMeta.SpaceBefore directly on every
// block the selection spans -- 0 clears the override back to "inherit
// from the block's own Style", the toolbar's Space Before picker's
// effect. A set, like SetBlockLineHeightMultiplier, not a step: a
// picker names a target amount of space, not a relative nudge.
func (d *Document) SetBlockSpaceBefore(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].SpaceBefore = v
	}
}

// SetBlockFirstLineIndent sets BlockMeta.FirstLineIndent directly on
// every block the selection spans -- 0 clears the override back to
// "the first line matches the rest of the paragraph" (see
// Style.FirstLineIndent's own doc comment for the positive/negative
// meaning), the toolbar's First-Line Indent picker's effect.
func (d *Document) SetBlockFirstLineIndent(v float64) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].FirstLineIndent = v
	}
}

// indentStepPx is how far one Increase/Decrease Indent click moves a
// block's indent -- matching gutterIndentFor's own list-item gutter
// width (20px), so an indent step visually lines up with where a
// bullet/numbered item's own text already starts.
const indentStepPx = 20.0

// IncreaseBlockIndent adds indentStepPx to every spanned block's own
// *current effective* indent -- styleForBlock(li).IndentExtra, which
// already merges any prior override on top of whatever the block's
// own Style contributes, so stepping compounds correctly whether the
// starting indent came from a style or an earlier click of this same
// button -- and stores the result as a direct BlockMeta.IndentExtra
// override. The toolbar's Increase Indent button.
func (d *Document) IncreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentExtra = d.StyleForBlock(li).IndentExtra + indentStepPx
	}
}

// DecreaseBlockIndent subtracts indentStepPx the same way, clamped to
// never go negative (a "less indented than none" state makes no
// sense). The toolbar's Decrease Indent button.
func (d *Document) DecreaseBlockIndent() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.StyleForBlock(li).IndentExtra - indentStepPx
		if v < 0 {
			v = 0
		}
		d.Blocks[li].IndentExtra = v
	}
}

// IncreaseBlockIndentRight/DecreaseBlockIndentRight are
// IncreaseBlockIndent/DecreaseBlockIndent's mirror image for the right
// side (BlockMeta.IndentRight) -- the toolbar's own Right Indent
// buttons, stepping every spanned block's own current effective right
// indent by indentStepPx, clamped to never go negative.
func (d *Document) IncreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].IndentRight = d.StyleForBlock(li).IndentRight + indentStepPx
	}
}

func (d *Document) DecreaseBlockIndentRight() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		v := d.StyleForBlock(li).IndentRight - indentStepPx
		if v < 0 {
			v = 0
		}
		d.Blocks[li].IndentRight = v
	}
}

// SetBlockAlignment sets BlockMeta.Alignment directly on every block
// the selection spans -- "" clears the override back to "inherit from
// the block's own Style" (see BlockMeta's own doc comment), the
// toolbar's Left/Center/Right/Justify buttons' effect. A set, like
// SetBlockLineHeightMultiplier, not a toggle: each button names its
// own target alignment rather than flipping one bool.
func (d *Document) SetBlockAlignment(align string) {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].Alignment = align
	}
}

// blockUniform reports whether get returns the same value for every
// block in [first, last], returning that shared value (OK=true), or a
// "mixed" result (OK=false) if it differs anywhere in the span or the
// span is out of range -- spannedBlockRange/blockUniform's block-level
// counterpart to document.go's selectionUniform.
func blockUniform[T comparable](d *Document, first, last int, get func(li int) T) Uniform[T] {
	if first < 0 || last >= len(d.Blocks) || first > last {
		return Uniform[T]{}
	}
	firstVal := get(first)
	for li := first + 1; li <= last; li++ {
		if get(li) != firstVal {
			return Uniform[T]{}
		}
	}
	return Uniform[T]{Value: firstVal, OK: true}
}

// blockFormatState summarizes the paragraph formatting the toolbar
// should reflect across the blocks the primary cursor's selection
// spans (or just its own block, with none) -- StyleName is the
// *resolved* name (defaultStyleNameForKind's fallback applied), since
// that's the concrete option the Style picker itself offers, and
// LineHeightMultiplier/IndentExtra/SpaceBefore/FirstLineIndent are
// styleForBlock's own resolved values (override-or-style), matching
// updateDebugState's existing "resolved, not raw" convention for
// LineHeightMultiplier/IndentExtra.
type blockFormatState struct {
	StyleName            Uniform[string]
	LineHeightMultiplier Uniform[float64]
	IndentExtra          Uniform[float64]
	IndentRight          Uniform[float64]
	SpaceBefore          Uniform[float64]
	FirstLineIndent      Uniform[float64]
	Alignment            Uniform[string]
	// Kind is the spanned blocks' own uniform BlockKind (task #233's
	// own fix): lets the toolbar reflect a bullet/numbered list button
	// as active when the cursor sits in one, the same way Alignment
	// already lets it reflect Left/Center/Right/Justify.
	Kind Uniform[BlockKind]
}

// CurrentBlockFormat computes blockFormatState for d's primary
// cursor. Uses spannedBlockRange, not spannedBlocks, since this runs
// on every redraw and must not collapse extra cursors as a side
// effect of merely querying state.
func (d *Document) CurrentBlockFormat() blockFormatState {
	first, last := d.SpannedBlockRange()
	return blockFormatState{
		StyleName: blockUniform(d, first, last, func(li int) string {
			name := d.Blocks[li].StyleName
			if name == "" {
				name = DefaultStyleNameForKind(d.Blocks[li].Kind)
			}
			return name
		}),
		LineHeightMultiplier: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).LineHeightMultiplier
		}),
		IndentExtra: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).IndentExtra
		}),
		IndentRight: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).IndentRight
		}),
		SpaceBefore: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).SpaceBefore
		}),
		FirstLineIndent: blockUniform(d, first, last, func(li int) float64 {
			return d.StyleForBlock(li).FirstLineIndent
		}),
		Alignment: blockUniform(d, first, last, func(li int) string {
			return NormalizeAlignment(d.StyleForBlock(li).Alignment)
		}),
		Kind: blockUniform(d, first, last, func(li int) BlockKind {
			return d.Blocks[li].Kind
		}),
	}
}
