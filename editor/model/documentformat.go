// documentformat.go holds document.go's own character-formatting
// setters (bold/italic/underline/strikethrough/superscript/subscript,
// font size/family, color/highlight, case transforms) and their
// toolbar-facing query counterpart (Uniform/FormatState/
// CurrentFormat) -- split out of document.go alongside documentedit.go/
// documentserialize.go.
package model

import "unicode"

// formatKind selects which field toggleSelectionFormat flips.
type formatKind int

const (
	FormatBold formatKind = iota
	FormatItalic
	FormatUnderline
	FormatSuperscript
	FormatStrikethrough
	FormatSubscript
	// FormatHyphenatable flips CharFormat.Hyphenatable -- see that
	// field's own doc comment. Unlike Superscript/Subscript, it has no
	// mutually-exclusive counterpart to clear alongside it.
	FormatHyphenatable
)

// fieldOf returns a pointer to the field kind selects within f, so
// toggleSelectionFormat/toggleSelectionFormatAllCursors can read and
// flip it generically instead of an if/else chain repeated per kind.
func (kind formatKind) fieldOf(f *CharFormat) *bool {
	switch kind {
	case FormatBold:
		return &f.Bold
	case FormatItalic:
		return &f.Italic
	case FormatUnderline:
		return &f.Underline
	case FormatStrikethrough:
		return &f.Strikethrough
	case FormatSubscript:
		return &f.Subscript
	case FormatHyphenatable:
		return &f.Hyphenatable
	default:
		return &f.Superscript
	}
}

// toggleSelectionFormat flips the field kind selects across every
// character in [lo, hi). The new value is based on the *first*
// selected character, so selecting mixed formatting and clicking Bold
// makes the whole selection bold (rather than an inconsistent
// per-char toggle). Superscript and Subscript are mutually exclusive
// -- switching one on for a character clears the other, the same
// convention every real word processor's own Superscript/Subscript
// pair follows, since a glyph can't visually be raised and lowered at
// once and FontFor's own 0.65x shrink doesn't stack -- toggling either
// one off just leaves both off, no special-casing needed there.
func (d *Document) toggleSelectionFormat(lo, hi int, kind formatKind) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	first := d.FmtAt(lo)
	target := !*kind.fieldOf(&first)
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		*kind.fieldOf(&f) = target
		if target && kind == FormatSuperscript {
			f.Subscript = false
		} else if target && kind == FormatSubscript {
			f.Superscript = false
		}
		d.SetFmtAt(i, f)
	}
}

// ToggleSelectionFormatAllCursors flips the field kind selects across
// every live cursor's own selection (a no-op for any cursor with
// none) -- the toolbar Bold/Italic/Underline/Superscript buttons'
// effect.
func (d *Document) ToggleSelectionFormatAllCursors(kind formatKind) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.toggleSelectionFormat(lo, hi, kind)
	}
}

// toggleCharacterStyle sets charFormat.StyleName to name across every
// character in [lo, hi), or clears it (back to "", meaning "no
// character style") if the selection's first character already carries
// name -- the same first-character-decides toggle rule
// toggleSelectionFormat uses for Bold/Italic/Underline/Superscript,
// just writing a Style by name (see styles.go) instead of flipping one
// bool field. This is how a character-scoped style like Link gets
// applied to or removed from a run of text.
func (d *Document) toggleCharacterStyle(lo, hi int, name string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	target := name
	if d.FmtAt(lo).StyleName == name {
		target = ""
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.StyleName = target
		d.SetFmtAt(i, f)
	}
}

// toggleCharacterStyleAllCursors applies toggleCharacterStyle across
// every live cursor's own selection (a no-op for any cursor with none)
// -- the toolbar Link button's effect.
func (d *Document) toggleCharacterStyleAllCursors(name string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.toggleCharacterStyle(lo, hi, name)
	}
}

