// render_document.go draws a real *model.Document's real
// model.LayoutDocument output through a real GioCanvas (canvas.go) --
// native's own document-editing canvas, deliberately narrower than
// main.gox's real redrawImpl (which this doesn't call or reuse:
// redrawImpl lives in the wasm-gated editor package and is tightly
// coupled to *editor's full browser-only state -- zoom mode,
// spellcheck squiggles, comments, presence cursors, floating images).
// This mirrors only the layers every one of those extras is drawn on
// top of: the gray backdrop + white page rects, each BlockImage's own
// real decoded image, cropped/rotated the same way the real web build
// draws it (task #107, Phase 30 -- drawImageBlocks; floating images,
// crop, and rotation added Phase 32), and each real character's own
// real glyph at its real layout position --
// enough to prove a real document genuinely paints on native through
// the same model.LayoutDocument/model.FontFor math the real web build
// uses, not a native-only reimplementation of layout.
//
// As of Phase 26 (task #107, MOBILE.md's own Tier B item 7), this also
// draws a real bounded viewport, not the document's own full height:
// every absolute Y this file computes is offset by -scrollY (a real,
// user-driven vertical scroll position, kept on canvas.input.scrollY --
// see scroll.go's own package doc comment for the fuller design,
// mirroring main.gox's own ed.scrollY), and RenderDocumentWidget's own
// Dimensions is now the smaller of the document's own full content
// height and the space its own caller (cmd/native/main.go's own
// layout.Flex) actually made available -- not the full content height
// unconditionally the way it was every phase before this one.
package native

import (
	"image"
	"strconv"

	"gioui.org/f32"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"

	"github.com/elaous/opendocs/editor/model"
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
	// findMatchColor/findCurrentMatchColor (task #107, Phase 57) mirror
	// editor/findreplace.go's own drawFindHighlights hardcoded fill
	// styles exactly: translucent amber for every live match, a
	// stronger orange for the current one.
	findMatchColor        = "rgba(250, 204, 21, 0.45)"
	findCurrentMatchColor = "rgba(249, 115, 22, 0.65)"
	// pageElementColor/pageElementFontSize/pageElementInset (task #107,
	// Phase 31) mirror editor/rendering.go's own hardcoded
	// drawPageElements styling exactly (that file's own unexported
	// pageElementFontSize/pageElementInset constants) -- a small,
	// intentional, disclosed duplication of two float64 literals rather
	// than exporting them from the wasm-gated editor package just for
	// this, the same "copy the two constants" call every other
	// hardcoded style value in this file (backdropColor, caretWidth,
	// ...) already makes for its own real-web-build counterpart.
	pageElementColor    = "rgb(107, 114, 128)"
	pageElementFontSize = 10.0
	pageElementInset    = 50.0
	// decorationTextColor/blockQuoteColor/codeBlockColor/formulaColor/
	// columnGutterColor (task #107, Phase 33) mirror
	// editor/rendering.go's own drawBlockDecorations hardcoded fill
	// styles exactly, the same disclosed constant duplication every
	// other real-web-build color in this file already makes.
	decorationTextColor = "rgb(55, 65, 81)"
	blockQuoteColor     = "rgb(148, 163, 184)"
	codeBlockColor      = "rgba(243, 244, 246, 1)"
	formulaColor        = "rgba(238, 235, 255, 0.6)"
	columnGutterColor   = "rgb(229, 231, 235)"
	// spellSquiggleColor (task #107, Phase 42) mirrors redrawImpl's own
	// hardcoded spellcheck squiggle SetStrokeStyle exactly (task #79).
	spellSquiggleColor = "rgb(220, 38, 38)"
	// peerCaretWidth/peerLabelFont/peerLabelTextColor (task #107,
	// Phase 43) mirror redrawImpl's own drawPeerCursors hardcoded
	// styling exactly (task #92): SetLineWidth(2) for the caret itself
	// (drawn here as a filled rect, not a stroked line -- see
	// drawPeerCursors' own doc comment), "11px sans-serif" for the name
	// label, and white label text against the peer's own color as its
	// background fill.
	peerCaretWidth     = 2.0
	peerLabelFont      = "11px sans-serif"
	peerLabelTextColor = "#ffffff"
	// designHandleSize/designOverlayColor (task #107, Phase 44) mirror
	// editor/design.go's own drawDesignOverlay hardcoded styling
	// exactly (that file's own identically-named/valued
	// designHandleSize constant).
	designHandleSize   = 8.0
	designOverlayColor = "rgb(37, 99, 235)"
	// grammarSquiggleColor (task #107, Phase 46) mirrors redrawImpl's
	// own hardcoded grammar-issue squiggle SetStrokeStyle exactly (task
	// #115/#160) -- coincidentally the same blue as designOverlayColor
	// just above, but a distinct constant since the two style entirely
	// unrelated passes and editor/main.gox.go itself keeps them as two
	// separate hardcoded literals rather than sharing one.
	grammarSquiggleColor = "rgb(37, 99, 235)"
	// commentPreviewBg/commentPreviewBorder/commentPreviewText/
	// commentPreviewFont (task #107, Phase 50) mirror index.html's own
	// "#comment-preview" CSS rule -- the light-theme values only (its
	// own --panel-bg/--panel-border/--text custom properties), the
	// same "no theme-switching story on native yet" posture every
	// other literal color constant in this file already accepts.
	commentPreviewBg     = "rgb(255, 255, 255)"
	commentPreviewBorder = "rgb(209, 213, 219)"
	commentPreviewText   = "rgb(17, 24, 39)"
	commentPreviewFont   = "11px sans-serif"
	// commentPreviewMaxWidth (task #107, Phase 62) mirrors index.html's
	// own "#comment-preview" CSS rule's "max-width: 24em" -- 24 times
	// commentPreviewFont's own 11px size, the same "em is relative to
	// this element's own font-size" rule the browser itself applies
	// there, so a tooltip wraps at the same real pixel width on both
	// builds despite native having no CSS `em` unit of its own to read.
	commentPreviewMaxWidth = 24 * 11.0
)

