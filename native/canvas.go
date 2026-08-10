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
// a raw js.Value image parameter with no native equivalent). This
// doc comment originally listed cursor, selection, spellcheck
// squiggles, comments, and floating images as staying real-web-only --
// every one of those has since landed here too (Phase 17/18, Phase 42,
// Phase 38/39, and Phase 30/32 respectively); presence cursors (task
// #92) remain the one real gap left from that original list.
//
// GioCanvas only needs to satisfy model.TextMeasurer as an interface
// (that's the one place it's passed somewhere expecting a specific
// type); every other method here is called directly by RenderDocument
// against the concrete *GioCanvas, so there was no need to reproduce
// html.Canvas2D's full shape at all.
package native

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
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

	"github.com/elaous/opendocs/editor/model"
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

	fillColor   color.NRGBA
	strokeColor color.NRGBA
	fontSize    float64
	fontFamily  string
	fontBold    bool
	fontItalic  bool

	// textAlign/textBaseline are FillText's own horizontal/vertical
	// text-positioning state (task #107, Phase 31) -- Context2D.
	// SetTextAlign/SetTextBaseline's own real semantics, narrowed to
	// the values editor/rendering.go's own drawPageElements actually
	// uses ("" -- Go's own zero value -- doubles as "left"/
	// "alphabetic", the same defaults Context2D itself starts with, so
	// every pre-Phase-31 FillText call site needs no change at all).
	// Unlike the real web build's own Save/Restore bracketing (which
	// this file has no equivalent of), a caller that sets either of
	// these away from its default is responsible for resetting it back
	// afterward -- see SetTextAlign's own doc comment.
	textAlign    string
	textBaseline string

	// input is interact.go's own persistent click/focus state -- see
	// that file's own doc comment for why it lives here (one
	// long-lived *GioCanvas already exists per process, so this needs
	// no separate wrapper type of its own).
	input canvasInput

	// images caches one decoded paint.ImageOp per distinct ImageSrc
	// (task #107, Phase 30) -- the same "decode once, reuse across
	// frames" reasoning main.gox.go's own ed.images cache doc comment
	// gives for its <img> elements: RenderDocument runs every frame,
	// and base64-decoding plus image.Decode-ing the same data: URL on
	// every single one would be wasted work a real document redraws
	// dozens of times a second for.
	images map[string]paint.ImageOp

	// spell is RenderDocument's own squiggle-underline pass source
	// (task #107, Phase 42) -- set via SetSpellCheck, not computed here:
	// GioCanvas has no *model.AppConfig of its own to read
	// SpellCheckEnabled/SpellCheckLanguage/SpellCheckCustomWords from,
	// the same reason canvasInput's own scrollY is pushed in from
	// outside rather than owned here.
	spell canvasSpellCheck

	// peers is RenderDocument's own live-collaborator-presence pass
	// source (task #107, Phase 43) -- set via SetPeers, the identical
	// "caller pushes state in from outside" shape SetSpellCheck's own
	// doc comment establishes: GioCanvas has no sync/broadcast loop of
	// its own to populate this from (native has no live-collab wiring
	// at all yet, MOBILE.md's own Tier D item 16), so a caller that
	// never calls SetPeers -- every native test in this package except
	// this phase's own -- gets a nil slice, drawPeerCursors' own no-op
	// case, the exact pre-Phase-43 behavior back.
	peers []model.PresencePeer

	// designMode is RenderDocument's own Design-mode frame-border/
	// handle overlay pass source (task #107, Phase 44) -- set via
	// SetDesignMode, the identical "caller pushes state in from
	// outside" shape SetSpellCheck/SetPeers already establish.
	designMode bool

	// explodeMode is interact.go's own real Explode-tool gate (task
	// #107, Phase 48) -- set via SetExplodeMode, mirroring
	// SetDesignMode's own shape exactly (editor/design.go's own
	// ed.explodeMode field, just pushed onto the canvas). While true,
	// HandleDocumentInput's own Design-mode branch opens the
	// box-count prompt on the next successful designHitTest instead of
	// starting an ordinary move/resize drag, the same
	// "explodeMode wins over an ordinary drag" priority
	// editor/main.gox.go's own OnMouseDown gives it.
	explodeMode bool

	// grammar is RenderDocument's own grammar-issue squiggle pass
	// source (task #107, Phase 46) -- set via SetGrammarCheck, the
	// identical "caller pushes state in from outside" shape
	// SetSpellCheck/SetPeers/SetDesignMode already establish. Unlike
	// spellcheck's own dict (which gates the pass entirely),
	// grammar.enabled only gates the *offline* model.GrammarCheckRanges
	// half -- grammar.llmIssues (DocState.GrammarLLMIssues, populated
	// by a real GrammarLLMCheck call) still renders even with enabled
	// false, mirroring editor/grammarcheck.go's own grammarIssues:
	// ed.config.GrammarCheckEnabled gates the offline rules but not an
	// already-fetched LLM result still worth showing.
	grammar canvasGrammarCheck

	// copiedFormat is Format Painter's own real armed state (task #107,
	// Phase 56, task #154) -- mirrors editor/copyformat.go's own
	// ed.copiedFormat exactly: nil means unarmed, a non-nil pointer is
	// the visual-format snapshot WireToolbarCopyFormat's own
	// "toolbar-copyformat" click handler took, waiting for
	// interact.go's own next real pointer.Release with a non-empty
	// selection to paint onto and clear. Toggled from two different
	// real call sites (the toolbar click, and that Release handler),
	// the same shape explodeMode's own doc comment already describes
	// for an identical reason -- not the stricter "caller pushes state
	// in, GioCanvas never mutates it itself" contract
	// SetSpellCheck/SetPeers/SetDesignMode's own doc comments describe.
	copiedFormat *model.CharFormat

	// findMatches/findCurrent are RenderDocument's own multi-match
	// highlight-layer pass source (task #107, Phase 57) -- set via
	// SetFindMatches, the identical "caller pushes state in from
	// outside" shape SetSpellCheck/SetPeers/SetGrammarCheck already
	// establish: GioCanvas has no *FindState of its own to read, so
	// findpanel.go's own caller (cmd/native/main.go) pushes whatever
	// FindState.Matches/Current currently are every frame FindPanel
	// might be visible.
	findMatches []model.FindMatch
	findCurrent int

	// zoom/zoomMode (task #107, Phase 63, MOBILE.md's own Tier B item 5
	// "toolbar-zoom" gap) mirror editor/main.gox.go's own ed.zoom/
	// ed.zoomMode exactly, just pushed onto the canvas the same
	// "caller pushes state in, GioCanvas doesn't reach out for it" way
	// designMode/spell/peers/grammar already are -- set via SetZoom
	// (cmd/native/main.go's own "toolbar-zoom" case), read back by
	// RenderDocumentWidget every frame (see that function's own doc
	// comment for the real math: model.ResolveZoom, already portable
	// and already unit-tested against the web build's own zoomFixed/
	// zoomFitWidth/zoomFitHeight cases, needed no native-only
	// reimplementing). Defaults to (model.ZoomFixed, 1) in NewGioCanvas,
	// not the zero value (model.ZoomFixed, 0) -- a zero zoom factor
	// would divide every downstream document-space measurement by zero,
	// the same "1, not the zero value" reasoning ed.zoom's own
	// newEditor initialization already establishes.
	zoom     float64
	zoomMode model.ZoomMode
}