// SetSelectionFontSize sets (not toggles) charFormat.FontSize across
// every character in [lo, hi) -- px 0 clears the override back to
// "inherit from the block style" (see charFormat's own doc comment).
// A set, unlike Bold's toggle, because a size picker names a target
// state, not a flip: picking "24" twice should still mean 24.
func (d *Document) SetSelectionFontSize(lo, hi int, px float64) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.FontSize = px
		d.SetFmtAt(i, f)
	}
}

// SetSelectionFontSizeAllCursors applies setSelectionFontSize across
// every live cursor's own selection -- the toolbar font-size picker's
// effect.
func (d *Document) SetSelectionFontSizeAllCursors(px float64) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.SetSelectionFontSize(lo, hi, px)
	}
}

// setSelectionFontFamily sets charFormat.FontFamily across every
// character in [lo, hi) -- family "" clears the override back to the
// default (sans-serif, or BlockCode's own monospace). Same
// set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionFontFamily(lo, hi int, family string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.FontFamily = family
		d.SetFmtAt(i, f)
	}
}

// SetSelectionFontFamilyAllCursors applies setSelectionFontFamily
// across every live cursor's own selection -- the toolbar font-family
// picker's effect.
func (d *Document) SetSelectionFontFamilyAllCursors(family string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionFontFamily(lo, hi, family)
	}
}

// setSelectionColor sets charFormat.Color across every character in
// [lo, hi) -- color "" clears the override back to the default text
// fill. Same set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionColor(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Color = color
		d.SetFmtAt(i, f)
	}
}

// SetSelectionColorAllCursors applies setSelectionColor across every
// live cursor's own selection -- the toolbar text-color picker's
// effect.
func (d *Document) SetSelectionColorAllCursors(color string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionColor(lo, hi, color)
	}
}

// setSelectionHighlight sets charFormat.Highlight across every
// character in [lo, hi) -- color "" clears the override back to no
// highlight. Same set-not-toggle reasoning as setSelectionFontSize.
func (d *Document) setSelectionHighlight(lo, hi int, color string) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Highlight = color
		d.SetFmtAt(i, f)
	}
}

// SetSelectionHighlightAllCursors applies setSelectionHighlight across
// every live cursor's own selection -- the toolbar highlight-color
// picker's effect.
func (d *Document) SetSelectionHighlightAllCursors(color string) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.setSelectionHighlight(lo, hi, color)
	}
}

// visualFormat returns f with Href/CommentID/FootnoteID/AnchorID/
// Hyphenatable zeroed -- the "visual formatting only" scope
// clearSelectionFormat already draws, reused here so Copy Formatting's
// own snapshot/apply pair can never carry a copied selection's own
// hyperlink destination, comment-thread anchor, footnote-mark anchor,
// in-document anchor target, or hyphenation eligibility onto an
// unrelated run of text it gets painted onto.
func visualFormat(f CharFormat) CharFormat {
	f.Href = ""
	f.CommentID = ""
	f.FootnoteID = ""
	f.AnchorID = ""
	f.Hyphenatable = false
	return f
}

// SelectionFormat returns the primary cursor's own current selection's
// visual formatting -- specifically the *first* selected character's,
// the same "first character decides" convention toggleSelectionFormat
// already uses -- for Copy Formatting's own "click to copy" step. ok
// is false with no (or an empty) selection to copy from.
func (d *Document) SelectionFormat() (CharFormat, bool) {
	lo, hi := d.Anchor, d.Cursor
	if lo > hi {
		lo, hi = hi, lo
	}
	if hi <= lo || lo < 0 || hi > d.Len() {
		return CharFormat{}, false
	}
	return visualFormat(d.FmtAt(lo)), true
}

// applySelectionFormat overwrites every *visual* charFormat field
// (the same set clearSelectionFormat resets) across [lo, hi) with f's
// own values, leaving each character's own Href/CommentID/FootnoteID/
// AnchorID exactly as they already were -- f itself never carries them
// either (see visualFormat), so there's nothing to overwrite them with
// even by accident.
func (d *Document) applySelectionFormat(lo, hi int, f CharFormat) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		existing := d.FmtAt(i)
		f.Href, f.CommentID, f.FootnoteID, f.AnchorID = existing.Href, existing.CommentID, existing.FootnoteID, existing.AnchorID
		d.SetFmtAt(i, f)
	}
}

