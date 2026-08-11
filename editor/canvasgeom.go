//go:build js && wasm

// canvasgeom.go holds the canvas's own coordinate-space and viewport helpers: canvasLocal/pointerNearChar (hit-testing support), resizeCanvas, scrollToCursor/clampScroll (keeping the cursor in view), and moveVertical (Up/Down arrow movement across wrapped/columned lines). Split out of main.gox (task: reduce main.gox's own size) -- no behavior change, same package, just its own file.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
)

// canvasLocal converts viewport-relative (x, y) -- what
// OnMouseDown/OnMouseMove report -- into coordinates relative to the
// canvas's own top-left corner, which is what layoutDocument/hitTest
// work in. The canvas's backing-store size matches the page exactly
// (see resizeCanvas), so this is already document space too -- no
// separate centering offset to undo here: index.html centers the
// canvas *element* itself via CSS, and BoundingRect().Left already
// reflects wherever that puts it on screen.
// canvasLocal converts viewport-relative (x, y) -- what
// OnMouseDown/OnMouseMove report -- into *document*-space coordinates
// (what layoutDocument/hitTest work in): first into the canvas
// element's own local space (BoundingRect().Left/Top, unaffected by
// zoom -- CSS centering places the element the same way regardless of
// its backing-store size), then out of *zoomed* pixels into document
// units by dividing by ed.zoom, undoing the ctx.SetTransform(zoom,
// ...) redrawImpl applies before every draw call.
func (ed *editor) canvasLocal(x, y float64) (float64, float64) {
	rect := ed.canvasElem.BoundingRect()
	return (x - rect.Left) / ed.zoom, (y - rect.Top) / ed.zoom
}

// pointerNearChar reports whether document-space position (lx, docY)
// is actually near character idx's own visual row -- not just "the
// character HitTest resolved to." HitTest always snaps to whichever
// character is *closest*, however far away that actually is (the
// right behavior for cursor placement, which must always land
// somewhere), but link/comment hover previews and comment-reveal-on-
// click reused that same unbounded snap to decide whether to pop
// something up, so a link/comment tooltip -- or the comments sidebar
// reveal on click -- fired from anywhere on a mostly-empty canvas, not
// just near the actual word/line it was about (task #222).
//
// Checks the whole row idx's own character sits on, not a tight
// per-glyph box: close enough vertically (within that row's own
// height) and horizontally within where that row's own text actually
// spans (plus a little padding) -- generous enough that real, on-text
// hovers/clicks never misfire (this only needs to reject "nowhere near
// any text on this row at all"), while still refusing anything below/
// beside a short row's own last line of real content, which is
// exactly the "anywhere on the canvas" complaint.
func (ed *editor) pointerNearChar(lay *model.Layout, idx int, lx, docY float64) bool {
	if idx < 0 || idx >= len(lay.Chars) {
		return false
	}
	cl := lay.Chars[idx]
	if model.Abs(docY-cl.Y) > ed.doc.RowHeightAt(idx) {
		return false
	}
	rowMinX, rowMaxX := cl.X, cl.X
	for _, other := range lay.Chars {
		if other.Line != cl.Line {
			continue
		}
		if other.X < rowMinX {
			rowMinX = other.X
		}
		if other.X > rowMaxX {
			rowMaxX = other.X
		}
	}
	const pad = 20.0
	return lx >= rowMinX-pad && lx <= rowMaxX+pad
}

// resizeCanvas sizes the canvas's backing store to the current page's
// own width times ed.zoom (see document.pageDimensions), and to fill
// the browser window's remaining height below the toolbar (with a
// small breathing margin) -- replacing the fixed 720x640 the page's
// own markup starts with, which could never show a full US Letter
// page width at all. At zoom 1 the canvas IS the page, with no extra
// internal width for a gray backdrop or an offset to reconcile
// between screen and document coordinates in canvasLocal -- the
// browser's own CSS centering (index.html's `margin: 0 auto`) places
// the element, and BoundingRect() already reflects wherever that
// puts it; at any other zoom, canvasLocal's own division by ed.zoom
// is the one place that reconciles the two spaces, not anything
// resizeCanvas itself needs to know about.
//
// zoomFitWidth/zoomFitHeight (see zoomMode's doc comment) recompute
// ed.zoom here (resolveZoom), against the space actually available:
// the page body's own content width for Fit Width (the same width CSS
// already centers the canvas within), or this function's own
// just-computed available height for Fit Height (so the page's whole
// height lines up with the visible, scrollable viewport -- not one
// page height *per redraw frame*, just the ratio zoom is computed
// from). zoomFixed (100%/50%) leaves ed.zoom exactly as the toolbar
// picked it.
//
// Runs at startup, again on every window resize (see wire), whenever
// the page size itself changes (the toolbar Page Size picker's
// handlers), and whenever the zoom picker itself changes.
func (ed *editor) resizeCanvas() {
	win := browser.Window()
	pw, ph := ed.doc.PageDimensions()
	rect := ed.canvasElem.BoundingRect()
	top := rect.Top
	if top < 0 {
		top = 0
	}
	availH := float64(win.InnerHeight()) - top - 16
	if availH < 240 {
		availH = 240
	}
	availW := float64(ed.document.Body().ClientWidth())

	ed.zoom = model.ResolveZoom(ed.zoomMode, ed.zoom, availW, availH, pw, ph)
	if ed.zoom <= 0 {
		ed.zoom = 1
	}

	ed.canvas.SetWidth(int(pw * ed.zoom))
	ed.canvas.SetHeight(int(availH))
}

