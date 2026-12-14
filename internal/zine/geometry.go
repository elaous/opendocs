package zine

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
	o.BleedMM = min(max(o.BleedMM, 0), MaxBleedMM)
	o.GutterMM = min(max(o.GutterMM, 0), MaxGutterMM)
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

// sheetSize is the sheet for pages of cw by ch: two-up for booklets, landscape paper for a mini zine,
// where the margin is taken out of the paper; a booklet sheet grows by it.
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
	p := SidePlan{W: sw, H: sh, Trim: Rect{m, m, sw - 2*m, sh - 2*m}, Bleed: o.BleedMM * ptPerMM, Marks: o.CropMarks}
	cellW, cellH := p.Trim.W/float64(side.Cols), p.Trim.H/float64(side.Rows)
	gutter := min(o.GutterMM*ptPerMM, cellW/3)
	for _, c := range side.Cells {
		if c.Page == 0 {
			continue
		}
		cell := Rect{p.Trim.X + float64(c.Col)*cellW, p.Trim.Y + float64(c.Row)*cellH, cellW, cellH}
		// Odd pages are bound on their left; turning a page swaps its sides.
		if spineLeft := c.Page%2 == 1 != c.Turned; spineLeft {
			cell.X += gutter
			cell.W -= gutter
		} else {
			cell.W -= gutter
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
