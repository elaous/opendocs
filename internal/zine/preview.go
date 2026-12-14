package zine

import "math"

// PreviewMaxSides is how many sides a preview shows.
const PreviewMaxSides = 8

// PercentRect is a box in percent of the sheet's width and height.
type PercentRect struct{ X, Y, W, H float64 }

// PreviewBox is a page on a previewed side.
type PreviewBox struct {
	Page   int
	Turned bool
	Rect   PercentRect
}

// PreviewSide is one printed side drawn to scale as percentages of the sheet.
type PreviewSide struct {
	Aspect float64 // sheet height over width
	Trim   PercentRect
	Bleed  PercentRect
	Boxes  []PreviewBox
	Marks  []PercentRect // hairlines as thin boxes
	Side   Side          // the grid the pages come from, for captions
}

// Preview lays out the first PreviewMaxSides sides of a document of n pages whose pages are pw by ph
// points, exactly as Impose does, and returns how many sides the export has.
func Preview(n int, l Layout, o Options, pw, ph float64) (shown []PreviewSide, total int) {
	if !l.Valid() || n < 1 || pw <= 0 || ph <= 0 {
		return nil, 0
	}
	o = o.Normalized()
	sides := Sides(n, l)
	for _, side := range sides[:min(len(sides), PreviewMaxSides)] {
		p := Arrange(l, o, pw, ph, side, nil)
		pct := func(r Rect) PercentRect {
			return PercentRect{r.X / p.W * 100, r.Y / p.H * 100, r.W / p.W * 100, r.H / p.H * 100}
		}
		s := PreviewSide{Aspect: p.H / p.W, Trim: pct(p.Trim), Side: side,
			Bleed: pct(Rect{p.Trim.X - p.Bleed, p.Trim.Y - p.Bleed, p.Trim.W + 2*p.Bleed, p.Trim.H + 2*p.Bleed})}
		for _, b := range p.Boxes {
			s.Boxes = append(s.Boxes, PreviewBox{b.Page, b.Turned, pct(b.Rect)})
		}
		for _, m := range markLines(p) {
			x, y := min(m[0], m[2]), min(m[1], m[3])
			s.Marks = append(s.Marks, pct(Rect{x, y, math.Abs(m[2] - m[0]), math.Abs(m[3] - m[1])}))
		}
		shown = append(shown, s)
	}
	return shown, len(sides)
}