// RenderDocument draws d onto canvas for one frame, against lay (this
// same frame's own already-computed model.LayoutDocument result --
// shared with RenderDocumentWidget's own scroll-offset math, which
// needs it before painting can even decide what scrollY to draw at, so
// it's passed in rather than computed internally the way it was every
// phase before Phase 26 added scrolling): a gray backdrop across the
// whole (w, h) content area, a white page rect per real page
// model.LayoutDocument's own Pages count reports (positioned via
// d.PageTop, the same absolute page-stacking math the real web build's
// own scroll model uses), and every real character at its real
// CharLayout position -- SoftLineBreak/ColumnBreak/'\n' characters
// carry no glyph of their own (mirroring redrawImpl's own skip for
// them) so only real visible runes paint. scrollY (task #107, Phase
// 26) is subtracted from every one of those absolute Y coordinates
// before painting, mirroring main.gox's own redrawImpl exactly (see
// its own "cl.Y - ed.scrollY" call sites) -- content above the current
// scroll position paints at a negative Y (clipped away by
// RenderDocumentWidget's own viewport clip.Rect, not by anything in
// this function), content within the viewport lands at its own real
// on-screen position.
//
// Per-character rendering fidelity (task #107, Phase 37): each
// character's own real CharFormat.Color/Highlight/Strikethrough and
// effective Style.Underline now paint, not just its font -- a gap that
// had been silently present since Phase 19 first wired the toolbar
// buttons that set these fields (bold/italic already rendered, via
// FontFor's own weight/style; these five never did, since nothing
// before this phase read them back out while drawing). Superscript/
// Subscript shift the glyph's own baseline Y the same way redrawImpl's
// own glyphY does (FontFor already shrinks the font size for both;
// this is only the vertical position half). Underline/Strikethrough
// are drawn as thin (1px) FillRects rather than a real stroked line --
// the same "filled rect reads as a line" reasoning StrokeRect/the
// caret/drawBlockDecorations' own column gutters already establish,
// since GioCanvas still has no real line-stroking primitive.
//
// A comment's own anchor wash (task #107, Phase 38) paints too: a
// light amber background behind text carrying a real
// CharFormat.CommentID, dimmer once that comment is resolved,
// deferring to a user's own Highlight when both are set on the same
// character -- mirroring redrawImpl's own CommentID branch (drawn
// immediately before the Highlight branch it precedes there too).
// This is real data-flow fidelity, not a new comments *feature* --
// native still has no UI of its own to add/resolve/browse comments
// (no CommentsPanel mounted, no comment-hover tooltip, no @mention),
// only to correctly show a document that already carries them
// (model.Document.AddComment, however it got there).
func RenderDocument(gtx layout.Context, canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64) {
	canvas.Begin(gtx)
	w, h := d.PageDimensions()

	// d.PageTop(lay.Pages-1)+h is the last page's own bottom edge in
	// the same absolute, page-stacked coordinate space CharLayout.Y
	// already uses -- reusing it here (rather than hardcoding the real
	// pageGap constant, unexported in editor/model) keeps this in sync
	// with whatever page-stacking math PageTop actually does.
	contentH := d.PageTop(lay.Pages-1) + h
	canvas.SetFillStyle(backdropColor)
	canvas.ClearRect(0, -scrollY, w, contentH)
	canvas.FillRect(0, -scrollY, w, contentH)

	footnotesByPage := footnotesByPage(d, lay)
	for p := 0; p < lay.Pages; p++ {
		canvas.SetFillStyle(pageColor)
		canvas.FillRect(0, d.PageTop(p)-scrollY, w, h)
		drawPageBackground(canvas, d, p, w, h, scrollY)
		drawPageElements(canvas, d, p, lay.Pages, w, h, scrollY)
		drawFootnotes(canvas, d, p, w, h, scrollY, footnotesByPage[p])
	}

	drawImageBlocks(canvas, d, lay, scrollY)
	drawBlockDecorations(canvas, d, lay, scrollY)

	lineMaxSizes := d.MaxFontSizeByLine()
	// commentResolved (task #107, Phase 38) mirrors redrawImpl's own
	// once-per-redraw lookup exactly: O(n) comments scanned once here,
	// rather than an O(n) scan of d.Comments for every one of this
	// loop's own characters, so a resolved comment's own highlight can
	// render dimmer than an open one's.
	commentResolved := make(map[string]bool, len(d.Comments))
	for _, c := range d.Comments {
		commentResolved[c.ID] = c.Resolved
	}
	// footnoteNumbers (task #107, footnotes phase) mirrors
	// commentResolved's own once-per-redraw shape: an O(document
	// length) pass built once here, not once per FootnoteMark character
	// drawn below -- see model.FootnoteNumbers' own doc comment.
	footnoteNumbers := model.FootnoteNumbers(d)
	// spellRanges (task #107, Phase 42) mirrors editor/spellcheck.go's
	// own spellRanges exactly, minus its own per-redraw cache: canvas.
	// spell.dict is nil unless a caller wired SetSpellCheck (see that
	// method's own doc comment), so most native tests -- everything but
	// spellcheck_test.go -- pay nothing beyond this one nil check.
	// Unlike the web build, this recomputes model.SpellCheckRanges fresh
	// every RenderDocument call rather than caching against the
	// document's own last-seen text -- the same disclosed "no
	// incremental tracking" trade-off lineOfChar's own doc comment
	// already accepts elsewhere in this file, fine at this file's own
	// test-document scale, a real cost were this ported to a document
	// large enough for it to matter.
	var spellRanges [][2]int
	if canvas.spell.dict != nil {
		spellRanges = model.SpellCheckRanges(d.String(), canvas.spell.dict, canvas.spell.custom)
	}
	spellIdx := 0
	// grammarIssues (task #107, Phase 46) mirrors editor/grammarcheck.go's
	// own grammarIssues combine logic: the offline
	// model.GrammarCheckRanges rules (only when canvas.grammar.enabled --
	// see that field's own doc comment) plus whatever real LLM result
	// canvas.grammar.llmIssues currently holds, appended after rather
	// than merged/re-sorted -- the identical shape ed.grammarIssues
	// already takes, not a native-only divergence. Same "no incremental
	// tracking" recompute-every-call trade-off spellRanges just above
	// already accepts.
	var grammarIssues []model.GrammarIssue
	if canvas.grammar.enabled {
		grammarIssues = model.GrammarCheckRanges(d.String())
	}
	grammarIssues = append(grammarIssues, canvas.grammar.llmIssues...)
	grammarIdx := 0
	n := d.Len()
	for i := 0; i < n; i++ {
		ch := d.RuneAt(i)
		if ch == '\n' || ch == model.SoftLineBreak || ch == model.ColumnBreak {
			continue
		}
		cl := lay.Chars[i]
		li := lineOfChar(d, i)
		charFmt := d.FmtAt(i)
		effStyle := d.EffectiveStyle(li, i)
		canvas.SetFont(model.FontFor(d.Blocks[li].Kind, effStyle, charFmt))
		// cl.Y is already absolute across the whole document's stacked-
		// pages coordinate space (model.Document.defaultFrame's own Y
		// starts from d.PageTop(page), not 0 per page), the same
		// absolute space main.gox's own redrawImpl draws characters in
		// (its own ed.ctx.FillText(..., cl.X, glyphY-ed.scrollY) call
		// never adds a page offset either) -- so no d.PageTop(cl.Page)
		// term belongs here, only -scrollY.
		y := cl.Y - scrollY

		// width (task #107, Phase 37): this character's own real drawn
		// span, spanning to the *next* character's own X -- the same
		// "next char's X, with an 8px sliver fallback across a line
		// wrap/column break" reasoning the selection-highlight loop
		// below already establishes -- used to size the Highlight
		// background rect and the Underline/Strikethrough lines below.
		next := lay.Chars[i+1]
		width := next.X - cl.X
		if next.Line != cl.Line || width <= 0 {
			width = 8
		}

		// Comment anchor wash (task #107, Phase 38): a light amber
		// background so commented text reads as "under discussion"
		// without fighting a user's own Highlight choice -- Highlight,
		// drawn right below, wins outright when both are set on the same
		// character (charFmt.Highlight == "" guards this branch), the
		// same precedence redrawImpl's own doc comment describes.
		// Resolved comments draw no wash at all (mirrors the real web
		// build's own redrawImpl, corrected the same way this port was
		// after shipping the same "still visible, just fainter" version
		// here first) -- resolving is the explicit "this is settled"
		// signal, and reopening it (model.Document.SetCommentResolved)
		// is the only way to bring the highlight back.
		if charFmt.CommentID != "" && charFmt.Highlight == "" && !commentResolved[charFmt.CommentID] {
			maxSize := 0.0
			if li < len(lineMaxSizes) {
				maxSize = lineMaxSizes[li]
			}
			rh := model.RowHeightForLine(d.StyleForBlock(li), maxSize)
			canvas.SetFillStyle("rgba(255, 193, 7, 0.35)")
			canvas.FillRect(cl.X, model.RowBoxTop(y, rh), width, rh)
		}

		if charFmt.Highlight != "" {
			maxSize := 0.0
			if li < len(lineMaxSizes) {
				maxSize = lineMaxSizes[li]
			}
			rh := model.RowHeightForLine(d.StyleForBlock(li), maxSize)
			canvas.SetFillStyle(charFmt.Highlight)
			canvas.FillRect(cl.X, model.RowBoxTop(y, rh), width, rh)
		}

		// A character's own explicit Color override always wins;
		// failing that, a named character style's own color (e.g.
		// "Link", task: link/anchor preview) already merged into
		// effStyle by EffectiveStyle; failing that, the plain document
		// default -- mirrors redrawImpl's own identical fallback chain.
		charColor := charFmt.Color
		if charColor == "" {
			charColor = effStyle.Color
		}
		if charColor == "" {
			charColor = textColor
		}
		canvas.SetFillStyle(charColor)

		// Superscript/Subscript (task #107, Phase 37) shift the glyph's
		// own drawn baseline Y without moving its stored layout Y --
		// FontFor already shrinks the font size for both (so measurement
		// in model.LayoutDocument and drawing here agree), this is only
		// the vertical position half, mirroring redrawImpl's own glyphY
		// exactly.
		glyphY := y
		if charFmt.Superscript {
			glyphY -= model.FontSize * 0.35
		} else if charFmt.Subscript {
			glyphY += model.FontSize * 0.15
		}
		// A FootnoteMark draws as its own current ordinal number, not the
		// (otherwise tofu-glyph) private-use rune itself -- mirrors
		// redrawImpl's own identical substitution exactly, see
		// editor/model/footnote.go's own package doc comment for why.
		glyphText := string(ch)
		if ch == model.FootnoteMark {
			if num, ok := footnoteNumbers[charFmt.FootnoteID]; ok {
				glyphText = strconv.Itoa(num)
			}
		}
		canvas.FillText(glyphText, cl.X, glyphY)

		// Underline/Strikethrough (task #107, Phase 37) draw as thin
		// (1px) filled rects -- GioCanvas still has no real line-
		// stroking primitive (see StrokeRect's own doc comment), the
		// same reasoning drawBlockDecorations' own column gutters
		// already establish for a plain horizontal rule. effStyle.Underline,
		// not the raw charFmt.Underline -- a run whose underline comes
		// from a named style (e.g. Link) resolves only through
		// EffectiveStyle, the same real bug (task #223) redrawImpl's own
		// doc comment already explains fixing.
		if effStyle.Underline {
			canvas.SetFillStyle(charColor)
			canvas.FillRect(cl.X, y+2, width, 1)
		}
		if charFmt.Strikethrough {
			canvas.SetFillStyle(charColor)
			canvas.FillRect(cl.X, y-model.FontSize*0.3, width, 1)
		}

		// Spellcheck squiggle (task #107, Phase 42) mirrors redrawImpl's
		// own zigzag loop shape exactly (spellIdx advanced past any
		// range that already ended, same [lo, hi) membership check), but
		// draws the wave as two adjacent 1px FillRects at alternating Y
		// (a stepped approximation) rather than a true diagonal
		// MoveTo/LineTo/Stroke path -- GioCanvas still has no path-
		// stroking primitive (see StrokeRect's own doc comment), the
		// same reason Underline/Strikethrough just above are flat rects
		// too. At this amplitude (1.5px) the visual difference between a
		// smooth wave and a two-step one is minor; still a disclosed
		// shape simplification, not a hidden one.
		for spellIdx < len(spellRanges) && spellRanges[spellIdx][1] <= i {
			spellIdx++
		}
		if spellIdx < len(spellRanges) && i >= spellRanges[spellIdx][0] && i < spellRanges[spellIdx][1] {
			squiggleY := y + 4
			amp := 1.5
			if i%2 == 0 {
				amp = -1.5
			}
			half := width / 2
			canvas.SetFillStyle(spellSquiggleColor)
			canvas.FillRect(cl.X, squiggleY, half, 1)
			canvas.FillRect(cl.X+half, squiggleY+amp, width-half, 1)
		}

		// Grammar squiggle (task #107, Phase 46) mirrors redrawImpl's own
		// second zigzag loop exactly -- same shape as the spellcheck
		// squiggle just above (same two-step approximation, same
		// reasoning), drawn a few pixels further below (squiggleY+3, not
		// +4) so a character flagged by both checkers at once still shows
		// two distinct waves rather than one drawn on top of the other.
		for grammarIdx < len(grammarIssues) && grammarIssues[grammarIdx].Range[1] <= i {
			grammarIdx++
		}
		if grammarIdx < len(grammarIssues) && i >= grammarIssues[grammarIdx].Range[0] && i < grammarIssues[grammarIdx].Range[1] {
			squiggleY := y + 7
			amp := 1.5
			if i%2 == 0 {
				amp = -1.5
			}
			half := width / 2
			canvas.SetFillStyle(grammarSquiggleColor)
			canvas.FillRect(cl.X, squiggleY, half, 1)
			canvas.FillRect(cl.X+half, squiggleY+amp, width-half, 1)
		}
	}

	// Find & Replace's own multi-match highlight layer (task #107,
	// Phase 57): drawn before the selection highlight below, mirroring
	// editor/main.gox.go's own real draw order (drawFindHighlights,
	// then the cursor/selection loop) exactly, so the current match's
	// own selection-driven blue highlight (SelectMatch sets Anchor/
	// Cursor to it -- see FindState.GotoCurrent's own doc comment)
	// paints on top of, not underneath, this layer's own orange.
	drawFindHighlights(canvas, d, lay, scrollY)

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
			canvas.FillRect(cl.X, model.RowBoxTop(cl.Y, rh)-scrollY, width, rh)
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
		canvas.FillRect(cl.X, top-scrollY, caretWidth, rh)
	}

	drawPeerCursors(canvas, d, lay, scrollY, canvas.peers)
	drawDesignOverlay(canvas, d, lay, scrollY)
	// Comment/link/spell-grammar hover tooltips (task #107, Phase 50
	// and Phase 58) are three independent overlays sharing one drawing
	// routine (drawHoverTooltip) -- mirrors editor/main.gox.go's own
	// OnMouseMove updating all three (Link, Comment, spell/grammar)
	// off the same pointer position every frame, each its own separate
	// #<x>-preview element there. All three can show at once if a
	// character somehow carries more than one (e.g. a misspelled word
	// that's also a link), the same independence that file's own
	// comment already documents.
	drawHoverTooltip(canvas, canvas.input.commentPreview, scrollY)
	drawHoverTooltip(canvas, canvas.input.linkPreview, scrollY)
	drawHoverTooltip(canvas, canvas.input.spellGrammarPreview, scrollY)
}

