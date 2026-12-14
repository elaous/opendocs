//go:build !(js && wasm)

package zine

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/docfile"
	"github.com/elaous/gojiberry/export"
	"github.com/elaous/gojiberry/export/remote"
	"github.com/signintech/gopdf"
)

func TestSaddleStitchPadsToAMultipleOfFour(t *testing.T) {
	for _, c := range []struct{ n, want int }{{0, 0}, {1, 4}, {4, 4}, {5, 8}, {8, 8}, {9, 12}} {
		if got := Padded(c.n, SaddleStitch); got != c.want {
			t.Errorf("Padded(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestSaddleStitchSheetOrder(t *testing.T) {
	cases := []struct {
		name string
		n    int
		want []Sheet
	}{
		{"four pages, one sheet", 4, []Sheet{{Pair{4, 1}, Pair{2, 3}}}},
		{"eight pages, nested sheets", 8, []Sheet{{Pair{8, 1}, Pair{2, 7}}, {Pair{6, 3}, Pair{4, 5}}}},
		{"five pages are padded with blanks", 5, []Sheet{{Pair{0, 1}, Pair{2, 0}}, {Pair{0, 3}, Pair{4, 5}}}},
		{"one page", 1, []Sheet{{Pair{0, 1}, Pair{0, 0}}}},
		{"no pages", 0, []Sheet{}},
	}
	for _, c := range cases {
		if got := Sheets(c.n, SaddleStitch); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPerfectBoundStacksSignaturesOfFourSheets(t *testing.T) {
	got := Sheets(20, PerfectBound)
	if len(got) != 5 {
		t.Fatalf("%d sheets, want 5 (a full signature and a one-sheet one)", len(got))
	}
	want := []Sheet{{Pair{16, 1}, Pair{2, 15}}, {Pair{14, 3}, Pair{4, 13}}, {Pair{12, 5}, Pair{6, 11}}, {Pair{10, 7}, Pair{8, 9}}, {Pair{20, 17}, Pair{18, 19}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Sheets(16, PerfectBound); !reflect.DeepEqual(got, Sheets(16, SaddleStitch)) {
		t.Error("one full signature orders like a saddle-stitch booklet")
	}
	if got, want := Sheets(18, PerfectBound)[4], (Sheet{Pair{0, 17}, Pair{18, 0}}); got != want {
		t.Errorf("the short last signature pads with blanks: %v, want %v", got, want)
	}
}

func TestEveryPageIsPlacedOnce(t *testing.T) {
	for _, l := range Layouts() {
		everyPageOnce(t, l)
	}
}

func everyPageOnce(t *testing.T, l Layout) {
	t.Helper()
	for n := 1; n <= 40; n++ {
		seen := map[int]int{}
		for _, s := range Sheets(n, l) {
			for _, p := range []int{s.Front.Left, s.Front.Right, s.Back.Left, s.Back.Right} {
				seen[p]++
			}
		}
		for p := 1; p <= n; p++ {
			if seen[p] != 1 {
				t.Fatalf("%s n=%d: page %d placed %d times", l, n, p, seen[p])
			}
		}
		if blanks := seen[0]; blanks != Padded(n, l)-n {
			t.Fatalf("n=%d: %d blanks", n, blanks)
		}
	}
}

func sourcePDF(t *testing.T, pages int, w, h float64) []byte {
	t.Helper()
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: gopdf.Rect{W: w, H: h}})
	for i := 0; i < pages; i++ {
		pdf.AddPage()
		pdf.RectFromUpperLeftWithStyle(10, 10, float64(10*(i+1)), 20, "F")
	}
	b, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestImposeSidesAreTwoPagesWide(t *testing.T) {
	out, err := Impose(sourcePDF(t, 5, 300, 400), SaddleStitch)
	if err != nil {
		t.Fatal(err)
	}
	rs := io.ReadSeeker(bytes.NewReader(out))
	sizes := pageSizes(&rs)
	if len(sizes) != 4 {
		t.Fatalf("%d sides, want 4 (two sheets)", len(sizes))
	}
	for p, s := range sizes {
		if b := s["/MediaBox"]; b["w"] != 600 || b["h"] != 400 {
			t.Errorf("side %d is %vx%v, want 600x400", p, b["w"], b["h"])
		}
	}
}

func TestImposeRejectsWhatIsNotAZine(t *testing.T) {
	if _, err := Impose(sourcePDF(t, 2, 300, 400), Layout("tri-fold")); err == nil {
		t.Error("an unknown layout was imposed")
	}
	if _, err := Impose([]byte("not a pdf"), SaddleStitch); err == nil {
		t.Error("a file that is not a PDF was imposed")
	}
}

func TestHandleImposesAnExportAndReportsIt(t *testing.T) {
	doc := docfile.Document{Title: "Z", Content: docfile.FromItems([]canvas.Item{canvas.Chars{Text: "Words on a page.\n"}})}
	in, err := docfile.JSON.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := Handle(remote.OpExport, Format(SaddleStitch), in)
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("export: %v", err)
	}
	rs := io.ReadSeeker(bytes.NewReader(pdf))
	if sides := len(pageSizes(&rs)); sides != 2 {
		t.Errorf("one page imposes to %d sides, want 2", sides)
	}
	out, err := Handle(remote.OpFidelity, Format(SaddleStitch), in)
	if err != nil {
		t.Fatal(err)
	}
	var r export.Report
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range r.Losses {
		found = found || l.Feature == export.FeatPageSize
	}
	if r.Format != Format(SaddleStitch) || !found {
		t.Errorf("report: %+v", r)
	}
	if _, err := Handle(remote.OpExport, "docx", in); err != nil {
		t.Errorf("other formats go to the worker: %v", err)
	}
}

func TestFitKeepsProportionsAndCentres(t *testing.T) {
	x, y, w, h := fit(map[string]float64{"w": 400, "h": 300}, 300, 300, 400)
	if w != 300 || h != 225 || x != 300 || y != 87.5 {
		t.Errorf("fit = %v %v %v %v", x, y, w, h)
	}
	if x, y, w, h = fit(map[string]float64{"w": 150, "h": 200}, 0, 300, 400); w != 300 || h != 400 || x != 0 || y != 0 {
		t.Errorf("a half-size page scales up to the cell: %v %v %v %v", x, y, w, h)
	}
}

func TestFormatNamesRoundTrip(t *testing.T) {
	if l, ok := LayoutOf(Format(SaddleStitch)); !ok || l != SaddleStitch {
		t.Errorf("LayoutOf(Format) = %q, %v", l, ok)
	}
	for _, f := range []string{"pdf", "pdf-", "pdf-tri-fold", "docx"} {
		if _, ok := LayoutOf(f); ok {
			t.Errorf("%q is not an imposed format", f)
		}
	}
	if _, err := Handle("import", Format(SaddleStitch), nil); err == nil {
		t.Error("an imposed format cannot be imported")
	}
}

func TestPerfectBoundSignatureBoundaries(t *testing.T) {
	cases := []struct{ n, padded, sheets int }{{1, 4, 1}, {16, 16, 4}, {17, 20, 5}, {32, 32, 8}, {33, 36, 9}, {48, 48, 12}}
	for _, c := range cases {
		if got := Padded(c.n, PerfectBound); got != c.padded {
			t.Errorf("Padded(%d) = %d, want %d", c.n, got, c.padded)
		}
		sheets := Sheets(c.n, PerfectBound)
		if len(sheets) != c.sheets {
			t.Errorf("%d pages: %d sheets, want %d", c.n, len(sheets), c.sheets)
		}
		for i, s := range sheets {
			lo, hi := i/4*SignaturePages, i/4*SignaturePages+SignaturePages
			for _, p := range []int{s.Front.Left, s.Front.Right, s.Back.Left, s.Back.Right} {
				if p != 0 && (p <= lo || p > hi) {
					t.Errorf("%d pages: sheet %d carries page %d outside its signature %d-%d", c.n, i, p, lo+1, hi)
				}
			}
		}
	}
	if got := Sheets(5, PerfectBound); !reflect.DeepEqual(got, Sheets(5, SaddleStitch)) {
		t.Errorf("a lone short signature orders like a booklet: %v", got)
	}
	if got := Sheets(0, PerfectBound); !reflect.DeepEqual(got, []Sheet{}) {
		t.Errorf("no pages: %v", got)
	}
}

func TestPerfectBoundImposesEveryPage(t *testing.T) {
	out, err := Impose(sourcePDF(t, 20, 300, 400), PerfectBound)
	if err != nil {
		t.Fatal(err)
	}
	rs := io.ReadSeeker(bytes.NewReader(out))
	if sides := len(pageSizes(&rs)); sides != 10 {
		t.Errorf("%d sides, want 10 (five sheets)", sides)
	}
}
