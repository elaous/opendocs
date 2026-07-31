// interact.go is native's first real interaction code (task #107,
// Phase 17, Tier A items 1/2/4 of MOBILE.md's own roadmap): click-to-
// place-cursor, focus, and basic keyboard editing on the document
// canvas render_document.go already paints. Selection (drag/Shift+
// arrow) stays out of scope for this phase -- see this file's own
// HandleDocumentInput doc comment for exactly what's covered.
//
// Registration follows gioui.org/widget.Editor's own real pattern
// (its processKey/command methods), not a hand-invented one: a
// gesture.Click for pointer press/position, key.FocusFilter{Target}
// to receive key.EditEvent once focused, and one key.Filter per named
// key this phase actually handles. canvas itself (a stable, long-
// lived *GioCanvas, one per process) is reused as the event.Tag/focus
// target across every frame -- Gio's own focus/filter machinery
// identifies a target by pointer identity, so this needs no separate
// wrapper type of its own.
package native

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"github.com/elaous/OnDesign/editor/model"
)

// click is GioCanvas's own persistent gesture.Click state -- must
// survive across frames (it tracks a pointer from Press through
// Release), so it lives on the same long-lived *GioCanvas every
// RenderDocumentWidget call already shares, not a value reconstructed
// per call.
//
// Declared here (not canvas.go) since it's this file's own concern --
// canvas.go stays purely about drawing, this file about input.
type canvasInput struct {
	click gesture.Click
}

// HandleDocumentInput processes one frame's worth of real pointer and
// keyboard input against d, using lay (this same frame's own
// model.LayoutDocument result, from RenderDocument) to resolve a click
// position to a document index through the exact same
// model.Document.PageAt/model.HitTest math main.gox's own OnMouseDown
// handler uses -- not a native-only reimplementation of hit-testing.
// size is the document's own laid-out (w, h) in the same local
// coordinate space RenderDocument already draws in, used to bound the
// click/focus area to exactly the document's own painted extent.
//
// Covered: a left click places the cursor (collapsing any selection,
// model.Document.ResetCursorTo -- the same effect a plain click has in
// the real web build) and grabs keyboard focus; printable typed text
// (key.EditEvent) inserts through model.Document.Insert;
// Backspace/Delete remove a character; Left/Right move the cursor one
// grapheme at a time (model.PrevGraphemeBoundary/
// NextGraphemeBoundary, not a bare pos±1 -- correct for multi-rune
// graphemes the same way main.gox's own arrow-key handler already is);
// Enter/Return inserts a paragraph break.
//
// Deliberately not yet covered (MOBILE.md's own Tier A, items 3/4's
// remaining half): Shift+arrow or mouse-drag selection, Home/End,
// word-boundary jumps, Alt-click multi-cursor -- each is a real,
// separate follow-up, not an oversight; this phase's own scope is
// "place a cursor and type," the prerequisite every later Tier A/B
// item depends on.
func HandleDocumentInput(gtx layout.Context, canvas *GioCanvas, d *model.Document, lay *model.Layout, size image.Point) {
	area := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	canvas.input.click.Add(gtx.Ops)
	// canvas itself (not canvas.input.click) is the tag every
	// key.FocusCmd/key.FocusFilter/key.Filter call below addresses --
	// gioui.org/widget.Editor's own real Layout does the exact same
	// thing (event.Op(gtx.Ops, e), right alongside its own
	// clicker/dragger.Add calls): a tag is only a valid key-routing
	// target once it's registered as its own event.Op for this frame,
	// which gesture.Click.Add's own internal event.Op(ops, c) call
	// registers *itself* (the embedded gesture.Click), not canvas.
	// Missing this call was a real bug caught the hard way: named-key
	// events (Backspace, arrows) silently never arrived at all, even
	// though the click itself (routed to the Click's own tag, not
	// canvas) still worked.
	event.Op(gtx.Ops, canvas)
	area.Pop()

	for {
		ev, ok := canvas.input.click.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind != gesture.KindPress {
			continue
		}
		gtx.Execute(key.FocusCmd{Tag: canvas})
		x, y := float64(ev.Position.X), float64(ev.Position.Y)
		page := d.PageAt(y)
		d.ResetCursorTo(model.HitTest(lay, page, x, y))
	}

	filters := []event.Filter{
		key.FocusFilter{Target: canvas},
		key.Filter{Focus: canvas, Name: key.NameDeleteBackward},
		key.Filter{Focus: canvas, Name: key.NameDeleteForward},
		key.Filter{Focus: canvas, Name: key.NameLeftArrow},
		key.Filter{Focus: canvas, Name: key.NameRightArrow},
		key.Filter{Focus: canvas, Name: key.NameReturn},
		key.Filter{Focus: canvas, Name: key.NameEnter},
	}
	for {
		e, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch e := e.(type) {
		case key.EditEvent:
			d.Insert(e.Text)
		case key.Event:
			if e.State != key.Press {
				continue
			}
			switch e.Name {
			case key.NameDeleteBackward:
				d.Backspace()
			case key.NameDeleteForward:
				d.Delete()
			case key.NameLeftArrow:
				d.MoveCursors(func(pos int) int { return model.PrevGraphemeBoundary(d, pos) }, false)
			case key.NameRightArrow:
				d.MoveCursors(func(pos int) int { return model.NextGraphemeBoundary(d, pos) }, false)
			case key.NameReturn, key.NameEnter:
				d.Insert("\n")
			}
		}
	}
}
