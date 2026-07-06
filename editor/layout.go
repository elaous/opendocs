//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/domrt/html"
)

// layoutDocument measures d against ctx (so it uses the exact same
// font metrics rendering will) and returns where every character (and
// the position just past the last one) ends up, indenting and sizing
// each logical line according to its own BlockMeta.Kind. The only part
// of layout genuinely wasm-only is this function's dependency on a
// real Context2D to measure text -- charLayout/layout/hitTest and the
// kind-aware sizing helpers (fontFor/indentFor/lineHeightFor) are pure
// logic and live in layoutmodel.go instead, so model_test.go can
// exercise rowHeightAt/lineOf natively without a browser.
func layoutDocument(ctx *html.Context2D, d *document, maxWidth float64) *layout {
	n := d.Len()
	lay := &layout{Chars: make([]charLayout, n+1)}

	logicalLine := 0
	kindOf := func(li int) BlockKind {
		if li >= 0 && li < len(d.Blocks) {
			return d.Blocks[li].Kind
		}
		return BlockParagraph
	}

	ind := indentFor(kindOf(0))
	rowHeight := lineHeightFor(kindOf(0))
	x, y, line := leftMargin+ind, topMargin, 0

	for i := 0; i < n; i++ {
		ch := d.runeAt(i)
		if ch == '\n' {
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line}
			logicalLine++
			ind = indentFor(kindOf(logicalLine))
			rowHeight = lineHeightFor(kindOf(logicalLine))
			x, y, line = leftMargin+ind, y+rowHeight, line+1
			continue
		}
		if ch == softLineBreak {
			// A soft break (Shift+Enter) forces a new visual row without
			// starting a new logical line/block -- unlike '\n' above,
			// logicalLine/ind/rowHeight stay put, since it's still the
			// same BlockMeta.
			lay.Chars[i] = charLayout{X: x, Y: y, Line: line}
			x, y, line = leftMargin+ind, y+rowHeight, line+1
			continue
		}
		ctx.SetFont(fontFor(kindOf(logicalLine), d.fmtAt(i)))
		w := ctx.MeasureTextWidth(string(ch))
		if x+w > maxWidth && x > leftMargin+ind {
			x, y, line = leftMargin+ind, y+rowHeight, line+1
		}
		lay.Chars[i] = charLayout{X: x, Y: y, Line: line}
		x += w
	}
	lay.Chars[n] = charLayout{X: x, Y: y, Line: line}
	lay.Lines = line + 1
	return lay
}
