//go:build js && wasm

// link.go is the browser-side half of the Insert Link feature
// (#link-panel) and its hover-preview tooltip (#link-preview):
// opening the dialog (anchored to the current selection, like
// comment.go's Add Comment dialog -- positionPanelNearSelection/
// wirePanelDrag, both reused directly rather than duplicated)
// prefilled from the current selection, offering the document's own
// named Anchors (anchor.go) as a quick "link within this document"
// target, committing via model's document.InsertLink(), and showing a
// real preview -- the anchored text itself for an internal link, the
// raw href for an external one -- whenever the pointer sits over a
// link (document.LinkAt()).
//
// An internal link's own href is "anchor:<id>" (anchorHrefPrefix),
// resolved against document.AnchorRange/document.Anchors -- replaces
// an earlier "link to any heading" picker, whose own href
// ("outline:<pos>") pointed at a raw buffer position with no anchor of
// its own to survive edits above it. The *only* way to create a link
// target inside the document is canvascontextmenu.go's own "Add
// Anchor" action on a real selection (model.Document.AddAnchor) --
// this file's own picker only ever lists anchors that already exist,
// it doesn't create them.
//
// Clicking the hover preview (task: link/anchor preview) opens an
// external href in a new tab (openLinkURL, canvascontextmenu.go's own
// Open Link action) or, for an internal one, scrolls the canvas to
// the anchored text (jumpToAnchor) -- the preview needs a real chance
// to be clicked at all, which is what wireLinkPreviewHoverClose's own
// debounced hide exists for (see its own doc comment): without it, the
// tooltip would vanish the instant the pointer leaves the hovered
// link's own on-canvas position, before it could ever reach the
// tooltip floating just below-right of it.
//
// A "cached preview" of an *external* page's own title/description
// (docs/ROADMAP.md's own Links entry) isn't attempted here: fetching
// an arbitrary third-party URL's own HTML from the browser hits CORS
// on virtually every real site (no server-side fetch proxy exists
// anywhere in this stack to route around it), so an external link's
// own preview stays the raw href, same as before -- a real, disclosed
// gap, not a silently-dropped one.
package editor

import (
	"strings"

	"github.com/elaous/gojiberry/domrt/browser"
)

// anchorHrefPrefix marks an Href as pointing at one of the document's
// own named Anchors (anchor.go) rather than an external URL -- e.g.
// "anchor:doc1-a3". The id after the prefix is never itself parsed for
// meaning (see nextAnchorID's own doc comment on the shape it takes);
// this file only ever needs to strip the prefix and look the rest up
// via Document.AnchorIndex/AnchorRange.
const anchorHrefPrefix = "anchor:"

