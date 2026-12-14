//go:build !(js && wasm)

package zine

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"io"
	"math"
	"reflect"
	"regexp"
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
		for _, side := range Sides(n, l) {
			for _, c := range side.Cells {
				seen[c.Page]++
			}
		}
		for p := 1; p <= n; p++ {
			if seen[p] != 1 {
				t.Fatalf("%s n=%d: page %d placed %d times", l, n, p, seen[p])
			}
		}
		if blanks := seen[0]; blanks != Padded(n, l)-n {
			t.Fatalf("%s n=%d: %d blanks", l, n, blanks)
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
	out, err := Impose(sourcePDF(t, 5, 300, 400), SaddleStitch, Options{}, "")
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
	if _, err := Impose(sourcePDF(t, 2, 300, 400), Layout("tri-fold"), Options{}, ""); err == nil {
		t.Error("an unknown layout was imposed")
	}
	if _, err := Impose([]byte("not a pdf"), SaddleStitch, Options{}, ""); err == nil {
		t.Error("a file that is not a PDF was imposed")
	}
}

func TestHandleImposesAnExportAndReportsIt(t *testing.T) {
	doc := docfile.Document{Title: "Z", Content: docfile.FromItems([]canvas.Item{canvas.Chars{Text: "Words on a page.\n"}})}
	in, err := docfile.JSON.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	req, err := json.Marshal(request{Doc: in})
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := Handle(remote.OpExport, Format(SaddleStitch), req)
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
	if _, err := Handle(remote.OpExport, Format(SaddleStitch), in); err == nil {
		t.Error("an imposed export needs the request envelope")
	}
	if _, err := Handle(remote.OpExport, "docx", in); err != nil {
		t.Errorf("other formats go to the worker: %v", err)
	}
}

