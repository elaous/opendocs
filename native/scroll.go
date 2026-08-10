// scroll.go implements native's own document-canvas scrolling (task
// #107, Phase 26, MOBILE.md's own Tier B item 7) -- the last gap
// keeping RenderDocumentWidget from being a real bounded viewport:
// until now it always reported Dimensions equal to the document's own
// full stacked-pages height, so cmd/native/main.go's own layout.Flex
// simply reserved that much space and nothing ever needed to scroll.
//
// clampScroll/scrollToCursor are direct ports of main.gox.go's own
// (*editor).clampScroll/(*editor).scrollToCursor -- same math, same
// order of operations -- narrowed to native's own page-only model: no
// pageless view, no header/footer/page-number "page furniture" (task
// #84), neither of which exists on native yet (see this thread's own
// Tier D gap list), so contentHeight is always the simple
// d.PageTop(lay.Pages-1)+pageH real_document.go's own RenderDocument
// already computes, not clampScroll's own more elaborate
// lastCharBottom trimming for those cases. Pure functions (returning a
// new scrollY rather than mutating an *editor field in place, since
// native has no equivalent long-lived per-document struct these could
// hang off of the way ed.scrollY does) so both are testable directly
// against a plain *model.Document/*model.Layout, no GPU needed.
package native

import (
	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/elaous/opendocs/editor/model"
)

// clampScroll keeps scrollY within [0, maxScroll] -- maxScroll is 0
// (no scrolling at all) once the whole document already fits within
// viewportH.
func clampScroll(scrollY, contentH, viewportH float64) float64 {
	maxScroll := contentH - viewportH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scrollY < 0 {
		return 0
	}
	if scrollY > maxScroll {
		return maxScroll
	}
	return scrollY
}

// scrollToCursor nudges scrollY (if needed) so the cursor's own
// current row stays within [scrollY, scrollY+viewportH) -- called
// every frame (the same "every redraw" trigger the real web build
// uses) so typing at the bottom, arrow keys, Home/End, and clicks all
// auto-scroll into view without every call site remembering to ask for
// it. Uses RowHeightAt (the logical line's own tallest run), not
// CaretHeightAt (just the character immediately before the cursor) --
// scrolling a heading's own row fully into view needs its real
// heading-tall height, the same distinction those two methods' own doc
// comments describe for drawing.
func scrollToCursor(d *model.Document, lay *model.Layout, scrollY, viewportH float64) float64 {
	cl := lay.Chars[d.Cursor]
	rh := d.RowHeightAt(d.Cursor)
	top := model.RowBoxTop(cl.Y, rh)
	bottom := top + rh
	if top < scrollY {
		return top
	}
	if bottom > scrollY+viewportH {
		return bottom - viewportH
	}
	return scrollY
}

// updateScrollFromWheel processes this frame's real mouse-wheel/touch-
// scroll gestures (gesture.Scroll, registered on canvas.input.scroll --
// the same real Gio gesture layout.List's own real scrolling is built
// on, not a native-only reimplementation of wheel handling) and returns
// the resulting, already-clamped scrollY. yrange bounds how far Gio
// itself will ever report scrolling past either edge in one call,
// computed fresh from the current scrollY/contentH/viewportH every
// frame the same way layout.List's own update method computes its
// bounds from its own current Position -- so a fling or a fast wheel
// spin naturally stops exactly at the content's own edge rather than
// needing a separate clampScroll call after every possible source of
// scroll change.
func updateScrollFromWheel(gtx layout.Context, canvas *GioCanvas, scrollY, contentH, viewportH float64) float64 {
	maxScroll := contentH - viewportH
	if maxScroll < 0 {
		maxScroll = 0
	}
	yrange := pointer.ScrollRange{Min: int(-scrollY), Max: int(maxScroll - scrollY)}
	delta := canvas.input.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Vertical, pointer.ScrollRange{}, yrange)
	if delta == 0 {
		return scrollY
	}
	return clampScroll(scrollY+float64(delta), contentH, viewportH)
}
