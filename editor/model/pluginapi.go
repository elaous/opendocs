// pluginapi.go is the document-side half of the plugin/scripting
// system (plugin.go, wasm-only, is the other half): the small,
// explicit set of operations a plugin's sandboxed Worker is actually
// allowed to invoke (see plugin.go's own doc comment for the message
// protocol and why a Worker, not eval'd code in the main thread, is
// what makes "only the exposed API, nothing else" actually true
// rather than just a convention). Pure logic, no js/wasm dependency,
// so it gets a plain native unit test the same way every other model
// file in this package does.
package model

import "strings"

// ParseFormatKind maps a plugin's own string argument (the "kind" it
// passed to OnDesign.toggleFormat) to a formatKind -- the plugin API's
// wire format for what's otherwise an internal enum. (false) for
// anything else, so plugin.go's dispatcher can report the plugin's own
// mistake back as an apiError instead of silently doing nothing.
func ParseFormatKind(name string) (formatKind, bool) {
	switch name {
	case "bold":
		return FormatBold, true
	case "italic":
		return FormatItalic, true
	case "underline":
		return FormatUnderline, true
	case "strikethrough":
		return FormatStrikethrough, true
	case "superscript":
		return FormatSuperscript, true
	case "subscript":
		return FormatSubscript, true
	}
	return 0, false
}

// ParseCaseKind is parseFormatKind's counterpart for
// OnDesign.transformCase's own "kind" argument.
func ParseCaseKind(name string) (caseKind, bool) {
	switch name {
	case "upper":
		return CaseUpper, true
	case "lower":
		return CaseLower, true
	case "title":
		return CaseTitle, true
	case "sentence":
		return CaseSentence, true
	}
	return 0, false
}

// rebasePosition adjusts a single cursor/anchor position pos for a
// [matchStart, matchStart+oldLen) range that just got replaced by a
// newLen-rune run: unaffected before the match, shifted by the
// length delta after it, and snapped to matchStart if it fell
// *inside* the replaced range (the same "a position inside a deleted
// span collapses to the deletion point" rule deleteRange's own
// callers rely on implicitly).
func rebasePosition(pos, matchStart, oldLen, newLen int) int {
	matchEnd := matchStart + oldLen
	switch {
	case pos <= matchStart:
		return pos
	case pos >= matchEnd:
		return pos + (newLen - oldLen)
	default:
		return matchStart
	}
}

// indexRunes finds the first occurrence of needle in haystack at or
// after from, or -1 if there is none. A plain O(n*m) scan -- documents
// are small enough, and match counts low enough, that this never needs
// to be smarter than the obvious loop.
func indexRunes(haystack, needle []rune, from int) int {
	if len(needle) == 0 || from < 0 {
		return -1
	}
	for i := from; i+len(needle) <= len(haystack); i++ {
		match := true
		for j, r := range needle {
			if haystack[i+j] != r {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// FindReplace replaces every non-overlapping occurrence of old with
// new across the *whole* document -- not scoped to any selection,
// unlike every other formatting command in this package, since a
// plugin's find-replace call has no cursor of its own to speak of.
// Returns how many were replaced (0 for no matches, or for an empty
// old). old/new may not contain '\n': a match can then never span more
// than one logical line, so there's no BlockMeta bookkeeping to do at
// all -- a deliberate, documented scope limit rather than teaching
// this function to split/merge blocks the way newlineSmart/deleteRange
// already have to.
//
// Matches are found once against an immutable snapshot of the
// document's text, then applied highest-position-first (the same
// descending-order reasoning forEachCursorDescending's own doc comment
// gives): applying a lower match can never invalidate a higher one
// that's already been placed, and every live cursor is rebased
// (rebasePosition) against each match as it's applied, so a plugin
// calling FindReplace mid-selection doesn't leave cursors pointing at
// nonsense afterward. Every newly-inserted rune adopts the format of
// the first character it replaced -- a deliberate simplification
// rather than attempting to preserve per-character formatting across a
// substitution whose length rarely matches what it replaced.
func (d *Document) FindReplace(old, new string) int {
	if old == "" || strings.ContainsRune(old, '\n') || strings.ContainsRune(new, '\n') {
		return 0
	}
	oldRunes, newRunes := []rune(old), []rune(new)
	haystack := []rune(d.String())

	var matches []int
	for from := 0; ; {
		idx := indexRunes(haystack, oldRunes, from)
		if idx < 0 {
			break
		}
		matches = append(matches, idx)
		from = idx + len(oldRunes)
	}
	if len(matches) == 0 {
		return 0
	}

	cs := d.Cursors()
	for i := len(matches) - 1; i >= 0; i-- {
		matchStart := matches[i]
		fmt := d.FmtAt(matchStart)
		items := make([]Char, len(newRunes))
		for j, r := range newRunes {
			items[j] = Char{Rune: r, Fmt: fmt}
		}
		d.deleteRange(matchStart, matchStart+len(oldRunes))
		d.buf.InsertAt(matchStart, items...)
		for j := range cs {
			cs[j].Pos = rebasePosition(cs[j].Pos, matchStart, len(oldRunes), len(newRunes))
			cs[j].Anchor = rebasePosition(cs[j].Anchor, matchStart, len(oldRunes), len(newRunes))
		}
	}
	d.setCursors(cs)
	d.resetBlockIfEmptyDoc()
	d.resetFormulaLineIfEmpty()
	return len(matches)
}
