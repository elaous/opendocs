package model

// Breadcrumb returns the ancestor heading path (outermost first) at
// the primary Cursor's own position -- ExtraCursors are never
// consulted, so a multi-cursor selection always shows the path for
// the same one cursor (Cursor/Anchor) every other single-cursor
// position tracker in this package (e.g. scrollToCursor's caller)
// already treats as primary. Built by walking Outline() in document
// order and maintaining a stack: each heading pops any open ancestor
// at its own level or deeper (a same-or-shallower heading always ends
// the previous one's scope), then pushes itself -- so once a
// heading's own Pos passes the cursor, what's left on the stack is
// exactly its nesting path, e.g. an H1 then H2 then a paragraph the
// cursor sits in yields [H1, H2]. A heading the cursor sits inside
// (Pos <= Cursor) is itself included as the path's own last entry.
func (d *Document) Breadcrumb() []outlineEntry {
	var stack []outlineEntry
	for _, e := range d.Outline() {
		if e.Pos > d.Cursor {
			break
		}
		for len(stack) > 0 && stack[len(stack)-1].Level >= e.Level {
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, e)
	}
	return stack
}
