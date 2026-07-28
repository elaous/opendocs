//go:build js && wasm

// tag.go is the browser-side half of task #83's block-level tagging:
// the toolbar's own Tag button, a plain Window.Prompt dialog (the
// same lightweight pattern the style editor's "New style name" and
// the page-size picker's "Custom page width/height" already use,
// rather than building a whole new panel for a single text field).
// Document-level tags (document.Tags) are the document manager's own
// job instead -- see documentmanager.go's editDocumentTags.
package editor

import (
	"github.com/elaous/OnDesign/editor/model"
)

// wireBlockTag wires the toolbar's Tag button.
func (ed *editor) wireBlockTag() {
	ed.on("toolbar-tag", "click", ed.openBlockTagPrompt)
}

// openBlockTagPrompt prompts for a tag to apply to every block the
// current selection spans (SetBlockTag's own span), prefilled with
// that span's own first block's current tag, if any. A cancelled or
// empty prompt is treated as "no change" rather than "clear the tag"
// -- window.prompt returns the same result (an empty string) for a
// deliberately-blanked field and an outright Cancel (see
// browser.Window.Prompt's own doc comment), and silently wiping out
// an existing tag on Cancel would be the wrong default. Clearing a
// tag on purpose is the canvas context menu's own "Clear Tag" item
// instead (canvascontextmenu.go), which acts on a specific
// right-clicked block rather than carrying this same ambiguity.
func (ed *editor) openBlockTagPrompt() {
	first, _ := ed.doc.SpannedBlockRange()
	current := ed.doc.BlockTagAt(first)
	ed.promptText("Tag this paragraph", current, func(answer string, ok bool) {
		if !ok {
			return
		}
		tag := model.NormalizeTag(answer)
		if tag == "" {
			return
		}
		ed.doc.SetBlockTag(tag)
		ed.redraw()
		ed.save()
	})
}