// ApplySelectionFormatAllCursors applies applySelectionFormat across
// every live cursor's own selection (a no-op for any cursor with
// none) -- Copy Formatting's own "select new text to paint it" step.
func (d *Document) ApplySelectionFormatAllCursors(f CharFormat) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.applySelectionFormat(lo, hi, f)
	}
}

// clearSelectionFormat resets every *visual* charFormat field across
// every character in [lo, hi) back to its "inherit from the block/
// paragraph Style" default: Bold/Italic/Underline/Strikethrough/
// Superscript/Subscript/StyleName/FontSize/FontFamily/Color/Highlight. Href and
// CommentID are deliberately left untouched -- a hyperlink's
// destination and a comment thread's anchor are data associations, not
// visual formatting, the same distinction real word processors' own
// "Clear Formatting" commands draw (it strips how a link looks, not
// that it's a link).
func (d *Document) clearSelectionFormat(lo, hi int) {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return
	}
	for i := lo; i < hi; i++ {
		f := d.FmtAt(i)
		f.Bold = false
		f.Italic = false
		f.Underline = false
		f.Strikethrough = false
		f.Superscript = false
		f.Subscript = false
		f.StyleName = ""
		f.FontSize = 0
		f.FontFamily = ""
		f.Color = ""
		f.Highlight = ""
		d.SetFmtAt(i, f)
	}
}

// ClearSelectionFormatAllCursors applies clearSelectionFormat across
// every live cursor's own selection (a no-op for any cursor with none)
// -- the toolbar/menu "Clear Formatting" command's effect. Also resets
// every block that selection spans back to the "Normal" paragraph
// style, the same way a real word processor's own "Clear Formatting"
// clears paragraph-level formatting (heading level, and so on), not
// just character-level Bold/Italic/etc. Scoped per cursor's own span
// directly here rather than via SetBlockStyle (which collapses
// multi-cursor state first, wrong for this multi-cursor-aware
// command): each cursor's own selection resets its own spanned blocks
// independently, the same shape clearSelectionFormat itself already
// has.
func (d *Document) ClearSelectionFormatAllCursors() {
	lines := d.LogicalLines()
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.clearSelectionFormat(lo, hi)
		if hi <= lo {
			continue
		}
		first, last := LineContaining(lines, lo), LineContaining(lines, hi)
		for li := first; li <= last; li++ {
			d.Blocks[li].StyleName = "Normal"
		}
	}
}

// caseKind selects which text-case transform transformCaseRange
// applies.
type caseKind int

const (
	CaseUpper caseKind = iota
	CaseLower
	CaseTitle
	CaseSentence
)

// transformCaseRange transforms buf[lo:hi) in place per kind: caseUpper
// /caseLower are a flat per-character transform; caseTitle capitalizes
// the first letter of every word (defined the same way linewise.go's
// isWordChar does) and lowercases the rest; caseSentence capitalizes
// the first letter of the range and of every sentence following a
// '.', '!', or '?', lowercasing everything else -- the same
// "Capitalize Each Word"/"Sentence case" transforms most word
// processors offer alongside plain upper/lowercase.
func (d *Document) transformCaseRange(lo, hi int, kind caseKind) {
	switch kind {
	case CaseUpper, CaseLower:
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			if kind == CaseUpper {
				c.Rune = unicode.ToUpper(c.Rune)
			} else {
				c.Rune = unicode.ToLower(c.Rune)
			}
			d.buf.Set(i, c)
		}
	case CaseTitle:
		atWordStart := true
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			if isWordChar(c.Rune) {
				if atWordStart {
					c.Rune = unicode.ToUpper(c.Rune)
				} else {
					c.Rune = unicode.ToLower(c.Rune)
				}
				atWordStart = false
			} else {
				atWordStart = true
			}
			d.buf.Set(i, c)
		}
	case CaseSentence:
		atSentenceStart := true
		for i := lo; i < hi; i++ {
			c := d.buf.At(i)
			switch {
			case c.Rune == '.' || c.Rune == '!' || c.Rune == '?':
				atSentenceStart = true
			case isWordChar(c.Rune):
				if atSentenceStart {
					c.Rune = unicode.ToUpper(c.Rune)
				} else {
					c.Rune = unicode.ToLower(c.Rune)
				}
				atSentenceStart = false
			}
			d.buf.Set(i, c)
		}
	}
}

