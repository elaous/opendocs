//go:build js && wasm

// button.go is the dynamic-side (created at runtime from Go, not
// rendered host-side by cmd/genindex the way ui/*.gox's own static
// markup is) counterpart of ui/toolbar.gox's btn/iconBtn/flatBtn
// family: two small factories -- newButton (a plain per-row action
// button, e.g. a comment/version/signature/document list entry's own
// Restore/Delete/Remove) and newFlatButton (an icon+label menu-item
// button, index.html's own .flat-btn class -- the canvas and document
// manager context menus' own shared shape, flatBtn's exact dynamic
// counterpart) -- replacing what used to be a `CreateElement("button")`
// /SetTextContent/SetAttribute/AddEventListener sequence repeated by
// hand in every file that builds a button this way. Both return the
// underlying js.Func alongside the element so callers can track it in
// whichever slice they already release on the next rebuild (e.g.
// ed.versionListFuncs, ed.canvasContextMenuFuncs) -- this file has no
// opinion on release timing, only on not repeating the construction
// itself.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/html"
)

// newButton creates a plain text button (no icon) wired to onClick,
// the shape every per-row list action (a comment's own Resolve/Edit/
// Delete, a saved version's own Restore/Delete, and so on) already
// takes. title may be "" to omit the attribute, the same convention
// ui/toolbar.gox's own btn takes.
func (ed *editor) newButton(text, title string, onClick func()) (*html.Element, js.Func) {
	btn := ed.document.CreateElement("button")
	btn.SetTextContent(text)
	if title != "" {
		btn.SetAttribute("title", title)
	}
	fn := jsFuncOf(onClick)
	btn.AddEventListener("click", fn)
	return btn, fn
}

// newFlatButton creates a menu-item button (index.html's own
// .flat-btn class) wired to onClick: a Material Symbols icon
// (index.html's own font subset, the same ligature-text convention
// ui/toolbar.gox's iconSpan renders declaratively) followed by a plain
// text label. title may be "" to omit the attribute.
func (ed *editor) newFlatButton(iconName, label, title string, onClick func()) (*html.Element, js.Func) {
	icon := ed.document.CreateElement("span")
	icon.ClassListAdd("material-symbols-outlined")
	icon.SetAttribute("aria-hidden", "true")
	icon.SetTextContent(iconName)

	btn := ed.document.CreateElement("button")
	btn.ClassListAdd("flat-btn")
	if title != "" {
		btn.SetAttribute("title", title)
	}
	btn.AppendChild(icon)
	btn.AppendChild(ed.document.CreateTextNode(label))
	fn := jsFuncOf(onClick)
	btn.AddEventListener("click", fn)
	return btn, fn
}