// scrollToCursor adjusts scrollY (if needed) so the cursor's current
// line is within [0, viewportH) -- called on every redraw so any
// cursor-moving operation (typing at the bottom, arrow keys, Home/End,
// a click) automatically scrolls into view without every call site
// needing to remember to ask for it.
func (ed *editor) scrollToCursor(viewportH float64) {
	cl := ed.lastLayout.Chars[ed.doc.Cursor]
	rh := ed.doc.RowHeightAt(ed.doc.Cursor)
	top := model.RowBoxTop(cl.Y, rh)
	bottom := top + rh
	if top < ed.scrollY {
		ed.scrollY = top
	} else if bottom > ed.scrollY+viewportH {
		ed.scrollY = bottom - viewportH
	}
}

// clampScroll keeps scrollY within [0, maxScroll] -- maxScroll is 0
// (no scrolling at all) once the whole (possibly multi-page) document
// already fits in the viewport. Pageless view has no page rectangles
// to measure against, so its content height comes from where the last
// character actually laid out instead.
func (ed *editor) clampScroll(lay *model.Layout, viewportH float64) {
	_, pageH := ed.doc.PageDimensions()
	contentHeight := ed.doc.PageTop(lay.Pages-1) + pageH
	lastCharBottom := lay.Chars[len(lay.Chars)-1].Y + ed.doc.EffectiveMarginBottom()
	// A configured header/footer/page-number (task #84) always paints
	// at a fixed distance from its own page's top/bottom edge,
	// regardless of how little actual text that page holds -- trimming
	// to lastCharBottom below would then clamp scrolling short of ever
	// reaching it on a page whose real content ends well above that.
	hasPageFurniture := ed.doc.HeaderText != "" || ed.doc.FooterText != "" || ed.doc.PageNumberPosition != ""
	if ed.doc.Pageless {
		contentHeight = lastCharBottom
	} else if lastCharBottom < contentHeight && !hasPageFurniture {
		// Every page before the last is a completed page, so its full
		// fixed height is real scrollable content -- but the fixed
		// height above assumes the *last* page is also completely
		// full, which inflates maxScroll by a whole page of trailing
		// whitespace for any document that doesn't happen to end
		// exactly at a page boundary (task #239: a short, single-page
		// document could still scroll a full page's worth). Capping at
		// where the last character actually landed removes only that
		// excess, since it can never fall below the completed pages'
		// own height (lastCharBottom always includes every earlier
		// page's full height, Y being absolute across the whole
		// document).
		contentHeight = lastCharBottom
	}
	maxScroll := contentHeight - viewportH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if ed.scrollY < 0 {
		ed.scrollY = 0
	} else if ed.scrollY > maxScroll {
		ed.scrollY = maxScroll
	}
}

// moveVertical moves every live cursor up/down one visual row, each
// keeping its own column (X position) -- unlike horizontal/word moves,
// the target index for each cursor depends on that cursor's own
// current layout position, so the newPos closure passed to
// d.doc.moveCursors captures ed.lastLayout instead of being a fixed
// offset.
func (ed *editor) moveVertical(dir int, extend bool) {
	if ed.lastLayout == nil {
		return
	}
	lay := ed.lastLayout
	ed.doc.MoveCursors(func(pos int) int {
		cur := lay.Chars[pos]
		targetLine := cur.Line + dir
		if targetLine < 0 || targetLine >= lay.Lines {
			return pos
		}
		// Find any character on targetLine to read its real Y (rows have
		// variable height once headings are involved -- see layout.go's
		// hitTest doc comment for why a fixed-lineHeight guess would be
		// wrong here too) -- and confirm it's still the same page/text
		// column cur is on. Line increases monotonically as text flows
		// column to column then page to page, so "the next Line index"
		// can legitimately belong to a completely different text column
		// once a block's own column count (BlockMeta.ColumnCount) is
		// more than 1. Moving up from a column's own
		// first row or down from its own last clamps in place instead of
		// jumping the cursor into a different column, the same way it
		// already clamps at the very top/bottom of the whole document.
		targetY := cur.Y
		for _, cl := range lay.Chars {
			if cl.Line == targetLine {
				if cl.Page != cur.Page || cl.Column != cur.Column {
					return pos
				}
				targetY = cl.Y
				break
			}
		}
		return model.HitTest(lay, cur.Page, cur.X, targetY)
	}, extend)
}
