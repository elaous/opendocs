package zine

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/signintech/gopdf"
)

var errNoPages = errors.New("zine: the document has no pages")

// Impose rearranges the pages of a PDF onto the sides of sheets, so that printing the result
// double-sided and folding it gives the zine. Every cell is the size of the first page.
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

	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: gopdf.Rect{W: cw * 2, H: ch}})
	templates := make(map[int]int, n)
	template := func(p int) int {
		if t, ok := templates[p]; ok {
			return t
		}
		rs := io.ReadSeeker(bytes.NewReader(src))
		t := pdf.ImportPageStream(&rs, p, "/MediaBox")
		templates[p] = t
		return t
	}
	side := func(p Pair) {
		pdf.AddPage()
		for i, p := range []int{p.Left, p.Right} {
			if p == 0 {
				continue
			}
			pdf.UseImportedTemplate(template(p), float64(i)*cw, 0, cw, ch)
		}
	}
	for _, s := range Sheets(n, l) {
		side(s.Front)
		side(s.Back)
	}
	return pdf.GetBytesPdfReturnErr()
}

func pageSizes(rs *io.ReadSeeker) map[int]map[string]map[string]float64 {
	var probe gopdf.GoPdf
	probe.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	return probe.GetStreamPageSizes(rs)
}
