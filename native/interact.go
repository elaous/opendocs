// interact.go is native's first real interaction code (task #107,
// Phase 17/18, Tier A items 1/2/3/4 of MOBILE.md's own roadmap):
// click-to-place-cursor, focus, basic keyboard editing, and selection
// (mouse-drag and Shift+arrow) on the document canvas
// render_document.go already paints -- see this file's own
// HandleDocumentInput doc comment for exactly what's covered.
//
// Registration follows gioui.org/widget.Editor's own real pattern
// (its processKey/command methods), not a hand-invented one:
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
// scrollY lives on canvasInput alongside dragging/dragPID.
//
// As of Phase 62, cursor-placement/drag-to-select no longer goes
// through gioui.org/gesture.Drag -- that primitive's own Press case
// accepts pointer.Source==Touch unconditionally (its own real,
// intentional behavior, meant for widgets that use Drag as their only
// gesture), which meant a one-finger touch drag over this canvas
// always won gesture.Scroll's own pointer.Grabbed race (Drag's own
// internal grab request has no Priority gate the way Scroll's own Drag
// case does), silently turning every touch-scroll attempt into a
// text-selection drag instead -- a real bug, not just an untested
// path, caught only once scroll_test.go's own
// TestTouchDragScrollsTheRealViewport actually tried to drive one.
// canvasInput's own dragging/dragPID fields plus a raw
// pointer.Filter{Kinds: Press|Drag|Release|Cancel} (merged into the
// same filter this file's own Move/Leave hover filter already
// registers on canvas, just below) replace it with the small subset of
// that logic actually needed, gated on pointer.Source == pointer.Mouse
// before ever entering "dragging" -- a touch press still places the
// cursor (tap-to-place, the same as before), but a touch drag is
// simply never claimed here at all, leaving it entirely free for
// canvas.input.scroll's own gesture.Scroll to grab instead, the same
// "tap places the cursor, one-finger drag scrolls" convention every
// real mobile text editor already uses.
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
	"time"

	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"github.com/elaous/opendocs/editor/model"
)

// dragging/dragPID (task #107, Phase 62; gesture.Drag itself from
// Phase 17 through Phase 61) is GioCanvas's own persistent
// text-selection-drag state -- must survive across frames (it tracks a
// pointer from Press through Release), so it lives on the same
// long-lived *GioCanvas every RenderDocumentWidget call already
// shares, not a value reconstructed per call.
//
// A hand-rolled bool/pointer.ID pair, not gesture.Drag (Phase 62's own
// change -- see HandleDocumentInput's own doc comment for why): the
// small amount of Press/Drag/Release state this actually needs (place
// the cursor on Press, extend the selection on a following Drag from
// the same pointer, stop on Release/Cancel) is easy to track directly
// against the same raw pointer.Event stream the pre-existing Move/
// Leave hover filter already reads, and doing so is what lets a touch
// Press deliberately never set dragging=true at all -- gesture.Drag's
// own Press case couldn't be told to skip Touch, since accepting it
// unconditionally is that primitive's own real, documented behavior.
//
// doubleClickDuration is how close together (in e.Time) two presses
// have to land to grow canvasInput.clickCount instead of resetting it
// -- copied from gioui.org/gesture's own unexported constant of the
// same name/value, which this file deliberately doesn't otherwise
// depend on (see canvasInput's own doc comment).
const doubleClickDuration = 200 * time.Millisecond