// drawFindHighlights paints task #107 Phase 57's own real multi-match
// highlight layer: mirrors editor/findreplace.go's own
// drawFindHighlights, walking m.Start..m.End per live match
// (canvas.findMatches, pushed in by SetFindMatches -- canvas.go's own
// "caller pushes state in from outside" shape SetSpellCheck/SetPeers/
// SetGrammarCheck already establish), not a whole-document sweep,
// since match count/length stays small in practice. Reuses the
// selection-highlight loop's own exact per-character rect shape just
// below (width from the *next* char's own X, falling back to an 8px
// sliver on a line/column wrap or a non-positive gap, height from
// CaretHeightAt) rather than the web build's own separate
// rowHeightOfLine/RuneAt('\n') bookkeeping -- CaretHeightAt already
// resolves a row's real height per character with no separate
// line-tracking counter needed, the same simplification that loop's
// own doc comment already establishes for this file. A no-op with
// nil/empty findMatches (the common case -- FindPanel closed, or
// SetFindMatches never called at all, matching every native test in
// this package except findpanel_test.go's own), mirroring
// canvasSpellCheck's own "unset means off" contract.
func drawFindHighlights(canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64) {
	for idx, m := range canvas.findMatches {
		color := findMatchColor
		if idx == canvas.findCurrent {
			color = findCurrentMatchColor
		}
		canvas.SetFillStyle(color)
		for i := m.Start; i < m.End; i++ {
			cl, next := lay.Chars[i], lay.Chars[i+1]
			width := next.X - cl.X
			if next.Line != cl.Line || width <= 0 {
				width = 8
			}
			rh := d.CaretHeightAt(i)
			canvas.FillRect(cl.X, model.RowBoxTop(cl.Y, rh)-scrollY, width, rh)
		}
	}
}

