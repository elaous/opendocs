//go:build js && wasm

// wire.go is the editor's own top-level event wiring: every OnMouseDown/OnMouseMove/OnMouseUp/OnWheel/OnKeyDown listener on the canvas and hidden input, the single largest function in this package. Split out of main.gox (task: reduce main.gox's own size) -- no behavior change, same package, just its own file.
package editor

import (
	"strings"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
)

func (ed *editor) wire() {
	ed.canvasElem.OnMouseDown(func(evt html.MouseEvent) {
		if evt.Button != 0 {
			// Right/middle-click: mousedown fires for every button, not
			// just the primary one, but a right-click's own job is the
			// context menu (OnContextMenu, wired separately below) --
			// falling through here would collapse/move the cursor (and
			// destroy any existing selection) out from under it before
			// the context menu even opens.
			return
		}
		// Canvas isn't focusable on its own, so without PreventDefault
		// the browser clears focus right after this handler returns --
		// undoing the ed.hidden.Focus() call below. See MouseEvent's
		// doc comment.
		evt.PreventDefault()
		lx, ly := ed.canvasLocal(evt.X, evt.Y)
		docY := ly + ed.scrollY

		if ed.designMode {
			viewportH := float64(ed.canvas.Height()) / ed.zoom
			fi, frameIdx, handle, ok := ed.designHitTest(ed.lastLayout, viewportH, lx, docY)
			if !ok {
				return // clicked empty space -- nothing to move/resize/explode
			}
			if ed.explodeMode {
				ed.explodeColumn(fi, evt.CtrlKey)
				ed.explodeMode = false
				ed.redrawPreservingScroll()
				ed.save()
				return
			}
			ed.dragFrame = &dragFrameState{
				Page: fi.Page, Column: fi.Column, FrameIdx: frameIdx,
				Handle: handle, StartX: lx, StartY: docY,
				OrigFrames:  append([]model.Frame(nil), fi.Frames...),
				ScopeToPage: evt.CtrlKey,
			}
			return
		}

		p := ed.doc.PageAt(docY)
		idx := model.HitTest(ed.lastLayout, p, lx, docY)
		if ed.formFillMode {
			li := model.LineContaining(ed.doc.LogicalLines(), idx)
			if li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockFormField {
				ed.fillFormField(li)
				return
			}
		}
		// Reset by default on every mousedown, whatever the click type --
		// a settled range from an earlier drag only survives into this
		// click if the plain-click branch below finds a fresh one
		// starting in the same table; anything else (a click elsewhere,
		// a double/triple-click, an Alt-click) drops it, the same way
		// clicking anywhere else already collapses the ordinary text
		// selection.
		ed.tableCellDrag = nil
		switch {
		case evt.Detail >= 3:
			// Triple-click: select the whole sentence/phrase up to (and
			// including) the next terminator -- evt.Detail is the DOM's
			// own native click count, already timed/positioned by the
			// browser itself (see gojiberry's MouseEvent.Detail doc
			// comment), so no hand-rolled click-timer state is needed
			// here.
			lo, hi := model.SentenceRangeAt(ed.doc, idx)
			ed.doc.SelectRange(lo, hi)
		case evt.Detail == 2:
			// Double-click: select the word (or, failing that, the
			// punctuation/whitespace run) touching idx.
			lo, hi := model.WordRangeAt(ed.doc, idx)
			ed.doc.SelectRange(lo, hi)
		case evt.AltKey:
			ed.doc.AddCursorAt(idx)
		default:
			// A plain click landing in a table cell starts a cell-range
			// drag (tableCellDragState, tablecelldrag.go) alongside the
			// ordinary cursor placement below -- MouseMove tracks it
			// further (see the table-aware branch there) if the drag
			// continues into other cells, and it's what the canvas
			// context menu's own Merge Cells action (canvascontextmenu.go)
			// reads once the drag settles.
			if li := model.LineContaining(ed.doc.LogicalLines(), idx); li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockTableCell {
				if tableStart, _, _, ok := ed.doc.TableBoundsAt(li); ok {
					b := ed.doc.Blocks[li]
					ed.tableCellDrag = &tableCellDragState{
						tableStart: tableStart,
						startRow:   b.TableRow, startCol: b.TableCol,
						curRow: b.TableRow, curCol: b.TableCol,
					}
				}
			}
			ed.doc.ResetCursorTo(idx)
		}
		// Clicking landed on commented text: also reveal it in the
		// comments sidebar (task #139), alongside -- not instead of --
		// ordinary cursor placement above, the same way this codebase
		// never lets one click-time effect silently override another.
		// Gated on pointerNearChar (task #222): without it, this fired
		// from anywhere on the canvas, since CommentAt only cares what
		// HitTest's own always-snaps-somewhere idx resolved to.
		// CommentAt(idx) reports on the character at idx-1 (its own
		// "immediately before pos" convention), so that's what the
		// proximity check needs to be measured against too.
		if id, ok := ed.doc.CommentAt(idx); ok && ed.pointerNearChar(ed.lastLayout, idx-1, lx, docY) {
			ed.revealComment(id)
		}
		ed.dragging = true
		ed.hidden.Focus()
		ed.caretOn = true
		ed.redraw()
	})
	ed.canvasElem.OnMouseMove(func(evt html.MouseEvent) {
		lx, ly := ed.canvasLocal(evt.X, evt.Y)
		docY := ly + ed.scrollY

		if ed.designMode {
			if ed.dragFrame == nil {
				// Not dragging -- just update the hover cursor so a
				// frame's body/edges/corners are distinguishable before
				// the user commits to a drag at all.
				viewportH := float64(ed.canvas.Height()) / ed.zoom
				if _, _, handle, ok := ed.designHitTest(ed.lastLayout, viewportH, lx, docY); ok {
					ed.canvasElem.Style().Set("cursor", cursorForHandle(handle))
				} else {
					ed.canvasElem.Style().Set("cursor", "default")
				}
				return
			}
			st := ed.dragFrame
			dx, dy := lx-st.StartX, docY-st.StartY
			chain := append([]model.Frame(nil), st.OrigFrames...)
			chain[st.FrameIdx] = model.ApplyHandleDelta(st.OrigFrames[st.FrameIdx], st.Handle, dx, dy)
			ed.doc.SetFramesForColumn(st.Page, st.Column, chain, st.ScopeToPage)
			ed.redrawPreservingScroll()
			return
		}

		p := ed.doc.PageAt(docY)
		idx := model.HitTest(ed.lastLayout, p, lx, docY)

		if !ed.dragging {
			// Each of these three "at" lookups only cares what
			// HitTest's own always-snaps-somewhere idx resolved to,
			// with no idea how far the pointer actually is from that
			// position -- so every one of these tooltips used to pop
			// up from anywhere on a mostly-empty canvas, not just near
			// the actual word/character they're about (task #222).
			// pointerNearChar gates each on real proximity instead.
			// LinkAt/CommentAt both report on the character at idx-1
			// (their own "immediately before pos" convention);
			// spellGrammarPreviewAt checks idx itself directly against
			// a [lo,hi] span, so its own proximity check uses idx.
			if href, ok := ed.doc.LinkAt(idx); ok && ed.pointerNearChar(ed.lastLayout, idx-1, lx, docY) {
				ed.showLinkPreview(href, evt.X, evt.Y)
			} else {
				ed.hideLinkPreview()
			}
			// Comments and links are independent overlays (a link is
			// StyleName+Href, a comment is CommentID) -- both tooltips
			// can show at once if a character somehow carries both,
			// each positioned identically off the same pointer
			// coordinates, the same way this codebase never makes one
			// per-character field's own UI presence depend on another's.
			if id, ok := ed.doc.CommentAt(idx); ok && ed.pointerNearChar(ed.lastLayout, idx-1, lx, docY) {
				if text, ok := ed.commentTextByID(id); ok {
					ed.showCommentPreview(text, evt.X, evt.Y)
				}
			} else {
				ed.hideCommentPreview()
			}
			// Task #160's own inline squiggle hover tooltip -- the same
			// third-parallel-overlay shape Link/Comment already are just
			// above, see spellgrammarinline.go's own doc comment.
			if text, ok := ed.spellGrammarPreviewAt(idx); ok && ed.pointerNearChar(ed.lastLayout, idx, lx, docY) {
				ed.showSpellGrammarPreview(text, evt.X, evt.Y)
			} else {
				ed.hideSpellGrammarPreview()
			}
			// Task #229's own fix: a form field (checkbox included) only
			// responds to a click while ed.formFillMode is on --
			// fillFormField's own doc comment (formfields.go) explains
			// why that gate exists at all -- but clicking one with fill
			// mode off used to silently fall through to plain cursor
			// placement with no sign a mode switch was needed. A
			// not-allowed hover cursor (the same disabled-state signal
			// index.html's own `.find-toggle:disabled` CSS already uses)
			// makes that state visible before the click, gated on
			// pointerNearChar the same way every other hover effect here
			// is, so it never fires from HitTest's own unbounded
			// nearest-match snap.
			li := model.LineContaining(ed.doc.LogicalLines(), idx)
			if !ed.formFillMode && li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockFormField && ed.pointerNearChar(ed.lastLayout, idx, lx, docY) {
				ed.canvasElem.Style().Set("cursor", "not-allowed")
			} else {
				ed.canvasElem.Style().Set("cursor", "")
			}
			return
		}
		if ed.tableCellDrag != nil {
			// Extending a cell-range drag: only the drag's own curRow/
			// curCol update, never the ordinary text cursor (MoveCursor
			// below) -- a linear buffer-position selection spanning
			// however many cells lie between the drag's start and here
			// would visually fight the cell-range highlight
			// drawBlockDecorations paints for this same state, not
			// reinforce it. Pointer straying outside the same table (a
			// different table, or plain text) just leaves the drag's own
			// last valid cell in place rather than losing the drag
			// entirely -- still resolvable to a sensible range on
			// MouseUp.
			if li := model.LineContaining(ed.doc.LogicalLines(), idx); li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockTableCell {
				if tableStart, _, _, ok := ed.doc.TableBoundsAt(li); ok && tableStart == ed.tableCellDrag.tableStart {
					b := ed.doc.Blocks[li]
					ed.tableCellDrag.curRow, ed.tableCellDrag.curCol = b.TableRow, b.TableCol
				}
			}
			ed.redraw()
			return
		}
		ed.doc.MoveCursor(idx, true)
		ed.redraw()
	})
	ed.canvasElem.AddEventListener("mouseleave", jsFuncOf(func() {
		ed.hideLinkPreview()
		ed.hideCommentPreview()
		ed.hideSpellGrammarPreview()
	}))
	ed.canvasElem.OnMouseUp(func(evt html.MouseEvent) {
		if ed.designMode {
			if ed.dragFrame != nil {
				ed.dragFrame = nil
				ed.redrawPreservingScroll()
				ed.save()
			}
			return
		}
		ed.dragging = false
		ed.applyCopyFormatIfArmed()
	})
	ed.canvasElem.OnWheel(func(evt html.WheelEvent) {
		evt.PreventDefault()
		// DeltaY arrives in screen/CSS pixels; scrollY is document
		// units (see redrawImpl's own doc comment) -- without dividing
		// by zoom, the same physical wheel motion would scroll a
		// zoomed-in page faster than its content visually moves, and a
		// zoomed-out one slower.
		ed.scrollY += evt.DeltaY / ed.zoom
		ed.redrawPreservingScroll()
	})
	ed.canvasElem.OnDragOver(func(evt html.DragEvent) {
		// Required for "drop" to fire on this element at all -- the
		// browser's own default for dragover is to refuse the drop.
		evt.PreventDefault()
		if evt.DataTransfer != nil {
			evt.DataTransfer.SetDropEffect("copy")
		}
	})
	ed.canvasElem.OnDrop(func(evt html.DragEvent) {
		evt.PreventDefault()
		if evt.DataTransfer == nil || ed.viewMode {
			return
		}
		for _, jsFile := range evt.DataTransfer.Files() {
			file := browser.WrapFile(jsFile)
			if !strings.HasPrefix(file.Type(), "image/") {
				continue
			}
			// Drop at the pointer's own position, not wherever the
			// cursor already happened to be -- same clientX/clientY ->
			// canvasLocal -> hitTest chain OnMouseDown uses to place the
			// cursor from a click.
			lx, ly := ed.canvasLocal(evt.Value.Get("clientX").Float(), evt.Value.Get("clientY").Float())
			docY := ly + ed.scrollY
			ed.doc.ResetCursorTo(model.HitTest(ed.lastLayout, ed.doc.PageAt(docY), lx, docY))
			ed.insertImageFile(file, nil)
			break // one image per drop, matching the file-picker's own single-file flow
		}
	})

	ed.hidden.AddEventListener("input", jsFuncOf(func() {
		v := ed.hidden.GetValue()
		ed.hidden.SetValue("")
		if v == "" || ed.viewMode {
			return
		}
		ed.doc.Insert(v)
		switch v {
		case " ", "`":
			ed.doc.TryMarkdownShortcut(rune(v[0]))
		case "^", "_":
			// Task #163's own second half: a closing `^`/`_` may complete
			// a "x^2^"/"x_2_" Superscript/Subscript span -- see
			// TryScriptShortcut's own doc comment (model/blocks.go).
			ed.doc.TryScriptShortcut(rune(v[0]))
		case ")":
			// Task #162's own Markdown link auto-conversion: a closing
			// ')' may complete a "[label](url)" span -- see
			// TryLinkShortcut's own doc comment (model/link.go).
			ed.doc.TryLinkShortcut(rune(v[0]))
		}
		ed.caretOn = true
		ed.redraw()
		ed.save()
	}))

	// Pasting an image (Ctrl/Cmd+V with an image on the clipboard --
	// a screenshot or a copied image, not a file) inserts it the same
	// way the toolbar's own file picker does, read off
	// clipboardData's own DataTransferItemList. There's no typed
	// ClipboardEvent wrapper here (domrt/html has none), so this
	// reaches for the raw JS event directly -- the same kind of escape
	// hatch DragEvent/KeyEvent already are elsewhere in this file.
	// Both image paste and plain text paste are Edit-mode-only
	// mutations (image paste blocked directly below; plain text paste
	// blocked by the "input" listener above, once the browser's own
	// native paste has filled the hidden input's value). Pasting a URL
	// over a selection is the one exception -- task #133's own "Insert
	// Link (selected text, e and v)" is available in View mode too, and
	// this *is* Insert Link, just reached by pasting instead of opening
	// the Link panel -- so that branch runs regardless of viewMode.
	ed.hidden.AddEventListener("paste", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		event := args[0]
		clipboard := event.Get("clipboardData")
		if clipboard.IsUndefined() || clipboard.IsNull() {
			return nil
		}
		if !ed.viewMode {
			items := clipboard.Get("items")
			for i := 0; i < items.Length(); i++ {
				item := items.Index(i)
				if !strings.HasPrefix(item.Get("type").String(), "image/") {
					continue
				}
				jsFile := item.Call("getAsFile")
				if jsFile.IsNull() {
					continue
				}
				event.Call("preventDefault")
				ed.insertImageFile(browser.WrapFile(jsFile), nil)
				return nil
			}
		}
		pasted := clipboard.Call("getData", "text/plain").String()
		if ed.doc.HasSelection() && model.LooksLikeURL(pasted) {
			event.Call("preventDefault")
			ed.doc.InsertLink(ed.selectedText(), pasted)
			ed.redraw()
			ed.save()
		}
		return nil
	}))

	ed.hidden.OnKeyDown(func(e html.KeyEvent) {
		// viewMode blocks every mutating case below (its own doc comment
		// has the full list of what "mutating" covers) but leaves
		// navigation/selection untouched -- each mutating branch checks
		// it individually, immediately after its own PreventDefault,
		// rather than one blanket check up front that would also catch
		// the navigation keys this switch needs to keep working.
		switch e.Key {
		case "Backspace":
			e.PreventDefault()
			if ed.viewMode {
				return
			}
			ed.doc.Backspace()
		case "Delete":
			e.PreventDefault()
			if ed.viewMode {
				return
			}
			ed.doc.Delete()
		case "Enter":
			e.PreventDefault()
			if ed.viewMode {
				return
			}
			switch {
			case (e.CtrlKey || e.MetaKey) && e.ShiftKey:
				// A column break (task #136): forces a jump to the next
				// column, same "doesn't touch Blocks at all" footing as
				// the plain soft break below -- see ColumnBreak's own
				// doc comment (model/document.go).
				ed.doc.Insert(string(model.ColumnBreak))
			case e.ShiftKey:
				// A soft break: unlike newlineSmart, this doesn't touch
				// Blocks at all (see softLineBreak's doc comment), so it
				// works at every live cursor rather than collapsing to
				// the primary first.
				ed.doc.Insert(string(model.SoftLineBreak))
			default:
				ed.doc.NewlineSmart()
			}
		case "ArrowLeft":
			e.PreventDefault()
			if e.CtrlKey || e.MetaKey {
				ed.doc.MoveCursors(func(pos int) int { return model.WordBoundaryBackward(ed.doc, pos) }, e.ShiftKey)
			} else {
				ed.doc.MoveCursors(func(pos int) int { return model.PrevGraphemeBoundary(ed.doc, pos) }, e.ShiftKey)
			}
		case "ArrowRight":
			e.PreventDefault()
			if e.CtrlKey || e.MetaKey {
				ed.doc.MoveCursors(func(pos int) int { return model.WordBoundaryForward(ed.doc, pos) }, e.ShiftKey)
			} else {
				ed.doc.MoveCursors(func(pos int) int { return model.NextGraphemeBoundary(ed.doc, pos) }, e.ShiftKey)
			}
		case "ArrowUp":
			e.PreventDefault()
			if e.AltKey {
				ed.runCommand(model.CommandMoveLineUp)
			} else {
				ed.moveVertical(-1, e.ShiftKey)
			}
		case "ArrowDown":
			e.PreventDefault()
			switch {
			case e.AltKey && e.ShiftKey:
				ed.runCommand(model.CommandDuplicateLine)
			case e.AltKey:
				ed.runCommand(model.CommandMoveLineDown)
			default:
				ed.moveVertical(1, e.ShiftKey)
			}
		case "Home":
			e.PreventDefault()
			ed.doc.MoveCursors(func(pos int) int { return model.LineStart(ed.lastLayout, pos) }, e.ShiftKey)
		case "End":
			e.PreventDefault()
			ed.doc.MoveCursors(func(pos int) int { return model.LineEnd(ed.lastLayout, pos) }, e.ShiftKey)
		case "Escape":
			e.PreventDefault()
			ed.doc.CollapseCursors()
			ed.cancelCopyFormat()
			ed.tableCellDrag = nil
		case "Tab":
			e.PreventDefault()
			if ed.viewMode {
				return
			}
			if ed.doc.TableTab(e.ShiftKey) {
				ed.redraw()
				ed.save()
				return
			}
			if !e.ShiftKey && ed.tryAutocomplete() {
				return
			}
			// Task #160's own Tab-to-fix: a flagged span's own top
			// suggestion, slotted in right after tryAutocomplete per
			// docs/ROADMAP.md's own precedence note -- autocompletion
			// targets an unflagged partial word being typed, a flagged
			// span is a different, essentially non-overlapping case.
			if !e.ShiftKey && ed.trySpellGrammarFix() {
				return
			}
			if e.ShiftKey {
				ed.doc.DecreaseBulletLevel()
			} else {
				ed.doc.IncreaseBulletLevel()
			}
		case "y", "Y":
			// Redo's traditional alternate binding -- kept as a fixed
			// alias outside the rebindable table itself, rather than a
			// second table row for the same command (see
			// model.DefaultKeyBindings' own doc comment for why).
			if e.CtrlKey || e.MetaKey {
				e.PreventDefault()
				ed.runCommand(model.CommandRedo)
			} else {
				return
			}
		default:
			// Every remaining rebindable command (Select All/Bold/
			// Italic/Underline/Superscript/Clear Formatting/Copy
			// Formatting/Uppercase/Lowercase/Undo/Redo/Open Find) is a
			// single modifier-triggered letter or punctuation key --
			// looked up in
			// ed.keyBindings rather than matched in a hardcoded case
			// per command, so a user's own rebinding (keybindings.go,
			// #keybindings-panel) takes effect without this switch
			// needing to change at all.
			// Single-letter keys are lower-cased first so "B" (Shift
			// held) and "b" both match one binding's own Key -- Shift
			// itself is still checked separately, exactly as it always
			// was ("u" vs Shift+"u" meaning Underline vs Uppercase).
			key := e.Key
			if len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
				key = string(key[0] - 'A' + 'a')
			}
			command, ok := model.FindCommand(ed.keyBindings, key, e.CtrlKey || e.MetaKey, e.ShiftKey, e.AltKey)
			if !ok {
				return
			}
			e.PreventDefault()
			ed.runCommand(command)
		}
		ed.caretOn = true
		ed.redraw()
		ed.save()
	})

	ed.on("toolbar-undo", "click", ed.undo)
	ed.on("toolbar-redo", "click", ed.redo)

	styleSelect := ed.element("toolbar-style")
	ed.on("toolbar-style", "change", func() {
		ed.doc.SetBlockStyle(styleSelect.GetValue())
		ed.redraw()
		ed.save()
	})
	ed.wireLinkPanel()
	ed.wireFontRepoPanel()
	ed.wireTablePanel()
	ed.wireFormFieldPanel()
	ed.wireFormulaButton()
	ed.wireCommentUI()
	ed.wireFootnoteUI()
	ed.wireBlockTag()
	ed.wireBackgroundPanel()
	ed.wirePageElementsPanel()
	ed.wireMarginsPanel()
	ed.wireOutlinePanel()
	ed.wireSpellGrammarPanel()
	ed.wireHistoryPanel()
	ed.wireVersionPanel()
	ed.wireTemplatesPanel()
	ed.wireSnippetsPanel()
	ed.wireVoiceOver()
	ed.wireDictation()
	ed.wireSigningPanel()
	ed.wireKeyBindingsPanel()

	ed.onFontPicked = ed.applyFontToSelection
	ed.wireFontPicker()

	// Insert Image: the visible toolbar button just clicks a hidden
	// <input type=file> (the standard trick for a styled file picker);
	// the input's own change handler hands the chosen file to
	// insertImageFile below, the same path pasting or dropping an
	// image onto the canvas also uses.
	ed.wireImages()
	ed.wireFormattingToolbar()
	ed.wireCopyFormat()
	ed.wireDesignMode()
	ed.wireViewportControls()

	window := browser.Window()
	window.AddEventListener("resize", func() {
		ed.resizeCanvas()
		ed.redrawPreservingScroll()
	})
	window.SetInterval(func() {
		ed.caretOn = !ed.caretOn
		ed.redrawPreservingScroll()
	}, 500)
	// Task #226's own periodic version snapshot -- see
	// autoSaveVersionIfDirty's own doc comment (versions.go) for why
	// this is a separate timer from save()'s own much shorter content-
	// autosave debounce, not the same interval reused.
	window.SetInterval(func() {
		ed.autoSaveVersionIfDirty()
	}, versionAutosaveIntervalMs())
	// A tab closing mid-debounce would otherwise lose whatever's typed
	// since the last flush -- flushSave is idempotent (a no-op re-write
	// of the same content) when nothing's actually pending, so this
	// never needs to check ed.saveTimerActive first.
	window.AddEventListener("beforeunload", func() {
		ed.flushSave()
	})

	ed.wireSync()
}
