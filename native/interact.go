// interact.go is native's first real interaction code (task #107,
// Phase 17/18, Tier A items 1/2/3/4 of MOBILE.md's own roadmap):
// click-to-place-cursor, focus, basic keyboard editing, and selection
// (mouse-drag and Shift+arrow) on the document canvas
// render_document.go already paints -- see this file's own
// HandleDocumentInput doc comment for exactly what's covered.
//
// Registration follows gioui.org/widget.Editor's own real pattern
// (its processKey/command methods), not a hand-invented one:
// gesture.Drag for pointer press/drag/release/position (not
// gesture.Click -- see canvasInput's own doc comment for why),
// key.FocusFilter{Target} to receive key.EditEvent once focused, and
// one key.Filter per named key this phase actually handles. canvas
// itself (a stable, long-lived *GioCanvas, one per process) is reused
// as the event.Tag/focus target across every frame -- Gio's own
// focus/filter machinery identifies a target by pointer identity, so
// this needs no separate wrapper type of its own.
//
// As of Phase 26, HandleDocumentInput also processes real mouse-wheel/
// touch-scroll gestures (gesture.Scroll, the same real Gio gesture
// gioui.org/layout.List's own real scrolling is built on) -- see
// scroll.go's own package doc comment for the fuller design and why
// scrollY lives on canvasInput alongside drag.
//
// As of Phase 29, it also processes real Ctrl/Cmd+C/X/V through Gio's
// own real system clipboard integration (gioui.org/io/clipboard,
// gioui.org/io/transfer) -- the same clipboard.WriteCmd/ReadCmd/
// transfer.DataEvent round trip gioui.org/widget.Editor's own real
// Copy/Cut/Paste (Editor.command/Editor.processKey) already
// establishes as the idiomatic Gio pattern, not a hand-invented one.
// Plain text only, matching editor/clipboard.go's own real web-build
// posture exactly (no rich-clipboard-format story anywhere else in
// this app either).
package native

import (
	"image"
	"io"
	"strings"

	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"github.com/elaous/OnDesign/editor/model"
)

// drag is GioCanvas's own persistent gesture.Drag state -- must
// survive across frames (it tracks a pointer from Press through
// Release), so it lives on the same long-lived *GioCanvas every
// RenderDocumentWidget call already shares, not a value reconstructed
// per call.
//
// gesture.Drag, not gesture.Click (Phase 17's own choice): Click.
// Update only ever reports Press/Release/Enter/Leave/Cancel -- no
// per-move position at all -- which was enough for Phase 17's "place
// a cursor" scope but can't drive drag-selection, which needs a
// position on every intermediate pointer.Drag event between Press and
// Release too. Drag.Update reports exactly that same Press/Release
// pair plus every Drag event in between, so switching to it (rather
// than adding a second gesture alongside Click) covers both Phase 17's
// click-to-place and Phase 18's drag-to-select through one gesture,
// the same way main.gox's own OnMouseDown/OnMouseMove/OnMouseUp thread
// a single ed.dragging bool through the whole click-then-drag
// sequence.
//
// Declared here (not canvas.go) since it's this file's own concern --
// canvas.go stays purely about drawing, this file about input.
type canvasInput struct {
	drag gesture.Drag
	// scroll is native's own real mouse-wheel/touch-scroll gesture
	// (task #107, Phase 26) -- see scroll.go's own
	// updateScrollFromWheel for how it drives scrollY.
	scroll gesture.Scroll
	// designDrag is a Design-mode move/resize drag in progress (task
	// #107, Phase 48) -- nil except between a successful
	// design.go/designHitTest Press and its own matching Release,
	// mirrors editor/main.gox.go's own ed.dragFrame field, just pushed
	// onto canvas.input instead of *editor for the same "must survive
	// across frames" reason drag/scroll above already are.
	designDrag *dragFrameState
	// commentPreview/linkPreview/spellGrammarPreview are the three real
	// hover tooltips' own current state (task #107, Phase 50's
	// hover.go's own updateCommentHover, and Phase 58's own
	// updateLinkHover/updateSpellGrammarHover) -- must survive across
	// frames the same reason every other field here does: a real
	// pointer.Move event only arrives on frames the pointer actually
	// moved, so each tooltip needs to stay visible (and
	// render_document.go's own drawHoverTooltip needs somewhere to
	// read it from) on every frame in between too.
	commentPreview      commentPreviewState
	linkPreview         commentPreviewState
	spellGrammarPreview commentPreviewState
	// scrollY is how many pixels of document content are scrolled
	// above the viewport's own top edge -- mirrors main.gox.go's own
	// ed.scrollY exactly: subtracted from every absolute Y at paint
	// time (render_document.go), added back to every pointer Y at
	// hit-test time (below), kept in [0, maxScroll] by scroll.go's own
	// clampScroll. Persists here (not a local var in
	// RenderDocumentWidget) for the same reason drag above does: it
	// must survive across frames.
	scrollY float64
}