func TestFitKeepsProportionsAndCentres(t *testing.T) {
	if got, want := fit(400, 300, Rect{300, 0, 300, 400}), (Rect{300, 87.5, 300, 225}); got != want {
		t.Errorf("fit = %v, want %v", got, want)
	}
	if got, want := fit(150, 200, Rect{0, 0, 300, 400}), (Rect{0, 0, 300, 400}); got != want {
		t.Errorf("a half-size page scales up to the cell: %v", got)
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
	out, err := Impose(sourcePDF(t, 20, 300, 400), PerfectBound, Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	rs := io.ReadSeeker(bytes.NewReader(out))
	if sides := len(pageSizes(&rs)); sides != 10 {
		t.Errorf("%d sides, want 10 (five sheets)", sides)
	}
}

func TestMiniZineFoldsIntoOrder(t *testing.T) {
	sides := Sides(8, MiniZine)
	if len(sides) != 1 || sides[0].Cols != 4 || sides[0].Rows != 2 {
		t.Fatalf("sides: %+v", sides)
	}
	at := map[int]Placement{}
	for _, c := range sides[0].Cells {
		at[c.Page] = c
		if c.Turned != (c.Row == 0) {
			t.Errorf("page %d: the top row alone is upside down", c.Page)
		}
	}
	adjacent := func(a, b int) bool {
		x, y := at[a], at[b]
		dc, dr := x.Col-y.Col, x.Row-y.Row
		return dc*dc+dr*dr == 1
	}
	cut := func(a, b int) bool { // the slit runs along the fold between the rows, under the two middle columns
		x, y := at[a], at[b]
		return x.Col == y.Col && x.Row != y.Row && (x.Col == 1 || x.Col == 2)
	}
	// Leaves (1,2) (3,4) (5,6) (7,8) and spine folds (2,3) (4,5) (6,7) (8,1) of the booklet.
	for _, pair := range [][2]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {2, 3}, {4, 5}, {6, 7}, {8, 1}} {
		if !adjacent(pair[0], pair[1]) || cut(pair[0], pair[1]) {
			t.Errorf("pages %d and %d must share an uncut fold", pair[0], pair[1])
		}
	}
}

func TestMiniZineMakesOneSheetForEveryEightPages(t *testing.T) {
	for _, c := range []struct{ n, padded, sides int }{{1, 8, 1}, {8, 8, 1}, {9, 16, 2}, {17, 24, 3}} {
		if got := Padded(c.n, MiniZine); got != c.padded {
			t.Errorf("Padded(%d) = %d, want %d", c.n, got, c.padded)
		}
		if got := len(Sides(c.n, MiniZine)); got != c.sides {
			t.Errorf("%d pages: %d sides, want %d", c.n, got, c.sides)
		}
	}
	second := Sides(10, MiniZine)[1]
	pages := map[int]int{}
	for _, c := range second.Cells {
		pages[c.Page]++
	}
	if pages[9] != 1 || pages[10] != 1 || pages[0] != 6 {
		t.Errorf("the second sheet holds pages 9 and 10 and six blanks: %v", pages)
	}
}

func TestMiniZineSheetIsLandscapeOnTheSamePaper(t *testing.T) {
	out, err := Impose(sourcePDF(t, 9, 300, 400), MiniZine, Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	rs := io.ReadSeeker(bytes.NewReader(out))
	sizes := pageSizes(&rs)
	if len(sizes) != 2 {
		t.Fatalf("%d sheets, want 2", len(sizes))
	}
	for p, s := range sizes {
		if b := s["/MediaBox"]; b["w"] != 400 || b["h"] != 300 {
			t.Errorf("sheet %d is %vx%v, want 400x300", p, b["w"], b["h"])
		}
	}
}

func TestMiniZineTurnsTheTopRow(t *testing.T) {
	out, err := Impose(sourcePDF(t, 8, 300, 400), MiniZine, Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	turned := bytes.Count(inflated(t, out), []byte("q\n -1.00000 "))
	if turned != 4 {
		t.Errorf("%d turned cells, want the 4 of the top row", turned)
	}
}

func TestSheetsIsForBookletsOnly(t *testing.T) {
	if got := Sheets(8, MiniZine); got != nil {
		t.Errorf("Sheets(MiniZine) = %v", got)
	}
}

func TestOptionsAreClamped(t *testing.T) {
	got := Options{BleedMM: -2, GutterMM: 99, CropMarks: true}.Normalized()
	if got.BleedMM != 0 || got.GutterMM != MaxGutterMM || !got.CropMarks {
		t.Errorf("Normalized = %+v", got)
	}
}

func TestBookletSheetGrowsByTheBleedAndMarks(t *testing.T) {
	side := Sides(4, SaddleStitch)[0]
	plain := Arrange(SaddleStitch, Options{}, 300, 400, side, nil)
	if plain.W != 600 || plain.H != 400 || plain.Trim != (Rect{0, 0, 600, 400}) {
		t.Fatalf("plain sheet: %+v", plain)
	}
	o := Options{BleedMM: 3, CropMarks: true}
	m := 3*ptPerMM + markGap + markLen
	got := Arrange(SaddleStitch, o, 300, 400, side, nil)
	if got.W != 600+2*m || got.H != 400+2*m || got.Trim != (Rect{m, m, 600, 400}) {
		t.Errorf("sheet with bleed and marks: %+v, margin %v", got, m)
	}
}

func TestMiniZineKeepsItsPaperWhateverTheMargin(t *testing.T) {
	side := Sides(8, MiniZine)[0]
	got := Arrange(MiniZine, Options{BleedMM: 3, CropMarks: true}, 300, 400, side, nil)
	if got.W != 400 || got.H != 300 || got.Trim.W >= 400 || got.Trim.X <= 0 {
		t.Errorf("%+v", got)
	}
}

func TestTheInnerMarginIsKeptBesideTheFold(t *testing.T) {
	side := Sides(4, SaddleStitch)[0] // 4 | 1: 4 is bound on its right, 1 on its left
	g := 10 * ptPerMM
	plain := Arrange(SaddleStitch, Options{}, 300, 400, side, nil)
	got := Arrange(SaddleStitch, Options{GutterMM: 10}, 300, 400, side, nil)
	left, right := got.Boxes[0], got.Boxes[1]
	if left.Page != 4 || right.Page != 1 {
		t.Fatalf("boxes: %+v", got.Boxes)
	}
	if left.Rect.X+left.Rect.W > 300-g+1e-6 {
		t.Errorf("page 4 reaches into the gutter: %+v", left.Rect)
	}
	if right.Rect.X < 300+g-1e-6 {
		t.Errorf("page 1 reaches into the gutter: %+v", right.Rect)
	}
	if left.Rect.W >= plain.Boxes[0].Rect.W {
		t.Error("the page shrinks to make room")
	}
}

func TestTheInnerMarginIsBesideTheFoldOfEveryMiniZinePage(t *testing.T) {
	side := Sides(8, MiniZine)[0]
	want := map[int]edge{1: edgeLeft, 2: edgeTop, 3: edgeBottom, 4: edgeLeft, 5: edgeRight, 6: edgeBottom, 7: edgeTop, 8: edgeRight}
	for _, c := range side.Cells {
		if got := spineEdge(side, c); got != want[c.Page] {
			t.Errorf("page %d: edge %v, want %v", c.Page, got, want[c.Page])
		}
	}
}

func TestTheInnerMarginMovesPagesAwayFromTheirFolds(t *testing.T) {
	side := Sides(8, MiniZine)[0]
	plain := Arrange(MiniZine, Options{}, 300, 400, side, nil)
	got := Arrange(MiniZine, Options{GutterMM: 5}, 300, 400, side, nil)
	rect := func(p SidePlan, page int) Rect {
		for _, b := range p.Boxes {
			if b.Page == page {
				return b.Rect
			}
		}
		t.Fatalf("page %d missing", page)
		return Rect{}
	}
	// Page 2 faces page 3 above it, so it keeps its top edge clear; page 5 faces 4 on its right.
	if g, p := rect(got, 2), rect(plain, 2); g.Y <= p.Y || g.X+g.W > p.X+p.W+1e-6 {
		t.Errorf("page 2: %v vs %v", g, p)
	}
	if g, p := rect(got, 5), rect(plain, 5); g.X+g.W >= p.X+p.W || g.X < p.X-1e-6 {
		t.Errorf("page 5: %v vs %v", g, p)
	}
}

func TestExtremeOptionsLeaveRoomForThePages(t *testing.T) {
	o := Options{BleedMM: 10, GutterMM: 30, CropMarks: true}
	for _, l := range Layouts() {
		for _, side := range Sides(16, l) {
			p := Arrange(l, o, 60, 80, side, nil)
			if p.Trim.W <= 0 || p.Trim.H <= 0 {
				t.Fatalf("%s: trim %+v", l, p.Trim)
			}
			for _, b := range p.Boxes {
				if b.Rect.W <= 0 || b.Rect.H <= 0 {
					t.Fatalf("%s: page %d has box %+v", l, b.Page, b.Rect)
				}
			}
		}
	}
	if got := (Options{BleedMM: math.NaN(), GutterMM: math.NaN()}).Normalized(); got.BleedMM != 0 || got.GutterMM != 0 {
		t.Errorf("NaN options: %+v", got)
	}
}

func TestHandleRejectsABadRequestAndAppliesTheOptions(t *testing.T) {
	doc := docfile.Document{Title: "Z", Content: docfile.FromItems([]canvas.Item{canvas.Chars{Text: "Words.\n"}})}
	in, err := docfile.JSON.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]byte{"not JSON": []byte("{"), "no document": []byte(`{"options":{}}`)} {
		if _, err := Handle(remote.OpExport, Format(SaddleStitch), bad); err == nil {
			t.Errorf("%s: the request was accepted", name)
		}
	}
	size := func(o Options) float64 {
		req, _ := json.Marshal(request{o, in})
		pdf, err := Handle(remote.OpExport, Format(SaddleStitch), req)
		if err != nil {
			t.Fatal(err)
		}
		sizes, err := SheetSizes(pdf)
		if err != nil || len(sizes) == 0 {
			t.Fatalf("%v %v", sizes, err)
		}
		return sizes[0][0]
	}
	if plain, marked := size(Options{}), size(Options{CropMarks: true}); marked <= plain {
		t.Errorf("crop marks did not reach the export: %v vs %v", plain, marked)
	}
}

func inflated(t *testing.T, pdf []byte) []byte {
	t.Helper()
	var all []byte
	for _, m := range regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`).FindAllSubmatch(pdf, -1) {
		if zr, err := zlib.NewReader(bytes.NewReader(m[1])); err == nil {
			data, _ := io.ReadAll(zr)
			all = append(all, data...)
		}
	}
	return all
}

func TestCropMarksAreDrawnAtTheFourCornersOfEachSide(t *testing.T) {
	src := sourcePDF(t, 4, 300, 400)
	with, err := Impose(src, SaddleStitch, Options{CropMarks: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	without, err := Impose(src, SaddleStitch, Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	lines := func(pdf []byte) int {
		return bytes.Count(inflated(t, pdf), []byte(" l\n")) + bytes.Count(inflated(t, pdf), []byte(" l "))
	}
	if lines(without) != 0 || lines(with) != 2*8 {
		t.Errorf("hairlines: %d without marks, %d with; want 0 and 16 (two sides, eight lines)", lines(without), lines(with))
	}
	sizes, err := SheetSizes(with)
	if err != nil || len(sizes) != 2 {
		t.Fatalf("%v %v", sizes, err)
	}
	m := markGap + markLen
	if math.Abs(sizes[0][0]-(600+2*m)) > 0.01 || math.Abs(sizes[0][1]-(400+2*m)) > 0.01 {
		t.Errorf("sheet %v, want %v x %v", sizes[0], 600+2*m, 400+2*m)
	}
}

func TestBleedCarriesTheBackgroundColourPastTheTrim(t *testing.T) {
	src := sourcePDF(t, 4, 300, 400)
	with, err := Impose(src, SaddleStitch, Options{BleedMM: 3}, "112233")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(inflated(t, with), []byte("0.067 0.133 0.200 rg")) {
		t.Errorf("no fill in the background colour:\n%s", inflated(t, with)[:min(400, len(inflated(t, with)))])
	}
	white, _ := Impose(src, SaddleStitch, Options{BleedMM: 3}, "")
	if bytes.Contains(inflated(t, white), []byte(" rg\nq\n0.00")) {
		t.Error("a fill without a background colour")
	}
}

func TestThemeBackgroundReadsTheDocumentColour(t *testing.T) {
	for css, want := range map[string]string{
		":root{--gj-color-text:#111111;--gj-color-background:#1a2B3c;}": "1A2B3C",
		":root{--gj-color-background:#abc;}":                            "AABBCC",
		":root{--gj-color-background:rgb(1,2,3);}":                      "",
		"": "",
	} {
		if got := themeBackground(css); got != want {
			t.Errorf("themeBackground(%q) = %q, want %q", css, got, want)
		}
	}
}

func TestPreviewMatchesTheImposedSides(t *testing.T) {
	shown, total := Preview(8, SaddleStitch, Options{}, 300, 400)
	if total != 4 || len(shown) != 4 {
		t.Fatalf("%d sides shown of %d, want 4 of 4", len(shown), total)
	}
	first := shown[0]
	if first.Aspect != 400.0/600 || len(first.Boxes) != 2 || first.Boxes[0].Page != 8 || first.Boxes[1].Page != 1 {
		t.Errorf("first side: %+v", first)
	}
	if first.Boxes[0].Rect != (PercentRect{0, 0, 50, 100}) || first.Boxes[1].Rect != (PercentRect{50, 0, 50, 100}) {
		t.Errorf("boxes: %+v", first.Boxes)
	}
	mini, _ := Preview(8, MiniZine, Options{}, 300, 400)
	turned := 0
	for _, b := range mini[0].Boxes {
		if b.Turned {
			turned++
		}
	}
	if len(mini) != 1 || len(mini[0].Boxes) != 8 || turned != 4 || mini[0].Aspect != 0.75 {
		t.Errorf("mini zine: %+v", mini)
	}
}

func TestPreviewShowsTheOptionsInsideTheSheet(t *testing.T) {
	o := Options{BleedMM: 3, GutterMM: 6, CropMarks: true}
	shown, _ := Preview(8, PerfectBound, o, 300, 400)
	s := shown[0]
	if len(s.Marks) != 8 {
		t.Errorf("%d marks, want 8", len(s.Marks))
	}
	inside := func(r PercentRect) bool {
		return r.X >= -1e-9 && r.Y >= -1e-9 && r.X+r.W <= 100+1e-9 && r.Y+r.H <= 100+1e-9
	}
	for _, r := range append([]PercentRect{s.Trim, s.Bleed}, s.Marks...) {
		if !inside(r) {
			t.Errorf("%+v is outside the sheet", r)
		}
	}
	if s.Bleed.X >= s.Trim.X || s.Bleed.W <= s.Trim.W {
		t.Errorf("the bleed surrounds the trim: %+v vs %+v", s.Bleed, s.Trim)
	}
}

func TestPreviewCapsTheSidesAndRefusesNonsense(t *testing.T) {
	shown, total := Preview(100, SaddleStitch, Options{}, 300, 400)
	if len(shown) != PreviewMaxSides || total != 50 {
		t.Errorf("%d shown of %d, want %d of 50", len(shown), total, PreviewMaxSides)
	}
	if s, n := Preview(0, SaddleStitch, Options{}, 300, 400); s != nil || n != 0 {
		t.Error("an empty document has no sides")
	}
	if s, _ := Preview(4, Layout("tri-fold"), Options{}, 300, 400); s != nil {
		t.Error("an unknown layout has no preview")
	}
}
