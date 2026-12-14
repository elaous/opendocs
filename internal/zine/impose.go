package zine

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/signintech/gopdf"
)

var errNoPages = errors.New("zine: the document has no pages")

// Impose places the pages of a PDF on the sides of sheets, in the order l folds into.
func Impose(src []byte, l Layout) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("zine: the PDF could not be read: %v", r)
		}
	}()
	if !l.Valid() {
		return nil, fmt.Errorf("zine: unknown layout %q", l)
	}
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

	sheetW, sheetH := sheetSize(l, cw, ch)
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: gopdf.Rect{W: sheetW, H: sheetH}})
	// Import in page order; other orders draw wrong pages.
	templates := make(map[int]int, n)
	for p := 1; p <= n; p++ {
		rs := io.ReadSeeker(bytes.NewReader(src))
		templates[p] = pdf.ImportPageStream(&rs, p, "/MediaBox")
	}
	for _, side := range Sides(n, l) {
		pdf.AddPage()
		cellW, cellH := sheetW/float64(side.Cols), sheetH/float64(side.Rows)
		for _, c := range side.Cells {
			if c.Page == 0 {
				continue
			}
			x0, y0 := float64(c.Col)*cellW, float64(c.Row)*cellH
			x, y, w, h := fit(sizes[c.Page]["/MediaBox"], x0, y0, cellW, cellH)
			if c.Turned {
				pdf.Rotate(180, x0+cellW/2, y0+cellH/2)
			}
			pdf.UseImportedTemplate(templates[c.Page], x, y, w, h)
			if c.Turned {
				pdf.RotateReset()
			}
		}
	}
	return pdf.GetBytesPdfReturnErr()
}

func pageSizes(rs *io.ReadSeeker) map[int]map[string]map[string]float64 {
	var probe gopdf.GoPdf
	probe.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	return probe.GetStreamPageSizes(rs)
}

// sheetSize is the sheet for pages of cw by ch: two-up for booklets, landscape paper for a mini zine.
func sheetSize(l Layout, cw, ch float64) (w, h float64) {
	if l == MiniZine {
		return max(cw, ch), min(cw, ch)
	}
	return cw * 2, ch
}

// fit scales a page to fill the cell at x, y, keeping proportions, centred.
func fit(page map[string]float64, x, y, cw, ch float64) (px, py, w, h float64) {
	pw, ph := page["w"], page["h"]
	if pw <= 0 || ph <= 0 {
		return x, y, cw, ch
	}
	scale := min(cw/pw, ch/ph)
	w, h = pw*scale, ph*scale
	return x + (cw-w)/2, y + (ch-h)/2, w, h
}