// canvasGrammarCheck holds RenderDocument's own grammar-squiggle pass
// state -- see the grammar field's own doc comment for enabled's
// narrower scope than canvasSpellCheck.dict's all-or-nothing gate.
type canvasGrammarCheck struct {
	enabled   bool
	llmIssues []model.GrammarIssue
}

// canvasSpellCheck holds the dictionary/custom-word-set RenderDocument's
// own squiggle pass checks against. Dict == nil (the zero value, same
// as a fresh *GioCanvas that never had SetSpellCheck called on it)
// means spellcheck is off -- mirrors editor/spellcheck.go's own
// activeSpellDict returning ok=false the same way, so a caller that
// never wires Settings at all (every native test in this package
// except spellcheck_test.go's own) gets the exact pre-Phase-42
// behavior back: no squiggles drawn, zero per-character cost beyond
// one nil comparison.
type canvasSpellCheck struct {
	dict   map[string]struct{}
	custom map[string]struct{}
}

// SetSpellCheck points RenderDocument's own squiggle pass at dict/
// custom for every frame until the next call -- the caller's own job
// to keep this in sync with a real *model.AppConfig (see
// native/spellcheck.go's own SpellDictFor, cmd/native/main.go's own
// call site), the same "caller pushes config in, GioCanvas doesn't
// reach out for it" shape SetTextAlign/SetTextBaseline's own doc
// comment already establishes for per-frame drawing state. Pass a nil
// dict to turn spellcheck off.
func (c *GioCanvas) SetSpellCheck(dict, custom map[string]struct{}) {
	c.spell.dict = dict
	c.spell.custom = custom
}

