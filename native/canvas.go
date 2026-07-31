// canvas.go is native's real document-editing canvas (task #107,
// Phase 16): a Gio-backed implementation of exactly the two methods
// model.LayoutDocument actually needs (model.TextMeasurer --
// SetFont/MeasureTextWidth, see editor/model/textlayout.go's own doc
// comment for why that extraction is what makes LayoutDocument
// callable here at all) plus a handful of real drawing methods
// (SetFillStyle/ClearRect/FillRect/FillText) this file's own
// RenderDocument uses to actually paint what LayoutDocument computes
// -- not the full ~29-method html.Canvas2D interface every real
// editor/*.gox-adjacent web call site uses (that interface itself is
// wasm-gated in gojiberry/domrt/html, and several of its methods take
// a raw js.Value image parameter with no native equivalent), and not
// main.gox's own much larger redrawImpl (cursor, selection, spellcheck
// squiggles, comments, presence cursors, floating images -- all of
// that stays real-web-only, deliberately out of scope here, same as
// every prior phase's own narrowing).
//
// GioCanvas only needs to satisfy model.TextMeasurer as an interface
// (that's the one place it's passed somewhere expecting a specific
// type); every other method here is called directly by RenderDocument
// against the concrete *GioCanvas, so there was no need to reproduce
// html.Canvas2D's full shape at all.
package native

import (
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"

	"golang.org/x/image/math/fixed"

	"github.com/elaous/OnDesign/editor/model"
)

// GioCanvas draws through a real gioui.org/text.Shaper onto a real
// layout.Context's op.Ops -- genuine glyph shaping and painting, the
// same primitives Phase 0's own throwaway spike proved viable, now
// real, tested, permanent code rather than a discarded proof of
// concept. gtx/ops are swapped in fresh every frame via Begin (native has
// no persistent canvas element the way a real <canvas> is; every
// frame gets a fresh op.Ops from Gio itself).
type GioCanvas struct {
	shaper *text.Shaper
	gtx    layout.Context

	fillColor  color.NRGBA
	fontSize   float64
	fontFamily string
	fontBold   bool
	fontItalic bool

	// input is interact.go's own persistent click/focus state -- see
	// that file's own doc comment for why it lives here (one
	// long-lived *GioCanvas already exists per process, so this needs
	// no separate wrapper type of its own).
	input canvasInput
}

// NewGioCanvas creates a canvas backed by shaper -- reuse a single
// long-lived *text.Shaper across frames (e.g. a material.Theme's own
// Shaper) rather than constructing a fresh one per frame, the same way
// every other real Gio text widget in this codebase already does.
func NewGioCanvas(shaper *text.Shaper) *GioCanvas {
	return &GioCanvas{shaper: shaper, fillColor: color.NRGBA{A: 0xff}, fontSize: model.FontSize, fontFamily: "sans-serif"}
}

// Begin points c at gtx for one frame's worth of drawing -- called
// once per frame before any Fill*/Clear*/MeasureTextWidth call,
// mirroring how a real <canvas> element's own Context2D is already
// bound to one drawing surface for its whole lifetime; here that
// surface (gtx.Ops) is rebuilt fresh every frame by Gio itself.
func (c *GioCanvas) Begin(gtx layout.Context) {
	c.gtx = gtx
}

// cssColorRE matches the two real color forms model.FontFor's own
// caller-side code and main.gox's own hardcoded fill/stroke styles
// use: rgb(r, g, b) / rgba(r, g, b, a) and #rrggbb. Anything else
// (a CSS named color this app happens not to use) falls back to
// opaque black rather than failing -- the same "degrade, don't crash"
// footing iconSpan's own missing-webfont fallback already established
// for native.
var cssColorRE = regexp.MustCompile(`^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*([\d.]+)\s*)?\)$`)

// parseCSSColor turns a CSS color string into a real color.NRGBA.
func parseCSSColor(s string) color.NRGBA {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") && (len(s) == 7 || len(s) == 4) {
		hex := s[1:]
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		r, err1 := strconv.ParseUint(hex[0:2], 16, 8)
		g, err2 := strconv.ParseUint(hex[2:4], 16, 8)
		b, err3 := strconv.ParseUint(hex[4:6], 16, 8)
		if err1 == nil && err2 == nil && err3 == nil {
			return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 0xff}
		}
	}
	if m := cssColorRE.FindStringSubmatch(s); m != nil {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		a := 255
		if m[4] != "" {
			if af, err := strconv.ParseFloat(m[4], 64); err == nil {
				a = int(af * 255)
			}
		}
		return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
	}
	return color.NRGBA{A: 0xff}
}

// SetFillStyle sets the color FillRect/FillText paint with next --
// Context2D.SetFillStyle's own real semantics (main.gox's redrawImpl
// calls it with exactly the two forms parseCSSColor handles).
func (c *GioCanvas) SetFillStyle(style string) {
	c.fillColor = parseCSSColor(style)
}