// drawPeerCursors paints task #92's own live collaborator presence
// (task #107, Phase 43): mirrors editor/main.gox.go's own
// drawPeerCursors exactly -- each peer resolved against d's *current*
// buffer this redraw (model.ResolvePeerCursor, not trusted at face
// value: a peer's own last-broadcast block may since have been edited,
// clamped automatically, or deleted entirely, ok false, in which case
// that peer is simply skipped rather than drawn at a stale position),
// a thin colored vertical caret plus a small name label above it. The
// caret is a filled rect, not a real stroked line, the same
// "GioCanvas has no path-stroking primitive" reasoning every other
// line-like decoration in this file already accepts -- unlike the
// squiggle above, this needed no shape approximation at all: a single
// straight vertical segment is already exactly representable as a
// filled rect, no diagonal geometry involved. No-op with a nil/empty
// peers (solo editing -- the only case any test in this package
// exercises before this phase, and the real default for every caller
// that hasn't wired live sync, since native has none of its own yet).
func drawPeerCursors(canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64, peers []model.PresencePeer) {
	for _, p := range peers {
		pos, ok := model.ResolvePeerCursor(d, p)
		if !ok || pos >= len(lay.Chars) {
			continue
		}
		cl := lay.Chars[pos]
		rh := d.RowHeightAt(pos)
		top := model.RowBoxTop(cl.Y, rh) - scrollY

		canvas.SetFillStyle(p.Color)
		canvas.FillRect(cl.X, top, peerCaretWidth, rh)

		name := p.Name
		if name == "" {
			name = "Anonymous"
		}
		canvas.SetFont(peerLabelFont)
		labelW := canvas.MeasureTextWidth(name)
		labelY := top - 2
		canvas.SetFillStyle(p.Color)
		canvas.FillRect(cl.X, labelY-11, labelW+6, 13)
		canvas.SetFillStyle(peerLabelTextColor)
		canvas.FillText(name, cl.X+3, labelY-1)
	}
}

// frameInstances returns one model.FrameInstance per (page, column)
// pair present anywhere in d (task #107, Phase 44) -- mirrors
// editor/design.go's own (*editor).visibleFrameInstances, minus its
// own scroll-viewport page-range pruning: that pruning is a pure
// performance optimization there (skip building frame instances for
// pages nowhere near the current scroll position), but RenderDocument's
// own per-page loop above already draws every page unconditionally
// every frame regardless of scroll position, relying entirely on
// RenderDocumentWidget's own viewport clip.Rect for visibility culling
// -- narrowing this to a scroll-dependent page range would be extra
// bookkeeping with no correctness benefit here, and would need a new
// viewportH parameter threading through RenderDocument's own 20+
// existing call sites for no real gain.
func frameInstances(d *model.Document, lay *model.Layout) []model.FrameInstance {
	lineCols := model.ColumnCountsByLine(d.Blocks)
	lineGaps := model.ColumnGapsByLine(d.Blocks)
	lineWidths := model.ColumnWidthsByLine(d.Blocks)
	lines := d.LogicalLines()

	seen := map[model.FrameKey]bool{}
	var out []model.FrameInstance
	for li, l := range lines {
		cl := lay.Chars[l.Start]
		key := model.FrameKey{Page: cl.Page, Column: cl.Column}
		if seen[key] {
			continue
		}
		seen[key] = true
		cols := 1
		if li < len(lineCols) {
			cols = lineCols[li]
		}
		gap := model.DefaultColumnGap
		if li < len(lineGaps) {
			gap = lineGaps[li]
		}
		var widths []float64
		if li < len(lineWidths) {
			widths = lineWidths[li]
		}
		out = append(out, model.FrameInstance{
			Page: cl.Page, Column: cl.Column, Cols: cols,
			Frames: d.EffectiveFrames(cl.Page, cl.Column, cols, gap, widths),
		})
	}
	return out
}

// drawDesignOverlay paints a border and four corner-handle squares for
// every frame instance in d, when canvas.designMode is on (task #107,
// Phase 44) -- mirrors editor/design.go's own drawDesignOverlay
// exactly: designHandleSize is that file's own identically-valued
// constant, and the border itself is StrokeRect's existing 1px outline
// (GioCanvas has no per-call configurable line width the way
// Context2D.SetLineWidth does -- StrokeRect's own doc comment -- but
// both this and the web build's own SetLineWidth(1) draw 1px regardless,
// so nothing is actually lost). No-op with designMode off, the default
// for every native test/caller that hasn't wired a Design-mode toggle
// of its own yet (SetDesignMode's own doc comment) -- native has no
// designHitTest/drag-to-resize/Explode-tool counterpart at all, only
// this read-only rendering half; see this phase's own ROADMAP.md entry
// for why that split is deliberate, not an oversight.
func drawDesignOverlay(canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64) {
	if !canvas.designMode {
		return
	}
	for _, fi := range frameInstances(d, lay) {
		for _, f := range fi.Frames {
			y := f.Y - scrollY
			canvas.SetStrokeStyle(designOverlayColor)
			canvas.StrokeRect(f.X, y, f.W, f.H)

			canvas.SetFillStyle(designOverlayColor)
			half := designHandleSize / 2
			for _, corner := range [][2]float64{
				{f.X, y}, {f.X + f.W, y}, {f.X, y + f.H}, {f.X + f.W, y + f.H},
			} {
				canvas.FillRect(corner[0]-half, corner[1]-half, designHandleSize, designHandleSize)
			}
		}
	}
}

// drawHoverTooltip paints one real hover tooltip from p -- the shared
// drawing routine for all three real hover overlays this package has
// (task #107, Phase 50's own Comments tooltip, and Phase 58's own Link
// and spell/grammar tooltips): hover.go's own updateCommentHover/
// updateLinkHover/updateSpellGrammarHover each keep their own
// commentPreviewState current every real pointer.Move event, RenderDocument
// calls this once per overlay every frame. Positioned the same "at the
// pointer's own X, 16px below its own Y" offset showCommentPreview/
// showLinkPreview/showSpellGrammarPreview's own identical CSS-left/top
// pair uses on the real web build (index.html's own single shared CSS
// rule for all three there too), scrollY subtracted back out here
// since p's own X/Y are stored in the document's real absolute
// coordinate space (commentPreviewState's own doc comment explains
// why) -- the same convention drawPeerCursors' own Y math already
// establishes. Truncated to commentPreviewMaxWidth via
// truncateWithEllipsis (task #107, Phase 62) rather than wrapped onto
// multiple lines -- index.html's own CSS rule pairs `max-width: 24em`
// with `white-space: nowrap; overflow: hidden; text-overflow:
// ellipsis`, real single-line truncation, not multi-line wrapping, so
// this matches that behavior exactly rather than building a
// line-wrapping-within-a-box primitive this package has never needed
// for anything else (model.LayoutDocument's own wrapping is a
// whole-document layout pass, not a single-string-in-a-box one).
func drawHoverTooltip(canvas *GioCanvas, p commentPreviewState, scrollY float64) {
	if !p.Visible {
		return
	}
	x, y := p.X, p.Y-scrollY+16

	canvas.SetFont(commentPreviewFont)
	text := truncateWithEllipsis(canvas, p.Text, commentPreviewMaxWidth)
	textW := canvas.MeasureTextWidth(text)
	const padX, padY, h = 6.0, 4.0, 18.0
	boxW := textW + padX*2

	canvas.SetFillStyle(commentPreviewBg)
	canvas.FillRect(x, y, boxW, h)
	canvas.SetStrokeStyle(commentPreviewBorder)
	canvas.StrokeRect(x, y, boxW, h)

	canvas.SetFillStyle(commentPreviewText)
	canvas.FillText(text, x+padX, y+h-padY)
}

// truncateWithEllipsis returns text unchanged if it already fits
// within maxWidth (canvas's own current font, per MeasureTextWidth),
// otherwise the longest leading prefix of text that fits alongside a
// trailing "..." -- real CSS `text-overflow: ellipsis`'s own behavior,
// just computed by hand rather than left to the browser's own layout
// engine (native has no such engine to defer to). Walks rune-by-rune
// from the end rather than byte-by-byte so a truncation point never
// lands mid-rune and corrupts a multi-byte character (task #134's own
// real non-ASCII text support -- CJK/Cyrillic/Arabic tooltip text is a
// real possibility here, not a hypothetical). Falls back to a bare
// "..." if even that alone doesn't fit (an unreasonably narrow
// maxWidth -- not a real call site today, but a safe answer regardless
// rather than an empty string).
func truncateWithEllipsis(canvas *GioCanvas, text string, maxWidth float64) string {
	if canvas.MeasureTextWidth(text) <= maxWidth {
		return text
	}
	const ellipsis = "..."
	runes := []rune(text)
	for i := len(runes) - 1; i > 0; i-- {
		candidate := string(runes[:i]) + ellipsis
		if canvas.MeasureTextWidth(candidate) <= maxWidth {
			return candidate
		}
	}
	return ellipsis
}

