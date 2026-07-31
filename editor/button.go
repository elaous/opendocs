//go:build js && wasm

// button.go is the dynamic-side (created at runtime from Go, not
// rendered host-side by cmd/genindex the way ui/*.gox's own static
// markup is) counterpart of ui/toolbar.gox's btn/iconBtn/flatBtn
// family: two small factories -- newButton (a plain per-row action
// button, e.g. a comment/version/signature/document list entry's own
// Restore/Delete/Remove) and newFlatButton (an icon+label menu-item
// button, index.html's own .flat-btn class -- the canvas and document
// manager context menus' own shared shape, flatBtn's exact dynamic
// counterpart).
//
// newButton is built through gojiberry's own components.Button +
// domrt.Mount instead of a hand-rolled CreateElement/SetTextContent/
// SetAttribute/AddEventListener sequence -- a deliberately small first
// slice of "use gojiberry as the rendering engine, not the state
// manager" for this app: domrt.Mount still needs a live container to
// append into (mountOnce below gives it a throwaway, never-attached
// <div>), and nothing here ever calls the returned Root's own Update.
// This file -- like every other OnDesign panel/menu file -- owns
// every state change after creation itself; a pressed/disabled toggle
// or label swap goes through the returned *html.Element directly, the
// same ClassListAdd/SetAttribute callers already use on any other
// element built by hand, never through gojiberry's own diff/patch
// cycle. newFlatButton stays hand-rolled for now: its icon+label shape
// doesn't map onto components.Button's own Content override as
// cleanly as newButton's plain text does, and converting it is a
// deliberately separate, later increment.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/domrt"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/gojiberry/gox"
)

// mountOnce builds node's real DOM node via domrt.Mount into a
// throwaway container that's never attached to the live document, and
// hands back the created element (and the Root a caller needs to pull
// its own click listener's js.Func back out of, e.g. via Listener).
// The scratch container itself is discarded the instant the real
// caller reparents the returned element elsewhere with AppendChild --
// an ordinary DOM move, since the scratch container was never part of
// the live tree to begin with.
func (ed *editor) mountOnce(node gox.Node) (*html.Element, *domrt.Root) {
	scratch := ed.document.CreateElement("div")
	root := domrt.Mount(scratch.JSValue(), node)
	return &html.Element{Element: root.FirstNode()}, root
}

// newButton creates a plain text button (no icon) wired to onClick,
// the shape every per-row list action (a comment's own Resolve/Edit/
// Delete, a saved version's own Restore/Delete, and so on) already
// takes. title may be "" to omit the attribute, the same convention
// ui/toolbar.gox's own btn takes.
func (ed *editor) newButton(text, title string, onClick func()) (*html.Element, js.Func) {
	el, root := ed.mountOnce(components.Button(components.ButtonProps{
		Label:   text,
		Title:   title,
		OnClick: func(gox.Event) { onClick() },
	}))
	return el, root.Listener("click")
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
