//go:build js && wasm

// viewport.go wires the toolbar controls that change how the document
// is displayed rather than what it contains: page size, zoom,
// Pageless/View Margins/View mode toggles, and the keyboard-shortcut
// reference panel. Design mode and its Explode tool have their own
// wiring (design.go's wireDesignMode) since they're a distinct,
// larger interaction mode rather than a single toggle/picker.
package editor

import (
	"strconv"

	"github.com/elaous/opendocs/editor/model"
)

// wireViewportControls wires page size, zoom, Pageless, View Margins,
// View mode, and the shortcuts panel toggle.
func (ed *editor) wireViewportControls() {
	ed.on("toolbar-pageless", "click", func() {
		ed.doc.Pageless = !ed.doc.Pageless
		if ed.doc.Pageless && ed.designMode {
			// Design mode positions frames against page geometry the
			// continuous view doesn't have -- leave it rather than let
			// its overlay draw against pages that no longer exist.
			ed.designMode = false
			ed.explodeMode = false
			ed.dragFrame = nil
			ed.canvasElem.Style().Set("cursor", "text")
		}
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-view-margins", "click", func() {
		ed.showMargins = !ed.showMargins
		ed.redrawPreservingScroll()
	})
	ed.on("toolbar-viewmode", "click", func() {
		ed.viewMode = !ed.viewMode
		if ed.viewMode {
			// Both modes leave frames visible/movable under Design mode's
			// own hood, but a drag is a mutation -- same reasoning
			// toolbar-pageless's own doc comment already gives for
			// leaving Design mode when its own geometry stops applying.
			ed.designMode = false
			ed.explodeMode = false
			ed.dragFrame = nil
			ed.canvasElem.Style().Set("cursor", "text")
		}
		ed.refreshViewModeUI()
		ed.redrawPreservingScroll()
	})
	ed.on("toolbar-shortcuts", "click", func() {
		ed.refreshKeyBindingsPanel()
		ed.element("shortcuts-panel").ClassListRemove("hidden")
	})
	ed.on("shortcuts-close", "click", func() {
		ed.cancelRebinding()
		ed.element("shortcuts-panel").ClassListAdd("hidden")
	})

	pageSizeSelect := ed.element("toolbar-pagesize")
	ed.on("toolbar-pagesize", "change", func() {
		value := pageSizeSelect.GetValue()
		if value != "custom" {
			ed.doc.SetPageSize(value)
			ed.resizeCanvas()
			ed.redraw()
			ed.save()
			return
		}
		// Prompted in inches (the unit a page size is naturally thought
		// of in), converted to the px-at-96dpi space every other
		// dimension in this file already uses -- the same
		// prompt-then-parse-then-clamp shape explodeColumn's own
		// "how many boxes?" dialog uses, silently no-op on a bad answer
		// rather than a confusing error dialog for a prototype-stage
		// picker. Restore the select to whatever size is actually in
		// effect on cancel/bad input, so the picker never shows
		// "Custom" while the document is still Letter/A4. The two
		// prompts chain (height only opens once width is answered)
		// since promptText -- unlike the old blocking
		// browser.Window().Prompt -- can only have one open at a time.
		ed.promptText("Custom page width (inches)", "8.5", func(wIn string, wOK bool) {
			w, errW := strconv.ParseFloat(wIn, 64)
			if !wOK || errW != nil || w <= 0 {
				pageSizeSelect.SetValue(string(model.ParsePageSizeName(ed.doc.PageSize)))
				return
			}
			ed.promptText("Custom page height (inches)", "11", func(hIn string, hOK bool) {
				h, errH := strconv.ParseFloat(hIn, 64)
				if !hOK || errH != nil || h <= 0 {
					pageSizeSelect.SetValue(string(model.ParsePageSizeName(ed.doc.PageSize)))
					return
				}
				ed.doc.SetCustomPageSize(w*96, h*96)
				ed.resizeCanvas()
				ed.redraw()
				ed.save()
			})
		})
	})

	zoomSelect := ed.element("toolbar-zoom")
	ed.on("toolbar-zoom", "change", func() {
		switch value := zoomSelect.GetValue(); value {
		case "fit-width":
			ed.zoomMode = model.ZoomFitWidth
		case "fit-height":
			ed.zoomMode = model.ZoomFitHeight
		default:
			// "1"/"0.5" -- a fixed factor the toolbar itself offers.
			// Falling back to 1 on a bad/empty value can't actually
			// happen from this <select>'s own fixed option list, but
			// keeps the zoom picker as blindly trusting of GetValue()
			// as the page-size one's own numeric parses are guarded.
			ed.zoomMode = model.ZoomFixed
			if z, err := strconv.ParseFloat(value, 64); err == nil {
				ed.zoom = z
			}
		}
		ed.resizeCanvas()
		ed.redraw()
		ed.save()
	})
}