// drawPageBackground paints page p's own background image (task #82;
// task #107, Phase 36), mirroring editor/rendering.go's own
// drawPageBackground: a no-op with no image configured
// (model.BackgroundImageForPage's own "" result, the identical
// "pay for only what you use" guard drawPageElements' own doc comment
// describes) or a source that fails to decode (GioCanvas.DrawImageCover's
// own no-op guard). Called from RenderDocument's own per-page loop
// right after that page's own white fill and before drawPageElements
// -- the same z-order editor/rendering.go's own drawPages establishes
// (background under text/furniture, over the plain white base) --
// using the identical model.BackgroundImageForPage/ParseBackgroundMode
// deterministic-per-page-index math the real web build uses, so a
// document carrying real BackgroundMode/BackgroundImages (however it
// got there -- native has no UI of its own yet to set them, task #82's
// own panel isn't wired here) reads the same on native as it would on
// the real web build. (x, y) is always (0, d.PageTop(p)-scrollY), the
// same pure-function-of-its-own-arguments shape drawPageElements/
// drawImageBlocks already establish.
func drawPageBackground(canvas *GioCanvas, d *model.Document, p int, w, h, scrollY float64) {
	src := model.BackgroundImageForPage(model.ParseBackgroundMode(d.BackgroundMode), d.BackgroundImages, p)
	if src == "" {
		return
	}
	canvas.DrawImageCover(src, 0, d.PageTop(p)-scrollY, w, h)
}

// drawPageElements paints page p's own header/footer text and page
// number (task #107, Phase 31), mirroring editor/rendering.go's own
// drawPageElements: a no-op with none of the three configured (the
// same "pay for only what you use" guard that function's own doc
// comment describes), otherwise the identical portable
// model.ResolveHeaderFooterText/model.ParsePageNumberPosition/
// model.FormatPageNumber math the real web build uses, so a document
// carrying real HeaderText/FooterText/PageNumberPosition/
// PageNumberFormat (however it got there -- native has no UI of its
// own to set them yet, task #85/#84's own panels aren't wired here)
// reads exactly the same on native as it would on the real web build.
// (x, y) is always (0, d.PageTop(p)-scrollY) at every real call site
// (RenderDocument's own per-page loop) -- passed through rather than
// recomputed here so this function stays a pure function of its own
// arguments, the same shape drawImageBlocks/scroll.go's own
// clampScroll/scrollToCursor already establish for testability.
//
// canvas.SetTextAlign("left")/SetTextBaseline("alphabetic") at the end
// resets GioCanvas's own new Phase 31 state back to its default --
// this file has no Save/Restore equivalent of editor/rendering.go's
// own ed.ctx.Save()/Restore() bracketing, so leaving either set would
// otherwise leak into the character-glyph FillText loop that runs
// right after this in RenderDocument.
func drawPageElements(canvas *GioCanvas, d *model.Document, p, total int, w, h, scrollY float64) {
	header := model.ResolveHeaderFooterText(d.HeaderText, p, total)
	footer := model.ResolveHeaderFooterText(d.FooterText, p, total)
	pos := model.ParsePageNumberPosition(d.PageNumberPosition)
	if header == "" && footer == "" && pos == model.PageNumberOff {
		return
	}

	x, y := 0.0, d.PageTop(p)-scrollY
	canvas.SetFont(strconv.Itoa(int(pageElementFontSize)) + "px sans-serif")
	canvas.SetFillStyle(pageElementColor)
	canvas.SetTextBaseline("middle")

	if header != "" {
		canvas.SetTextAlign("center")
		canvas.FillText(header, x+w/2, y+pageElementInset)
	}
	if footer != "" {
		canvas.SetTextAlign("center")
		canvas.FillText(footer, x+w/2, y+h-pageElementInset)
	}

	if pos != model.PageNumberOff {
		text := model.FormatPageNumber(model.ParsePageNumberFormat(d.PageNumberFormat), p, total)
		ml, mr := d.EffectiveMarginLeft(), d.EffectiveMarginRight()
		var tx, ty float64
		switch pos {
		case model.PageNumberTopLeft:
			canvas.SetTextAlign("left")
			tx, ty = x+ml, y+pageElementInset
		case model.PageNumberTopCenter:
			canvas.SetTextAlign("center")
			tx, ty = x+w/2, y+pageElementInset
		case model.PageNumberTopRight:
			canvas.SetTextAlign("right")
			tx, ty = x+w-mr, y+pageElementInset
		case model.PageNumberBottomLeft:
			canvas.SetTextAlign("left")
			tx, ty = x+ml, y+h-pageElementInset
		case model.PageNumberBottomRight:
			canvas.SetTextAlign("right")
			tx, ty = x+w-mr, y+h-pageElementInset
		default: // model.PageNumberBottomCenter
			canvas.SetTextAlign("center")
			tx, ty = x+w/2, y+h-pageElementInset
		}
		canvas.FillText(text, tx, ty)
	}

	canvas.SetTextAlign("left")
	canvas.SetTextBaseline("alphabetic")
}

// numberedFootnote pairs a footnote's own current ordinal
// (model.FootnoteNumbers -- never stale, recomputed fresh every
// redraw, see editor/model/footnote.go's own package doc comment) with
// its Text, footnotesByPage/drawFootnotes' own draw-ready shape --
// mirrors editor/rendering.go's own identical type of the same name.
type numberedFootnote struct {
	Number int
	Text   string
}

// footnotesByPage groups every footnote in the document by the page
// its own FootnoteMark character landed on (lay.Chars[i].Page -- the
// exact same page model.LayoutDocument's own footnoteReserved
// accumulated room for), in document order -- mirrors
// editor/rendering.go's own identically-named function exactly, called
// once per RenderDocument call (an O(document length) pass, not once
// per page).
func footnotesByPage(d *model.Document, lay *model.Layout) map[int][]numberedFootnote {
	out := make(map[int][]numberedFootnote)
	numbers := model.FootnoteNumbers(d)
	n := d.Len()
	for i := 0; i < n; i++ {
		if d.RuneAt(i) != model.FootnoteMark {
			continue
		}
		id := d.FmtAt(i).FootnoteID
		num, ok := numbers[id]
		if !ok {
			continue
		}
		text, ok := d.FootnoteText(id)
		if !ok {
			continue
		}
		page := lay.Chars[i].Page
		out[page] = append(out[page], numberedFootnote{Number: num, Text: text})
	}
	return out
}

// footnoteAreaInset/footnoteRuleGap mirror editor/rendering.go's own
// identically-named constants exactly (footnoteAreaInset shares
// pageElementInset's own value -- footer text and the footnote area
// both sit inside the same bottom-margin band).
const (
	footnoteAreaInset = pageElementInset
	footnoteRuleGap   = 6.0
)

// drawFootnotes paints page p's own footnote area at its bottom (task
// #107, footnotes phase) -- mirrors editor/rendering.go's own
// drawFootnotes exactly: a thin divider rule, then each footnote's own
// "N. wrapped note text" block stacked top-to-bottom in document
// order, inside the exact room model.LayoutDocument's own
// footnoteReserved already reserved (textlayout.go). A no-op for a
// page with none. Uses the identical model.FootnoteBodyFont/
// model.WrapPlainText pair the reservation measurement used, against
// the identical GioCanvas satisfying model.TextMeasurer every other
// real measurement in this file already goes through, so the wrapped
// line count drawn here always matches the height that was actually
// reserved.
func drawFootnotes(canvas *GioCanvas, d *model.Document, p int, w, h, scrollY float64, footnotes []numberedFootnote) {
	if len(footnotes) == 0 {
		return
	}
	y := d.PageTop(p) - scrollY
	ml, mr, mb := d.EffectiveMarginLeft(), d.EffectiveMarginRight(), d.EffectiveMarginBottom()
	contentWidth := w - ml - mr

	canvas.SetFont(model.FootnoteBodyFont())
	canvas.SetTextAlign("left")
	canvas.SetTextBaseline("alphabetic")

	lineSets := make([][]string, len(footnotes))
	totalLines := 0
	for i, f := range footnotes {
		lines := model.WrapPlainText(canvas, strconv.Itoa(f.Number)+". "+f.Text, contentWidth)
		lineSets[i] = lines
		totalLines += len(lines)
	}

	areaBottom := y + h - mb + footnoteAreaInset
	areaTop := areaBottom - float64(totalLines)*model.FootnoteLineHeight
	canvas.SetFillStyle(pageElementColor)
	canvas.FillRect(ml, areaTop-footnoteRuleGap, contentWidth, 1)

	lineY := areaTop
	for _, lines := range lineSets {
		for _, line := range lines {
			canvas.FillText(line, ml, lineY+model.FootnoteBodyFontSize)
			lineY += model.FootnoteLineHeight
		}
	}

	canvas.SetTextAlign("left")
	canvas.SetTextBaseline("alphabetic")
}

