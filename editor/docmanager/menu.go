//go:build js && wasm

// menu.go is the panel's own per-card context menu: opened by a
// right-click or a touch long-press on a card (wireLongPress/
// renderCards' own OnContextMenu wiring), it shows Duplicate/Edit
// Tags/Delete (or, viewing the trash, Restore/Delete Permanently) --
// the actions themselves live in actions.go.
package docmanager

import (
	"fmt"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// longPressMS is how long a touch has to hold still before it counts
// as a long-press (opening the same per-card context menu a
// right-click would) rather than the start of a scroll -- 500ms, the
// same rough threshold most native long-press gestures use.
const longPressMS = 500

// longPressSlop is how many CSS px of movement a held touch tolerates
// before it's treated as a scroll/drag instead of a long-press,
// canceling the pending timer.
const longPressSlop = 10.0

// wireLongPress opens the same context menu a right-click does
// (openMenu) after card is held for longPressMS with no more than
// longPressSlop px of movement -- gojiberry has no typed touch-event
// wrapper the way it does for OnContextMenu/mouse events, so this
// reaches syscall/js directly for the raw TouchEvent's own
// touches[0].clientX/clientY. touchstart itself is never
// preventDefault'd (that would break ordinary scrolling within the
// grid); only a touchend that followed a fired long-press is, to
// suppress the browser's own synthetic click that would otherwise
// follow and immediately open the document underneath the menu that's
// now showing.
// wireLongPress returns the three js.Func values it attaches
// (touchstart/touchmove/touchend) so the caller can track them
// alongside card's own other listeners for release on the next
// rebuild -- see cardFuncs's own doc comment.
func (m *Manager) wireLongPress(card *html.Element, id string, trashed bool) []js.Func {
	window := browser.Window()
	timerActive := false
	var timerID int
	fired := false
	var startX, startY float64

	cancel := func() {
		if timerActive {
			window.ClearTimeout(timerID)
			timerActive = false
		}
	}

	touchstartFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		touches := args[0].Get("touches")
		if touches.Length() == 0 {
			return nil
		}
		t := touches.Index(0)
		startX, startY = t.Get("clientX").Float(), t.Get("clientY").Float()
		fired = false
		timerActive = true
		timerID = window.SetTimeout(func() {
			timerActive = false
			fired = true
			m.openMenu(id, trashed, startX, startY)
		}, longPressMS)
		return nil
	})
	card.AddEventListener("touchstart", touchstartFn)
	touchmoveFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 || !timerActive {
			return nil
		}
		touches := args[0].Get("touches")
		if touches.Length() == 0 {
			return nil
		}
		t := touches.Index(0)
		dx := t.Get("clientX").Float() - startX
		dy := t.Get("clientY").Float() - startY
		if dx*dx+dy*dy > longPressSlop*longPressSlop {
			cancel()
		}
		return nil
	})
	card.AddEventListener("touchmove", touchmoveFn)
	touchendFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		cancel()
		if fired && len(args) > 0 {
			args[0].Call("preventDefault")
		}
		return nil
	})
	card.AddEventListener("touchend", touchendFn)
	return []js.Func{touchstartFn, touchmoveFn, touchendFn}
}

// openMenu shows a small Duplicate/Delete menu for the card with the
// given id, positioned at (x, y) -- viewport-relative client
// coordinates, the same ones OnContextMenu/the long-press handler
// above both already report. Rebuilds #docmanager-contextmenu from
// scratch each time, so opening a second menu implicitly closes
// whatever was already showing -- at most one is ever open. The
// full-viewport backdrop underneath closes it on any outside click.
func (m *Manager) openMenu(id string, trashed bool, x, y float64) {
	releaseJSFuncs(m.menuFuncs)
	m.menuFuncs = nil
	root := m.host.Element("docmanager-contextmenu")
	root.SetInnerHTML("")

	backdrop := m.host.CreateElement("div")
	backdrop.ClassListAdd("docmanager-contextmenu-backdrop")
	backdropFn := jsFuncOf(m.closeMenu)
	backdrop.AddEventListener("click", backdropFn)
	m.menuFuncs = append(m.menuFuncs, backdropFn)
	root.AppendChild(backdrop)

	menu := m.host.CreateElement("div")
	menu.ClassListAdd("docmanager-contextmenu")
	menu.SetAttribute("style", fmt.Sprintf("left: %.0fpx; top: %.0fpx;", x, y))

	// item builds one menu button that closes this menu before running
	// action -- the same shape canvascontextmenu.go's own item closure
	// uses.
	item := func(iconName, label, title string, action func()) {
		btn, fn := m.host.NewFlatButton(iconName, label, title, func() {
			m.closeMenu()
			action()
		})
		m.menuFuncs = append(m.menuFuncs, fn)
		menu.AppendChild(btn)
	}

	if trashed {
		item("restore_from_trash", "Restore", "Move this document out of the trash", func() { m.RestoreDocument(id) })
		item("delete_forever", "Delete Permanently", "Permanently delete this document -- this can't be undone", func() { m.PermanentlyDeleteDocument(id) })
	} else {
		item("content_copy", "Duplicate", "Duplicate this document", func() { m.Duplicate(id) })
		item("sell", "Edit Tags…", "Edit this document's own tags", func() { m.EditTags(id) })
		item("delete", "Delete", "Move this document to the trash", func() { m.DeleteDocument(id) })
	}

	root.AppendChild(menu)
}

// closeMenu hides whatever openMenu last showed.
//
// Deliberately does NOT release menuFuncs here, even though this also
// discards the elements they're attached to: every menu button's own
// handler calls this as its *first* statement, while still executing
// as part of that very button's own click dispatch -- releasing
// menuFuncs here would release that handler's own underlying js.Func
// mid-call. Ordinarily harmless, except a real click can synchronously
// dispatch a second time on the same, by-then-detached-but-still-
// listening button before Go's event loop ever gets a turn -- and that
// second dispatch would then be calling an already-Released func, a
// hard syscall/js error ("call to released function"), not just a
// leak. So these are left alive until the *next* openMenu call
// releases them instead (openMenu is only ever reached from a fresh
// right-click/long-press, a genuinely separate later user action,
// never synchronously nested inside one of this menu's own still-
// executing button handlers) -- bounding the leak to at most one
// closed-and-never-reopened menu's worth of funcs, rather than
// eliminating it outright.
func (m *Manager) closeMenu() {
	m.host.Element("docmanager-contextmenu").SetInnerHTML("")
}
