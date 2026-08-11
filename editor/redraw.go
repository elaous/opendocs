//go:build js && wasm

// redraw.go is the editor's own repaint pipeline: redraw/redrawPreservingScroll/redrawImpl (the actual Context2D drawing pass), drawPeerCursors, and the two post-redraw UI-sync passes (updateDebugState/updateToolbarState/refreshViewModeUI). Split out of main.gox (task: reduce main.gox's own size) -- no behavior change, same package, just its own file.
package editor

import (
	"strconv"

	"github.com/elaous/opendocs/editor/model"
)

// redraw recomputes layout, scrolls just enough to keep the cursor
// in view (since the cursor -- or the document around it -- just
// changed), then paints. Call redrawPreservingScroll instead from
// anywhere the cursor didn't move but a repaint is still needed (the
// blink timer, a manual scroll): otherwise this would immediately snap
// the viewport back to the cursor on every single repaint, making
// wheel-scrolling to look at another part of the document impossible.
func (ed *editor) redraw() {
	ed.redrawImpl(true)
}

// redrawPreservingScroll repaints without re-following the cursor --
// see redraw's doc comment for why this distinction exists.
func (ed *editor) redrawPreservingScroll() {
	ed.redrawImpl(false)
}

// redrawImpl measures and draws entirely in *document* space (w, h
// below, and every X/Y layoutDocument produces): Context2D.
// MeasureTextWidth -- what layoutDocument's own font metrics come
// from -- is unaffected by the current transform, only where
// subsequent fill/stroke calls actually land on the physical pixel
// grid is. So the one ctx.SetTransform(zoom, ...) call below is
// sufficient to make every draw call in this pass, drawPages,
// drawBlockDecorations, and drawDesignOverlay render at the current
// zoom -- none of that code, or layoutDocument, needs to know zoom
// exists at all. Set fresh (not compounded via Scale) each redraw so
// repeated calls can't accumulate.
func (ed *editor) redrawImpl(followCursor bool) {
	w, h := float64(ed.canvas.Width())/ed.zoom, float64(ed.canvas.Height())/ed.zoom

	lay := layoutDocument(ed.ctx, ed.doc)
	ed.lastLayout = lay
	if followCursor {
		ed.scrollToCursor(h)
	}
	ed.clampScroll(lay, h)

	ed.ctx.SetTransform(ed.zoom, 0, 0, ed.zoom, 0, 0)
	ed.ctx.ClearRect(0, 0, w, h)
	ed.ctx.SetFillStyle("rgb(229, 231, 235)") // gray backdrop visible in the vertical gap between pages
	ed.ctx.FillRect(0, 0, w, h)
	ed.drawPages(h)

	ed.drawBlockDecorations(lay)

	cursors := ed.doc.Cursors()

	// lineMaxSizes/rowHeightOfLine: per-line row heights that account
	// for per-character font-size overrides (see rowHeightForLine),
	// computed once per redraw rather than per character.
	lineMaxSizes := ed.doc.MaxFontSizeByLine()
	lineColCounts := model.ColumnCountsByLine(ed.doc.Blocks)
	lineColGaps := model.ColumnGapsByLine(ed.doc.Blocks)
	lineColWidths := model.ColumnWidthsByLine(ed.doc.Blocks)
	rowHeightOfLine := func(li, col int) float64 {
		if li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockImage {
			if ed.doc.Blocks[li].ImageFloat != model.FloatNone {
				return model.LineHeight // a float's line is a thin anchor, not an image-tall row
			}
			cols := 1
			if li < len(lineColCounts) {
				cols = lineColCounts[li]
			}
			gap := model.DefaultColumnGap
			if li < len(lineColGaps) {
				gap = lineColGaps[li]
			}
			var widths []float64
			if li < len(lineColWidths) {
				widths = lineColWidths[li]
			}
			return model.ImageRowHeight(ed.doc.Blocks[li], ed.doc.ColumnWidthAt(cols, col, gap, widths))
		}
		if li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockFormField {
			return model.FormFieldRowHeight(ed.doc.Blocks[li])
		}
		maxSize := 0.0
		if li >= 0 && li < len(lineMaxSizes) {
			maxSize = lineMaxSizes[li]
		}
		return model.RowHeightForLine(ed.doc.StyleForBlock(li), maxSize)
	}

	ed.drawFindHighlights(lay, rowHeightOfLine)

	// Each cursor's own selection (if any) gets its own lineOf lookup --
	// an O(n) search, same cost rowHeightAt already documents as
	// acceptable per cursor, since the number of live cursors stays
	// small in practice. Unlike the single incremental counter a
	// primary-only editor could get away with, cursors may have gaps
	// between them (unselected text, or another cursor's own
	// selection), so there's no single forward sweep that stays valid
	// across all of them.
	ed.ctx.SetFillStyle("rgba(37, 99, 235, 0.25)")
	for _, c := range cursors {
		lo, hi := c.Anchor, c.Pos
		if lo > hi {
			lo, hi = hi, lo
		}
		if hi <= lo {
			continue
		}
		lineOfChar := ed.doc.LineOf(lo)
		for i := lo; i < hi; i++ {
			if ed.doc.RuneAt(i) == '\n' {
				lineOfChar++
			}
			cl, next := lay.Chars[i], lay.Chars[i+1]
			width := next.X - cl.X
			if next.Line != cl.Line || width <= 0 {
				width = 8
				// An image block's own line is a single placeholder
				// character with no next char on the same visual line,
				// so the fallback above always fired for it, drawing an
				// 8px sliver instead of a rect spanning the image (task
				// #231: "image selection... not showing up as outline").
				// Use the image's own actual displayed width instead,
				// the same ImageDisplaySize call drawBlockDecorations
				// itself draws the image at.
				if lineOfChar < len(ed.doc.Blocks) && ed.doc.Blocks[lineOfChar].Kind == model.BlockImage {
					cols := 1
					if lineOfChar < len(lineColCounts) {
						cols = lineColCounts[lineOfChar]
					}
					gap := model.DefaultColumnGap
					if lineOfChar < len(lineColGaps) {
						gap = lineColGaps[lineOfChar]
					}
					var widths []float64
					if lineOfChar < len(lineColWidths) {
						widths = lineColWidths[lineOfChar]
					}
					colWidth := ed.doc.ColumnWidthAt(cols, cl.Column, gap, widths)
					if imgW, _ := model.ImageDisplaySize(ed.doc.Blocks[lineOfChar], colWidth); imgW > 0 {
						width = imgW
					}
				}
			}
			rh := rowHeightOfLine(lineOfChar, cl.Column)
			ed.ctx.FillRect(cl.X, model.RowBoxTop(cl.Y, rh)-ed.scrollY, width, rh)
		}
	}

	// Highlight the image block the primary cursor is currently on --
	// distinct from the per-cursor selection loop just above, because
	// an image's own logical line is always genuinely zero characters
	// wide (LogicalLines' own [Start,End) span for it: Start == End, no
	// placeholder rune in the buffer at all, just an empty line the
	// block metadata alone marks as BlockImage). A plain click leaves
	// Anchor == Cursor with no selection whatsoever for that loop to
	// draw, so without this a click landing on an image gave no visual
	// sign it had "selected" it, even though SetImageFloat/
	// SetImageWrapContour/StepImageRotation/SetImageClip (and this same
	// redraw's own toolbar Float/Wrap sync, updateToolbarState) were
	// already silently keyed off exactly this same LineContaining(Cursor)
	// check. Keyed off the cursor position directly rather than a
	// selection range, so it also works for the one line position with
	// no character before it to build a range from at all: an image as
	// the very first block in the document (Start == End == 0).
	if li := model.LineContaining(ed.doc.LogicalLines(), ed.doc.Cursor); li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockImage {
		meta := ed.doc.Blocks[li]
		cl := lay.Chars[ed.doc.Cursor]
		cols := 1
		if li < len(lineColCounts) {
			cols = lineColCounts[li]
		}
		gap := model.DefaultColumnGap
		if li < len(lineColGaps) {
			gap = lineColGaps[li]
		}
		var widths []float64
		if li < len(lineColWidths) {
			widths = lineColWidths[li]
		}
		colWidth := ed.doc.ColumnWidthAt(cols, cl.Column, gap, widths)
		if w, h := model.ImageDisplaySize(meta, colWidth); w > 0 && h > 0 {
			top := model.RowBoxTop(cl.Y, rowHeightOfLine(li, cl.Column))
			if meta.ImageFloat != model.FloatNone {
				// Matches drawBlockDecorations' own float-specific top --
				// see that function's doc comment for why a float's own
				// row is measured from its baseline, not rowBoxTop.
				top = cl.Y - model.FontSize
			}
			ed.ctx.SetFillStyle("rgba(37, 99, 235, 0.25)")
			ed.ctx.FillRect(cl.X, top-ed.scrollY, w, h)
		}
	}

	// lineOfChar tracks the logical line index incrementally as this
	// loop scans forward through every character once, instead of
	// calling document.lineOf (an O(n) search over the whole buffer)
	// per character -- the same incremental technique layoutDocument
	// itself uses, needed for the same reason: doing it per-character
	// instead would make one redraw O(n^2) in document length.
	lineOfChar := 0
	const defaultTextColor = "rgb(17, 24, 39)"
	n := ed.doc.Len()
	// spellRanges/spellIdx: task #79's own misspelled-word ranges,
	// computed once per redraw (cached across redraws that don't
	// change the text -- see spellRanges' own doc comment) and walked
	// forward with the same single-pass-pointer technique lineOfChar
	// itself uses just above, since both ranges and this loop's own i
	// only ever advance.
	spellRanges := ed.spellRanges()
	spellIdx := 0
	// grammarIssues/grammarIdx: task #115's own flagged spans, the same
	// once-per-redraw-computed, single-pass-pointer shape spellRanges/
	// spellIdx take just above.
	grammarIssues := ed.grammarIssues()
	grammarIdx := 0
	// commentResolved: task #80's own per-comment resolved lookup,
	// computed once per redraw (not per character -- O(n) comments
	// scanned once, rather than an O(n) scan of ed.doc.Comments for
	// every one of this loop's own characters) so a resolved comment's
	// own highlight can render dimmer than an open one's.
	commentResolved := make(map[string]bool, len(ed.doc.Comments))
	for _, c := range ed.doc.Comments {
		commentResolved[c.ID] = c.Resolved
	}
	// footnoteNumbers: task #84's own per-footnote ordinal lookup
	// (footnote.go), the same once-per-redraw-computed shape
	// commentResolved just above already establishes -- see
	// FootnoteNumbers' own doc comment for why this is O(document
	// length) once, not O(document length) per footnote mark drawn.
	footnoteNumbers := model.FootnoteNumbers(ed.doc)
	for i := 0; i < n; i++ {
		ch := ed.doc.RuneAt(i)
		if ch == '\n' {
			lineOfChar++
			continue
		}
		if ch == model.SoftLineBreak {
			continue // no glyph -- see softLineBreak's doc comment
		}
		y := lay.Chars[i].Y - ed.scrollY
		if y < ed.doc.EffectiveMarginTop()-model.LineHeight*2 || y > h+model.LineHeight*2 {
			continue // outside the viewport -- skip the paint, not just clip it
		}
		charFmt := ed.doc.FmtAt(i)
		cl, next := lay.Chars[i], lay.Chars[i+1]
		width := next.X - cl.X
		if next.Line != cl.Line || width <= 0 {
			width = 8
		}
		if charFmt.CommentID != "" && charFmt.Highlight == "" && !commentResolved[charFmt.CommentID] {
			// Task #80's own comment-anchor marker: a light amber wash so
			// commented text reads as "under discussion" without fighting
			// a user's own Highlight choice (Highlight, drawn right
			// below, wins outright when both are set on the same
			// character -- an edge case rare enough not to need a
			// two-tone rect). Resolved comments draw no wash at all --
			// resolving is the explicit "this is settled" signal, and
			// reopening it (comment.go's setCommentResolved) is the only
			// way to bring the highlight back, the same way a resolved
			// comment's own Reopen button is the only way to act on it
			// again at all.
			rh := rowHeightOfLine(lineOfChar, cl.Column)
			ed.ctx.SetFillStyle("rgba(255, 193, 7, 0.35)")
			ed.ctx.FillRect(cl.X, model.RowBoxTop(y, rh), width, rh)
		}
		if charFmt.Highlight != "" {
			// A text highlighter's background, not a code block's own
			// fixed tint (drawBlockDecorations) -- painted first so the
			// glyph itself draws on top of it, sized to this row's own
			// height (a heading's row is taller than a plain
			// paragraph's) the same way the selection-highlight loop
			// above already sizes its own rects.
			rh := rowHeightOfLine(lineOfChar, cl.Column)
			ed.ctx.SetFillStyle(charFmt.Highlight)
			ed.ctx.FillRect(cl.X, model.RowBoxTop(y, rh), width, rh)
		}
		effStyle := ed.doc.EffectiveStyle(lineOfChar, i)
		// A character's own explicit Color override always wins;
		// failing that, a named character style's own color (e.g.
		// "Link", task: link/anchor preview) already merged into
		// effStyle by EffectiveStyle; failing that, the plain document
		// default.
		textColor := charFmt.Color
		if textColor == "" {
			textColor = effStyle.Color
		}
		if textColor == "" {
			textColor = defaultTextColor
		}
		ed.ctx.SetFillStyle(textColor)
		ed.ctx.SetFont(model.FontFor(ed.doc.Blocks[lineOfChar].Kind, effStyle, charFmt))
		// Superscript raises the glyph visually and Subscript lowers it
		// (both already shrink the font in fontFor/layoutDocument so
		// measurement and drawing agree) without moving its stored
		// baseline Y -- cursor placement and hit-testing stay tied to
		// the normal line, not the visually-shifted glyph.
		glyphY := y
		if charFmt.Superscript {
			glyphY -= model.FontSize * 0.35
		} else if charFmt.Subscript {
			glyphY += model.FontSize * 0.15
		}
		// A FootnoteMark draws as its own current ordinal number, not the
		// (otherwise tofu-glyph) private-use rune itself -- recomputed
		// fresh from footnoteNumbers every redraw rather than stored, see
		// footnote.go's own package doc comment for why.
		glyphText := string(ch)
		if ch == model.FootnoteMark {
			if num, ok := footnoteNumbers[charFmt.FootnoteID]; ok {
				glyphText = strconv.Itoa(num)
			}
		}
		ed.ctx.FillText(glyphText, cl.X, glyphY)
		// Underline/Strikethrough are drawn manually (canvas text has
		// no native text-decoration) as a short stroke in the run's own
		// text color, matching what every real text-decoration
		// rendering does by default -- at y+2 (just under the
		// baseline) for Underline, y-fontSize*0.3 (roughly through a
		// lowercase glyph's own middle) for Strikethrough.
		// effStyle.Underline, not the raw charFmt.Underline: a run whose
		// Underline comes from a named style (e.g. "Link", StyleName-
		// only -- InsertLink itself never sets CharFormat.Underline)
		// resolves through EffectiveStyle, and checking the unresolved
		// field here meant a linked run's own underline never actually
		// drew (task #223).
		if effStyle.Underline {
			ed.ctx.SetStrokeStyle(textColor)
			ed.ctx.SetLineWidth(1)
			ed.ctx.BeginPath()
			ed.ctx.MoveTo(cl.X, y+2)
			ed.ctx.LineTo(cl.X+width, y+2)
			ed.ctx.Stroke()
		}
		if charFmt.Strikethrough {
			ed.ctx.SetStrokeStyle(textColor)
			ed.ctx.SetLineWidth(1)
			ed.ctx.BeginPath()
			ed.ctx.MoveTo(cl.X, y-model.FontSize*0.3)
			ed.ctx.LineTo(cl.X+width, y-model.FontSize*0.3)
			ed.ctx.Stroke()
		}
		// Squiggly red underline for a misspelled word (task #79) --
		// one small up/down zigzag segment per character, alternating
		// by this loop's own i so consecutive characters chain into a
		// continuous wave, drawn a couple pixels below Underline's own
		// line (y+2) so the two never overlap.
		for spellIdx < len(spellRanges) && spellRanges[spellIdx][1] <= i {
			spellIdx++
		}
		if spellIdx < len(spellRanges) && i >= spellRanges[spellIdx][0] && i < spellRanges[spellIdx][1] {
			squiggleY := y + 4
			amp := 1.5
			if i%2 == 0 {
				amp = -1.5
			}
			ed.ctx.SetStrokeStyle("rgb(220, 38, 38)")
			ed.ctx.SetLineWidth(1)
			ed.ctx.BeginPath()
			ed.ctx.MoveTo(cl.X, squiggleY)
			ed.ctx.LineTo(cl.X+width/2, squiggleY+amp)
			ed.ctx.LineTo(cl.X+width, squiggleY)
			ed.ctx.Stroke()
		}
		// Squiggly blue underline for a grammar issue (task #115) -- the
		// same zigzag shape/geometry as spellcheck's own red squiggle
		// just above, drawn a couple pixels further below (squiggleY+3)
		// so a character flagged by both checkers at once still shows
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
			ed.ctx.SetStrokeStyle("rgb(37, 99, 235)")
			ed.ctx.SetLineWidth(1)
			ed.ctx.BeginPath()
			ed.ctx.MoveTo(cl.X, squiggleY)
			ed.ctx.LineTo(cl.X+width/2, squiggleY+amp)
			ed.ctx.LineTo(cl.X+width, squiggleY)
			ed.ctx.Stroke()
		}
	}

	if ed.caretOn {
		ed.ctx.SetStrokeStyle("rgb(17, 24, 39)")
		ed.ctx.SetLineWidth(1)
		for _, c := range cursors {
			if c.Pos != c.Anchor {
				continue // has a selection -- the highlight above stands in for a caret
			}
			cl := lay.Chars[c.Pos]
			rh := ed.doc.CaretHeightAt(c.Pos)
			ed.ctx.BeginPath()
			ed.ctx.MoveTo(cl.X, model.RowBoxTop(cl.Y, rh)-ed.scrollY)
			ed.ctx.LineTo(cl.X, model.RowBoxTop(cl.Y, rh)-ed.scrollY+rh)
			ed.ctx.Stroke()
		}
	}

	if len(lay.Hyphens) > 0 {
		// Every entry is a soft, computed-this-redraw hyphen
		// (hyphenation.go/layout.go's own word-lookahead) -- painted in
		// the same plain default text color/font every squiggle
		// underline already ignores per-character overrides for, since
		// a hyphen sits between two characters that could themselves
		// carry different formatting, with no one obviously "correct"
		// choice to inherit from.
		ed.ctx.SetFillStyle(defaultTextColor)
		ed.ctx.SetFont(model.FontFor(model.BlockParagraph, model.NormalStyle(), model.CharFormat{}))
		for _, hm := range lay.Hyphens {
			ed.ctx.FillText("-", hm.X, hm.Y-ed.scrollY)
		}
	}

	ed.drawPeerCursors(lay)
	ed.drawDesignOverlay(lay, h)

	ed.updateDebugState()
	ed.updateToolbarState()
	ed.updateWordCount()
	ed.updateA11yLive()
	ed.updateA11yDocumentText()
	ed.updateBreadcrumb()
}