// cssFontRE parses the CSS font shorthand model.FontFor emits:
// "[italic ][bold ]SIZEpx family" (family possibly double-quoted for a
// multi-word name -- see FontFor's own cssFontFamily helper). Anything
// that doesn't match falls back to this canvas's already-set font
// unchanged, the same degrade-don't-crash footing parseCSSColor uses.
var cssFontRE = regexp.MustCompile(`^(italic\s+)?(bold\s+)?([\d.]+)px\s+(.+)$`)

// SetFont parses font (model.FontFor's own CSS shorthand) into the
// size/weight/style/family MeasureTextWidth/FillText actually shape
// glyphs with -- font.Font's own Typeface accepts CSS generic family
// keywords (serif/sans-serif/monospace) directly (see gioui.org/font's
// own doc comment), which is exactly what FontFor's non-custom-family
// branches already emit, so no name-mapping table is needed for the
// common case.
func (c *GioCanvas) SetFont(fnt string) {
	m := cssFontRE.FindStringSubmatch(strings.TrimSpace(fnt))
	if m == nil {
		return
	}
	c.fontItalic = m[1] != ""
	c.fontBold = m[2] != ""
	if size, err := strconv.ParseFloat(m[3], 64); err == nil {
		c.fontSize = size
	}
	c.fontFamily = strings.Trim(m[4], `"`)
}

// giofont builds the real gioui.org/font.Font the current SetFont
// state describes.
func (c *GioCanvas) giofont() font.Font {
	f := font.Font{Typeface: font.Typeface(c.fontFamily)}
	if c.fontBold {
		f.Weight = font.Bold
	}
	if c.fontItalic {
		f.Style = font.Italic
	}
	return f
}

func (c *GioCanvas) params() text.Parameters {
	return text.Parameters{Font: c.giofont(), PxPerEm: fixed.I(int(c.fontSize + 0.5))}
}

// MeasureTextWidth shapes text through the real shaper and sums every
// glyph's own real Advance -- the same font metrics FillText paints
// with, so layout (model.LayoutDocument, which only ever calls this
// and SetFont) and rendering agree, exactly the guarantee
// Context2D.MeasureTextWidth gives the real web build.
func (c *GioCanvas) MeasureTextWidth(text_ string) float64 {
	if text_ == "" {
		return 0
	}
	c.shaper.LayoutString(c.params(), text_)
	var total fixed.Int26_6
	for {
		g, ok := c.shaper.NextGlyph()
		if !ok {
			break
		}
		total += g.Advance
	}
	return float64(total) / 64
}

// ClearRect paints an opaque white rect over (x, y, w, h) -- native's
// stand-in for Context2D.ClearRect (real transparency isn't needed
// here: RenderDocument always paints its own gray backdrop and page
// rects right after, mirroring redrawImpl's own
// ClearRect-then-fill-backdrop sequence).
func (c *GioCanvas) ClearRect(x, y, w, h float64) {
	c.fillRectColor(x, y, w, h, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
}

// FillRect paints a solid (x, y, w, h) rect in the current fill color.
func (c *GioCanvas) FillRect(x, y, w, h float64) {
	c.fillRectColor(x, y, w, h, c.fillColor)
}

func (c *GioCanvas) fillRectColor(x, y, w, h float64, col color.NRGBA) {
	if c.gtx.Ops == nil || w <= 0 || h <= 0 {
		return
	}
	r := image.Rect(int(x), int(y), int(x+w), int(y+h))
	defer clip.Rect(r).Push(c.gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(c.gtx.Ops)
	paint.PaintOp{}.Add(c.gtx.Ops)
}

// FillText paints text with its own baseline at (x, y), in the
// current fill color and font -- Context2D.FillText's own real
// semantics (default textAlign="left"/textBaseline="alphabetic", the
// only mode main.gox's redrawImpl ever uses, so this doesn't implement
// SetTextAlign/SetTextBaseline at all).
func (c *GioCanvas) FillText(text_ string, x, y float64) {
	if c.gtx.Ops == nil || text_ == "" {
		return
	}
	c.shaper.LayoutString(c.params(), text_)
	var glyphs []text.Glyph
	for {
		g, ok := c.shaper.NextGlyph()
		if !ok {
			break
		}
		glyphs = append(glyphs, g)
	}
	if len(glyphs) == 0 {
		return
	}
	// Glyphs shape starting at document-space (0, 0); offsetting by
	// (x, y) lands the shaped run's own baseline exactly where
	// FillText's contract promises, the same translate-then-paint
	// sequence gioui.org/widget.Label's own paintGlyph uses (see that
	// function's own doc comment).
	off := f32.Pt(float32(x), float32(y))
	trans := op.Affine(f32.AffineId().Offset(off)).Push(c.gtx.Ops)
	path := c.shaper.Shape(glyphs)
	outline := clip.Outline{Path: path}.Op().Push(c.gtx.Ops)
	paint.ColorOp{Color: c.fillColor}.Add(c.gtx.Ops)
	paint.PaintOp{}.Add(c.gtx.Ops)
	outline.Pop()
	trans.Pop()
}

var _ model.TextMeasurer = (*GioCanvas)(nil)
