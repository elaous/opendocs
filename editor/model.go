//go:build js && wasm

// Package main implements OnDesign's canvas-rendered block editor:
// the "Google Docs meets Notion" generic block model (paragraph,
// heading, bullet/numbered list, quote, code), ported from
// gojiberry/examples/canvas-editor-app and generalized from flat rich
// text into typed blocks. model.go holds the document itself
// (independent of rendering); blocks.go adds block-kind tracking and
// Markdown-style shortcuts on top of it; linewise.go adds
// VSCode-style line/word commands; layout.go does word-wrap/
// hit-testing, kind-aware (a heading is bigger, a list item is
// indented); main.gox wires it all to a real canvas, a hidden input
// for keyboard capture, and a formatting toolbar.
package main

import "encoding/json"

// charFormat is the formatting applied to a single character.
type charFormat struct {
	Bold   bool
	Italic bool
}

// document is the whole editor buffer: a flat sequence of characters,
// each with its own format, plus a cursor/selection and one BlockMeta
// per logical line (see blocks.go). Keeping format per-character
// (rather than per-run) makes insertion, deletion, and toggling
// bold/italic on an arbitrary range simple slice operations, at the
// cost of some redundant memory for long runs of identically-formatted
// text -- a fine trade at this scale (see the root README for the
// rope/piece-table upgrade a much larger document would actually need).
//
// Invariant every mutating method below maintains: len(Blocks) ==
// len(logicalLines()) always -- one BlockMeta per line delimited by
// '\n', kept in sync as lines are created (a '\n' inserted), destroyed
// (a '\n' deleted, merging two lines), or reordered (moveLineUp/Down,
// duplicateLine).
type document struct {
	Chars  []rune
	Fmt    []charFormat
	Blocks []BlockMeta

	Cursor int // index into Chars/Fmt where the next typed character is inserted
	Anchor int // selection anchor; selection is empty when Anchor == Cursor
}

// newDocument returns an empty document with the single BlockMeta a
// zero-length buffer's one (empty) logical line always needs.
func newDocument() *document {
	return &document{Blocks: []BlockMeta{{Kind: BlockParagraph}}}
}

// selection returns the current selection as an ordered [lo, hi) range
// (possibly empty, when Anchor == Cursor).
func (d *document) selection() (lo, hi int) {
	if d.Anchor < d.Cursor {
		return d.Anchor, d.Cursor
	}
	return d.Cursor, d.Anchor
}

// hasSelection reports whether there's a non-empty selection.
func (d *document) hasSelection() bool {
	lo, hi := d.selection()
	return hi > lo
}

// insert inserts text at the cursor (replacing the selection first, if
// any), formatted like the character immediately before the insertion
// point (or unformatted, at the very start of the document). Any '\n'
// within text grows Blocks with a new, default-Paragraph entry per new
// line, keeping document's invariant intact even for a plain multi-line
// paste -- newlineSmart (blocks.go) is the dedicated Enter-key path
// that overrides this default with real list-continuation behavior.
func (d *document) insert(text string) {
	if d.hasSelection() {
		d.deleteSelection()
	}
	format := charFormat{}
	if d.Cursor > 0 {
		format = d.Fmt[d.Cursor-1]
	}
	runes := []rune(text)
	startLine := lineContaining(d.logicalLines(), d.Cursor)

	newChars := make([]rune, 0, len(d.Chars)+len(runes))
	newFmt := make([]charFormat, 0, len(d.Fmt)+len(runes))
	newChars = append(newChars, d.Chars[:d.Cursor]...)
	newFmt = append(newFmt, d.Fmt[:d.Cursor]...)
	for range runes {
		newFmt = append(newFmt, format)
	}
	newChars = append(newChars, runes...)
	newChars = append(newChars, d.Chars[d.Cursor:]...)
	newFmt = append(newFmt, d.Fmt[d.Cursor:]...)
	d.Chars = newChars
	d.Fmt = newFmt

	if newLines := countRune(runes, '\n'); newLines > 0 {
		inserted := make([]BlockMeta, newLines)
		for i := range inserted {
			inserted[i] = BlockMeta{Kind: BlockParagraph}
		}
		blocks := make([]BlockMeta, 0, len(d.Blocks)+newLines)
		blocks = append(blocks, d.Blocks[:startLine+1]...)
		blocks = append(blocks, inserted...)
		blocks = append(blocks, d.Blocks[startLine+1:]...)
		d.Blocks = blocks
	}

	d.Cursor += len(runes)
	d.Anchor = d.Cursor
}

func countRune(rs []rune, target rune) int {
	n := 0
	for _, r := range rs {
		if r == target {
			n++
		}
	}
	return n
}

// deleteSelection removes the current selection, if any, and collapses
// the cursor to where it started, removing one BlockMeta per '\n'
// the selection spanned. Reports whether anything was deleted.
func (d *document) deleteSelection() bool {
	lo, hi := d.selection()
	if hi <= lo {
		return false
	}
	removedLines := countRune(d.Chars[lo:hi], '\n')
	if removedLines > 0 {
		start := lineContaining(d.logicalLines(), lo) + 1
		d.Blocks = append(d.Blocks[:start], d.Blocks[start+removedLines:]...)
	}
	d.Chars = append(d.Chars[:lo], d.Chars[hi:]...)
	d.Fmt = append(d.Fmt[:lo], d.Fmt[hi:]...)
	d.Cursor = lo
	d.Anchor = lo
	if len(d.Chars) == 0 {
		// Clearing the entire document resets its one remaining (empty)
		// block back to Paragraph, matching Google Docs: deleting
		// everything, including a heading, leaves plain "Normal text"
		// behind rather than an empty heading.
		d.Blocks[0].Kind = BlockParagraph
	}
	return true
}

