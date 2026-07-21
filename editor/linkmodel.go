// linkmodel.go holds the Insert Link dialog's pure logic --
// document.insertLink() and document.linkAt() -- with no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// undomodel.go's own doc comment establishes for undo.go. link.go
// (wasm-only) is the panel wiring on top: the dialog itself and the
// hover-preview tooltip.
package editor

// insertLink replaces the primary cursor's own selection (or inserts at
// its collapsed position, if there is none) with label text carrying
// the Link character style and href, then collapses to a single cursor
// right after the inserted label -- the Insert Link dialog's commit
// action. Unlike insert()/toggleCharacterStyleAllCursors, this only
// ever acts on the primary cursor and discards every other live one,
// the same collapse-to-primary posture findreplacemodel.go's own
// selectMatch takes: a link's own label and destination are chosen
// once through a single dialog, not a per-cursor multi-cursor
// operation, so there's no well-defined per-cursor result for a
// bystander cursor to rebase against.
func (d *document) insertLink(label, href string) {
	lo, hi := d.selection()
	if hi > lo {
		d.deleteRange(lo, hi)
	}
	runes := []rune(label)
	f := charFormat{StyleName: "Link", Href: href}
	items := make([]char, len(runes))
	for i, r := range runes {
		items[i] = char{Rune: r, Fmt: f}
	}
	d.buf.InsertAt(lo, items...)
	d.Cursor, d.Anchor = lo+len(runes), lo+len(runes)
	d.ExtraCursors = nil
}

// linkAt reports the href of the character immediately before pos, if
// it carries the Link character style with a non-empty href -- what a
// hover-preview tooltip checks against the position under the pointer.
// "Immediately before" (not "at") matches how every other per-
// character format lookup in this package treats a position: the same
// convention insert's own "formatted like the character immediately
// before each insertion point" doc comment describes.
func (d *document) linkAt(pos int) (href string, ok bool) {
	if pos <= 0 || pos > d.Len() {
		return "", false
	}
	f := d.fmtAt(pos - 1)
	if f.StyleName != "Link" || f.Href == "" {
		return "", false
	}
	return f.Href, true
}
