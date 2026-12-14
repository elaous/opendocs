package zine

import "math"

const (
	ptPerMM = 72.0 / 25.4
	markGap = 1 * ptPerMM // space between the bleed and a crop mark
	markLen = 4 * ptPerMM
)

// Options are the print settings of an imposed PDF, in millimetres.
type Options struct {
	BleedMM   float64 `json:"bleedMM"`   // background colour carried past the trim
	GutterMM  float64 `json:"gutterMM"`  // inner margin, kept clear beside every fold
	CropMarks bool    `json:"cropMarks"` // corner marks outside the bleed
}

// Option limits in millimetres.
const (
	MaxBleedMM  = 10
	MaxGutterMM = 30
)

// Normalized clamps the settings to their limits.
func (o Options) Normalized() Options {
	clamp := func(v, hi float64) float64 {
		if math.IsNaN(v) {
			return 0
		}
		return min(max(v, 0), hi)
	}
	o.BleedMM = clamp(o.BleedMM, MaxBleedMM)
	o.GutterMM = clamp(o.GutterMM, MaxGutterMM)
	return o
}

// Rect is a box on a sheet in points, from the top left.
type Rect struct{ X, Y, W, H float64 }

// Box is where a page goes on a side.
type Box struct {
	Page   int
	Turned bool
	Rect   Rect // the scaled page
}

// SidePlan is the geometry of one printed side.
type SidePlan struct {
	W, H  float64 // the sheet
	Trim  Rect    // the block of pages, where the paper is cut
	Bleed float64
	Marks bool
	Boxes []Box
}

// margin is the paper kept outside the trim for the bleed and the crop marks.
func (o Options) margin() float64 {
	m := o.BleedMM * ptPerMM
	if o.CropMarks {
		m += markGap + markLen
	}
	return m
}

// sheetSize is two-up for booklets (growing by the margin), landscape paper for a mini zine.
func sheetSize(l Layout, o Options, cw, ch float64) (w, h float64) {
	if l == MiniZine {
		return max(cw, ch), min(cw, ch)
	}
	m := o.margin()
	return cw*2 + 2*m, ch + 2*m
}

// Arrange works out where the pages of a side go. Pages are cw by ch, or size(page) when it is not nil.
func Arrange(l Layout, o Options, cw, ch float64, side Side, size func(page int) (w, h float64)) SidePlan {
	o = o.Normalized()
	sw, sh := sheetSize(l, o, cw, ch)
	m := o.margin()
	if l == MiniZine {
		m = min(m, min(sw, sh)/6)
	}
	p := SidePlan{W: sw, H: sh, Trim: Rect{m, m, sw - 2*m, sh - 2*m}, Bleed: o.BleedMM * ptPerMM, Marks: o.CropMarks}
	cellW, cellH := p.Trim.W/float64(side.Cols), p.Trim.H/float64(side.Rows)
	gutter := min(o.GutterMM*ptPerMM, cellW/3, cellH/3)
	for _, c := range side.Cells {
		if c.Page == 0 {
			continue
		}
		cell := Rect{p.Trim.X + float64(c.Col)*cellW, p.Trim.Y + float64(c.Row)*cellH, cellW, cellH}
		switch spineEdge(side, c) {
		case edgeLeft:
			cell.X, cell.W = cell.X+gutter, cell.W-gutter
		case edgeRight:
			cell.W -= gutter
		case edgeTop:
			cell.Y, cell.H = cell.Y+gutter, cell.H-gutter
		case edgeBottom:
			cell.H -= gutter
		}
		pw, ph := cw, ch
		if size != nil {
			pw, ph = size(c.Page)
		}
		p.Boxes = append(p.Boxes, Box{Page: c.Page, Turned: c.Turned, Rect: fit(pw, ph, cell)})
	}
	return p
}

// fit scales a page to fill the cell, keeping proportions, centred.
func fit(pw, ph float64, cell Rect) Rect {
	if pw <= 0 || ph <= 0 {
		return cell
	}
	scale := min(cell.W/pw, cell.H/ph)
	w, h := pw*scale, ph*scale
	return Rect{cell.X + (cell.W-w)/2, cell.Y + (cell.H-h)/2, w, h}
}

type edge int

const (
	edgeLeft edge = iota
	edgeRight
	edgeTop
	edgeBottom
)

// spineEdge is the edge of a placed page that lies on the fold it is bound at: the one towards the page it
// faces when that is on the side, otherwise the left of an odd page and the right of an even one, swapped
// when the page is turned.
func spineEdge(side Side, c Placement) edge {
	facing := c.Page + 1
	if c.Page%2 == 1 {
		facing = c.Page - 1
	}
	for _, o := range side.Cells {
		if o.Page != facing || facing == 0 {
			continue
		}
		switch dc, dr := o.Col-c.Col, o.Row-c.Row; {
		case dr == 0 && dc == 1:
			return edgeRight
		case dr == 0 && dc == -1:
			return edgeLeft
		case dc == 0 && dr == 1:
			return edgeBottom
		case dc == 0 && dr == -1:
			return edgeTop
		}
	}
	if c.Page%2 == 1 != c.Turned {
		return edgeLeft
	}
	return edgeRight
}

// markLines are the crop marks of a side as x1, y1, x2, y2: a pair outside the bleed at each trim corner.
func markLines(p SidePlan) [][4]float64 {
	if !p.Marks {
		return nil
	}
	var lines [][4]float64
	from, to := p.Bleed+markGap, p.Bleed+markGap+markLen
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			cx, cy := p.Trim.X, p.Trim.Y
			if sx > 0 {
				cx += p.Trim.W
			}
			if sy > 0 {
				cy += p.Trim.H
			}
			lines = append(lines, [4]float64{cx + sx*from, cy, cx + sx*to, cy}, [4]float64{cx, cy + sy*from, cx, cy + sy*to})
		}
	}
	return lines
}