// backspace deletes the selection, or the character before the
// cursor if there's no selection -- removing the BlockMeta for the
// line that gets merged away when that character is a '\n'.
func (d *document) backspace() {
	if d.deleteSelection() {
		return
	}
	if d.Cursor == 0 {
		return
	}
	mergedLine := -1
	if d.Chars[d.Cursor-1] == '\n' {
		mergedLine = lineContaining(d.logicalLines(), d.Cursor)
	}
	d.Chars = append(d.Chars[:d.Cursor-1], d.Chars[d.Cursor:]...)
	d.Fmt = append(d.Fmt[:d.Cursor-1], d.Fmt[d.Cursor:]...)
	d.Cursor--
	d.Anchor = d.Cursor
	if mergedLine >= 0 {
		d.Blocks = append(d.Blocks[:mergedLine], d.Blocks[mergedLine+1:]...)
	}
}

// delete deletes the selection, or the character after the cursor if
// there's no selection -- removing the BlockMeta for the line that
// gets merged away when that character is a '\n'.
func (d *document) delete() {
	if d.deleteSelection() {
		return
	}
	if d.Cursor >= len(d.Chars) {
		return
	}
	mergedLine := -1
	if d.Chars[d.Cursor] == '\n' {
		mergedLine = lineContaining(d.logicalLines(), d.Cursor+1)
	}
	d.Chars = append(d.Chars[:d.Cursor], d.Chars[d.Cursor+1:]...)
	d.Fmt = append(d.Fmt[:d.Cursor], d.Fmt[d.Cursor+1:]...)
	if mergedLine >= 0 {
		d.Blocks = append(d.Blocks[:mergedLine], d.Blocks[mergedLine+1:]...)
	}
}

// moveCursor sets the cursor to idx (clamped in range), extending the
// selection instead of collapsing it when extend is true (e.g.
// Shift+ArrowLeft/Right).
func (d *document) moveCursor(idx int, extend bool) {
	if idx < 0 {
		idx = 0
	}
	if idx > len(d.Chars) {
		idx = len(d.Chars)
	}
	d.Cursor = idx
	if !extend {
		d.Anchor = idx
	}
}

// formatKind selects which field toggleSelectionFormat flips.
type formatKind int

const (
	formatBold formatKind = iota
	formatItalic
)

// toggleSelectionFormat flips Bold or Italic (per kind) across every
// character in [lo, hi). The new value is based on the *first*
// selected character, so selecting mixed formatting and clicking Bold
// makes the whole selection bold (rather than an inconsistent
// per-char toggle).
func (d *document) toggleSelectionFormat(lo, hi int, kind formatKind) {
	if hi <= lo || lo < 0 || hi > len(d.Fmt) {
		return
	}
	var target bool
	if kind == formatBold {
		target = !d.Fmt[lo].Bold
	} else {
		target = !d.Fmt[lo].Italic
	}
	for i := lo; i < hi; i++ {
		if kind == formatBold {
			d.Fmt[i].Bold = target
		} else {
			d.Fmt[i].Italic = target
		}
	}
}

// run is a maximal span of consecutive characters sharing the same
// format -- the unit a document (de)serializes to/from, and the unit
// layout.go measures/draws in one font-switch instead of
// per-character.
type run struct {
	Text   string `json:"text"`
	Bold   bool   `json:"bold"`
	Italic bool   `json:"italic"`
}

// serializedDocument is marshalDocument/unmarshalDocument's wire
// format: the run-length-encoded text (as canvas-editor-app's own
// format already was) plus the per-line block kinds this editor adds.
type serializedDocument struct {
	Runs   []run       `json:"runs"`
	Blocks []BlockMeta `json:"blocks"`
}

// runs merges d's per-character format into the fewest runs that
// reproduce it exactly.
func (d *document) runs() []run {
	var out []run
	for i, ch := range d.Chars {
		f := d.Fmt[i]
		if n := len(out); n > 0 && out[n-1].Bold == f.Bold && out[n-1].Italic == f.Italic {
			out[n-1].Text += string(ch)
			continue
		}
		out = append(out, run{Text: string(ch), Bold: f.Bold, Italic: f.Italic})
	}
	return out
}

// marshalDocument serializes d to JSON via its run-length encoding
// plus its block kinds.
func marshalDocument(d *document) (string, error) {
	b, err := json.Marshal(serializedDocument{Runs: d.runs(), Blocks: d.Blocks})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// unmarshalDocument rebuilds a document from marshalDocument's output.
func unmarshalDocument(data string) (*document, error) {
	var sd serializedDocument
	if err := json.Unmarshal([]byte(data), &sd); err != nil {
		return nil, err
	}
	d := newDocument()
	for _, r := range sd.Runs {
		for _, ch := range r.Text {
			d.Chars = append(d.Chars, ch)
			d.Fmt = append(d.Fmt, charFormat{Bold: r.Bold, Italic: r.Italic})
		}
	}
	if len(sd.Blocks) > 0 {
		d.Blocks = sd.Blocks
	}
	// Guard against a corrupt/truncated save rather than panic on a
	// length mismatch later -- pad or trim Blocks back to invariant.
	want := len(d.logicalLines())
	for len(d.Blocks) < want {
		d.Blocks = append(d.Blocks, BlockMeta{Kind: BlockParagraph})
	}
	if len(d.Blocks) > want {
		d.Blocks = d.Blocks[:want]
	}
	return d, nil
}
