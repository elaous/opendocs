//go:build js && wasm

// link.go is the browser-side half of the Insert Link feature
// (#link-panel) and its hover-preview tooltip (#link-preview):
// opening the dialog prefilled from the current selection, offering
// the document's own headings as a quick "link within this document"
// search target (reusing outline.go's document.outline() rather
// than duplicating it), committing via link.go's
// document.insertLink(), and showing a small tooltip with a link's own
// href whenever the pointer sits over one (document.linkAt()).
package editor

// wireLinkPanel wires the toolbar's Insert Link button and the panel's
// own Insert/Cancel/heading-picker controls.
func (ed *editor) wireLinkPanel() {
	ed.on("toolbar-link", "click", ed.openLinkPanel)
	ed.on("link-insert", "click", ed.commitLinkPanel)
	ed.on("link-cancel", "click", func() {
		ed.element("link-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
	ed.on("link-heading", "change", func() {
		v := ed.element("link-heading").GetValue()
		if v != "" {
			ed.element("link-href").SetValue(v)
		}
	})
}

// openLinkPanel prefills the label field from the current selection's
// own text (empty when there's none, the collapsed-cursor case),
// captures that same selection into ed.linkPanelLo/linkPanelHi (task
// #164 -- see its own doc comment on the editor struct for why: the
// panel is non-modal, so the document underneath stays clickable while
// it's open, and commitLinkPanel must act on the selection that was
// live *here*, not whatever the cursor has since moved to), fills the
// heading picker fresh (in case headings changed since it was last
// open, the same reasoning openOutlinePanel's own doc comment gives),
// and shows the panel.
func (ed *editor) openLinkPanel() {
	label := ""
	ed.linkPanelLo, ed.linkPanelHi = ed.doc.Selection()
	if ed.doc.HasSelection() {
		label = ed.doc.TextRange(ed.linkPanelLo, ed.linkPanelHi)
	}
	ed.element("link-label").SetValue(label)
	ed.element("link-href").SetValue("")
	ed.renderLinkHeadingPicker()
	ed.element("link-panel").ClassListRemove("hidden")
	ed.element("link-href").Focus()
}

// renderLinkHeadingPicker rebuilds the "link to a heading" dropdown
// from the document's own outline -- a lightweight, no-navigation-
// required stand-in for a real cross-document link search: picking a
// heading fills the href field with an internal anchor
// ("outline:<pos>") that a hover preview shows just like any other
// href, with no special in-document jump-on-click behavior wired up
// (that would need real link-following, which this feature doesn't
// add).
func (ed *editor) renderLinkHeadingPicker() {
	sel := ed.element("link-heading")
	sel.SetInnerHTML(`<option value="">Link to a heading in this document…</option>`)
	for _, e := range ed.doc.Outline() {
		opt := ed.document.CreateElement("option")
		opt.SetAttribute("value", "outline:"+itoa(e.Pos))
		opt.SetTextContent(e.Text)
		sel.AppendChild(opt)
	}
}

// commitLinkPanel applies the panel's current label/href fields via
// insertLink and closes it -- a no-op (panel stays open) if either
// field is still empty, so a stray Enter/click can't insert a
// half-filled link. Restores ed.linkPanelLo/linkPanelHi (captured at
// open time by openLinkPanel) onto the document's own cursor/anchor
// first -- see that function's own doc comment and the editor struct's
// own linkPanelLo field for why: InsertLink itself always acts on
// whatever the *current* selection is, so this is what actually makes
// the insert land where the panel was opened, not wherever the cursor
// has since wandered while it sat open. Clamped to the document's own
// current length in case content was deleted (shrinking the document)
// while the panel was open, so a stale, now out-of-range position
// can't be handed to InsertLink.
func (ed *editor) commitLinkPanel() {
	label := ed.element("link-label").GetValue()
	href := ed.element("link-href").GetValue()
	if label == "" || href == "" {
		return
	}
	n := ed.doc.Len()
	lo, hi := clampInt(ed.linkPanelLo, 0, n), clampInt(ed.linkPanelHi, 0, n)
	ed.doc.Cursor, ed.doc.Anchor = lo, hi
	ed.doc.InsertLink(label, href)
	ed.element("link-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}

// showLinkPreview positions #link-preview just below-right of the
// pointer (clientX/clientY, matching the tooltip's own `position:
// fixed`) and shows it with href as its text.
func (ed *editor) showLinkPreview(href string, x, y float64) {
	el := ed.element("link-preview")
	el.SetTextContent(href)
	el.Style().Set("left", itoa(int(x))+"px")
	el.Style().Set("top", itoa(int(y)+16)+"px")
	el.ClassListRemove("hidden")
}

// hideLinkPreview hides the hover tooltip -- called whenever the
// pointer moves off a link, or off the canvas entirely.
func (ed *editor) hideLinkPreview() {
	ed.element("link-preview").ClassListAdd("hidden")
}
