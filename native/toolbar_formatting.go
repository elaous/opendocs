// toolbar_formatting.go wires the toolbar controls that have a direct,
// selection/block-scoped real model.Document mutation behind them in
// editor/formatting.go -- task #107's own Tier B, first real slice
// (MOBILE.md's own item 5, "the 69 remaining Toolbar ids"):
// bold/italic/underline/strikethrough/superscript/subscript/
// clearformat, title/sentence case, bullet/numbered list toggles,
// indent (both directions), alignment, column count, and the
// font-size/line-height/space-before/first-line-indent/color/
// highlight value controls. Every one of these calls the identical
// editor/model method editor/formatting.go's own real web wiring
// calls, against the real *model.Document doc.go already threads
// through Undo/Redo -- reading doc.Doc fresh inside each callback
// (not a *model.Document captured once at Wire-call time), since
// Undo/Redo can replace it wholesale between one frame and the next,
// same posture WireToolbarUndoRedo's own real wiring already takes in
// cmd/native/main.go.
//
// Built on top of WireToolbarButtons/WireToolbarValueChanges (not a
// second, separate set of r.On registrations) so every id these two
// dispatch through stays covered by their own existing exhaustive
// tests (TestToolbarButtonsAllFireThroughRealClicks/
// TestToolbarSelectsAllFireThroughRealPicks/
// TestToolbarColorInputsFireThroughRealTyping) -- an id with no case
// below still fires onClick/onChange, it just has nothing to do yet,
// same as before this file existed.
//
// Deliberately not covered here (task #107's own remaining Tier B gap
// list, not oversights): "toolbar-copyformat" (Format Painter needs
// its own armed/drag-select state machine, not a single click-time
// mutation); "toolbar-style" (named styles -- a much larger picker
// with its own StyleEditorPanel dependency); "toolbar-columns-2-1"/
// "toolbar-columns-1-2" (mixed-ratio column layouts, tied to the
// Frame/ColumnFrames model Phase 2 introduced -- no Design-mode frame
// rendering exists on native yet to make that visible at all);
// zoom/pagesize/float/wrap (view-only, or image float/wrap -- no
// Design-mode surface exists on native to make either visible yet,
// Tier D's own gap list).
//
// Toggling bullet/numbered here genuinely flips the block's own Kind
// (BlockBulletItem/BlockNumberedItem); as of task #107 Phase 33,
// render_document.go's own drawBlockDecorations paints the real
// resulting bullet symbol/numbered-item index too (this file's own
// earlier doc comment disclosed that gap; Phase 33 closed it).
package native

import (
	"strconv"

	"github.com/elaous/gojiberry/goxgio"

	"github.com/elaous/OnDesign/editor/model"
)

// WireToolbarFormatting registers real model.Document mutations for
// every toolbar control listed in this file's own doc comment.
func WireToolbarFormatting(r *goxgio.Renderer, doc *DocState) {
	WireToolbarButtons(r, func(id string) {
		switch id {
		case "toolbar-bold":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatBold)
		case "toolbar-italic":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatItalic)
		case "toolbar-underline":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatUnderline)
		case "toolbar-strikethrough":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatStrikethrough)
		case "toolbar-superscript":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatSuperscript)
		case "toolbar-subscript":
			doc.Doc.ToggleSelectionFormatAllCursors(model.FormatSubscript)
		case "toolbar-clearformat":
			doc.Doc.ClearSelectionFormatAllCursors()
		case "toolbar-titlecase":
			doc.Doc.TransformSelectionCaseAllCursors(model.CaseTitle)
		case "toolbar-sentencecase":
			doc.Doc.TransformSelectionCaseAllCursors(model.CaseSentence)
		case "toolbar-bullet":
			doc.Doc.ToggleListKind(model.BlockBulletItem)
		case "toolbar-numbered":
			doc.Doc.ToggleListKind(model.BlockNumberedItem)
		case "toolbar-indent-increase":
			doc.Doc.IncreaseBlockIndent()
		case "toolbar-indent-decrease":
			doc.Doc.DecreaseBlockIndent()
		case "toolbar-indentright-increase":
			doc.Doc.IncreaseBlockIndentRight()
		case "toolbar-indentright-decrease":
			doc.Doc.DecreaseBlockIndentRight()
		case "toolbar-align-left":
			doc.Doc.SetBlockAlignment(model.AlignLeft)
		case "toolbar-align-center":
			doc.Doc.SetBlockAlignment(model.AlignCenter)
		case "toolbar-align-right":
			doc.Doc.SetBlockAlignment(model.AlignRight)
		case "toolbar-align-justify":
			doc.Doc.SetBlockAlignment(model.AlignJustify)
		case "toolbar-color-clear":
			doc.Doc.SetSelectionColorAllCursors("")
		case "toolbar-highlight-clear":
			doc.Doc.SetSelectionHighlightAllCursors("")
		case "toolbar-columns-1":
			doc.Doc.SetColumnCount(1)
		case "toolbar-columns-2":
			doc.Doc.SetColumnCount(2)
		case "toolbar-columns-3":
			doc.Doc.SetColumnCount(3)
		case "toolbar-columns-4":
			doc.Doc.SetColumnCount(4)
		}
		// Unconditional, matching editor/formatting.go's own posture
		// (every one of its handlers calls ed.save() -> recordUndoPoint
		// at its own end, regardless of whether anything actually
		// changed) -- an id this switch has no case for yet still falls
		// through to a real RecordUndoPoint() call, but
		// model.UndoState.Record's own next==Current check already
		// makes that a genuine no-op (interact.go's own doc comment on
		// HandleDocumentInput's onEdit covers the identical reasoning
		// for keyboard input, task #107 Phase 20).
		doc.RecordUndoPoint()
	})

	WireToolbarValueChanges(r, func(id, value string) {
		switch id {
		case "toolbar-fontsize":
			// "0" is the picker's own "Size" placeholder entry --
			// SetSelectionFontSizeAllCursors treats 0 as "clear the
			// override," matching editor/formatting.go's own
			// toolbar-fontsize handler, so a non-numeric or absent
			// value is simply ignored rather than defaulted to 0.
			if px, err := strconv.ParseFloat(value, 64); err == nil {
				doc.Doc.SetSelectionFontSizeAllCursors(px)
			}
		case "toolbar-lineheight":
			if v, err := strconv.ParseFloat(value, 64); err == nil {
				doc.Doc.SetBlockLineHeightMultiplier(v)
			}
		case "toolbar-spacebefore":
			if v, err := strconv.ParseFloat(value, 64); err == nil {
				doc.Doc.SetBlockSpaceBefore(v)
			}
		case "toolbar-firstlineindent":
			if v, err := strconv.ParseFloat(value, 64); err == nil {
				doc.Doc.SetBlockFirstLineIndent(v)
			}
		case "toolbar-color":
			doc.Doc.SetSelectionColorAllCursors(value)
		case "toolbar-highlight":
			doc.Doc.SetSelectionHighlightAllCursors(value)
		}
		doc.RecordUndoPoint()
	})
}