// drawImageBlocks paints every BlockImage line's own image (task #107,
// Phase 30; floating images, crop, and rotation added Phase 32),
// called from RenderDocument right after the page rects and before any
// text -- images sitting under text the same z-order
// editor/rendering.go's own drawBlockDecorations doc comment
// establishes (nothing else in this file layers a background
// decoration under text yet, so this is the only consumer of that
// ordering here so far). An image line's own row position comes from
// lay.Chars[l.Start] even though the line itself carries zero real
// characters (model.Document.InsertImage's own doc comment: "the
// image always gets a line of its own", empty) -- the same lookup
// editor/rendering.go's own drawBlockDecorations already relies on,
// since LayoutDocument still records a real CharLayout entry at that
// buffer position for exactly this row-geometry purpose.
//
// Floating images (ImageFloat != FloatNone) need no separate lookup of
// their own: layout.go's own registerFloat already encodes a float's
// real exclusion-rect position into that same lay.Chars[l.Start] entry
// (floatCharPos[li] = {ex.X, ex.Y + FontSize} -- see textlayout.go's
// own doc comment), so cl.X is already the float's own real left edge
// and cl.Y-FontSize is its own real top edge, the identical
// `top = y - model.FontSize` shortcut editor/rendering.go's own
// drawBlockDecorations already takes rather than recomputing
// model.FloatExclusion from scratch. Crop (BlockMeta.ImageClip*) and
// rotation (ImageRotation) reuse the exact source-rect/center-rotate
// math ImageDisplaySize's own doc comment already describes, passed
// through to GioCanvas.DrawImageTransformed unchanged -- native has
// still no UI of its own to *set* either (no crop/rotate/float
// pickers wired here), only to correctly *show* a document that
// already carries them (however it got there).
//
// A caption (task #107, Phase 35) paints in the strip
// model.ImageCaptionExtraHeight already reserved below the image --
// only for a non-floating image, matching ImageRowHeight's own guard
// for reserving that space at all (a floating image's caption isn't
// rendered, the same skip editor/rendering.go's own drawBlockDecorations
// already takes, see BlockMeta.ImageCaption's own doc comment). Small
// muted italic text, the same "page furniture, not document content"
// styling drawPageElements' own header/footer text uses -- mirroring
// editor/rendering.go's own caption block field for field. GioCanvas
// has no transform-stack equivalent of that function's own
// Save/Restore bracketing (the same gap drawFormFieldWidget's own doc
// comment already notes), so SetTextBaseline is reset back to its own
// default right after this call -- font needs no equivalent reset
// since every other real FillText call site in this file (the main
// character loop, drawBlockDecorations, drawPageElements) already
// sets its own font before drawing rather than relying on whatever
// was last left behind.
func drawImageBlocks(canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64) {
	lines := d.LogicalLines()
	lineCols := model.ColumnCountsByLine(d.Blocks)
	lineGaps := model.ColumnGapsByLine(d.Blocks)
	lineWidths := model.ColumnWidthsByLine(d.Blocks)
	for li, l := range lines {
		meta := d.Blocks[li]
		if meta.Kind != model.BlockImage {
			continue
		}
		cl := lay.Chars[l.Start]
		availWidth := d.ColumnWidthAt(lineCols[li], cl.Column, lineGaps[li], lineWidths[li])
		w, h := model.ImageDisplaySize(meta, availWidth)
		if w <= 0 || h <= 0 {
			continue
		}
		top := model.RowBoxTop(cl.Y, model.ImageRowHeight(meta, availWidth))
		if meta.ImageFloat != model.FloatNone {
			top = cl.Y - model.FontSize
		}
		sx := meta.ImageW * meta.ImageClipLeft
		sy := meta.ImageH * meta.ImageClipTop
		sw := meta.ImageW * (1 - meta.ImageClipLeft - meta.ImageClipRight)
		sh := meta.ImageH * (1 - meta.ImageClipTop - meta.ImageClipBottom)
		canvas.DrawImageTransformed(meta.ImageSrc, sx, sy, sw, sh, cl.X, top-scrollY, w, h, float64(meta.ImageRotation))

		if meta.ImageCaption != "" && meta.ImageFloat == model.FloatNone {
			canvas.SetFont("italic " + strconv.Itoa(int(pageElementFontSize)) + "px sans-serif")
			canvas.SetFillStyle(pageElementColor)
			canvas.SetTextBaseline("top")
			canvas.FillText(meta.ImageCaption, cl.X, top+h+2-scrollY)
			canvas.SetTextBaseline("")
		}
	}
}

