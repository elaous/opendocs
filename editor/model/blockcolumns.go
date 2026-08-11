// blockcolumns.go holds blocks.go's own multi-column layout controls
// (count/gap/width-ratio, each on the same sparse "0/nil means inherit
// from the previous block" footing -- see BlockMeta's own doc comment
// in blocks.go) -- split out of blocks.go alongside blockshortcuts.go/
// blockformat.go/blockimages.go/blocktables.go.
package model

// EffectiveColumnCount returns the column count actually in effect at
// block li: its own ColumnCount if it explicitly set one, otherwise
// the nearest explicit value at or before li, or 1 if none of blocks[0:li+1]
// ever set one. A one-off, random-access query (used by SetColumnCount
// to find "whatever was in effect before this edit" at an arbitrary
// block) -- a rendering/layout pass over every line should use
// columnCountsByLine instead, which computes the same thing for every
// line in one forward pass rather than paying this backward scan once
// per line.
func EffectiveColumnCount(blocks []BlockMeta, li int) int {
	for i := li; i >= 0; i-- {
		if blocks[i].ColumnCount > 0 {
			return blocks[i].ColumnCount
		}
	}
	return 1
}

// ColumnCountsByLine returns, for every block in blocks, the column
// count actually in effect there -- the same value effectiveColumnCount
// would return for that index, computed for all of them together in a
// single forward pass (each block either sets a new value or carries
// the previous one forward) instead of a backward scan per line.
func ColumnCountsByLine(blocks []BlockMeta) []int {
	out := make([]int, len(blocks))
	cols := 1
	for i, b := range blocks {
		if b.ColumnCount > 0 {
			cols = b.ColumnCount
		}
		out[i] = cols
	}
	return out
}