// wireLinkPanel wires the toolbar's Insert Link button, the panel's
// own Insert/Cancel/anchor-picker/drag-handle controls, and the hover
// preview's own hover-to-stay-open/click-to-follow behavior.
func (ed *editor) wireLinkPanel() {
	ed.on("toolbar-link", "click", ed.openLinkPanel)
	ed.on("link-insert", "click", ed.commitLinkPanel)
	ed.on("link-cancel", "click", func() {
		ed.element("link-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
	ed.on("link-anchor", "change", func() {
		v := ed.element("link-anchor").GetValue()
		if v != "" {
			ed.element("link-href").SetValue(v)
		}
	})
	ed.wirePanelDrag("link-panel-drag", "link-panel")
	ed.wireLinkPreviewHoverClose()
	ed.on("link-preview", "click", ed.followLinkPreview)
}

// openLinkPanel prefills the label field from the current selection's
// own text (empty when there's none, the collapsed-cursor case),
// captures that same selection into ed.linkPanelLo/linkPanelHi (task
// #164 -- see its own doc comment on the editor struct for why: the
// panel is non-modal, so the document underneath stays clickable while
// it's open, and commitLinkPanel must act on the selection that was
// live *here*, not whatever the cursor has since moved to), fills the
// anchor picker fresh (in case anchors changed since it was last open,
// the same reasoning openOutlinePanel's own doc comment gives), and
// shows the panel positioned against that same selection (or, with no
// selection, wherever positionPanelNearSelection's own guard leaves
// .find-panel's plain centered default).
func (ed *editor) openLinkPanel() {
	label := ""
	ed.linkPanelLo, ed.linkPanelHi = ed.doc.Selection()
	if ed.doc.HasSelection() {
		label = ed.doc.TextRange(ed.linkPanelLo, ed.linkPanelHi)
	}
	ed.element("link-label").SetValue(label)
	ed.element("link-href").SetValue("")
	ed.renderLinkAnchorPicker()
	ed.element("link-panel").ClassListRemove("hidden")
	ed.positionPanelNearSelection("link-panel")
	ed.element("link-href").Focus()
}

// renderLinkAnchorPicker rebuilds the "link to an anchor" dropdown
// from the document's own named Anchors (anchor.go) -- picking one
// fills the href field with "anchor:<id>", which InsertLink then just
// stores as an opaque Href like any other, and this file's own
// showLinkPreview/jumpToAnchor later resolve back into the anchor's
// own text/position.
func (ed *editor) renderLinkAnchorPicker() {
	sel := ed.element("link-anchor")
	sel.SetInnerHTML(`<option value="">Link to an anchor in this document…</option>`)
	for _, a := range ed.doc.Anchors {
		opt := ed.document.CreateElement("option")
		opt.SetAttribute("value", anchorHrefPrefix+a.ID)
		opt.SetTextContent(a.Name)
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

// linkPreviewCloseDelayMs is wireLinkPreviewHoverClose's own debounce
// -- shorter than fontPickerCloseDelayMs (1500ms): the preview sits
// right next to the link it's about, a much shorter reach than the
// toolbar-button-to-dropdown-panel distance that delay was tuned for,
// so a short window is enough for an ordinary hand movement onto it
// without making the tooltip feel sticky/slow to dismiss otherwise.
const linkPreviewCloseDelayMs = 250

// showLinkPreview positions #link-preview just below-right of the
// pointer (clientX/clientY, matching the tooltip's own `position:
// fixed`) and shows either the anchored text itself (an internal
// "anchor:<id>" href -- an anchor whose own characters have all since
// been deleted, AnchorRange's own "orphaned" case, shows a plain
// placeholder instead of nothing) or href verbatim (an external one).
// Exactly one of ed.linkPreviewHref/linkPreviewAnchorID is left
// non-"" afterward, read back by followLinkPreview on a click.
// Cancels any pending wireLinkPreviewHoverClose hide first: the
// pointer moving from one link straight to another (skipping empty
// space) would otherwise still be inside its old close-delay window
// when this fires, which would hide the *new* preview moments after
// showing it.
func (ed *editor) showLinkPreview(href string, x, y float64) {
	ed.cancelLinkPreviewClose()
	el := ed.element("link-preview")
	if id, ok := strings.CutPrefix(href, anchorHrefPrefix); ok {
		ed.linkPreviewAnchorID, ed.linkPreviewHref = id, ""
		text := "(anchor no longer exists)"
		if i := ed.doc.AnchorIndex(id); i >= 0 {
			text = ed.doc.Anchors[i].Name
		}
		el.SetTextContent(text)
		el.ClassListAdd("link-preview-internal")
	} else {
		ed.linkPreviewHref, ed.linkPreviewAnchorID = href, ""
		el.SetTextContent(href)
		el.ClassListRemove("link-preview-internal")
	}
	el.Style().Set("left", itoa(int(x))+"px")
	el.Style().Set("top", itoa(int(y)+16)+"px")
	el.ClassListRemove("hidden")
}

// hideLinkPreview schedules #link-preview to hide linkPreviewCloseDelayMs
// from now -- called on every pointer move that isn't over a link (so,
// unlike a real click handler, very frequently while the pointer
// wanders plain text), hence the "already hidden" guard: without it,
// every one of those calls would still cancel-and-reschedule a timer
// that's just going to fire the exact same hide a moment later, for no
// benefit. The delay itself (not hiding immediately, the way this
// function used to) is what gives the pointer a real chance to reach
// the preview element itself before it disappears out from under it --
// see wireLinkPreviewHoverClose's own doc comment.
func (ed *editor) hideLinkPreview() {
	el := ed.element("link-preview")
	if el.ClassListContains("hidden") {
		return
	}
	ed.cancelLinkPreviewClose()
	ed.linkPreviewCloseTimerActive = true
	ed.linkPreviewCloseTimerID = browser.Window().SetTimeout(func() {
		ed.linkPreviewCloseTimerActive = false
		ed.hideLinkPreviewNow()
	}, linkPreviewCloseDelayMs)
}

// hideLinkPreviewNow hides #link-preview immediately, bypassing
// hideLinkPreview's own delay -- followLinkPreview's own post-click
// cleanup, and wireLinkPreviewHoverClose's timer callback itself.
func (ed *editor) hideLinkPreviewNow() {
	ed.cancelLinkPreviewClose()
	ed.element("link-preview").ClassListAdd("hidden")
}

// cancelLinkPreviewClose cancels any pending hideLinkPreview timer --
// wireLinkPreviewHoverClose's own mouseenter handler, and every place
// above that needs to guarantee no stale timer fires later against
// whatever the preview shows next.
func (ed *editor) cancelLinkPreviewClose() {
	if !ed.linkPreviewCloseTimerActive {
		return
	}
	browser.Window().ClearTimeout(ed.linkPreviewCloseTimerID)
	ed.linkPreviewCloseTimerActive = false
}

// wireLinkPreviewHoverClose keeps #link-preview open while the pointer
// sits over it, canceling whatever hideLinkPreview timer the pointer
// leaving the hovered link on canvas already armed -- without this,
// the preview would always vanish linkPreviewCloseDelayMs after the
// pointer leaves the link's own on-canvas hit area, which happens the
// instant the pointer starts moving *toward* the floating tooltip
// itself (it's a separate element positioned just below-right of that
// point, not a sub-region of the link's own hit area), making it
// effectively unclickable. Registered once (called from wireLinkPanel,
// itself called once from wire), the same "wire it once, guard with
// state" shape wireFontPickerHoverClose already establishes.
func (ed *editor) wireLinkPreviewHoverClose() {
	ed.on("link-preview", "mouseenter", ed.cancelLinkPreviewClose)
	ed.on("link-preview", "mouseleave", func() {
		ed.linkPreviewHref, ed.linkPreviewAnchorID = "", ""
		ed.hideLinkPreviewNow()
	})
}

// followLinkPreview is #link-preview's own click handler: opens
// ed.linkPreviewHref in a new tab, or scrolls the canvas to
// ed.linkPreviewAnchorID's own anchored text -- exactly one is ever
// set (showLinkPreview's own doc comment). Hides the preview
// immediately afterward either way, rather than waiting out the
// ordinary hover-close delay.
func (ed *editor) followLinkPreview() {
	switch {
	case ed.linkPreviewHref != "":
		openLinkURL(ed.linkPreviewHref)
	case ed.linkPreviewAnchorID != "":
		ed.jumpToAnchor(ed.linkPreviewAnchorID)
	}
	ed.linkPreviewHref, ed.linkPreviewAnchorID = "", ""
	ed.hideLinkPreviewNow()
}

// jumpToAnchor collapses the cursor to anchor id's own start and
// redraws (which follows the cursor -- redraw's own doc comment),
// scrolling the canvas so the anchored text is back in view -- the
// task's own explicit ask ("an anchor should scroll the page to the
// text with the anchor"), the same "move the document cursor, then
// redraw" shape comment.go's own click-to-jump-to-anchor uses for a
// comment's own anchor. A no-op for an anchor whose own characters
// have all since been deleted (AnchorRange's own "orphaned" case).
func (ed *editor) jumpToAnchor(id string) {
	lo, _, ok := ed.doc.AnchorRange(id)
	if !ok {
		return
	}
	ed.doc.Cursor, ed.doc.Anchor = lo, lo
	ed.doc.ExtraCursors = nil
	ed.redraw()
}
