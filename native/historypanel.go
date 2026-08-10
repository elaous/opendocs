// historypanel.go mounts ui.HistoryPanel() (task #118's command
// history) with real content: unlike every other panel in panels.go
// (a static NodeFunc proving goxgio's own tag coverage, nothing more),
// this one rebuilds the real, unmodified ui.HistoryPanel() tree's own
// #history-list div with real entries built from a real *DocState's
// own model.UndoState.History -- the same description-plus-timestamp-
// per-edit content editor/history_ui.go's own renderHistory populates
// via DOM mutation (ed.document.CreateElement/AppendChild), just
// expressed as a tree rebuild since native has no persistent DOM to
// mutate into (goxgio re-renders a fresh gox.Node tree every frame
// instead) -- see this file's own replaceChildByID helper for exactly
// how "the same node, but with this one child's own children swapped"
// is expressed without touching ui.HistoryPanel()'s own real,
// unmodified authored shell (the close button, the panel's own
// heading) at all.
//
// Real content here (not a hand-invented native-only list) is worth
// calling out: task #107 Phase 20 wired DocState.RecordUndoPoint into
// both real typing and real toolbar edits, so by the time a user opens
// this panel on native, doc.History() already has real entries to
// show -- this phase's own work is purely "render them," not "make
// there be something to render."
package native

import (
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/ui"
)

// HistoryPanelNode returns ui.HistoryPanel()'s own real tree with its
// #history-list div's children replaced by doc's own real history
// entries, newest first -- history_ui.go's own renderHistory documents
// why newest-first (the edit a user opening this panel is almost
// always after). An empty history shows the identical "No edits yet"
// message renderHistory's own empty-state does.
func HistoryPanelNode(doc *DocState) gox.Node {
	entries := doc.History()
	var items []gox.Node
	if len(entries) == 0 {
		items = []gox.Node{
			gox.El("div", []gox.Attr{gox.A("class", "history-empty")}, gox.Text("No edits yet")),
		}
	} else {
		for i := len(entries) - 1; i >= 0; i-- {
			e := entries[i]
			items = append(items, gox.El("div", []gox.Attr{gox.A("class", "history-item")},
				gox.El("div", []gox.Attr{gox.A("class", "history-item-description")}, gox.Text(e.Description)),
				gox.El("div", []gox.Attr{gox.A("class", "history-item-time")}, gox.Text(e.At.Local().Format("Jan 2, 3:04 PM"))),
			))
		}
	}
	return replaceChildByID(ui.HistoryPanel(), "history-list", items)
}

// RenderHistoryPanel lays out HistoryPanelNode(doc) via r.
func RenderHistoryPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer, doc *DocState) layout.Dimensions {
	return r.Layout(gtx, th, HistoryPanelNode(doc))
}

// WireHistoryPanelClose registers onClose to fire when
// HistoryPanelNode()'s own close button (id "history-close") is
// clicked -- mirrors WireOutlinePanelClose exactly (render.go).
func WireHistoryPanelClose(r *goxgio.Renderer, onClose func()) {
	r.On("history-close", "click", func(gox.Event) { onClose() })
}

// WireToolbarHistoryButton registers onOpen to fire when Toolbar's own
// "toolbar-history" button is clicked -- mirrors
// WireToolbarOutlineButton exactly (render.go): one real per-button
// wiring function per panel-opening trigger, kept separate from
// WireToolbarFormatting's own switch, which stays scoped to real
// document mutations only (see that file's own doc comment) -- opening
// a panel is UI-only state, not a document edit.
func WireToolbarHistoryButton(r *goxgio.Renderer, onOpen func()) {
	r.On("toolbar-history", "click", func(gox.Event) { onOpen() })
}

// idOf reads n's own "id" attribute, or "" if it has none --
// goxgio's own private idOf helper reimplemented here (unexported in
// that package) since replaceChildByID needs the identical lookup to
// find the right node to rebuild around.
func idOf(n gox.Node) string {
	for _, a := range n.Attrs {
		if a.Name == "id" {
			return a.Value
		}
	}
	return ""
}

// replaceChildByID returns a copy of n with the descendant whose own
// "id" attribute equals id given newChildren in place of its own
// existing Children -- everything else in the tree (every other
// node's own Attrs/Tag/Key) copied through completely unchanged. Used
// to inject real, dynamic content into one specific div inside an
// otherwise real, unmodified editor/ui component's own tree -- the
// closest native equivalent to main.gox's own
// ed.element(id).AppendChild(...) DOM mutation: gox.Node trees are
// plain immutable values, not a live DOM, so "mutating" one child
// means rebuilding the path down to it.
func replaceChildByID(n gox.Node, id string, newChildren []gox.Node) gox.Node {
	if idOf(n) == id {
		n.Children = newChildren
		return n
	}
	if len(n.Children) == 0 {
		return n
	}
	children := make([]gox.Node, len(n.Children))
	for i, c := range n.Children {
		children[i] = replaceChildByID(c, id, newChildren)
	}
	n.Children = children
	return n
}
