// render_document.go draws a real *model.Document's real
// model.LayoutDocument output through a real GioCanvas (canvas.go) --
// native's own document-editing canvas, deliberately narrower than
// main.gox's real redrawImpl (which this doesn't call or reuse:
// redrawImpl lives in the wasm-gated editor package and is tightly
// coupled to *editor's full browser-only state -- scroll, zoom mode,
// spellcheck squiggles, comments, presence cursors, floating images).
// This mirrors only the two layers every one of those extras is drawn
// on top of: the gray backdrop + white page rects, and each real
// character's own real glyph at its real layout position -- enough to
// prove a real document genuinely paints on native through the same
// model.LayoutDocument/model.FontFor math the real web build uses, not
// a native-only reimplementation of layout.
package native

import (
	"image"

	"gioui.org/layout"

	"github.com/elaous/OnDesign/editor/model"
)

// backdropColor/pageColor/textColor mirror main.gox's own redrawImpl
// hardcoded fill styles (see that file's own ed.ctx.SetFillStyle
// calls) -- not read from the document, since native has no theme/dark
// -mode setting of its own yet.
const (
	backdropColor = "rgb(229, 231, 235)"
	pageColor     = "rgb(255, 255, 255)"
	textColor     = "rgb(17, 24, 39)"
	// caretColor mirrors main.gox's own caret SetStrokeStyle; native
	// draws it as a thin filled rect (FillRect) rather than a stroked
	// line, since GioCanvas doesn't implement line-stroking (canvas.go
	// only ever needed Fill*/Clear*/FillText for Phase 16's own
	// read-only paint) -- a 2px-wide filled rect reads the same as a
	// thin caret line at this scale.
	caretColor = "rgb(17, 24, 39)"
	caretWidth = 2.0
	// selectionColor mirrors main.gox's own redrawImpl selection-
	// highlight fill exactly (rgba(37, 99, 235, 0.25), a translucent
	// blue) -- GioCanvas.SetFillStyle/parseCSSColor already handle the
	// rgba(...) form, so this is the identical string, not a
	// reimplementation of the color.
	selectionColor = "rgba(37, 99, 235, 0.25)"
)

// RenderDocument draws d onto canvas for one frame: a gray backdrop
// across the whole (w, h) viewport, a white page rect per real page
// model.LayoutDocument's own Pages count reports (positioned via
// d.PageTop, the same absolute page-stacking math the real web build's
// own scroll model uses), and every real character at its real
// CharLayout position -- SoftLineBreak/ColumnBreak/'\n' characters
// carry no glyph of their own (mirroring redrawImpl's own skip for
// them) so only real visible runes paint.
func RenderDocument(gtx layout.Context, canvas *GioCanvas, d *model.Document) *model.Layout {
	canvas.Begin(gtx)
	w, h := d.PageDimensions()

	lay := model.LayoutDocument(canvas, d)

	// d.PageTop(lay.Pages-1)+h is the last page's own bottom edge in
	// the same absolute, page-stacked coordinate space CharLayout.Y
	// already uses -- reusing it here (rather than hardcoding the real
	// pageGap constant, unexported in editor/model) keeps this in sync
	// with whatever page-stacking math PageTop actually does.
	viewportH := d.PageTop(lay.Pages-1) + h
	canvas.SetFillStyle(backdropColor)
	canvas.ClearRect(0, 0, w, viewportH)
	canvas.FillRect(0, 0, w, viewportH)

	for p := 0; p < lay.Pages; p++ {
		canvas.SetFillStyle(pageColor)
		canvas.FillRect(0, d.PageTop(p), w, h)
	}

	canvas.SetFillStyle(textColor)
	n := d.Len()
	for i := 0; i < n; i++ {
		ch := d.RuneAt(i)
		if ch == '\n' || ch == model.SoftLineBreak || ch == model.ColumnBreak {
			continue
		}
		cl := lay.Chars[i]
		li := lineOfChar(d, i)
		canvas.SetFont(model.FontFor(d.Blocks[li].Kind, d.EffectiveStyle(li, i), d.FmtAt(i)))
		// cl.Y is already absolute across the whole document's stacked-
		// pages coordinate space (model.Document.defaultFrame's own Y
		// starts from d.PageTop(page), not 0 per page), the same
		// absolute space main.gox's own redrawImpl draws characters in
		// (its own ed.ctx.FillText(..., cl.X, glyphY) call never adds a
		// page offset either) -- so no d.PageTop(cl.Page) term belongs
		// here.
		canvas.FillText(string(ch), cl.X, cl.Y)
	}

	// Selection highlight (task #107, Phase 18): mirrors main.gox's own
	// redrawImpl per-character selection loop, narrowed to the primary
	// cursor only (native has no multi-cursor of its own yet, unlike
	// the web build's own per-cursor loop over d.Cursors()). Each
	// character in [lo, hi) gets its own rect spanning to the *next*
	// character's own X -- not one rect from lo's X to hi's X -- since
	// a line wrap or column break between two selected characters means
	// "next char's X" isn't simply "further right on the same row";
	// falling back to a fixed 8px sliver whenever that's not true (line
	// changed, or the gap is zero/negative) mirrors redrawImpl's own
	// fallback for exactly the same reason, minus its own image-block
	// special case (native has no image blocks yet, task #107's own
	// Tier D gap list).
	if lo, hi := d.Selection(); hi > lo {
		canvas.SetFillStyle(selectionColor)
		for i := lo; i < hi; i++ {
			cl, next := lay.Chars[i], lay.Chars[i+1]
			width := next.X - cl.X
			if next.Line != cl.Line || width <= 0 {
				width = 8
			}
			rh := d.CaretHeightAt(i)
			canvas.FillRect(cl.X, model.RowBoxTop(cl.Y, rh), width, rh)
		}
	}

	// Caret (task #107, Phase 17): only when the cursor has no
	// selection, mirroring main.gox's own redrawImpl guard
	// (`c.Pos != c.Anchor` skips the caret in favor of the selection
	// highlight drawn just above instead). Drawn as a solid filled
	// rect, not yet blinking (MOBILE.md's own phrasing) -- blinking
	// needs a repaint timer independent of real user input, a real but
	// separate follow-up.
	if d.Cursor == d.Anchor {
		cl := lay.Chars[d.Cursor]
		rh := d.CaretHeightAt(d.Cursor)
		top := model.RowBoxTop(cl.Y, rh)
		canvas.SetFillStyle(caretColor)
		canvas.FillRect(cl.X, top, caretWidth, rh)
	}

	return lay
}

