package model

// MaxFontSizeByLine returns, per logical line, the largest explicit
// charFormat.FontSize anywhere on that line (0 for a line with no
// per-character size overrides at all) -- computed for every line in
// one forward pass over the buffer, the same single-sweep shape
// columnCountsByLine uses, since layout needs it per line and a
// per-line rescan would be O(n^2).
func (d *Document) MaxFontSizeByLine() []float64 {
	out := make([]float64, len(d.Blocks))
	li := 0
	n := d.Len()
	for i := 0; i < n && li < len(out); i++ {
		if d.RuneAt(i) == '\n' {
			li++
			continue
		}
		if s := d.FmtAt(i).FontSize; s > out[li] {
			out[li] = s
		}
	}
	return out
}

// CharLayout is where character i is drawn: X is its left edge, Y its
// baseline (an absolute coordinate in the whole tall multi-page
// document, not relative to Page's own top), Line the index into
// layout's Lines, Page which page (see pageTop) it's laid out on, and
// Column which side-by-side column on that page (see columnLeft) --
// how many columns exist there is a per-block property (see
// blocks.go's BlockMeta.ColumnCount), not a single page-wide number,
// so Column's range varies by row rather than being fixed for the
// whole document.
type CharLayout struct {
	X, Y   float64
	Line   int
	Page   int
	Column int
}

// HyphenMark is one soft, computed-at-layout-time hyphen task #97's
// own word-lookahead decided to insert -- never a real document
// character (see hyphenation.go's own doc comment for why), just a
// pixel position for main.gox's redraw to paint a "-" glyph at.
type HyphenMark struct {
	X, Y float64
}

// Layout is the computed position of every character in a document,
// word-wrapped to a page's content width and broken onto a new page
// (Pages) whenever a row wouldn't fit within the current one's content
// bottom. Line breaks within a page happen on '\n' (an explicit
// Enter), a soft break, a hyphenation.go-chosen break point (Hyphens
// records where each inserted "-" glyph goes) for a word marked
// CharFormat.Hyphenatable, or, failing all three, mid-word -- this is
// a character-
// based wrap, not word-based, so a very long unbroken (or
// unhyphenatable) word can still overflow a line.
type Layout struct {
	Chars   []CharLayout // parallel to document's characters, plus one extra trailing entry for the end-of-document caret position
	Hyphens []HyphenMark
	Lines   int
	Pages   int // total page count (at least 1, even for an empty document)
}

// Abs is float64's absolute value -- small enough (and used often
// enough in this file's distance comparisons) that pulling in "math"
// for it isn't worth it.
func Abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// ZoomMode is how the toolbar's Zoom picker (main.gox's resizeCanvas)
// decides the canvas's current scale factor. zoomFixed (100%/50%)
// leaves it exactly as picked, independent of window size;
// zoomFitWidth/zoomFitHeight recompute it (resolveZoom) against
// whatever space is actually available every time resizeCanvas runs
// -- including on a live window resize -- so "Fit Width" keeps
// fitting rather than freezing the last-computed factor. Defaults to
// zoomFixed at zoom 1 (100%), not a fit mode, so a document's canvas
// is exactly page-width wide at startup regardless of window size --
// see newEditor.
type ZoomMode int

const (
	ZoomFixed ZoomMode = iota
	ZoomFitWidth
	ZoomFitHeight
)

// ResolveZoom computes the effective zoom factor for mode:
// zoomFitWidth divides the available width by the page's own width,
// zoomFitHeight divides the available height by the page's own
// height, and zoomFixed (or an invalid availW for Fit Width, e.g. 0
// before the DOM has laid out at all) just returns current unchanged.
// Pulled out of resizeCanvas (which is otherwise all DOM/Canvas calls,
// wasm-only) so this arithmetic -- the actual "what should the zoom
// number be" decision -- has a plain native unit test, the same
// pure-logic-out-of-main.gox split every other sizing helper in this
// file already gets.
func ResolveZoom(mode ZoomMode, current, availW, availH, pageW, pageH float64) float64 {
	switch mode {
	case ZoomFitWidth:
		if availW > 0 && pageW > 0 {
			return availW / pageW
		}
	case ZoomFitHeight:
		if pageH > 0 {
			return availH / pageH
		}
	}
	return current
}

