package model

// floatStandoff is the whitespace kept between a floating image's
// exclusion rect and the text wrapped around it, on every side --
// InDesign's "text wrap offset".
const floatStandoff = 8.0

// minWrapSpan is the narrowest horizontal interval text will bother
// flowing into when a float splits a row -- a sliver narrower than
// this reads as a broken column of single characters, so it's dropped
// and the text moves on to the next interval (or row) instead.
const minWrapSpan = 24.0

// RowIntervals returns the horizontal spans within [spanLo, spanHi]
// that a text row occupying the vertical band [bandTop, bandBot) may
// flow through, subtracting every exclusion rect (a floating image,
// padded by floatStandoff) that vertically overlaps the band --
// step 3 of the images plan: generalizing a row's single x/rightEdge
// to a per-row interval list. A row that overlaps no exclusion gets
// exactly one interval, the full span, so text without floats lays
// out identically to before intervals existed. Intervals narrower
// than minWrapSpan are dropped (see its doc comment); the result can
// legitimately be empty when a float (plus standoff) swallows the
// whole span, in which case the caller skips the band entirely and
// advances to the next row. Exclusions are subtracted in turn from
// whatever intervals remain, so overlapping floats compose. This is
// deliberately shape-agnostic: step 4 (wrapping an image's alpha
// contour) will feed *tighter per-band rects* for the same image
// instead of one bounding box, and nothing here changes.
func RowIntervals(spanLo, spanHi, bandTop, bandBot float64, exclusions []Frame) [][2]float64 {
	spans := [][2]float64{{spanLo, spanHi}}
	for _, ex := range exclusions {
		if ex.Y-floatStandoff >= bandBot || ex.Y+ex.H+floatStandoff <= bandTop {
			continue // no vertical overlap with this row's band
		}
		exLo, exHi := ex.X-floatStandoff, ex.X+ex.W+floatStandoff
		var next [][2]float64
		for _, s := range spans {
			if exHi <= s[0] || exLo >= s[1] {
				next = append(next, s) // no horizontal overlap
				continue
			}
			if exLo > s[0] {
				next = append(next, [2]float64{s[0], exLo})
			}
			if exHi < s[1] {
				next = append(next, [2]float64{exHi, s[1]})
			}
		}
		spans = next
	}
	out := spans[:0]
	for _, s := range spans {
		if s[1]-s[0] >= minWrapSpan {
			out = append(out, s)
		}
	}
	return out
}

// AlphaBand is one horizontal slice of an image's opaque extent, in
// the image's own natural pixel space: source rows [Y0, Y1) have
// opaque pixels (alpha above the scan's threshold) spanning [Lo, Hi).
// A fully transparent slice simply has no band at all, so text may
// flow straight through it -- see contourExclusions. Produced by the
// wasm-side alpha scan (main.gox's scanAlphaBands, needing a real
// canvas readback) and consumed by pure layout math, which is why the
// type lives here rather than behind the js/wasm build tag.
type AlphaBand struct {
	Y0, Y1, Lo, Hi float64
}

// ContourExclusions is the alpha-contour counterpart of
// floatExclusion: instead of one bounding-box rect, one rect per
// opaque band, each scaled from the image's natural pixel space to
// its display size and offset by the float's own placement -- exactly
// the tighter per-band rects rowIntervals was designed to consume
// unchanged (step 4 of the images plan being a data upgrade, not a
// second layout engine). Text then hugs the image's actual shape:
// wider spans beside a circle's narrow top and bottom, the full span
// through any fully transparent slice.
func ContourExclusions(meta BlockMeta, frame Frame, anchorY float64, bands []AlphaBand) []Frame {
	box := FloatExclusion(meta, frame, anchorY)
	if meta.ImageW <= 0 {
		return []Frame{box}
	}
	scale := box.W / meta.ImageW
	out := make([]Frame, 0, len(bands))
	for _, b := range bands {
		if b.Hi <= b.Lo || b.Y1 <= b.Y0 {
			continue
		}
		out = append(out, Frame{
			X: box.X + b.Lo*scale,
			Y: box.Y + b.Y0*scale,
			W: (b.Hi - b.Lo) * scale,
			H: (b.Y1 - b.Y0) * scale,
		})
	}
	if len(out) == 0 {
		// No usable shape data (an image with no opaque pixels at all,
		// or a scan that produced nothing): fall back to the bounding
		// box rather than letting text overprint the image.
		return []Frame{box}
	}
	return out
}

// FloatExclusion computes the on-page rect a floating image occupies:
// anchored at anchorY (the flow position where its line sat when
// layout reached it), placed against the frame's left or right edge
// or centered between them, sized by the same scale-to-fit math an
// in-flow image row uses.
func FloatExclusion(meta BlockMeta, frame Frame, anchorY float64) Frame {
	w, h := ImageDisplaySize(meta, frame.W)
	x := frame.X
	switch meta.ImageFloat {
	case FloatRight:
		x = frame.X + frame.W - w
	case FloatCenter:
		x = frame.X + (frame.W-w)/2
	}
	return Frame{X: x, Y: anchorY, W: w, H: h}
}