// SetPeers points RenderDocument's own peer-cursor pass at peers for
// every frame until the next call -- mirrors SetSpellCheck's own
// "caller pushes state in, GioCanvas doesn't reach out for it" shape
// exactly. Pass nil (or don't call this at all) to draw no peer
// cursors -- the same "no-op with an empty ed.peers" contract
// editor/main.gox.go's own drawPeerCursors doc comment describes.
func (c *GioCanvas) SetPeers(peers []model.PresencePeer) {
	c.peers = peers
}

// SetDesignMode toggles RenderDocument's own Design-mode overlay pass
// for every frame until the next call -- mirrors editor/design.go's
// own ed.designMode field exactly, just pushed onto the canvas instead
// of read from *editor. false (the zero value, so a canvas that never
// had this called behaves exactly as before Phase 44) draws no
// overlay at all, the same "designMode itself" early-return
// drawDesignOverlay's own doc comment describes.
func (c *GioCanvas) SetDesignMode(on bool) {
	c.designMode = on
}

// SetZoom points RenderDocumentWidget's own real canvas-scaling pass
// (task #107, Phase 63) at mode/factor for every frame until the next
// call -- mirrors editor/viewport.go's own "toolbar-zoom" change
// handler exactly: model.ZoomFitWidth/ZoomFitHeight ignore factor
// entirely (RenderDocumentWidget recomputes the real effective zoom
// against whatever space is actually available every frame,
// model.ResolveZoom's own contract), model.ZoomFixed sets it exactly
// to factor, independent of window size, until the next SetZoom call.
// cmd/native/main.go's own "toolbar-zoom" case is this method's only
// real caller; every other native test/caller that never calls this
// keeps NewGioCanvas's own (ZoomFixed, 1) default, the same "behaves
// exactly as before this phase" contract every other Set* method here
// already establishes for its own feature.
func (c *GioCanvas) SetZoom(mode model.ZoomMode, factor float64) {
	c.zoomMode = mode
	if mode == model.ZoomFixed {
		c.zoom = factor
	}
}

// SetExplodeMode toggles the Explode tool (task #107, Phase 48) --
// mirrors SetDesignMode's own shape exactly. Turning Design mode off
// entirely is expected to also turn this off (mirrors
// editor/main.gox.go's own wireDesignMode, which clears ed.explodeMode
// alongside ed.designMode) -- cmd/native/main.go's own toolbar-design
// handler does this the same way, not this method itself, the same
// "push state in, don't cross-couple two independent setters" posture
// every other Set* method on this type already takes.
func (c *GioCanvas) SetExplodeMode(on bool) {
	c.explodeMode = on
}

// ExplodeMode reports whether the Explode tool is currently armed --
// cmd/native/main.go's own toolbar-explode handler reads this to
// decide whether a click toggles it on or off.
func (c *GioCanvas) ExplodeMode() bool {
	return c.explodeMode
}

// SetCopiedFormat arms (a non-nil f) or disarms (nil) Format Painter --
// WireToolbarCopyFormat's own real "toolbar-copyformat" click handler
// calls this; interact.go's own real pointer.Release case calls it
// again with nil once it's actually painted a copied format onto a
// real selection (or found none to paint onto).
func (c *GioCanvas) SetCopiedFormat(f *model.CharFormat) {
	c.copiedFormat = f
}

// CopiedFormat reports Format Painter's own current armed snapshot, if
// any -- nil means unarmed. WireToolbarCopyFormat's own click handler
// reads this to decide whether a click arms or cancels (the same
// toggle-to-cancel shape editor/copyformat.go's own wireCopyFormat
// already establishes); ToolbarNodeWithCopyFormatActive (render.go)
// reads it to paint the toolbar button's own real "active" state.
func (c *GioCanvas) CopiedFormat() *model.CharFormat {
	return c.copiedFormat
}