// RenderDocumentWidget is RenderDocument wrapped as an ordinary Gio
// widget (a func(layout.Context) layout.Dimensions, the shape every
// other Render* function in this package already returns), for use in
// a layout.Flex/layout.Rigid the same way RenderToolbar/
// RenderOutlinePanel already are -- Dimensions reports the real
// content size (page width, full stacked-pages height) so surrounding
// layout reserves the right amount of space. Also drives
// interact.go's own HandleDocumentInput over the same (gtx, lay, size)
// this frame just computed -- click-to-cursor, focus, and basic
// keyboard editing (task #107, Phase 17) -- so d can come back out of
// this call genuinely mutated by real user input, not just painted
// read-only the way Phase 16 left it. Scrolling is still out of scope
// (see this file's own package doc comment for the fuller list of
// what's still out of scope). onEdit is passed straight through to
// HandleDocumentInput -- see that function's own doc comment for when
// it fires; pass nil for a genuinely read-only mount (no caller in
// this codebase does, but a future test harness might).
func RenderDocumentWidget(canvas *GioCanvas, d *model.Document, onEdit func()) func(layout.Context) layout.Dimensions {
	return func(gtx layout.Context) layout.Dimensions {
		lay := RenderDocument(gtx, canvas, d)
		w, h := d.PageDimensions()
		size := image.Pt(int(w), int(d.PageTop(lay.Pages-1)+h))
		HandleDocumentInput(gtx, canvas, d, lay, size, onEdit)
		return layout.Dimensions{Size: size}
	}
}

// lineOfChar returns the logical block index rune i belongs to --
// counting '\n's before i, the same way d.EffectiveStyle's own callers
// throughout editor/*.go already resolve "which block is this
// character's own." Not memoized/incremental (each call rescans from
// 0): fine at this drawing pass's own scale (used once per visible
// character per frame against documents this phase's own headless
// tests exercise), same trade-off model.LayoutDocument's own loop
// already makes by tracking logicalLine incrementally as it goes --
// were this a hot path over large documents it would want the same
// incremental tracking, not a fresh scan per character.
func lineOfChar(d *model.Document, i int) int {
	line := 0
	for j := 0; j < i; j++ {
		if d.RuneAt(j) == '\n' {
			line++
		}
	}
	return line
}