// SetColumnCount changes how many side-by-side columns the page
// layout uses from here on, clamped to [1, 4] -- the toolbar Columns
// buttons' effect. With no selection, it writes an open-ended marker
// on the primary cursor's own block: that value becomes the new
// default for every following block until some later block sets its
// own marker (see effectiveColumnCount) -- a mode switch, like
// changing the ruler in a word processor, not a one-off edit. With a
// selection, the change is bounded to exactly the blocks it touches:
// unless the block right after the selection already has a marker of
// its own, this writes one there restoring whatever value was in
// effect just past the selection, so applying "2 columns" to the
// middle of a document doesn't also affect everything after it --
// this is what makes "half a page in two columns, the rest in one"
// possible. Collapses any active multi-cursor state first, same
// reasoning as toggleListKind: which blocks a selection spans is a
// single, primary-cursor-specific notion.
func (d *Document) SetColumnCount(n int) {
	if n < 1 {
		n = 1
	}
	if n > 4 {
		n = 4
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnCount == 0 {
		d.Blocks[last+1].ColumnCount = EffectiveColumnCount(d.Blocks, last)
	}
	d.Blocks[first].ColumnCount = n
	// Picking a plain N-column layout means "even split, no
	// asymmetry" -- clear any "2+1"/"1+2" override this exact block
	// previously carried (see BlockMeta.ColumnWidths) rather than
	// leaving a now-stale weight list behind it.
	d.Blocks[first].ColumnWidths = nil
}

// minColumnGap/maxColumnGap bound SetColumnGap's input, the same
// "clamp rather than reject" posture SetColumnCount's own [1, 4] clamp
// takes. minColumnGap is deliberately > 0: 0 is ColumnGap's own
// "inherit" sentinel (see BlockMeta.ColumnGap), so a real override can
// never collide with it.
const (
	minColumnGap = 4.0
	maxColumnGap = 120.0
)

// EffectiveColumnGap returns the column gap actually in effect at
// block li -- its own ColumnGap if it explicitly set one, otherwise the
// nearest explicit value at or before li, or DefaultColumnGap if none
// of blocks[0:li+1] ever set one. The exact same shape as
// EffectiveColumnCount, just resolving ColumnGap instead of ColumnCount
// and falling back to DefaultColumnGap instead of 1.
func EffectiveColumnGap(blocks []BlockMeta, li int) float64 {
	for i := li; i >= 0; i-- {
		if blocks[i].ColumnGap > 0 {
			return blocks[i].ColumnGap
		}
	}
	return DefaultColumnGap
}

// ColumnGapsByLine returns, for every block in blocks, the column gap
// actually in effect there -- the exact same shape as
// ColumnCountsByLine, just resolving ColumnGap instead of ColumnCount.
func ColumnGapsByLine(blocks []BlockMeta) []float64 {
	out := make([]float64, len(blocks))
	gap := DefaultColumnGap
	for i, b := range blocks {
		if b.ColumnGap > 0 {
			gap = b.ColumnGap
		}
		out[i] = gap
	}
	return out
}

// SetColumnGap changes the horizontal whitespace between columns from
// here on, clamped to [minColumnGap, maxColumnGap] -- the Column
// Spacing picker's own effect, mirroring SetColumnCount exactly (same
// open-ended "from here on" marker with no selection, same
// selection-bounded restore-the-prior-value-just-past-it behavior with
// one) with ColumnGap in place of ColumnCount throughout.
func (d *Document) SetColumnGap(px float64) {
	if px < minColumnGap {
		px = minColumnGap
	}
	if px > maxColumnGap {
		px = maxColumnGap
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnGap == 0 {
		d.Blocks[last+1].ColumnGap = EffectiveColumnGap(d.Blocks, last)
	}
	d.Blocks[first].ColumnGap = px
}

// EffectiveColumnWidths returns the column width-ratio list actually in
// effect at block li -- its own ColumnWidths if it explicitly set one
// (len > 0), otherwise the nearest explicit list at or before li, or
// nil if none of blocks[0:li+1] ever set one (meaning "even split",
// see BlockMeta.ColumnWidths). The exact same shape as
// EffectiveColumnCount/EffectiveColumnGap, just resolving ColumnWidths
// and falling back to nil instead of a numeric default.
func EffectiveColumnWidths(blocks []BlockMeta, li int) []float64 {
	for i := li; i >= 0; i-- {
		if len(blocks[i].ColumnWidths) > 0 {
			return blocks[i].ColumnWidths
		}
	}
	return nil
}

// ColumnWidthsByLine returns, for every block in blocks, the column
// width-ratio list actually in effect there -- the exact same shape as
// ColumnCountsByLine/ColumnGapsByLine, just resolving ColumnWidths.
func ColumnWidthsByLine(blocks []BlockMeta) [][]float64 {
	out := make([][]float64, len(blocks))
	var widths []float64
	for i, b := range blocks {
		if len(b.ColumnWidths) > 0 {
			widths = b.ColumnWidths
		}
		out[i] = widths
	}
	return out
}

// ColumnWidthsEqual reports whether a and b are the same width-ratio
// list -- both nil (or both empty) counts as equal. Slices aren't
// comparable with Go's own == the way ColumnCount/ColumnGap's plain
// ints are, so layout.go's own region-transition check (editor
// package, wasm-only) uses this instead to detect whether
// ColumnWidths actually changed between two adjacent lines.
func ColumnWidthsEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SetColumnWidths applies an explicit width-ratio layout (task #136's
// asymmetric "2+1"/"1+2" presets) from here on -- e.g. weights
// [2, 1] for "2+1" (a wide column then a narrow one), [1, 2] for "1+2"
// (the mirror image). Sets both ColumnCount (len(weights), clamped to
// [1, 4] the same as SetColumnCount) and ColumnWidths (a copy of
// weights) together on the same block, mirroring SetColumnCount's own
// open-ended (no selection) / selection-bounded behavior exactly --
// restoring both the prior ColumnCount and ColumnWidths on the block
// right after a bounded selection, not just ColumnCount. A nil or
// empty weights is a no-op: there's no sensible "0-column" layout to
// apply.
func (d *Document) SetColumnWidths(weights []float64) {
	if len(weights) == 0 {
		return
	}
	n := len(weights)
	if n > 4 {
		n = 4
		weights = weights[:4]
	}
	cp := append([]float64(nil), weights...)
	d.CollapseCursors()
	lines := d.LogicalLines()
	lo, hi := d.Selection()
	first := LineContaining(lines, lo)
	last := first
	bounded := d.HasSelection()
	if bounded {
		last = LineContaining(lines, hi)
	}
	if bounded && last+1 < len(d.Blocks) && d.Blocks[last+1].ColumnCount == 0 {
		d.Blocks[last+1].ColumnCount = EffectiveColumnCount(d.Blocks, last)
		d.Blocks[last+1].ColumnWidths = EffectiveColumnWidths(d.Blocks, last)
	}
	d.Blocks[first].ColumnCount = n
	d.Blocks[first].ColumnWidths = cp
}