// drawBlockDecorations paints every non-image block's own kind-
// specific decoration (task #107, Phase 33; form fields added
// Phase 34), mirroring editor/rendering.go's own function of the same
// name: a bullet symbol/numbered-item index drawn to the left of the
// row, a blockquote's own left accent bar, a code/formula block's own
// tinted background rect, a table cell's own fill/border, a form
// field's own widget (drawFormFieldWidget), and (for a multi-column
// line) thin gutter dividers between columns. Called from
// RenderDocument right after drawImageBlocks and before the main
// character-glyph loop -- the same "decoration under text" ordering
// drawImageBlocks' own doc comment already establishes, since none of
// these decorations paint over real document text (a bullet symbol/
// item number sits in the row's own left gutter, never under a real
// character; every other case here is a background fill/widget drawn
// before the text loop overpaints its own real glyphs on top -- a
// form field's own line carries no real document characters at all,
// the same "gets a line of its own, empty" contract BlockImage's own
// doc comment already describes for images).
//
// BlockImage alone is deliberately excluded: it's drawImageBlocks' own
// job already. A table cell's own caption-equivalent (none exists) and
// a bullet's own document-level custom symbol (BulletSymbolForLevel's
// own cfg parameter) fall back to model.DefaultConfig() here since
// native has no UI of its own yet to customize it -- the same "no UI
// to set X yet, only to correctly show a document that already
// carries it" posture drawImageBlocks' own doc comment already takes
// for crop/rotation.
func drawBlockDecorations(canvas *GioCanvas, d *model.Document, lay *model.Layout, scrollY float64) {
	lines := d.LogicalLines()
	lineCols := model.ColumnCountsByLine(d.Blocks)
	lineGaps := model.ColumnGapsByLine(d.Blocks)
	lineWidths := model.ColumnWidthsByLine(d.Blocks)
	lineMaxSizes := d.MaxFontSizeByLine()
	cfg := model.DefaultConfig()

	for li, l := range lines {
		kind := d.Blocks[li].Kind
		if kind == model.BlockImage {
			continue
		}
		style := d.StyleForBlock(li)
		cl := lay.Chars[l.Start]
		y := cl.Y - scrollY
		maxSize := 0.0
		if li < len(lineMaxSizes) {
			maxSize = lineMaxSizes[li]
		}
		rh := model.RowHeightForLine(style, maxSize)
		gap := lineGaps[li]
		widths := lineWidths[li]
		if kind == model.BlockTableCell {
			if start, rows, tblCols, ok := d.TableBoundsAt(li); ok && d.TableGeometryOK(start, rows, tblCols) {
				frameX := d.ColumnLeftAt(lineCols[li], cl.Column, gap, widths)
				frameW := d.ColumnWidthAt(lineCols[li], cl.Column, gap, widths)
				rh = d.TableRowHeightsAt(canvas, start, rows, tblCols, frameX, frameW, lineMaxSizes)[d.Blocks[li].TableRow]
			}
		}
		if kind == model.BlockFormField {
			rh = model.FormFieldRowHeight(d.Blocks[li])
		}

		n := lineCols[li]
		colX := d.ColumnLeftAt(n, cl.Column, gap, widths)
		boxTop := model.RowBoxTop(y, rh)

		if n > 1 {
			canvas.SetFillStyle(columnGutterColor)
			for c := 0; c < n-1; c++ {
				gutterX := d.ColumnLeftAt(n, c, gap, widths) + d.ColumnWidthAt(n, c, gap, widths) + gap/2
				canvas.FillRect(gutterX, boxTop, strokeWidth, rh)
			}
		}

		switch kind {
		case model.BlockBulletItem:
			canvas.SetFillStyle(decorationTextColor)
			canvas.SetFont(model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{}))
			level := d.Blocks[li].Level
			bulletX := colX + float64(level)*model.BulletLevelIndentPx
			canvas.FillText(model.BulletSymbolForLevel(d, cfg, level), bulletX, y)
		case model.BlockNumberedItem:
			canvas.SetFillStyle(decorationTextColor)
			canvas.SetFont(model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{}))
			canvas.FillText(strconv.Itoa(model.NumberedItemIndex(d.Blocks, li))+".", colX, y)
		case model.BlockQuote:
			canvas.SetFillStyle(blockQuoteColor)
			canvas.FillRect(colX+4, boxTop, 3, rh)
		case model.BlockCode:
			canvas.SetFillStyle(codeBlockColor)
			canvas.FillRect(colX, boxTop, d.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		case model.BlockFormula:
			canvas.SetFillStyle(formulaColor)
			canvas.FillRect(colX, boxTop, d.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		case model.BlockTableCell:
			meta := d.Blocks[li]
			_, cellW := model.TableCellRect(meta, 0, d.ColumnWidthAt(n, cl.Column, gap, widths))
			fill, border := model.TableCellColors(meta.TableScheme, meta.TableRow)
			// A cell's own manual TableCellBackground/TableCellBorderColor
			// override (per-cell background/border styling) layers above
			// the scheme's own colors just resolved -- see
			// TableCellOverride's own doc comment for the inherit/none/
			// preset three-way. Mirrors editor/rendering.go's own
			// BlockTableCell case exactly.
			fill, border = model.TableCellOverride(meta, fill, border)
			if fill != "" {
				canvas.SetFillStyle(fill)
				canvas.FillRect(cl.X, boxTop, cellW, rh)
			}
			if border != "" {
				canvas.SetStrokeStyle(border)
				canvas.StrokeRect(cl.X, boxTop, cellW, rh)
			}
		case model.BlockFormField:
			drawFormFieldWidget(canvas, d.Blocks[li], colX, boxTop, d.ColumnWidthAt(n, cl.Column, gap, widths), rh)
		}
	}
}

// formFieldLabelFont/formFieldValueFont (task #107, Phase 34) mirror
// editor/rendering.go's own hardcoded pair exactly -- that file is
// wasm-gated (//go:build js && wasm), so these can't be imported
// directly, the same small disclosed duplication every other
// real-web-build style value in this file already makes.
var (
	formFieldLabelFont = model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{Bold: true, FontSize: 13})
	formFieldValueFont = model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{FontSize: 15})
)