// HandleDocumentInput processes one frame's worth of real pointer and
// keyboard input against d, using lay (this same frame's own
// model.LayoutDocument result, from RenderDocument) to resolve a click
// position to a document index through the exact same
// model.Document.PageAt/model.HitTest math main.gox's own OnMouseDown
// handler uses -- not a native-only reimplementation of hit-testing.
// size is the viewport's own (w, h) in the same local coordinate space
// RenderDocument already draws in, used to bound the click/focus/
// scroll area to exactly the viewport RenderDocumentWidget allocated
// this frame -- not necessarily the document's own full painted
// extent any more (task #107, Phase 26): scrollY is this frame's own
// already-computed vertical scroll offset (RenderDocumentWidget's own
// canvas.input.scrollY, kept in sync with what RenderDocument just
// painted at), added to a click/drag's own local Y before hit-testing
// so it resolves against the document's real absolute coordinate
// space the same way main.gox's own OnMouseDown adds ed.scrollY back
// in; contentH is the document's own full stacked-pages height, needed
// alongside size.Y (this frame's own viewportH) to bound how far a
// real mouse-wheel/touch-scroll gesture is allowed to move scrollY.
//
// Covered: a left click places the cursor (collapsing any selection,
// model.Document.ResetCursorTo -- the same effect a plain click has in
// the real web build) and grabs keyboard focus; dragging afterward
// extends the primary cursor's own selection (model.Document.
// MoveCursor(idx, true), the same single-primary-cursor rule that
// method's own doc comment describes -- mouse-drag selection only
// ever follows one pointer path); printable typed text
// (key.EditEvent) inserts through model.Document.Insert;
// Backspace/Delete remove a character (or the selection, once one
// exists); Enter/Return inserts a paragraph break; Left/Right move (or,
// with Shift held, extend) one grapheme at a time
// (model.PrevGraphemeBoundary/NextGraphemeBoundary), or one word at a
// time with Ctrl/Cmd held (model.WordBoundaryBackward/Forward, the
// same `e.CtrlKey || e.MetaKey` check main.gox's own ArrowLeft/
// ArrowRight handler uses); Home/End move (or extend) to the start/end
// of the current visual line (model.LineStart/LineEnd, promoted from
// what used to be main.gox's own unexported lineStart/lineEnd -- see
// that model package function's own doc comment); Ctrl/Cmd+C copies
// the current selection to the real system clipboard (a no-op with
// none), Ctrl/Cmd+X does the same then deletes it, and Ctrl/Cmd+V
// inserts the real system clipboard's own text content at the cursor
// (replacing the selection, if any, the same way typed text already
// does -- model.Document.Insert's own forEachCursorDescending handles
// that internally).
//
// onEdit, if non-nil, fires once per real key event processed (both
// key.EditEvent and key.Event, mirroring main.gox's own "input"/
// "keydown" handlers, each of which calls ed.save() -> recordUndoPoint
// unconditionally at the end, regardless of which branch fired --
// including a pure cursor move with no text change, since
// model.UndoState.Record's own next==Current check already makes that
// a no-op rather than something this caller needs to filter out
// itself) -- not per pointer event, since main.gox's own OnMouseDown
// never calls ed.save() either (placing a cursor isn't itself an
// edit). Wire it to a real *DocState's own recordUndoPoint (task
// #107, Phase 20) so native's Undo/Redo -- already real since Phase 15
// -- covers typing and not just the one seeded startup edit.
//
// Deliberately not yet covered: Alt-click multi-cursor -- a real,
// separate follow-up, not an oversight.
//
// As of Phase 48, canvas.designMode (GioCanvas.SetDesignMode, task
// #107 Phase 44) takes over this same pointer loop entirely while on
// -- mirrors editor/main.gox.go's own OnMouseDown/OnMouseMove/
// OnMouseUp designMode branches, which return early before any of the
// ordinary cursor-placement/selection logic below ever runs. See
// design.go's own handleDesignModeGesture for the real move/resize/
// Explode behavior; onExplode is this function's own extra hook for
// it (nil-safe, ordinary editing callers that never enable Design mode
// can pass nil the same way most callers already leave a spellcheck
// dict unset).
func HandleDocumentInput(gtx layout.Context, canvas *GioCanvas, d *model.Document, lay *model.Layout, size image.Point, scrollY, contentH float64, onEdit func(), onExplode func(fi model.FrameInstance, scopeToPage bool)) {
	area := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	canvas.input.drag.Add(gtx.Ops)
	canvas.input.scroll.Add(gtx.Ops)
	// canvas itself (not canvas.input.drag) is the tag every
	// key.FocusCmd/key.FocusFilter/key.Filter call below addresses --
	// gioui.org/widget.Editor's own real Layout does the exact same
	// thing (event.Op(gtx.Ops, e), right alongside its own
	// clicker/dragger.Add calls): a tag is only a valid key-routing
	// target once it's registered as its own event.Op for this frame,
	// which gesture.Drag.Add's own internal event.Op(ops, d) call
	// registers *itself* (the embedded gesture.Drag), not canvas.
	// Missing this call was a real bug caught the hard way (Phase 17):
	// named-key events (Backspace, arrows) silently never arrived at
	// all, even though the click itself (routed to the Drag's own tag,
	// not canvas) still worked.
	event.Op(gtx.Ops, canvas)
	area.Pop()

	for {
		ev, ok := canvas.input.drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		// ev.Position arrives in the viewport's own local coordinate
		// space (0 at the visible top edge); +scrollY converts it back
		// into the document's real absolute coordinate space
		// CharLayout.Y/PageAt/HitTest all use -- the same addition
		// main.gox's own OnMouseDown makes against ed.scrollY.
		x, y := float64(ev.Position.X), float64(ev.Position.Y)+scrollY

		if canvas.designMode {
			handleDesignModeGesture(canvas, d, lay, ev.Kind, x, y, ev.Modifiers, onEdit, onExplode)
			continue
		}

		page := d.PageAt(y)
		idx := model.HitTest(lay, page, x, y)
		switch ev.Kind {
		case pointer.Press:
			gtx.Execute(key.FocusCmd{Tag: canvas})
			d.ResetCursorTo(idx)
		case pointer.Drag:
			d.MoveCursor(idx, true)
		case pointer.Release:
			// Format Painter (task #107, Phase 56, task #154): mirrors
			// editor/copyformat.go's own applyCopyFormatIfArmed, called
			// from every real mouseup regardless of whether it's
			// actually armed (a no-op otherwise, the same posture that
			// function's own doc comment describes) -- paints
			// canvas.copiedFormat onto whatever real selection this
			// mouseup leaves behind, then disarms. Deliberately keyed
			// off d.Anchor != d.Cursor, not "was this Release preceded
			// by a real Drag": a plain click while armed must not
			// silently disarm with nothing painted (the same "don't
			// cost the copied formatting to an accidental click"
			// reasoning that function's own doc comment gives), so an
			// empty selection here is simply left alone, armed state
			// and all, for the next real drag to actually use.
			if canvas.copiedFormat != nil && d.Anchor != d.Cursor {
				d.ApplySelectionFormatAllCursors(*canvas.copiedFormat)
				canvas.copiedFormat = nil
				if onEdit != nil {
					onEdit()
				}
			}
		}
	}

	// Real mouse-wheel/touch-scroll (task #107, Phase 26): updated here
	// (after this frame's own paint already happened in
	// RenderDocumentWidget) rather than before, the same one-frame-lag
	// posture every other real edit in this function already has --
	// RenderDocument always paints with whatever canvas.input.scrollY
	// was left at the *end* of the previous frame, and a real
	// window repaints continuously, so the lag is imperceptible.
	canvas.input.scrollY = updateScrollFromWheel(gtx, canvas, scrollY, contentH, float64(size.Y))

	// Optional: key.ModShift on every named-key filter below -- with
	// neither Required nor Optional set, gioui.org/io/input's own
	// keyFilterMatch rejects *any* modifier at all
	// (`e.Modifiers&^(f.Required|f.Optional) != 0`), so Shift+Left/
	// Right/Backspace/.../Enter would never have matched these filters
	// in the first place without this -- a real gap Phase 18's own
	// Shift+arrow selection work surfaced (Phase 17 never held Shift
	// while pressing any of these keys, so it went unnoticed). Left/
	// Right also allow ModCtrl/ModCommand (in any combination with
	// Shift) for word-boundary jumps -- main.gox's own ArrowLeft/
	// ArrowRight handler checks `e.CtrlKey || e.MetaKey` the same way,
	// there's no single "the" shortcut modifier in this Gio version to
	// normalize the two into one flag.
	// Ctrl/Cmd+C/X/V each need two filters, not one Required: ModCtrl|
	// ModCommand -- key.Filter.Required is a set of modifiers that must
	// *all* be included (see its own doc comment), not "any one of
	// these," so a single filter combining both bits would only match a
	// keypress holding both Ctrl and Cmd at once, never either alone.
	// gioui.org/widget.Editor's own real Copy/Cut/Paste filters sidestep
	// this by using key.ModShortcut (a platform-specific alias for
	// ModCommand on darwin/js, ModCtrl elsewhere), but interact.go's own
	// established pattern already checks ModCtrl/ModCommand explicitly
	// everywhere else in this file (see wordJump below, and the
	// LeftArrow/RightArrow filters' own Optional bits) rather than
	// introducing that alias here -- kept consistent rather than mixing
	// two different cross-platform-modifier idioms in one file.
	// transfer.TargetFilter registers canvas as a valid Ctrl/Cmd+V
	// paste target, delivering the clipboard's own content back as a
	// transfer.DataEvent -- the same registration
	// gioui.org/widget.Editor's own real paste path makes.
	filters := []event.Filter{
		key.FocusFilter{Target: canvas},
		transfer.TargetFilter{Target: canvas, Type: "application/text"},
		key.Filter{Focus: canvas, Name: key.NameDeleteBackward, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: key.NameDeleteForward, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: key.NameLeftArrow, Optional: key.ModShift | key.ModCtrl | key.ModCommand},
		key.Filter{Focus: canvas, Name: key.NameRightArrow, Optional: key.ModShift | key.ModCtrl | key.ModCommand},
		key.Filter{Focus: canvas, Name: key.NameHome, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: key.NameEnd, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: key.NameReturn, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: key.NameEnter, Optional: key.ModShift},
		key.Filter{Focus: canvas, Name: "C", Required: key.ModCtrl},
		key.Filter{Focus: canvas, Name: "C", Required: key.ModCommand},
		key.Filter{Focus: canvas, Name: "X", Required: key.ModCtrl},
		key.Filter{Focus: canvas, Name: "X", Required: key.ModCommand},
		key.Filter{Focus: canvas, Name: "V", Required: key.ModCtrl},
		key.Filter{Focus: canvas, Name: "V", Required: key.ModCommand},
		// pointer.Move/pointer.Leave (task #107, Phase 50) are a
		// distinct Kind from Press/Drag/Release -- Gio only ever
		// reports Move while no button is held (a button held turns
		// the identical physical motion into Drag instead), so this
		// naturally only ever fires for a genuine hover, the same
		// "not currently dragging" gate editor/main.gox.go's own
		// OnMouseMove checks explicitly (`!ed.dragging`) for free, with
		// no separate state of this file's own to track. Delivered
		// through this same gtx.Event(filters...) call (not
		// canvas.input.drag.Update's own loop above, which only ever
		// asks for Press/Drag/Release/Cancel) since gesture.Drag has no
		// reason to ever see a no-button-down Move at all.
		pointer.Filter{Target: canvas, Kinds: pointer.Move | pointer.Leave},
	}
	for {
		e, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch e := e.(type) {
		case key.EditEvent:
			d.Insert(e.Text)
			if onEdit != nil {
				onEdit()
			}
		case key.Event:
			if e.State != key.Press {
				continue
			}
			extend := e.Modifiers.Contain(key.ModShift)
			wordJump := e.Modifiers.Contain(key.ModCtrl) || e.Modifiers.Contain(key.ModCommand)
			switch e.Name {
			case key.NameDeleteBackward:
				d.Backspace()
			case key.NameDeleteForward:
				d.Delete()
			case key.NameLeftArrow:
				if wordJump {
					d.MoveCursors(func(pos int) int { return model.WordBoundaryBackward(d, pos) }, extend)
				} else {
					d.MoveCursors(func(pos int) int { return model.PrevGraphemeBoundary(d, pos) }, extend)
				}
			case key.NameRightArrow:
				if wordJump {
					d.MoveCursors(func(pos int) int { return model.WordBoundaryForward(d, pos) }, extend)
				} else {
					d.MoveCursors(func(pos int) int { return model.NextGraphemeBoundary(d, pos) }, extend)
				}
			case key.NameHome:
				d.MoveCursors(func(pos int) int { return model.LineStart(lay, pos) }, extend)
			case key.NameEnd:
				d.MoveCursors(func(pos int) int { return model.LineEnd(lay, pos) }, extend)
			case key.NameReturn, key.NameEnter:
				d.Insert("\n")
			case "C", "X":
				if lo, hi := d.Selection(); hi > lo {
					text := d.TextRange(lo, hi)
					gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
					if e.Name == "X" {
						d.Delete()
					}
				}
			case "V":
				gtx.Execute(clipboard.ReadCmd{Tag: canvas})
			}
			if onEdit != nil {
				onEdit()
			}
		case transfer.DataEvent:
			// The other half of Ctrl/Cmd+V, delivered asynchronously
			// once the system clipboard actually responds -- mirrors
			// gioui.org/widget.Editor's own real Editor.processKey
			// transfer.DataEvent case exactly (io.ReadAll(e.Open()),
			// then Insert). d.Insert already replaces an active
			// selection internally (forEachCursorDescending), the same
			// way typed text does, so no separate Delete call is needed
			// here the way Cut's own key.Event case above needs one.
			content, err := io.ReadAll(e.Open())
			if err == nil && len(content) > 0 {
				d.Insert(string(content))
				if onEdit != nil {
					onEdit()
				}
			}
		case pointer.Event:
			// Comments/Link/spell-grammar hover tooltips (task #107,
			// Phase 50 and Phase 58) -- mirrors OnMouseMove's own
			// designMode early-return (Design mode owns pointer
			// handling entirely while on, hover.go's own package doc
			// comment) and its own !ed.dragging gate (this case is
			// unreachable while a button is held at all, see the
			// pointer.Filter's own comment above for why).
			if canvas.designMode {
				continue
			}
			if e.Kind == pointer.Leave {
				canvas.input.commentPreview.Visible = false
				canvas.input.linkPreview.Visible = false
				canvas.input.spellGrammarPreview.Visible = false
				continue
			}
			x, y := float64(e.Position.X), float64(e.Position.Y)+scrollY
			updateCommentHover(canvas, d, lay, x, y)
			updateLinkHover(canvas, d, lay, x, y)
			updateSpellGrammarHover(canvas, d, lay, x, y)
		}
	}
}
