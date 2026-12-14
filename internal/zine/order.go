// Package zine orders and imposes pages for folded print: booklets and mini zines.
package zine

// Layout is how the sheets of a zine are folded and bound.
type Layout string

const (
	SaddleStitch Layout = "saddle-stitch"
	PerfectBound Layout = "perfect-bound"
	MiniZine     Layout = "mini-zine"
)

// Pair is the two pages a side of a sheet carries, left to right. Zero is a blank page.
type Pair struct{ Left, Right int }

// Sheet is one sheet of paper: the pages of its front and of its back.
type Sheet struct{ Front, Back Pair }

// MiniZinePages is the pages on one mini zine sheet.
const MiniZinePages = 8

// Layouts lists the supported layouts in the order they were added.
func Layouts() []Layout { return []Layout{SaddleStitch, PerfectBound, MiniZine} }

// Valid reports whether l is a supported layout.
func (l Layout) Valid() bool {
	for _, k := range Layouts() {
		if k == l {
			return true
		}
	}
	return false
}

// Padded is the page count a document of n pages is padded to, with blank pages at the end.
func Padded(n int, l Layout) int {
	if n < 1 {
		return 0
	}
	if l == MiniZine {
		return (n + MiniZinePages - 1) / MiniZinePages * MiniZinePages
	}
	return (n + 3) / 4 * 4
}

// SignaturePages is the pages of a full perfect-bound signature.
const SignaturePages = 16

// Sheets orders pages 1..n on the double-sided sheets of a booklet layout, padding with blanks.
// A perfect-bound book is a stack of booklets (signatures). It returns nil for MiniZine; use Sides.
func Sheets(n int, l Layout) []Sheet {
	if l == MiniZine {
		return nil
	}
	total := Padded(n, l)
	if l != PerfectBound {
		return nested(0, total, n)
	}
	sheets := []Sheet{}
	for start := 0; start < total; start += SignaturePages {
		sheets = append(sheets, nested(start, min(SignaturePages, total-start), n)...)
	}
	return sheets
}

// nested orders size pages, from page start+1, as one booklet; pages after n are blank.
func nested(start, size, n int) []Sheet {
	page := func(p int) int {
		if p > n {
			return 0
		}
		return p
	}
	sheets := make([]Sheet, 0, size/4)
	for i := 0; i < size/4; i++ {
		sheets = append(sheets, Sheet{
			Front: Pair{page(start + size - 2*i), page(start + 2*i + 1)},
			Back:  Pair{page(start + 2*i + 2), page(start + size - 2*i - 1)},
		})
	}
	return sheets
}

// Placement puts a page (zero is blank) in a grid cell of a side; Turned means upside down.
type Placement struct {
	Page, Col, Row int
	Turned         bool
}

// Side is one printed side of a sheet: a grid of Cols by Rows cells.
type Side struct {
	Cols, Rows int
	Cells      []Placement
}

// miniGrid is a mini zine sheet, row by row. The top row is upside down.
var miniGrid = [2][4]int{{6, 5, 4, 3}, {7, 8, 1, 2}}

// Sides places pages 1..n on the printed sides of layout l, front before back.
func Sides(n int, l Layout) []Side {
	var sides []Side
	if l == MiniZine {
		for first := 0; first < Padded(n, l); first += MiniZinePages {
			s := Side{Cols: 4, Rows: 2}
			for row, pages := range miniGrid {
				for col, p := range pages {
					if p += first; p > n {
						p = 0
					}
					s.Cells = append(s.Cells, Placement{Page: p, Col: col, Row: row, Turned: row == 0})
				}
			}
			sides = append(sides, s)
		}
		return sides
	}
	for _, sh := range Sheets(n, l) {
		for _, p := range []Pair{sh.Front, sh.Back} {
			sides = append(sides, Side{Cols: 2, Rows: 1, Cells: []Placement{{Page: p.Left}, {Page: p.Right, Col: 1}}})
		}
	}
	return sides
}
