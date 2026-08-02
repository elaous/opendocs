// copyformat.go wires Format Painter (task #154) on native (task #107,
// Phase 56) -- the one id toolbar_formatting.go's own
// WireToolbarButtons/WireToolbarValueChanges dispatch couldn't cover,
// since it's a real two-step armed/drag-release state machine, not a
// single click-time model mutation. Mirrors editor/copyformat.go's own
// wireCopyFormat/armCopyFormat/applyCopyFormatIfArmed/cancelCopyFormat
// exactly: the armed snapshot itself lives on *GioCanvas
// (canvas.copiedFormat, see that type's own doc comment for why this
// is the one field on it that isn't purely "caller pushes state in
// from outside" the way SetSpellCheck/SetPeers/SetDesignMode already
// are), since it needs to be visible to both this file's own toolbar
// click handler and interact.go's own real pointer.Release case
// (HandleDocumentInput's own "paint onto whatever a drag-select's own
// mouseup leaves behind" step) -- the same two-real-call-sites shape
// explodeMode already established one phase ago.
package native

import (
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// WireToolbarCopyFormat wires the toolbar's own "toolbar-copyformat"
// button: mirrors editor/copyformat.go's own wireCopyFormat exactly --
// clicking while unarmed snapshots the active selection's own visual
// format (a real no-op with no selection to copy from,
// model.Document.SelectionFormat's own ok=false case), clicking again
// while already armed cancels.
func WireToolbarCopyFormat(r *goxgio.Renderer, doc *DocState, canvas *GioCanvas) {
	r.On("toolbar-copyformat", "click", func(gox.Event) {
		if canvas.CopiedFormat() != nil {
			canvas.SetCopiedFormat(nil)
			return
		}
		f, ok := doc.Doc.SelectionFormat()
		if !ok {
			return
		}
		canvas.SetCopiedFormat(&f)
	})
}

// ToolbarNodeWithCopyFormatActive returns ToolbarNode()'s own real tree
// with the "toolbar-copyformat" button's own "active" class set to
// canvas's own current armed state -- the real visual feedback
// editor/copyformat.go's own armCopyFormat/cancelCopyFormat give via a
// real ClassListAdd/Remove("active") call on the real web build,
// expressed as a tree rewrite the same way setNodeClassActive
// (findpanel.go) already does for FindPanel's own toggle buttons,
// since goxgio re-renders a fresh gox.Node tree every frame rather than
// mutating a persistent DOM node in place. cmd/native/main.go's own
// Toolbar mount call uses this instead of a bare ToolbarNode() so the
// button's own real armed state is actually visible on screen, not
// just tracked internally.
func ToolbarNodeWithCopyFormatActive(canvas *GioCanvas) gox.Node {
	return setNodeClassActive(ToolbarNode(), "toolbar-copyformat", canvas.CopiedFormat() != nil)
}
