//go:build js && wasm

// share.go is the browser-side half of task #86's link-based document
// sharing: the Share panel (#share-panel, ui/sharepanel.gox, opened
// from the File menu's "Share…" item) and the startup half that reopens
// a shared link's own target document instead of the browser's usual
// last-open one -- see main.gox's newEditor, where parseShareParams'
// own result overrides docID/storage before loadDocument ever runs.
// sharemodel.go holds the pure logic (canShareByLink/buildShareURL/
// parseShareParams) this file wires up to the DOM.
//
// The link itself is deliberately not real access control: a "View
// only" link is a client-side default -- what mode a recipient's own
// browser opens the document in -- not a security boundary; nothing
// stops a recipient from flipping the Edit/View toggle (task #133)
// locally, the same way that toggle was never a security boundary
// either. Real, server-enforced per-user permissions now exist as of
// task #140 -- see this panel's own "People with access" section,
// collaborators.go -- layered on top of task #141's identity; the
// link above and that section are independent mechanisms, and a
// document with an ACL set via the People section rejects an
// anonymous share-link visitor who isn't on that list, even with a
// valid "View only" link (see collaborators.go's own top doc comment,
// and gojiberry/docstore's acl.go, for the actual enforcement).
package editor

import (
	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
)

// wireSharePanel hooks up the panel's own internal controls -- the
// File menu's "Share…" item that opens it is wired in filemenu.go
// alongside Language…/Account…, the same split those two already use
// between their own dedicated file (config.go/identity.go) and the
// File menu's own wiring file.
func (ed *editor) wireSharePanel() {
	ed.on("share-close", "click", func() {
		ed.element("share-panel").ClassListAdd("hidden")
	})
	ed.on("share-mode", "change", ed.refreshShareLink)
	ed.on("share-copy", "click", ed.copyShareLink)
}

// openSharePanel shows #share-unavailable (with an explanation) in
// place of the actual mode picker/link when canShareByLink says this
// document isn't on a server a share link could ever reach -- see
// sharemodel.go's own doc comment.
func (ed *editor) openSharePanel() {
	if model.CanShareByLink(ed.config) {
		ed.element("share-unavailable").ClassListAdd("hidden")
		ed.element("share-available").ClassListRemove("hidden")
		ed.refreshShareLink()
		ed.refreshPeopleSection()
	} else {
		ed.element("share-unavailable").ClassListRemove("hidden")
		ed.element("share-available").ClassListAdd("hidden")
	}
	ed.element("share-copied-hint").ClassListAdd("hidden")
	ed.element("share-panel").ClassListRemove("hidden")
}

// refreshShareLink rebuilds #share-link's own value from #share-mode's
// current selection -- called on open, and again every time that
// select changes, so the link shown always matches the mode picker
// rather than needing a separate "Generate" step.
func (ed *editor) refreshShareLink() {
	mode := ed.element("share-mode").GetValue()
	href := browser.Window().Location().Get("href").String()
	ed.element("share-link").SetValue(model.BuildShareURL(href, ed.docID, ed.config.StorageRemoteURL, mode))
}

// copyShareLink writes #share-link's own current value to the system
// clipboard. Runs in its own goroutine -- see copySelection's own doc
// comment (clipboard.go) for why WriteClipboardText can never block a
// DOM event callback directly.
func (ed *editor) copyShareLink() {
	link := ed.element("share-link").GetValue()
	if link == "" {
		return
	}
	ed.element("share-copied-hint").ClassListRemove("hidden")
	go func() {
		_ = browser.WriteClipboardText(link)
	}()
}