// SetGrammarCheck points RenderDocument's own grammar-squiggle pass at
// enabled/llmIssues for every frame until the next call -- mirrors
// SetSpellCheck/SetPeers/SetDesignMode's own shape. enabled gates only
// the offline model.GrammarCheckRanges rules (canvasGrammarCheck's own
// doc comment explains why llmIssues still renders regardless); pass
// nil llmIssues when no LLM check has ever run yet.
func (c *GioCanvas) SetGrammarCheck(enabled bool, llmIssues []model.GrammarIssue) {
	c.grammar.enabled = enabled
	c.grammar.llmIssues = llmIssues
}

// SetFindMatches points RenderDocument's own multi-match highlight
// pass (drawFindHighlights, render_document.go) at matches/current for
// every frame until the next call -- mirrors SetSpellCheck/SetPeers/
// SetGrammarCheck's own shape. Pass a nil/empty matches to turn the
// highlight layer off (FindPanel closed, or nothing found).
func (c *GioCanvas) SetFindMatches(matches []model.FindMatch, current int) {
	c.findMatches = matches
	c.findCurrent = current
}

// NewGioCanvas creates a canvas backed by shaper -- reuse a single
// long-lived *text.Shaper across frames (e.g. a material.Theme's own
// Shaper) rather than constructing a fresh one per frame, the same way
// every other real Gio text widget in this codebase already does.
func NewGioCanvas(shaper *text.Shaper) *GioCanvas {
	return &GioCanvas{shaper: shaper, fillColor: color.NRGBA{A: 0xff}, fontSize: model.FontSize, fontFamily: "sans-serif", images: map[string]paint.ImageOp{}, zoom: 1, zoomMode: model.ZoomFixed}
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

// SetStrokeStyle sets the color StrokeRect draws its own outline with
// -- Context2D.SetStrokeStyle's own real semantics, added (task #107,
// Phase 33) alongside StrokeRect for render_document.go's own
// drawBlockDecorations, the first caller in this package to need a
// stroke color distinct from the current fill color (a table cell's
// own border, drawn over that same cell's own fill).
func (c *GioCanvas) SetStrokeStyle(style string) {
	c.strokeColor = parseCSSColor(style)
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

// SetTextAlign sets FillText's own horizontal alignment relative to
// its own x argument: "" (the zero value) or "left" leaves x as the
// text's own start (FillText's pre-Phase-31 behavior, unchanged); "
// center" centers the shaped run on x; "right" ends the run at x.
// Matches Context2D.SetTextAlign's own three values
// editor/rendering.go's own drawPageElements actually calls ("start"/
// "end" are never used anywhere in this app, so aren't handled here
// either -- an unrecognized value behaves as "left", the same
// degrade-don't-crash posture parseCSSColor's own fallback already
// establishes).
func (c *GioCanvas) SetTextAlign(align string) {
	c.textAlign = align
}

// SetTextBaseline sets FillText's own vertical baseline: "" (the zero
// value) or "alphabetic" leaves y as the glyph baseline itself
// (FillText's pre-Phase-31 behavior, unchanged); "middle" centers the
// shaped run's own real font-metric vertical extent (Ascent/Descent,
// not a guessed offset) on y. Matches Context2D.SetTextBaseline's own
// two values drawPageElements actually calls.
func (c *GioCanvas) SetTextBaseline(baseline string) {
	c.textBaseline = baseline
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

// params builds the real gioui.org/text.Parameters MeasureTextWidth/
// FillText both shape with. MaxWidth is set to math.MaxInt (task #107,
// Phase 31) -- text.Parameters' own zero value leaves it at 0, which
// gioui.org/text's own real wrapping logic reads as "wrap after zero
// pixels of width," forcing every single glyph onto its own line (each
// landing at X=0, Y stepping down by roughly a line height) rather
// than laying a multi-character run out horizontally. This was
// invisible before Phase 31: RenderDocument's own character loop only
// ever calls FillText with one rune at a time (a single glyph
// "wrapping to its own line" is a no-op), and MeasureTextWidth only
// ever sums each glyph's own Advance regardless of its shaped
// position, so neither call site's own prior behavior depended on
// this field at all -- Phase 31's drawPageElements is the first real
// caller to shape a genuine multi-character string in one FillText
// call (a header/footer/page-number's own real text), which is what
// surfaced it. Found and fixed via a real headless-GPU pixel test
// (canvas_test.go's own TestFillTextAlignmentPositionsTheRealGlyphBounds)
// during this same phase, not a separate follow-up.
func (c *GioCanvas) params() text.Parameters {
	return text.Parameters{Font: c.giofont(), PxPerEm: fixed.I(int(c.fontSize + 0.5)), MaxWidth: math.MaxInt}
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

// strokeWidth is StrokeRect's own fixed outline thickness -- native has
// no real line-stroking primitive (this file's own package doc comment
// already notes GioCanvas implements only Fill*/Clear*/FillText, not
// html.Canvas2D's full ~29-method shape), so StrokeRect draws its
// outline as four thin FillRect edges instead, the same "a filled rect
// reads the same as a thin stroked line at this scale" reasoning
// caretWidth's own doc comment (render_document.go) already establishes
// for the caret.
const strokeWidth = 1.0

// StrokeRect paints a strokeWidth-thick outline around (x, y, w, h) in
// the current stroke color (SetStrokeStyle) -- Context2D.StrokeRect's
// own real semantics, added (task #107, Phase 33) for
// drawBlockDecorations' own table-cell borders. The four edges are
// drawn as ordinary filled rects (see strokeWidth's own doc comment),
// each full-length along the rect's own perimeter rather than mitered
// at the corners -- indistinguishable from a real mitered stroke at
// strokeWidth's own 1px thickness.
func (c *GioCanvas) StrokeRect(x, y, w, h float64) {
	if w <= 0 || h <= 0 {
		return
	}
	c.fillRectColor(x, y, w, strokeWidth, c.strokeColor)
	c.fillRectColor(x, y+h-strokeWidth, w, strokeWidth, c.strokeColor)
	c.fillRectColor(x, y, strokeWidth, h, c.strokeColor)
	c.fillRectColor(x+w-strokeWidth, y, strokeWidth, h, c.strokeColor)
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
	var width, maxAscent, maxDescent fixed.Int26_6
	for {
		g, ok := c.shaper.NextGlyph()
		if !ok {
			break
		}
		glyphs = append(glyphs, g)
		width += g.Advance
		if g.Ascent > maxAscent {
			maxAscent = g.Ascent
		}
		if g.Descent > maxDescent {
			maxDescent = g.Descent
		}
	}
	if len(glyphs) == 0 {
		return
	}
	// Glyphs shape starting at document-space (0, 0); offsetting by
	// (x, y) lands the shaped run's own baseline exactly where
	// FillText's contract promises, the same translate-then-paint
	// sequence gioui.org/widget.Label's own paintGlyph uses (see that
	// function's own doc comment). textAlign/textBaseline (task #107,
	// Phase 31) adjust that offset before the translate, rather than
	// moving the already-shaped glyphs themselves: "center"/"right"
	// shift x back by half/all of the run's own real shaped width (not
	// a guessed average-character-width estimate); "middle" shifts y by
	// half the run's own real (Ascent-Descent) span -- the same
	// derivation Context2D's own "middle" baseline uses (the em box
	// spans baseline-Ascent to baseline+Descent; solving for the
	// baseline that puts (x, y)'s own y at that box's midpoint gives
	// dy = y + (Ascent-Descent)/2).
	dx, dy := x, y
	switch c.textAlign {
	case "center":
		dx -= float64(width) / 64 / 2
	case "right":
		dx -= float64(width) / 64
	}
	if c.textBaseline == "middle" {
		dy += float64(maxAscent-maxDescent) / 64 / 2
	}
	off := f32.Pt(float32(dx), float32(dy))
	trans := op.Affine(f32.AffineId().Offset(off)).Push(c.gtx.Ops)
	path := c.shaper.Shape(glyphs)
	outline := clip.Outline{Path: path}.Op().Push(c.gtx.Ops)
	paint.ColorOp{Color: c.fillColor}.Add(c.gtx.Ops)
	paint.PaintOp{}.Add(c.gtx.Ops)
	outline.Pop()
	trans.Pop()
}

// decodeDataURLImage decodes src -- a "data:<mime-type>;base64,<data>"
// URL, the only form BlockMeta.ImageSrc's own doc comment says this
// app ever produces (self-contained in the saved document, no
// separate asset fetch) -- into a real image.Image. PNG and JPEG are
// the two real formats images.go's own extensionForMime doc comment
// names; GIF is included too since it costs nothing extra (a third
// blank import) and image.Decode already dispatches on whichever of
// the three the data's own magic bytes are, not on the declared MIME
// type in the URL itself. Returns ok=false for anything else
// (malformed data: URL, a MIME type none of the three blank-imported
// decoders recognize, truncated/corrupt bytes) -- the same
// degrade-don't-crash posture parseCSSColor's own fallback already
// establishes in this file, not a panic.
func decodeDataURLImage(src string) (image.Image, bool) {
	_, b64, ok := strings.Cut(src, ",")
	if !ok || !strings.Contains(src, ";base64") {
		return nil, false
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	return img, true
}

// imageOpFor returns the cached paint.ImageOp for src, decoding and
// caching it on first use -- ok=false if src doesn't decode (see
// decodeDataURLImage), cached as a zero paint.ImageOp so a
// permanently-broken src (a truncated data: URL that will never start
// decoding successfully) isn't re-decoded every single frame either;
// its own Size() being (0,0) is exactly what DrawImage's own early-out
// below already checks for.
func (c *GioCanvas) imageOpFor(src string) (paint.ImageOp, bool) {
	if iop, ok := c.images[src]; ok {
		return iop, iop.Size().X > 0 && iop.Size().Y > 0
	}
	img, ok := decodeDataURLImage(src)
	if !ok {
		c.images[src] = paint.ImageOp{}
		return paint.ImageOp{}, false
	}
	iop := paint.NewImageOp(img)
	c.images[src] = iop
	return iop, true
}

// DrawImage paints src (a data: URL image, see decodeDataURLImage)
// scaled to fill the real (x, y, w, h) rect -- native's stand-in for
// Context2D.DrawImageScaled, the simplest of rendering.go's own three
// real DrawImage* calls (no source-rect crop, no rotation). A thin
// wrapper over DrawImageTransformed (task #107, Phase 32) passing the
// decoded image's own real natural size as the source rect and 0 for
// rotation -- every caller that doesn't need crop/rotation (most of
// them) keeps this simpler four-argument call rather than always
// having to know and pass the natural size itself.
func (c *GioCanvas) DrawImage(src string, x, y, w, h float64) {
	imgOp, ok := c.imageOpFor(src)
	if !ok {
		return
	}
	size := imgOp.Size()
	c.drawImageOp(imgOp, 0, 0, float64(size.X), float64(size.Y), x, y, w, h, 0)
}

// DrawImageTransformed paints src (see decodeDataURLImage), sampling
// only the source sub-rect (sx, sy, sw, sh) -- in the decoded image's
// own real natural pixel space, the same space BlockMeta.ImageW/
// ImageH/ImageClip* already describe crop in (task #107, Phase 32) --
// scaled to fill the real (x, y, w, h) destination rect and rotated
// rotationDegrees (one of 0/90/180/270, BlockMeta.ImageRotation's own
// only real values) about that destination rect's own center. native's
// stand-in for rendering.go's own DrawImageClipped plus its own
// Translate/Rotate save/restore bracketing around it, collapsed into
// one call since GioCanvas has no persistent transform-stack state of
// its own to Save/Restore the way a real Context2D does.
func (c *GioCanvas) DrawImageTransformed(src string, sx, sy, sw, sh, x, y, w, h, rotationDegrees float64) {
	imgOp, ok := c.imageOpFor(src)
	if !ok {
		return
	}
	c.drawImageOp(imgOp, sx, sy, sw, sh, x, y, w, h, rotationDegrees)
}

// DrawImageCover paints src (see decodeDataURLImage) scaled via
// model.CoverFit to fully cover the (x, y, w, h) box, clipped to
// exactly that box -- native's stand-in for CSS's own
// "background-size: cover" (task #82's own page-background feature,
// task #107 Phase 36 on native), a shape neither DrawImage nor
// DrawImageTransformed can express: both always scale content to
// exactly the rect they clip to, but a cover fit deliberately scales
// PAST its own box in whichever dimension doesn't match the image's
// own aspect ratio (so the box is filled with no letterboxing), then
// crops that overflow away -- two different rects (the scaled
// content's own, larger rect, and the box it's clipped to), not the
// one rect drawImageOp's own shared clip-equals-scale-target shape
// assumes. A no-op for a non-positive box or a failed/degenerate
// CoverFit (a zero-size decoded image).
func (c *GioCanvas) DrawImageCover(src string, x, y, w, h float64) {
	imgOp, ok := c.imageOpFor(src)
	if !ok || c.gtx.Ops == nil || w <= 0 || h <= 0 {
		return
	}
	size := imgOp.Size()
	dw, dh, ox, oy := model.CoverFit(float64(size.X), float64(size.Y), w, h)
	if dw <= 0 || dh <= 0 {
		return
	}

	r := image.Rect(int(x), int(y), int(x+w), int(y+h))
	defer clip.Rect(r).Push(c.gtx.Ops).Pop()

	trans := f32.AffineId().
		Scale(f32.Point{}, f32.Pt(float32(dw)/float32(size.X), float32(dh)/float32(size.Y))).
		Offset(f32.Pt(float32(x+ox), float32(y+oy)))
	defer op.Affine(trans).Push(c.gtx.Ops).Pop()
	imgOp.Add(c.gtx.Ops)
	paint.PaintOp{}.Add(c.gtx.Ops)
}

// drawImageOp is DrawImage/DrawImageTransformed's own shared paint
// sequence. A no-op for any non-positive size -- the same "paint
// nothing rather than crash" contract every other Fill*/Clear* method
// in this file already has for a pathological input.
//
// clip.Rect is pushed first, in this call's own absolute (x, y, w, h)
// canvas-space coordinates -- the same space FillRect/FillText already
// paint in -- *before* any of the transform below, so it constrains
// painting to exactly that on-screen rect regardless of source size or
// rotation. dw/dh is the *pre-rotation* content size: equal to (w, h)
// normally, but swapped to (h, w) for a 90/270 rotation, matching
// rendering.go's own reasoning exactly ("Rotation draws the
// (already-cropped) source at its pre-rotation size, centered on the
// same point ImageDisplaySize's post-rotation w/h box occupies -- a
// 90/180/270 rotation of a rectangle about its own center never moves
// that center"). The transform is built up in the order it's meant to
// apply (Affine2D calls compose left-to-right -- confirmed by reading
// f32/affine.go's own scale/rotate implementations, and already relied
// on by FillText's own alignment offset above): translate the source
// rect's own top-left to the origin, scale it to (dw, dh), center it
// on the origin, rotate about the origin, then translate to the
// destination rect's own real center (cx, cy) -- the same point
// regardless of rotation, so this last step is unconditional.
func (c *GioCanvas) drawImageOp(imgOp paint.ImageOp, sx, sy, sw, sh, x, y, w, h, rotationDegrees float64) {
	if c.gtx.Ops == nil || w <= 0 || h <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	r := image.Rect(int(x), int(y), int(x+w), int(y+h))
	defer clip.Rect(r).Push(c.gtx.Ops).Pop()

	dw, dh := w, h
	if rotationDegrees == 90 || rotationDegrees == 270 {
		dw, dh = h, w
	}
	cx, cy := x+w/2, y+h/2

	trans := f32.AffineId().
		Offset(f32.Pt(float32(-sx), float32(-sy))).
		Scale(f32.Point{}, f32.Pt(float32(dw)/float32(sw), float32(dh)/float32(sh))).
		Offset(f32.Pt(float32(-dw/2), float32(-dh/2)))
	if rotationDegrees != 0 {
		trans = trans.Rotate(f32.Point{}, float32(rotationDegrees*math.Pi/180))
	}
	trans = trans.Offset(f32.Pt(float32(cx), float32(cy)))

	defer op.Affine(trans).Push(c.gtx.Ops).Pop()
	imgOp.Add(c.gtx.Ops)
	paint.PaintOp{}.Add(c.gtx.Ops)
}

var _ model.TextMeasurer = (*GioCanvas)(nil)
