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
// As of task #107 Phase 56, "toolbar-style" (SetBlockStyle -- a plain
// select-change call, the same shape every other value control here
// already has; native's own ToolbarNode options are already the exact
// static built-in set model.Document.AllStyleNames returns by default,
// since there's no Style Editor UI on native yet to ever add a custom
// one), "toolbar-columns-2-1"/"toolbar-columns-1-2" (SetColumnWidths --
// this doc comment's own earlier claim that these needed Design-mode
// frame rendering to be visible turned out to be stale: they're a
// plain per-block BlockMeta mutation the existing multi-column layout
// pipeline already renders correctly, the identical pipeline
// "toolbar-columns-1/2/3/4" already exercises just above), and
// "toolbar-pagesize"/"toolbar-float"/"toolbar-wrap" (SetPageSize/
// SetImageFloat/SetImageWrapContour -- also plain cursor-scoped model
// calls, no different in shape from anything else in this file) are
// all covered too. See copyformat.go for "toolbar-copyformat" (Format
// Painter), which genuinely does need its own real armed/drag-release
// state machine and so isn't wired through WireToolbarButtons/
// WireToolbarValueChanges here.
//
// "toolbar-zoom" is covered too, as of task #107 Phase 63 -- see
// canvas.go's own SetZoom and render_document.go's own
// RenderDocumentWidget doc comment for the real mechanism (a real
// op.Affine scale transform, not a portable editor/model mutation, so
// it's wired here against canvas directly rather than doc.Doc the way
// every other case in this switch is).
//
// "toolbar-pagesize"'s own "custom" option is covered too, as of task
// #107 Phase 64 -- see OpenCustomPageSizePrompt's own doc comment for
// the real chained-prompt mechanism (native/prompt.go's own
// *PromptState, already real since Phase 48/49, just not previously
// wired to this id).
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
// every toolbar control listed in this file's own doc comment. canvas
// is only used for "toolbar-zoom" (task #107, Phase 63); ps is only
// used for "toolbar-pagesize"'s own "custom" option (task #107, Phase
// 64) -- every other case here still mutates doc.Doc exclusively.
func WireToolbarFormatting(r *goxgio.Renderer, doc *DocState, canvas *GioCanvas, ps *PromptState) {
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
		case "toolbar-columns-2-1":
			doc.Doc.SetColumnWidths([]float64{2, 1})
		case "toolbar-columns-1-2":
			doc.Doc.SetColumnWidths([]float64{1, 2})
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
		case "toolbar-style":
			doc.Doc.SetBlockStyle(value)
		case "toolbar-pagesize":
			if value == "custom" {
				// Mirrors editor/viewport.go's own "custom" branch: don't
				// call SetPageSize("custom") directly here (that would
				// silently keep whatever CustomPageW/H the document
				// already has, or fall back to Letter-sized dimensions if
				// none were ever set, without ever actually asking the
				// user for new ones) -- open the real chained prompt
				// instead, which calls SetPageSize itself once it has a
				// real answer (see OpenCustomPageSizePrompt's own doc
				// comment).
				OpenCustomPageSizePrompt(r, ps, doc)
				return
			}
			doc.Doc.SetPageSize(value)
		case "toolbar-float":
			doc.Doc.SetImageFloat(model.ParseImageFloat(value))
		case "toolbar-wrap":
			doc.Doc.SetImageWrapContour(value == "contour")
		case "toolbar-zoom":
			// Mirrors editor/viewport.go's own "toolbar-zoom" change
			// handler exactly: "fit-width"/"fit-height" select a mode
			// RenderDocumentWidget recomputes every frame against
			// whatever space is actually available (canvas.zoom itself
			// is irrelevant for either, SetZoom's own doc comment), any
			// other value is a fixed factor ("1"/"0.5", the toolbar's
			// own only other real options) -- a bad/empty value can't
			// actually reach here from this <select>'s own fixed option
			// list, so silently doing nothing on a parse failure (rather
			// than falling back to some default factor) matches
			// editor/viewport.go's own identical non-handling of that
			// case.
			switch value {
			case "fit-width":
				canvas.SetZoom(model.ZoomFitWidth, 0)
			case "fit-height":
				canvas.SetZoom(model.ZoomFitHeight, 0)
			default:
				if z, err := strconv.ParseFloat(value, 64); err == nil {
					canvas.SetZoom(model.ZoomFixed, z)
				}
			}
		}
		doc.RecordUndoPoint()
	})
}

// OpenCustomPageSizePrompt mirrors editor/viewport.go's own
// "toolbar-pagesize" change handler's "custom" branch: two chained
// native/prompt.go prompts (width, then height, both in inches -- the
// unit a page size is naturally thought of in, converted to the
// px-at-96dpi space every other dimension in this app already uses),
// the second only opened once the first has a real answer (`OpenPrompt`
// -- like `promptText` -- only ever has one prompt open at a time, so
// these can't run concurrently regardless). A bad/empty/non-positive
// answer at either step is a silent no-op -- `doc.Doc.PageSize` is left
// exactly as it was (`SetCustomPageSize` is never reached), matching
// every other bad-input case in this file (`toolbar-fontsize` etc.)
// leaving well enough alone rather than erroring.
//
// One real, disclosed divergence from `editor/viewport.go`'s own
// identical branch: that one also resets its `<select>`'s own
// displayed value back to whatever size is actually still in effect on
// a bad answer (`pageSizeSelect.SetValue(...)`), so the picker never
// shows "Custom" while the document is still Letter/A4. `ToolbarNode()`
// here has no live-state-reflecting mechanism for *any* `<select>` to
// hook the equivalent reset into (confirmed by reading `goxgio`'s own
// `Renderer.SetValue` directly: it only ever writes into
// `r.valueRequests`, which `layoutSelect` -- the real code path a
// `<select>` id like "toolbar-pagesize" renders through -- never reads
// at all; only `layoutInput`, for real text `<input>`s, does), and
// building one is a materially larger, separate change (every
// `<select>` on this toolbar would need its own per-frame "what's
// actually selected" wiring, threaded through `ToolbarNode`'s zero-arg
// signature and therefore every one of its ~15 existing call sites) --
// left open rather than attempted here. The real page dimensions
// themselves are never affected either way; only the picker's own
// displayed text can end up briefly stale after a cancelled/bad
// answer.
func OpenCustomPageSizePrompt(r *goxgio.Renderer, ps *PromptState, doc *DocState) {
	OpenPrompt(r, ps, "Custom page width (inches)", "8.5", func(wIn string, wOK bool) {
		w, errW := strconv.ParseFloat(wIn, 64)
		if !wOK || errW != nil || w <= 0 {
			return
		}
		OpenPrompt(r, ps, "Custom page height (inches)", "11", func(hIn string, hOK bool) {
			h, errH := strconv.ParseFloat(hIn, 64)
			if !hOK || errH != nil || h <= 0 {
				return
			}
			doc.Doc.SetCustomPageSize(w*96, h*96)
			doc.RecordUndoPoint()
		})
	})
}
