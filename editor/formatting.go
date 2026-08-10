//go:build js && wasm

// formatting.go wires the toolbar's character- and paragraph-level
// formatting controls: bold/italic/underline/strikethrough/color/
// highlight/superscript, title/sentence case, bullet/numbered list
// toggles, line spacing/indent/alignment/space-before/first-line-
// indent, font size, and column count. The actual mutations these
// call into live in blocks.go/document.go/layout.go, reachable from
// a native test with no browser at all -- this file is only the
// toolbar element lookups and event registration.
package editor

import (
	"strconv"

	"github.com/elaous/opendocs/editor/model"
)

// wireFormattingToolbar wires every plain character/paragraph
// formatting control on the toolbar. Font family has its own wiring
// (fontpicker.go's wireFontPicker) since it opens a whole picker
// panel rather than a single control.
func (ed *editor) wireFormattingToolbar() {
	sizeSelect := ed.element("toolbar-fontsize")
	ed.on("toolbar-fontsize", "change", func() {
		// "0" is the picker's "Size" placeholder/default entry --
		// setSelectionFontSize treats 0 as "clear the override", so
		// re-picking it restores the style-driven size.
		px, err := strconv.ParseFloat(sizeSelect.GetValue(), 64)
		if err != nil {
			return
		}
		ed.doc.SetSelectionFontSizeAllCursors(px)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-bold", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatBold)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-italic", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatItalic)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-underline", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatUnderline)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-strikethrough", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatStrikethrough)
		ed.redraw()
		ed.save()
	})
	colorInput := ed.element("toolbar-color")
	applyColor := func() {
		ed.doc.SetSelectionColorAllCursors(colorInput.GetValue())
		ed.redraw()
		ed.save()
	}
	// Both "input" (fires live as the native color picker's own value
	// changes, before it's dismissed) and "change" (fires once, on
	// dismissal) -- task #221's own reported "color... doesn't work":
	// "change" alone depends on the picker dialog reaching a definite
	// commit/dismiss, which doesn't fire reliably the same way across
	// every browser/OS color-picker implementation. Binding both is
	// harmless (applying the same already-idempotent color twice, at
	// worst) and makes the fix land regardless of which event a given
	// browser actually fires.
	ed.on("toolbar-color", "input", applyColor)
	ed.on("toolbar-color", "change", applyColor)
	ed.on("toolbar-color-clear", "click", func() {
		ed.doc.SetSelectionColorAllCursors("")
		ed.redraw()
		ed.save()
	})
	highlightInput := ed.element("toolbar-highlight")
	applyHighlight := func() {
		ed.doc.SetSelectionHighlightAllCursors(highlightInput.GetValue())
		ed.redraw()
		ed.save()
	}
	ed.on("toolbar-highlight", "input", applyHighlight)
	ed.on("toolbar-highlight", "change", applyHighlight)
	ed.on("toolbar-highlight-clear", "click", func() {
		ed.doc.SetSelectionHighlightAllCursors("")
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-superscript", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatSuperscript)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-subscript", "click", func() {
		ed.doc.ToggleSelectionFormatAllCursors(model.FormatSubscript)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-clearformat", "click", func() {
		ed.doc.ClearSelectionFormatAllCursors()
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-titlecase", "click", func() {
		ed.doc.TransformSelectionCaseAllCursors(model.CaseTitle)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-sentencecase", "click", func() {
		ed.doc.TransformSelectionCaseAllCursors(model.CaseSentence)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-bullet", "click", func() {
		ed.doc.ToggleListKind(model.BlockBulletItem)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-numbered", "click", func() {
		ed.doc.ToggleListKind(model.BlockNumberedItem)
		ed.redraw()
		ed.save()
	})
	lineHeightSelect := ed.element("toolbar-lineheight")
	ed.on("toolbar-lineheight", "change", func() {
		// "0" is the picker's "Line spacing" placeholder/default entry --
		// SetBlockLineHeightMultiplier treats 0 as "clear the override",
		// same convention the Size picker's own "0" entry uses.
		v, err := strconv.ParseFloat(lineHeightSelect.GetValue(), 64)
		if err != nil {
			return
		}
		ed.doc.SetBlockLineHeightMultiplier(v)
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-indent-increase", "click", func() {
		ed.doc.IncreaseBlockIndent()
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-indent-decrease", "click", func() {
		ed.doc.DecreaseBlockIndent()
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-indentright-increase", "click", func() {
		ed.doc.IncreaseBlockIndentRight()
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-indentright-decrease", "click", func() {
		ed.doc.DecreaseBlockIndentRight()
		ed.redraw()
		ed.save()
	})
	for _, align := range []string{model.AlignLeft, model.AlignCenter, model.AlignRight, model.AlignJustify} {
		align := align
		ed.on("toolbar-align-"+align, "click", func() {
			ed.doc.SetBlockAlignment(align)
			ed.redraw()
			ed.save()
		})
	}
	spaceBeforeSelect := ed.element("toolbar-spacebefore")
	ed.on("toolbar-spacebefore", "change", func() {
		// "0" is the picker's "Space before" placeholder/default entry --
		// SetBlockSpaceBefore treats 0 as "clear the override", same
		// convention the Line Spacing/Size pickers' own "0" entries use.
		v, err := strconv.ParseFloat(spaceBeforeSelect.GetValue(), 64)
		if err != nil {
			return
		}
		ed.doc.SetBlockSpaceBefore(v)
		ed.redraw()
		ed.save()
	})
	firstLineIndentSelect := ed.element("toolbar-firstlineindent")
	ed.on("toolbar-firstlineindent", "change", func() {
		// "0" is the picker's "First-line indent" placeholder/default
		// entry -- SetBlockFirstLineIndent treats 0 as "the first line
		// matches the rest of the paragraph", same 0-means-inherit
		// convention every other paragraph-format picker here uses.
		v, err := strconv.ParseFloat(firstLineIndentSelect.GetValue(), 64)
		if err != nil {
			return
		}
		ed.doc.SetBlockFirstLineIndent(v)
		ed.redraw()
		ed.save()
	})

	for n := 1; n <= 4; n++ {
		count := n
		ed.on("toolbar-columns-"+itoa(count), "click", func() {
			ed.doc.SetColumnCount(count)
			ed.redraw()
			ed.save()
		})
	}
	ed.on("toolbar-columns-2-1", "click", func() {
		ed.doc.SetColumnWidths([]float64{2, 1})
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-columns-1-2", "click", func() {
		ed.doc.SetColumnWidths([]float64{1, 2})
		ed.redraw()
		ed.save()
	})
	columnGapSelect := ed.element("toolbar-columngap")
	ed.on("toolbar-columngap", "change", func() {
		v, err := strconv.ParseFloat(columnGapSelect.GetValue(), 64)
		if err != nil {
			return
		}
		ed.doc.SetColumnGap(v)
		ed.redraw()
		ed.save()
	})
}
