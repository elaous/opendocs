package zine

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/signintech/gopdf"
)

var errNoPages = errors.New("zine: the document has no pages")

// Impose places the pages of a PDF on the sides of sheets, in the order l folds into. A background
// colour ("RRGGBB") is carried into the bleed.
func Impose(src []byte, l Layout, o Options, background string) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("zine: the PDF could not be read: %v", r)
		}
	}()
	if !l.Valid() {
		return nil, fmt.Errorf("zine: unknown layout %q", l)
	}
	o = o.Normalized()
	rs := io.ReadSeeker(bytes.NewReader(src))
	sizes := pageSizes(&rs)
	n := len(sizes)
	if n == 0 {
		return nil, errNoPages
	}
	box, ok := sizes[1]["/MediaBox"]
	if !ok {
		return nil, errors.New("zine: the first page has no size")
	}
	cw, ch := box["w"], box["h"]
	size := func(p int) (float64, float64) { return sizes[p]["/MediaBox"]["w"], sizes[p]["/MediaBox"]["h"] }

	sides := Sides(n, l)
	first := Arrange(l, o, cw, ch, sides[0], size)
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: gopdf.Rect{W: first.W, H: first.H}})
	// Import in page order; other orders draw wrong pages.
	templates := make(map[int]int, n)
	for p := 1; p <= n; p++ {
		rs := io.ReadSeeker(bytes.NewReader(src))
		templates[p] = pdf.ImportPageStream(&rs, p, "/MediaBox")
	}
	for _, side := range sides {
		pdf.AddPage()
		plan := Arrange(l, o, cw, ch, side, size)
		drawBleed(&pdf, plan, background)
		for _, b := range plan.Boxes {
			r := b.Rect
			if b.Turned {
				pdf.Rotate(180, r.X+r.W/2, r.Y+r.H/2)
			}
			pdf.UseImportedTemplate(templates[b.Page], r.X, r.Y, r.W, r.H)
			if b.Turned {
				pdf.RotateReset()
			}
		}
		drawMarks(&pdf, plan)
	}
	return pdf.GetBytesPdfReturnErr()
}

// drawBleed paints the background colour over the trim and the bleed around it.
func drawBleed(pdf *gopdf.GoPdf, p SidePlan, background string) {
	r, g, b, ok := hexRGB(background)
	if !ok || p.Bleed <= 0 {
		return
	}
	pdf.SetFillColor(r, g, b)
	pdf.RectFromUpperLeftWithStyle(p.Trim.X-p.Bleed, p.Trim.Y-p.Bleed, p.Trim.W+2*p.Bleed, p.Trim.H+2*p.Bleed, "F")
}

// drawMarks draws a pair of hairlines outside the bleed at each corner of the trim.
func drawMarks(pdf *gopdf.GoPdf, p SidePlan) {
	if !p.Marks {
		return
	}
	pdf.SetLineWidth(0.5)
	pdf.SetStrokeColor(0, 0, 0)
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
			pdf.Line(cx+sx*from, cy, cx+sx*to, cy)
			pdf.Line(cx, cy+sy*from, cx, cy+sy*to)
		}
	}
}

func hexRGB(h string) (r, g, b uint8, ok bool) {
	if len(h) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}

func pageSizes(rs *io.ReadSeeker) map[int]map[string]map[string]float64 {
	var probe gopdf.GoPdf
	probe.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	return probe.GetStreamPageSizes(rs)
}

// SheetSizes are the sizes of the pages of a PDF in points.
func SheetSizes(pdf []byte) (sizes [][2]float64, err error) {
	defer func() {
		if r := recover(); r != nil {
			sizes, err = nil, fmt.Errorf("zine: the PDF could not be read: %v", r)
		}
	}()
	rs := io.ReadSeeker(bytes.NewReader(pdf))
	m := pageSizes(&rs)
	for p := 1; p <= len(m); p++ {
		b := m[p]["/MediaBox"]
		sizes = append(sizes, [2]float64{b["w"], b["h"]})
	}
	return sizes, nil
}
