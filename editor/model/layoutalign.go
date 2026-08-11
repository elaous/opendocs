package model

// Alignment values a paragraph's Style/BlockMeta.Alignment can hold --
// AlignLeft is also what "" (unset) normalizes to, so a document/style
// that's never touched alignment renders exactly as before this
// feature existed.
const (
	AlignLeft    = "left"
	AlignCenter  = "center"
	AlignRight   = "right"
	AlignJustify = "justify"
)

// NormalizeAlignment maps "" (unset) and any unrecognized value to
// alignLeft, the same graceful-degrade parsePageSizeName's own doc
// comment describes for an unrecognized page-size string.
func NormalizeAlignment(s string) string {
	switch s {
	case AlignCenter, AlignRight, AlignJustify:
		return s
	default:
		return AlignLeft
	}
}

// ApplyRowAlignment shifts a non-left-aligned row's characters
// horizontally to match its resolved alignment -- layoutDocument's own
// character-by-character stream only ever produces a left-aligned
// position (text starting flush at the row's own available left
// edge), so this is a second pass over its output rather than
// something threaded into that already-dense loop directly.
//
// chars is layoutDocument's own lay.Chars, mutated in place and
// returned for convenience. runes is the document's text, rune-indexed
// the same way chars is (runes[i] is the rune chars[i] positions),
// needed only to find the interior space characters a justified row
// stretches. rowLogicalLine maps each visual row (0-based, matching
// charLayout.Line) to the BlockMeta/logical-line index its text
// belongs to; alignmentByLine is that same logical line's own resolved
// (normalizeAlignment'd) alignment. rowLeft/rowContentRight/rowWidth
// are per-row: rowLeft is the row's own actual left-aligned start X
// (already reflecting indent, first-line-indent, and -- see the scope
// limit below -- NOT any floating-image carve-out), rowContentRight is
// the X immediately past the row's own last character, and rowWidth is
// the frame's full available width from rowLeft to its own right edge.
//
// Known scope limit: rowWidth is always the row's *full* frame width,
// never narrowed for a row a floating image's exclusion rect actually
// split into more than one horizontal interval (layoutDocument itself
// tracks those narrower intervals for word-wrap, but doesn't thread
// them through to here) -- a centered/right/justified row that happens
// to share its band with a float may shift text over the image rather
// than respecting the narrower gap. Floats combined with non-left
// alignment is a rare enough combination that this is an accepted,
// documented gap rather than a reason to thread interval-level
// tracking through ApplyRowAlignment too.
func ApplyRowAlignment(chars []CharLayout, runes []rune, rowLogicalLine []int, alignmentByLine []string, rowLeft, rowContentRight, rowWidth []float64) []CharLayout {
	numRows := len(rowLeft)
	if numRows == 0 {
		return chars
	}
	// Every row's own characters are contiguous in chars (Line only
	// ever increases as layoutDocument's single forward pass runs), so
	// one linear scan finds each row's own [start, end) index range --
	// O(n) total, rather than an O(rows*n) rescan of chars per row.
	rowStart := make([]int, numRows)
	rowEnd := make([]int, numRows)
	cur := 0
	for i, cl := range chars {
		if cl.Line != cur {
			rowEnd[cur] = i
			cur = cl.Line
			rowStart[cur] = i
		}
	}
	rowEnd[cur] = len(chars)

	for row := 0; row < numRows; row++ {
		align := AlignLeft
		if li := rowLogicalLine[row]; li >= 0 && li < len(alignmentByLine) {
			align = alignmentByLine[li]
		}
		if align == AlignLeft {
			continue
		}
		lo, hi := rowStart[row], rowEnd[row]
		extra := rowWidth[row] - (rowContentRight[row] - rowLeft[row])
		if extra <= 0 {
			continue // the row already fills (or overflows) its own available width
		}
		switch align {
		case AlignCenter:
			shiftRange(chars, lo, hi, extra/2)
		case AlignRight:
			shiftRange(chars, lo, hi, extra)
		case AlignJustify:
			// The last row of a justified paragraph stays left-aligned
			// -- every real word processor's own convention, since
			// stretching a short final line out to the full margin
			// reads as a mistake, not a deliberate choice.
			if row == numRows-1 || rowLogicalLine[row+1] != rowLogicalLine[row] {
				continue
			}
			justifyRange(chars, runes, lo, hi, extra)
		}
	}
	return chars
}

// shiftRange adds dx to every character's X in chars[lo:hi).
func shiftRange(chars []CharLayout, lo, hi int, dx float64) {
	for i := lo; i < hi; i++ {
		chars[i].X += dx
	}
}

// justifyRange distributes extra pixels of width evenly across the
// interior space characters within chars[lo:hi) -- InDesign/Word's own
// "justify" stretches the gaps *between* words, not the letters within
// them. A row with no interior space (one long word/run) is left
// exactly as laid out: there's nothing to stretch that wouldn't distort
// the word itself.
func justifyRange(chars []CharLayout, runes []rune, lo, hi int, extra float64) {
	var spaces []int
	for i := lo; i < hi; i++ {
		if i < len(runes) && runes[i] == ' ' {
			spaces = append(spaces, i)
		}
	}
	if len(spaces) == 0 {
		return
	}
	perSpace := extra / float64(len(spaces))
	si, shift := 0, 0.0
	for i := lo; i < hi; i++ {
		chars[i].X += shift
		if si < len(spaces) && spaces[si] == i {
			shift += perSpace
			si++
		}
	}
}
