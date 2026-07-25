// a11y.go holds the pure half of task #88's screen-reader support: a
// canvas-rendered document has no DOM text of its own for assistive
// technology to read at all -- see this app's own README/index.html
// intro text ("there is no contenteditable or <textarea> anywhere").
// DescribeCursorContext computes what a screen reader should be told
// after a cursor move or edit; the wasm-only half (a11y.go, editor
// package) pushes that string into a dedicated, visually-hidden
// aria-live region (#a11y-live) on every redraw -- deliberately not
// the existing #editor-hidden-input capture element, whose own
// "input" listener (main.gox) immediately clears and re-interprets
// any non-empty value as freshly-typed content: writing an announcement
// there would corrupt the document instead of merely announcing it.
package model

import "strconv"

// DescribeCursorContext returns what a screen reader should announce
// for d's own current cursor/selection state: a short "N characters
// selected: <text>" summary when there's a selection (so committing
// Bold/Italic/a Link/etc. to a selection is intelligible without
// requiring sighted confirmation of what was acted on), or the full
// text of the block the (collapsed) cursor sits in otherwise -- the
// same "hear the paragraph you're editing, the way a real text field
// would announce it" contract typing into an ordinary <textarea>
// already gives for free. "" for an out-of-range cursor (shouldn't
// happen in practice, but Blocks/LogicalLines can transiently
// disagree mid-mutation the same way other Blocks-indexed lookups
// already guard against).
func (d *Document) DescribeCursorContext() string {
	if d.HasSelection() {
		lo, hi := d.Selection()
		n := hi - lo
		unit := "characters"
		if n == 1 {
			unit = "character"
		}
		return strconv.Itoa(n) + " " + unit + " selected: " + d.TextRange(lo, hi)
	}
	lines := d.LogicalLines()
	li := d.LineOf(d.Cursor)
	if li < 0 || li >= len(lines) {
		return ""
	}
	return d.TextRange(lines[li].Start, lines[li].End)
}
