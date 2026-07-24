// link.go holds the Insert Link dialog's pure logic --
// document.insertLink() and document.linkAt() -- with no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// undo.go's own doc comment establishes for undo.go. link.go
// (wasm-only) is the panel wiring on top: the dialog itself and the
// hover-preview tooltip. LooksLikeURL/TryLinkShortcut (task #162) are
// the pure half of Markdown auto-conversion's link syntax --
// clipboard.go's own paste-a-URL-over-a-selection check now calls
// LooksLikeURL here instead of keeping its own copy.
package model

import "strings"

// LooksLikeURL is deliberately conservative -- an http(s):// prefix
// only, not a general "does this smell like a domain name" heuristic --
// since a false positive would silently turn an ordinary pasted
// sentence, or ordinary typed text, into a broken link instead of
// leaving it as plain text.
func LooksLikeURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// TryLinkShortcut is Markdown auto-conversion's link half (task #162):
// unlike TryMarkdownShortcut's whole-line Kind conversions, this
// converts a mid-line *span* -- `[label](url)` -- the moment the
// closing ')' is typed (triggerRune), so it can't reuse that
// function's line-Kind-only shape either. Scans backward from the
// just-typed ')' for a well-formed, immediately-adjacent
// `[label](url)` ending there: the '(' right before it, a ']'
// immediately before *that* (Markdown's own no-gap-between-them
// syntax), then the '[' matching it -- aborting early if an unrelated
// bracket is hit along the way, so it can never reach back across an
// earlier, already-converted part of the line (that text no longer
// contains any brackets/parens of its own once InsertLink has replaced
// it). label/url both empty, or url failing LooksLikeURL's own
// conservative check, simply doesn't fire, leaving the typed text
// alone -- the same "no match, no-op" posture TryMarkdownShortcut/
// TryScriptShortcut already take. Reports whether a conversion
// happened. Must be called immediately after the triggering rune has
// already been inserted.
//
// Multi-cursor support isn't implemented, for the same reason
// TryScriptShortcut's own doc comment gives: this only collapses to
// the primary cursor when a link actually converts, so ordinary
// multi-cursor typing that never happens to complete a
// `[...](...)` span is unaffected. Like TryScriptShortcut (and unlike
// TryMarkdownShortcut), there's no BlockTableCell guard: this only
// ever touches CharFormat via InsertLink, never a block's own Kind.
func (d *Document) TryLinkShortcut(triggerRune rune) bool {
	if triggerRune != ')' {
		return false
	}
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	line := lines[li]

	closeParenIdx := d.Cursor - 1 // the just-typed ')' itself
	if closeParenIdx < line.Start || d.RuneAt(closeParenIdx) != ')' {
		return false
	}

	openParenIdx := -1
	for i := closeParenIdx - 1; i >= line.Start; i-- {
		switch d.RuneAt(i) {
		case '(':
			openParenIdx = i
		case ')':
			return false // an unrelated earlier ')' -- not a clean match
		}
		if openParenIdx >= 0 {
			break
		}
	}
	if openParenIdx < 0 || openParenIdx == line.Start {
		return false
	}
	url := d.TextRange(openParenIdx+1, closeParenIdx)
	if url == "" || !LooksLikeURL(url) {
		return false
	}

	// The label's closing ']' must sit immediately before the '(' --
	// Markdown's own `[label](url)` syntax allows no gap between them.
	closeBracketIdx := openParenIdx - 1
	if d.RuneAt(closeBracketIdx) != ']' {
		return false
	}

	openBracketIdx := -1
	for i := closeBracketIdx - 1; i >= line.Start; i-- {
		switch d.RuneAt(i) {
		case '[':
			openBracketIdx = i
		case ']':
			return false // an unrelated earlier ']' -- not a clean match
		}
		if openBracketIdx >= 0 {
			break
		}
	}
	if openBracketIdx < 0 {
		return false
	}
	label := d.TextRange(openBracketIdx+1, closeBracketIdx)
	if label == "" {
		return false
	}

	d.CollapseCursors()
	d.Cursor, d.Anchor = openBracketIdx, closeParenIdx+1
	d.InsertLink(label, url)
	return true
}

// InsertLink replaces the primary cursor's own selection (or inserts at
// its collapsed position, if there is none) with label text carrying
// the Link character style and href, then collapses to a single cursor
// right after the inserted label -- the Insert Link dialog's commit
// action. Unlike insert()/toggleCharacterStyleAllCursors, this only
// ever acts on the primary cursor and discards every other live one,
// the same collapse-to-primary posture findreplace.go's own
// selectMatch takes: a link's own label and destination are chosen
// once through a single dialog, not a per-cursor multi-cursor
// operation, so there's no well-defined per-cursor result for a
// bystander cursor to rebase against.
func (d *Document) InsertLink(label, href string) {
	lo, hi := d.Selection()
	if hi > lo {
		d.deleteRange(lo, hi)
	}
	runes := []rune(label)
	f := CharFormat{StyleName: "Link", Href: href}
	items := make([]Char, len(runes))
	for i, r := range runes {
		items[i] = Char{Rune: r, Fmt: f}
	}
	d.buf.InsertAt(lo, items...)
	d.Cursor, d.Anchor = lo+len(runes), lo+len(runes)
	d.ExtraCursors = nil
}

// LinkAt reports the href of the character immediately before pos, if
// it carries the Link character style with a non-empty href -- what a
// hover-preview tooltip checks against the position under the pointer.
// "Immediately before" (not "at") matches how every other per-
// character format lookup in this package treats a position: the same
// convention insert's own "formatted like the character immediately
// before each insertion point" doc comment describes.
func (d *Document) LinkAt(pos int) (href string, ok bool) {
	if pos <= 0 || pos > d.Len() {
		return "", false
	}
	f := d.FmtAt(pos - 1)
	if f.StyleName != "Link" || f.Href == "" {
		return "", false
	}
	return f.Href, true
}