// Declared here (not canvas.go) since it's this file's own concern --
// canvas.go stays purely about drawing, this file about input.
type canvasInput struct {
	// dragging is whether a real mouse-sourced drag-to-select is
	// currently in progress (Press through Release/Cancel);  dragPID is
	// which pointer.ID it belongs to, so a second pointer pressing
	// while the first is still down (unusual on a mouse, but not
	// impossible) can't have its own Drag events misattributed to the
	// first pointer's own selection.
	dragging bool
	dragPID  pointer.ID
	// clickCount/lastClickAt track consecutive same-spot clicks for
	// double/triple-click word/sentence selection (task: MultiClick),
	// mirroring gioui.org/gesture.Click's own doubleClickDuration logic
	// exactly (200ms between one Press and the next resets the streak
	// to 1, otherwise it grows) rather than pulling in a whole
	// gesture.Click just for this one field -- interact.go's own
	// canvasInput doc comment above already explains why this file
	// reads the raw pointer.Event stream directly instead of any
	// gesture.* wrapper. This is the native counterpart to the web
	// build's evt.Detail (see gojiberry's MouseEvent.Detail and
	// main.gox's own OnMouseDown), which the browser computes for free
	// but Gio does not.
	clickCount  int
	lastClickAt time.Duration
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
// the real web build) and grabs keyboard focus; a second/third press
// landing within doubleClickDuration of the last selects the word
// (model.WordRangeAt) or whole sentence (model.SentenceRangeAt) under
// it instead (task: MultiClick) -- the native counterpart to the web
// build's evt.Detail-driven multi-click in main.gox's own OnMouseDown,
// since Gio's raw pointer.Event carries no click-count of its own (see
// canvasInput's own doubleClickDuration doc comment); dragging afterward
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
	canvas.input.scroll.Add(gtx.Ops)
	// canvas itself is the tag every key.FocusCmd/key.FocusFilter/
	// key.Filter call below addresses, and (as of Phase 62) the tag the
	// raw pointer.Filter below addresses too -- gioui.org/widget.Editor's
	// own real Layout does the exact same thing (event.Op(gtx.Ops, e),
	// right alongside its own clicker/dragger.Add calls): a tag is only
	// a valid key-routing target once it's registered as its own
	// event.Op for this frame. Missing this call was a real bug caught
	// the hard way (Phase 17): named-key events (Backspace, arrows)
	// silently never arrived at all, even though a click still worked
	// (back when it was routed to a separate embedded gesture.Drag's
	// own tag, which registered itself independently via its own
	// Add call -- see this file's own canvasInput doc comment for why
	// that's no longer how a click is routed as of Phase 62).
	event.Op(gtx.Ops, canvas)
	area.Pop()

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
		// pointer.Move/Leave/Press/Drag/Release/Cancel are all delivered
		// through this one raw pointer.Filter now (task #107, Phase 62 --
		// Press/Drag/Release/Cancel used to go through a separate
		// embedded gesture.Drag's own Update loop instead; see
		// canvasInput's own doc comment for why that changed).
		// Move/Leave (task #107, Phase 50) is a distinct Kind from
		// Press/Drag/Release -- Gio only ever reports Move while no
		// button is held (a button held turns the identical physical
		// motion into Drag instead), so it naturally only ever fires
		// for a genuine hover, the same "not currently dragging" gate
		// editor/main.gox.go's own OnMouseMove checks explicitly
		// (`!ed.dragging`) for free, with no separate state of this
		// file's own to track for that part.
		pointer.Filter{Target: canvas, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Move | pointer.Leave},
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
			switch e.Kind {
			case pointer.Move, pointer.Leave:
				// Comments/Link/spell-grammar hover tooltips (task #107,
				// Phase 50 and Phase 58) -- mirrors OnMouseMove's own
				// designMode early-return (Design mode owns pointer
				// handling entirely while on, hover.go's own package doc
				// comment) and its own !ed.dragging gate (this case is
				// unreachable while a button is held at all, since a
				// button held turns Move into Drag instead, per the
				// pointer.Filter's own comment above).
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

			case pointer.Press, pointer.Drag, pointer.Release, pointer.Cancel:
				// Cursor placement and mouse-drag-to-select (task #107,
				// Phase 17/18) -- as of Phase 62 read directly off this
				// same raw pointer.Event stream rather than a separate
				// embedded gesture.Drag's own Update loop; see
				// canvasInput's own doc comment for why. Design mode
				// (Phase 48) is unaffected: handleDesignModeGesture still
				// sees every Kind, from every pointer.Source, exactly the
				// same as before this change.
				x, y := float64(e.Position.X), float64(e.Position.Y)+scrollY
				if canvas.designMode {
					handleDesignModeGesture(canvas, d, lay, e.Kind, x, y, e.Modifiers, onEdit, onExplode)
					continue
				}
				switch e.Kind {
				case pointer.Press:
					// A mouse press that isn't the primary button (a
					// right-click, a middle-click) is ignored outright,
					// never placing the cursor or starting a drag -- the
					// same guard gesture.Drag's own Press case used to
					// apply before ever returning such an event to this
					// file at all. A touch press carries no button state
					// to check, so it always passes.
					if e.Source == pointer.Mouse && e.Buttons != pointer.ButtonPrimary {
						continue
					}
					gtx.Execute(key.FocusCmd{Tag: canvas})
					idx := model.HitTest(lay, d.PageAt(y), x, y)
					// Consecutive same-timing presses grow clickCount for
					// word/sentence multi-click selection (task: MultiClick)
					// -- see canvasInput's own doc comment for why this is
					// hand-tracked here rather than pulled from a
					// gesture.Click.
					if e.Time-canvas.input.lastClickAt < doubleClickDuration {
						canvas.input.clickCount++
					} else {
						canvas.input.clickCount = 1
					}
					canvas.input.lastClickAt = e.Time
					switch {
					case canvas.input.clickCount >= 3:
						lo, hi := model.SentenceRangeAt(d, idx)
						d.SelectRange(lo, hi)
					case canvas.input.clickCount == 2:
						lo, hi := model.WordRangeAt(d, idx)
						d.SelectRange(lo, hi)
					default:
						d.ResetCursorTo(idx)
					}
					// Only a real mouse press starts a text-selection
					// drag (task #107, Phase 62) -- a touch press still
					// places the cursor above, but deliberately never
					// sets dragging=true, leaving canvas.input.scroll's
					// own gesture.Scroll free to claim a following touch
					// drag instead of this file racing it for
					// pointer.Grabbed priority. See canvasInput's own
					// doc comment for the fuller story.
					if e.Source == pointer.Mouse {
						canvas.input.dragging = true
						canvas.input.dragPID = e.PointerID
					}
				case pointer.Drag:
					if !canvas.input.dragging || e.PointerID != canvas.input.dragPID {
						continue
					}
					idx := model.HitTest(lay, d.PageAt(y), x, y)
					d.MoveCursor(idx, true)
				case pointer.Release:
					canvas.input.dragging = false
					// Format Painter (task #107, Phase 56, task #154):
					// mirrors editor/copyformat.go's own
					// applyCopyFormatIfArmed, called from every real
					// mouseup regardless of whether it's actually armed
					// (a no-op otherwise, the same posture that
					// function's own doc comment describes) -- paints
					// canvas.copiedFormat onto whatever real selection
					// this mouseup leaves behind, then disarms.
					// Deliberately keyed off d.Anchor != d.Cursor, not
					// "was this Release preceded by a real Drag": a
					// plain click while armed must not silently disarm
					// with nothing painted (the same "don't cost the
					// copied formatting to an accidental click"
					// reasoning that function's own doc comment gives),
					// so an empty selection here is simply left alone,
					// armed state and all, for the next real drag to
					// actually use.
					if canvas.copiedFormat != nil && d.Anchor != d.Cursor {
						d.ApplySelectionFormatAllCursors(*canvas.copiedFormat)
						canvas.copiedFormat = nil
						if onEdit != nil {
							onEdit()
						}
					}
				case pointer.Cancel:
					canvas.input.dragging = false
				}
			}
		}
	}
}