// drawFormFieldWidget paints one BlockFormField line's own widget
// within its row box (x, boxTop, w, rh) -- native's version of
// editor/rendering.go's own drawFormField, task #107 Phase 34, closing
// the one decoration `drawBlockDecorations` (Phase 33) deliberately
// left out. A checkbox draws as a single inline row (box + check +
// label); every other kind draws a label line above either a bordered
// input box (text/number/select, with a "Choose one"/placeholder
// fallback when FormFieldValue is empty, and a "▾" affordance for
// select) or -- for FormFieldNumberRange -- a slider.
//
// The slider is native's one real, disclosed simplification: Gio's
// own GioCanvas has no path-stroking or arc-drawing primitive (see
// StrokeRect's own doc comment -- this file's only "stroke" is four
// filled rects), so the track/filled-portion pair that would be a
// stroked line on the real web build is a thin FillRect instead (the
// same reasoning already applies to StrokeRect/the caret), and the
// thumb that would be a filled circle (ed.ctx.Arc) is a small filled
// square centered on the same point instead -- visually close enough
// at this widget's own small scale, and disclosed here rather than
// silently approximated.
//
// Unlike editor/rendering.go's own ed.ctx.Save()/Restore() bracketing,
// GioCanvas has no transform/state stack of its own (the same gap
// drawPageElements' own doc comment already notes), so every text
// alignment/baseline this function sets is reset via a deferred call
// before returning -- on every path, not just the ones that happen to
// set it, so a future case added here can't forget the reset the way
// a one-off inline reset at the end of a specific branch could.
func drawFormFieldWidget(canvas *GioCanvas, meta model.BlockMeta, x, boxTop, w, rh float64) {
	defer func() {
		canvas.SetTextAlign("")
		canvas.SetTextBaseline("")
	}()

	if meta.FormFieldType == model.FormFieldCheckbox {
		size := model.FormFieldCheckboxSize
		cy := boxTop + (rh-size)/2
		canvas.SetStrokeStyle("rgb(107, 114, 128)")
		canvas.StrokeRect(x, cy, size, size)
		if model.FormFieldChecked(meta) {
			canvas.SetFillStyle("rgb(37, 99, 235)")
			canvas.FillRect(x+3, cy+3, size-6, size-6)
		}
		canvas.SetFillStyle("rgb(31, 41, 55)")
		canvas.SetFont(formFieldValueFont)
		canvas.FillText(meta.FormFieldLabel, x+size+8, boxTop+rh-model.FontSize/2)
		return
	}

	canvas.SetTextBaseline("top")
	canvas.SetFillStyle("rgb(55, 65, 81)")
	canvas.SetFont(formFieldLabelFont)
	canvas.FillText(meta.FormFieldLabel, x, boxTop)

	inputTop := boxTop + model.FormFieldLabelHeight + model.FormFieldGap
	inputH := model.FormFieldInputHeight

	if meta.FormFieldType == model.FormFieldNumberRange {
		trackY := inputTop + inputH/2
		const trackThickness = 4.0
		canvas.SetFillStyle("rgb(203, 213, 225)")
		canvas.FillRect(x, trackY-trackThickness/2, w, trackThickness)

		frac := 0.0
		if meta.FormFieldMax > meta.FormFieldMin {
			if v, err := strconv.ParseFloat(meta.FormFieldValue, 64); err == nil {
				frac = (v - meta.FormFieldMin) / (meta.FormFieldMax - meta.FormFieldMin)
			}
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		thumbX := x + w*frac

		canvas.SetFillStyle("rgb(37, 99, 235)")
		canvas.FillRect(x, trackY-trackThickness/2, thumbX-x, trackThickness)

		const thumbSize = 12.0
		canvas.FillRect(thumbX-thumbSize/2, trackY-thumbSize/2, thumbSize, thumbSize)

		canvas.SetFillStyle("rgb(75, 85, 99)")
		canvas.SetFont(formFieldValueFont)
		canvas.SetTextAlign("right")
		valueText := meta.FormFieldValue
		if valueText == "" {
			valueText = "(unset)"
		}
		canvas.FillText(valueText, x+w, inputTop)
		return
	}

	canvas.SetStrokeStyle("rgb(203, 213, 225)")
	canvas.StrokeRect(x, inputTop, w, inputH)

	text := meta.FormFieldValue
	placeholder := text == ""
	if placeholder {
		switch meta.FormFieldType {
		case model.FormFieldSelect:
			text = "Choose one"
		default:
			text = meta.FormFieldPlaceholder
		}
	}
	if placeholder {
		canvas.SetFillStyle("rgb(156, 163, 175)")
	} else {
		canvas.SetFillStyle("rgb(17, 24, 39)")
	}
	canvas.SetFont(formFieldValueFont)
	canvas.SetTextBaseline("middle")
	canvas.FillText(text, x+8, inputTop+inputH/2)

	if meta.FormFieldType == model.FormFieldSelect {
		canvas.SetFillStyle("rgb(107, 114, 128)")
		canvas.SetTextAlign("right")
		canvas.FillText("▾", x+w-8, inputTop+inputH/2)
	}
}

// RenderDocumentWidget is RenderDocument wrapped as an ordinary Gio
// widget (a func(layout.Context) layout.Dimensions, the shape every
// other Render* function in this package already returns), for use in
// a layout.Flex/layout.Rigid the same way RenderToolbar/
// RenderOutlinePanel already are. As of Phase 26, Dimensions reports a
// real bounded viewport -- the smaller of the document's own full
// content height and whatever space gtx.Constraints.Max.Y actually
// makes available (cmd/native/main.go's own layout.Flex reserves
// exactly that much, not the full document unconditionally the way
// every phase before this one did) -- with the visible portion driven
// by canvas.input.scrollY (see scroll.go's own package doc comment):
// nudged first so the cursor's own current row stays in view
// (scrollToCursor, mirroring main.gox's own "every redraw" trigger),
// then clamped into [0, maxScroll]. A real mouse-wheel/touch-scroll
// gesture's own effect on scrollY is processed inside
// HandleDocumentInput instead, one frame later -- see that function's
// own doc comment for why that lag is fine.
//
// The whole document still lays out every frame (model.LayoutDocument
// is not itself scroll-aware -- there would be nothing to gain from
// making it so, since every character's own absolute position is
// needed regardless of which ones end up visible), only what actually
// falls within the viewport is clipped to and painted at its own real
// on-screen position.
//
// Also drives interact.go's own HandleDocumentInput over the same
// (gtx, lay, size, scrollY) this frame just computed -- click-to-
// cursor, focus, and basic keyboard editing (task #107, Phase 17) --
// so d can come back out of this call genuinely mutated by real user
// input, not just painted read-only the way Phase 16 left it. onEdit
// is passed straight through to HandleDocumentInput -- see that
// function's own doc comment for when it fires; pass nil for a
// genuinely read-only mount (no caller in this codebase does, but a
// future test harness might).
//
// Accessibility (task #107, Phase 41; task #88's own native
// counterpart): the document canvas below is raw GioCanvas painting --
// glyph fills and rects, no widget tree -- so it carries zero
// information for assistive technology on its own, the exact "a
// canvas-rendered document has no DOM text of its own" gap
// editor/model/a11y.go's own doc comment describes for the web build.
// The area clip pushed just below is this widget's own semantic node
// (io/semantic ops attach to "the most recent pushed clip operation" --
// see gioui.org/io/semantic's own package doc comment); marking it
// semantic.Editor and giving it a real semantic.LabelOp of
// d.DescribeCursorContext() -- the identical portable summary
// editor/a11y.go's own updateA11yLive pushes into the web build's
// #a11y-live aria-live region every redraw -- is this widget's own
// counterpart. No no-op-when-unchanged guard is needed the way
// updateA11yLive's own ed.a11yLastAnnounced is: Gio's own semantic
// diffing (AppendSemanticDiffs, consumed by the Android backend today --
// see this phase's own ROADMAP.md entry for why only Android, not every
// desktop backend, actually forwards this tree to a real OS
// accessibility API in this Gio version) only reports a node as changed
// when its content actually differs frame to frame, so recomputing and
// re-adding the same LabelOp on an unchanged redraw is already a no-op
// as far as any real screen reader observes.
//
// Every other real native UI -- all 31 editor/ui panels mounted through
// goxgio, Toolbar included -- already carries real semantics for free:
// goxgio renders every button/label/input through Gio's own
// widget/material components (material.Button, material.Label,
// material.Editor, material.CheckBox), and those already call
// semantic.Button/semantic.LabelOp/semantic.Editor/semantic.SelectedOp
// internally (see gioui.org/widget/material's own button.go/label.go/
// editor.go) -- this was true before this phase touched anything,
// simply as a property of using real material widgets throughout
// (goxgio's own render.go doc comment) rather than reimplementing
// button/label/input painting by hand. This phase's own
// accessibility_test.go proves that free coverage directly, not just
// asserts it.
// Zoom (task #107, Phase 63, MOBILE.md's own Tier B item 5 "toolbar-
// zoom" gap): canvas.zoom/canvas.zoomMode (SetZoom, canvas.go) push a
// real op.Affine scale transform around both the paint below
// (RenderDocument) and the input registration below (HandleDocumentInput),
// wrapping the identical (gtx, lay, size, scrollY) neither needed any
// change of their own to support -- every coordinate inside both
// functions stays in plain, unscaled document space exactly as
// before this phase, since Gio's own pointer-event delivery already
// inverts a transform for any filter registered inside it
// (gioui.org/io/input's own pointerQueue.invTransform, confirmed by
// reading that package directly), the same way a real <canvas>'s own
// Context2D.SetTransform would require main.gox's own canvasLocal to
// invert *by hand* (see that function's own doc comment) -- Gio
// simply does this part for free. zoom itself is resolved the
// identical portable model.ResolveZoom editor/viewport.go's own
// "toolbar-zoom" change handler already calls, against gtx.Constraints
// (this widget's own real "available space," the same role
// win.InnerHeight()/document.Body().ClientWidth() play in
// resizeCanvas) -- persisted back onto canvas.zoom every frame so
// zoomFitWidth/zoomFitHeight keep re-fitting on a live window resize,
// not just the frame SetZoom was last called on, mirroring
// resizeCanvas's own "recomputed every redraw, not just on the
// toolbar's own change event" posture exactly. size (document space)
// still drives scrollToCursor/clampScroll/HandleDocumentInput
// unchanged; screenSize (size scaled by zoom) is this widget's own
// real reported Dimensions -- matching resizeCanvas's own
// canvas.SetWidth(pw*zoom) exactly, and (unlike resizeCanvas's own
// unconditional canvas.SetHeight(availH)) still respecting this
// widget's own Phase-26 "report the *content's* own height, not the
// full available height, when content is shorter" contract --
// TestRenderDocumentWidgetReportsBoundedViewport's own "window taller
// than content" subtest already covers this and needed no changes to
// keep passing.
func RenderDocumentWidget(canvas *GioCanvas, d *model.Document, onEdit func(), onExplode func(fi model.FrameInstance, scopeToPage bool)) func(layout.Context) layout.Dimensions {
	return func(gtx layout.Context) layout.Dimensions {
		lay := model.LayoutDocument(canvas, d)
		w, h := d.PageDimensions()
		contentH := d.PageTop(lay.Pages-1) + h

		availW := float64(gtx.Constraints.Max.X)
		availH := float64(gtx.Constraints.Max.Y)
		canvas.zoom = model.ResolveZoom(canvas.zoomMode, canvas.zoom, availW, availH, w, h)
		if canvas.zoom <= 0 {
			canvas.zoom = 1
		}
		zoom := canvas.zoom

		viewportH := contentH
		if gtx.Constraints.Max.Y > 0 && availH/zoom < viewportH {
			viewportH = availH / zoom
		}

		scrollY := scrollToCursor(d, lay, canvas.input.scrollY, viewportH)
		canvas.input.scrollY = clampScroll(scrollY, contentH, viewportH)
		scrollY = canvas.input.scrollY

		size := image.Pt(int(w), int(viewportH))
		screenSize := image.Pt(int(w*zoom), int(viewportH*zoom))

		transform := op.Affine(f32.Affine2D{}.Scale(f32.Pt(0, 0), f32.Pt(float32(zoom), float32(zoom)))).Push(gtx.Ops)
		area := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
		semantic.Editor.Add(gtx.Ops)
		semantic.LabelOp(d.DescribeCursorContext()).Add(gtx.Ops)
		RenderDocument(gtx, canvas, d, lay, scrollY)
		HandleDocumentInput(gtx, canvas, d, lay, size, scrollY, contentH, onEdit, onExplode)
		area.Pop()
		transform.Pop()
		return layout.Dimensions{Size: screenSize}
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
