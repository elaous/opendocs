//go:build js && wasm

// copyformat.go is task #154's own browser-side wiring: arming
// ed.copiedFormat from the toolbar's Copy Formatting button (the
// "click to copy" step) and painting it onto whatever a drag-select's
// own mouseup leaves behind (the "select new text to apply it" step,
// wired from main.gox's own OnMouseUp). The actual snapshot/paint
// logic (SelectionFormat/ApplySelectionFormatAllCursors) lives in
// editor/model/document.go -- this file is only the toolbar button and
// the one-shot arm/disarm state machine on top of it.
package editor

// wireCopyFormat wires the toolbar's Copy Formatting button: clicking
// it while unarmed snapshots the active selection's own visual
// format (a no-op with no selection to copy from); clicking it again
// while already armed cancels, the same toggle-to-cancel shape the
// key-binding editor's own "Change" capture doesn't need (it only
// ever cancels via Escape) but a persistent toolbar button benefits
// from, since there's no other visible way to back out short of
// actually making a selection.
func (ed *editor) wireCopyFormat() {
	ed.on("toolbar-copyformat", "click", func() {
		if ed.copiedFormat != nil {
			ed.cancelCopyFormat()
			return
		}
		ed.armCopyFormat()
	})
}

// armCopyFormat snapshots the active selection's own visual format
// (a no-op with no selection to copy from, or in View mode) -- the
// toolbar button's own "not yet armed" click branch, and the canvas
// context menu's own Copy Formatting item (canvascontextmenu.go),
// which has no toggle-to-cancel affordance of its own and so only
// ever arms, never cancels.
func (ed *editor) armCopyFormat() {
	if ed.viewMode {
		return
	}
	f, ok := ed.doc.SelectionFormat()
	if !ok {
		return
	}
	ed.copiedFormat = &f
	ed.element("toolbar-copyformat").ClassListAdd("active")
}

// applyCopyFormatIfArmed paints ed.copiedFormat onto the primary
// cursor's own current selection and disarms -- called from every
// mouseup (main.gox's OnMouseUp) regardless of whether Copy Formatting
// is actually armed, since it's a no-op otherwise. Deliberately does
// *not* disarm on an empty selection (a plain click, not a real drag):
// an accidental click while armed shouldn't cost the copied
// formatting, since the obvious recovery -- just drag-select the
// intended target next -- would otherwise need re-arming from
// scratch.
func (ed *editor) applyCopyFormatIfArmed() {
	if ed.copiedFormat == nil || ed.viewMode {
		return
	}
	if ed.doc.Anchor == ed.doc.Cursor {
		return
	}
	ed.doc.ApplySelectionFormatAllCursors(*ed.copiedFormat)
	ed.cancelCopyFormat()
	ed.redraw()
	ed.save()
}

// cancelCopyFormat disarms Copy Formatting without applying anything
// -- Escape, a successful paint, and clicking the toolbar button again
// while already armed all funnel through here. A no-op when nothing's
// armed, so every caller can call it unconditionally.
func (ed *editor) cancelCopyFormat() {
	if ed.copiedFormat == nil {
		return
	}
	ed.copiedFormat = nil
	ed.element("toolbar-copyformat").ClassListRemove("active")
}