// TransformSelectionCaseAllCursors applies kind's case transform to
// every live cursor's own selection in place (a no-op for any cursor
// with none).
func (d *Document) TransformSelectionCaseAllCursors(kind caseKind) {
	for _, c := range d.Cursors() {
		lo, hi := c.Pos, c.Anchor
		if lo > hi {
			lo, hi = hi, lo
		}
		d.transformCaseRange(lo, hi, kind)
	}
}

// Uniform is selectionUniform/blockUniform's result: Value is only
// meaningful when OK is true. OK false is "mixed" -- Google Docs' own
// convention for a selection/span where the property differs
// somewhere within it, at which point a toolbar control shows blank/
// unpressed rather than any one of the differing values.
type Uniform[T comparable] struct {
	Value T
	OK    bool
}

// selectionUniform reports whether get returns the same value for
// every character in [lo, hi), returning that shared value (OK=true),
// or a "mixed" result (the zero value, OK=false) if it differs
// anywhere in the range or the range is empty.
func selectionUniform[T comparable](d *Document, lo, hi int, get func(CharFormat) T) Uniform[T] {
	if hi <= lo || lo < 0 || hi > d.Len() {
		return Uniform[T]{}
	}
	first := get(d.FmtAt(lo))
	for i := lo + 1; i < hi; i++ {
		if get(d.FmtAt(i)) != first {
			return Uniform[T]{}
		}
	}
	return Uniform[T]{Value: first, OK: true}
}

// FormatState summarizes the character formatting the toolbar should
// reflect: the primary cursor's own selection, or -- with no selection
// -- the character immediately to its left (the same "typing inherits
// from the left" rule insert() itself applies at pos-1), matching what
// typing right now would produce. Each field is "mixed" (OK=false)
// when the selection spans more than one value, the same way Google
// Docs blanks a toolbar control rather than showing an arbitrary pick.
type FormatState struct {
	Bold          Uniform[bool]
	Italic        Uniform[bool]
	Underline     Uniform[bool]
	Strikethrough Uniform[bool]
	Superscript   Uniform[bool]
	Subscript     Uniform[bool]
	StyleName     Uniform[string]
	FontSize      Uniform[float64]
	FontFamily    Uniform[string]
	Color         Uniform[string]
	Highlight     Uniform[string]
}

// CurrentFormat computes formatState for d's primary cursor. See
// formatState's own doc comment for the no-selection fallback.
func (d *Document) CurrentFormat() FormatState {
	lo, hi := d.Selection()
	if hi <= lo {
		pos := d.Cursor - 1
		if pos < 0 || pos >= d.Len() {
			return FormatState{}
		}
		lo, hi = pos, pos+1
	}
	return FormatState{
		Bold:          selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Bold }),
		Italic:        selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Italic }),
		Underline:     selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Underline }),
		Strikethrough: selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Strikethrough }),
		Superscript:   selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Superscript }),
		Subscript:     selectionUniform(d, lo, hi, func(f CharFormat) bool { return f.Subscript }),
		StyleName:     selectionUniform(d, lo, hi, func(f CharFormat) string { return f.StyleName }),
		FontSize:      selectionUniform(d, lo, hi, func(f CharFormat) float64 { return f.FontSize }),
		FontFamily:    selectionUniform(d, lo, hi, func(f CharFormat) string { return f.FontFamily }),
		Color:         selectionUniform(d, lo, hi, func(f CharFormat) string { return f.Color }),
		Highlight:     selectionUniform(d, lo, hi, func(f CharFormat) string { return f.Highlight }),
	}
}