// HitTest returns the index of the character position closest to
// (clickX, clickY) within the given page -- the same index space as
// document.Cursor, so its result can be assigned directly to Cursor/
// Anchor on a click. The caller resolves the page first (pageForY),
// rather than HitTest inferring it from clickY itself, so a click
// below the whole document (or in the visual gap between two pages)
// still resolves to a sensible page instead of whatever a raw
// nearest-Y search across the whole tall document happens to prefer.
//
// Two side-by-side columns on the same page share the same Y range
// (column 2's row 5 sits at roughly the same Y as column 1's row 5),
// which would make a naive "closest Y across the whole page" search
// match whichever column's row happens to be closest to clickY --
// possibly the wrong one, if clickX was actually within the other
// column. Rather than have the caller resolve a column up front the
// way it resolves the page (columns are a per-block property now --
// see BlockMeta.ColumnCount -- so there's no single page-wide count to
// resolve clickX against with columnLeft/columnContentWidth), ties on
// Y distance are broken by X distance instead: among every character
// sharing the minimum Y distance, whichever is also closest in X wins,
// and its Line becomes the target row. Columns never overlap in X
// (columnGap always separates them), so whichever column's characters
// actually sit under clickX will always win that tie-break -- no need
// to know how many columns exist at all.
//
// Finds the target row from the actual per-character Y layoutDocument
// computed (not a fixed-lineHeight guess), since a heading's row is
// taller than a plain paragraph's -- guessing from a constant would
// misidentify which row a click below a heading landed on.
func HitTest(lay *Layout, page int, clickX, clickY float64) int {
	targetLine := -1
	bestYDist, bestXDist := 1e18, 1e18
	for _, cl := range lay.Chars {
		if cl.Page != page {
			continue
		}
		yDist := Abs(cl.Y - clickY)
		xDist := Abs(cl.X - clickX)
		if yDist < bestYDist || (yDist == bestYDist && xDist < bestXDist) {
			bestYDist, bestXDist = yDist, xDist
			targetLine = cl.Line
		}
	}
	if targetLine == -1 {
		// This page has no characters yet (a page past the end of the
		// document) -- fall back to the very end of the document, the
		// closest sensible position to "where text would go next".
		return len(lay.Chars) - 1
	}

	best, bestDist := 0, 1e18
	for i, cl := range lay.Chars {
		if cl.Line != targetLine {
			continue
		}
		dist := Abs(cl.X - clickX)
		if dist < bestDist {
			best, bestDist = i, dist
		}
	}
	return best
}

// LineStart and LineEnd find the first/last character index sharing
// idx's own (word-wrapped visual) line, for Home/End -- promoted here
// from what used to be main.gox's own unexported lineStart/lineEnd
// (task #107's own native mobile backend needed the identical logic,
// and both only ever operate on a *Layout, no wasm dependency, the
// same portability reasoning that already moved HitTest/
// PrevGraphemeBoundary/NextGraphemeBoundary/CaretHeightAt/RowBoxTop
// here rather than leaving them native-only reimplementations).
func LineStart(lay *Layout, idx int) int {
	line := lay.Chars[idx].Line
	for i := idx; i > 0; i-- {
		if lay.Chars[i-1].Line != line {
			return i
		}
	}
	return 0
}

func LineEnd(lay *Layout, idx int) int {
	line := lay.Chars[idx].Line
	for i := idx; i < len(lay.Chars)-1; i++ {
		if lay.Chars[i+1].Line != line {
			return i
		}
	}
	return len(lay.Chars) - 1
}