// drawPeerCursors paints task #92's own live collaborator presence:
// one thin colored caret plus a small name label per entry in
// ed.peers, each resolved against d's *current* buffer this redraw
// (model.ResolvePeerCursor) rather than trusted at face value -- a
// peer's own last-broadcast block may since have been edited (clamped
// automatically) or deleted entirely (ok false), in which case that
// peer is simply skipped this redraw rather than drawn at a stale or
// nonsensical position. No-op with an empty ed.peers (solo editing,
// or sync enabled but genuinely alone on the document right now), so
// this costs nothing beyond the one always-cheap slice check for
// every redraw a real collaborator isn't actually present for.
func (ed *editor) drawPeerCursors(lay *model.Layout) {
	for _, p := range ed.peers {
		pos, ok := model.ResolvePeerCursor(ed.doc, p)
		if !ok || pos >= len(lay.Chars) {
			continue
		}
		cl := lay.Chars[pos]
		rh := ed.doc.RowHeightAt(pos)
		top := model.RowBoxTop(cl.Y, rh) - ed.scrollY

		ed.ctx.SetStrokeStyle(p.Color)
		ed.ctx.SetLineWidth(2)
		ed.ctx.BeginPath()
		ed.ctx.MoveTo(cl.X, top)
		ed.ctx.LineTo(cl.X, top+rh)
		ed.ctx.Stroke()

		name := p.Name
		if name == "" {
			name = "Anonymous"
		}
		ed.ctx.SetFont("11px sans-serif")
		labelW := ed.ctx.MeasureTextWidth(name)
		labelY := top - 2
		ed.ctx.SetFillStyle(p.Color)
		ed.ctx.FillRect(cl.X, labelY-11, labelW+6, 13)
		ed.ctx.SetFillStyle("#ffffff")
		ed.ctx.FillText(name, cl.X+3, labelY-1)
	}
}
