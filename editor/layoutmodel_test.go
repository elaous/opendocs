package main

import (
	"fmt"
	"strings"
	"testing"
)

// px formats a font size exactly the way fontFor's own fmt.Sprintf
// does ("%g"), so a test can check a specific size actually appears in
// the CSS font string rather than reimplementing float formatting.
func px(size float64) string {
	return fmt.Sprintf("%g", size)
}

func TestFontForHeadingsAreBiggerAndAlwaysBold(t *testing.T) {
	plain := fontFor(BlockParagraph, normalStyle(), charFormat{})
	if strings.Contains(plain, "bold") {
		t.Fatalf("fontFor(paragraph, Normal, {}) = %q, should not be bold", plain)
	}

	h1 := fontFor(BlockHeading1, builtinStyles["Heading 1"], charFormat{})
	if !strings.Contains(h1, "bold") {
		t.Fatalf("fontFor(heading1, Heading 1, {}) = %q, headings are always bold even with no explicit Bold format", h1)
	}
	if !strings.Contains(h1, px(fontSize*1.6)) {
		t.Fatalf("fontFor(heading1, Heading 1, {}) = %q, want it sized at fontSize*1.6 (%v)", h1, fontSize*1.6)
	}

	h2 := fontFor(BlockHeading2, builtinStyles["Heading 2"], charFormat{})
	if !strings.Contains(h2, px(fontSize*1.35)) {
		t.Fatalf("fontFor(heading2, Heading 2, {}) = %q, want it sized at fontSize*1.35 (%v)", h2, fontSize*1.35)
	}

	h3 := fontFor(BlockHeading3, builtinStyles["Heading 3"], charFormat{})
	if !strings.Contains(h3, px(fontSize*1.15)) {
		t.Fatalf("fontFor(heading3, Heading 3, {}) = %q, want it sized at fontSize*1.15 (%v)", h3, fontSize*1.15)
	}
}

func TestFontForQuoteIsAlwaysItalicCodeIsMonospace(t *testing.T) {
	// BlockQuote's italic and BlockCode's monospace are Kind-intrinsic
	// quirks that apply regardless of the style in effect -- Normal here
	// to prove neither depends on the style carrying Italic itself.
	quote := fontFor(BlockQuote, normalStyle(), charFormat{})
	if !strings.Contains(quote, "italic") {
		t.Fatalf("fontFor(quote, Normal, {}) = %q, quotes are always italic even with no explicit Italic format", quote)
	}
	code := fontFor(BlockCode, normalStyle(), charFormat{})
	if !strings.Contains(code, "monospace") {
		t.Fatalf("fontFor(code, Normal, {}) = %q, want the monospace family", code)
	}
}

func TestFontForCharFormatOverridesAndSuperscriptShrinks(t *testing.T) {
	bold := fontFor(BlockParagraph, normalStyle(), charFormat{Bold: true})
	if !strings.Contains(bold, "bold") {
		t.Fatalf("fontFor(paragraph, Normal, {Bold: true}) = %q, want bold", bold)
	}
	italic := fontFor(BlockParagraph, normalStyle(), charFormat{Italic: true})
	if !strings.Contains(italic, "italic") {
		t.Fatalf("fontFor(paragraph, Normal, {Italic: true}) = %q, want italic", italic)
	}
	sup := fontFor(BlockParagraph, normalStyle(), charFormat{Superscript: true})
	if !strings.Contains(sup, px(fontSize*0.65)) {
		t.Fatalf("fontFor(paragraph, Normal, {Superscript: true}) = %q, want shrunk to fontSize*0.65 (%v) so layout reserves the narrower width a smaller glyph needs", sup, fontSize*0.65)
	}
}

func TestFontForStyleBoldItalicSizeCascade(t *testing.T) {
	// A style carrying its own Bold/Italic/FontSizeMultiplier (as a
	// custom style might, independent of any built-in) should cascade
	// into the font string exactly as a heading's built-in values do.
	custom := Style{FontSizeMultiplier: 2, Bold: true, Italic: true}
	got := fontFor(BlockParagraph, custom, charFormat{})
	if !strings.Contains(got, "bold") || !strings.Contains(got, "italic") {
		t.Fatalf("fontFor(paragraph, custom{Bold,Italic}, {}) = %q, want both bold and italic", got)
	}
	if !strings.Contains(got, px(fontSize*2)) {
		t.Fatalf("fontFor(paragraph, custom{FontSizeMultiplier:2}, {}) = %q, want sized at fontSize*2 (%v)", got, fontSize*2)
	}
}

func TestResolveZoomFixedLeavesCurrentUnchanged(t *testing.T) {
	if got := resolveZoom(zoomFixed, 0.5, 900, 700, 816, 1056); got != 0.5 {
		t.Fatalf("resolveZoom(zoomFixed, 0.5, ...) = %v, want 0.5 unchanged", got)
	}
}

func TestResolveZoomFitWidthDividesAvailableByPageWidth(t *testing.T) {
	if got, want := resolveZoom(zoomFitWidth, 1, 408, 700, 816, 1056), 0.5; got != want {
		t.Fatalf("resolveZoom(zoomFitWidth, avail=408, pageW=816) = %v, want %v", got, want)
	}
}

func TestResolveZoomFitHeightDividesAvailableByPageHeight(t *testing.T) {
	if got, want := resolveZoom(zoomFitHeight, 1, 900, 528, 816, 1056), 0.5; got != want {
		t.Fatalf("resolveZoom(zoomFitHeight, avail=528, pageH=1056) = %v, want %v", got, want)
	}
}

func TestResolveZoomFitWidthFallsBackToCurrentWithNoAvailableWidth(t *testing.T) {
	// Before the DOM has laid out at all, Body().ClientWidth() can
	// report 0 -- resolveZoom must not divide by (or into) that and
	// produce a zero/degenerate zoom.
	if got := resolveZoom(zoomFitWidth, 1, 0, 700, 816, 1056); got != 1 {
		t.Fatalf("resolveZoom(zoomFitWidth, avail=0) = %v, want current (1) unchanged", got)
	}
}

func TestResolveZoomIgnoresPageDimensionOfZero(t *testing.T) {
	if got := resolveZoom(zoomFitWidth, 1, 900, 700, 0, 1056); got != 1 {
		t.Fatalf("resolveZoom(zoomFitWidth, pageW=0) = %v, want current unchanged, not a divide-by-zero result", got)
	}
	if got := resolveZoom(zoomFitHeight, 1, 900, 700, 816, 0); got != 1 {
		t.Fatalf("resolveZoom(zoomFitHeight, pageH=0) = %v, want current unchanged, not a divide-by-zero result", got)
	}
}

func TestFontForStyleFontFamilyCascade(t *testing.T) {
	// A style's own FontFamily wins over the plain sans-serif default
	// and BlockCode's monospace, but a character's explicit override
	// still wins over the style.
	styled := Style{FontSizeMultiplier: 1, FontFamily: "Lora"}
	got := fontFor(BlockParagraph, styled, charFormat{})
	if !strings.Contains(got, "Lora") {
		t.Fatalf("fontFor(paragraph, style{FontFamily:Lora}, {}) = %q, want it to include the style's own family", got)
	}

	gotCode := fontFor(BlockCode, styled, charFormat{})
	if !strings.Contains(gotCode, "Lora") || strings.Contains(gotCode, "monospace") {
		t.Fatalf("fontFor(code, style{FontFamily:Lora}, {}) = %q, want the style's family to win over BlockCode's own monospace default", gotCode)
	}

	overridden := fontFor(BlockParagraph, styled, charFormat{FontFamily: "monospace"})
	if !strings.Contains(overridden, "monospace") || strings.Contains(overridden, "Lora") {
		t.Fatalf("fontFor(paragraph, style{FontFamily:Lora}, {FontFamily:monospace}) = %q, want the character's own explicit override to win over the style", overridden)
	}

	plain := fontFor(BlockParagraph, normalStyle(), charFormat{})
	if strings.Contains(plain, "Lora") {
		t.Fatalf("fontFor(paragraph, Normal, {}) = %q, want no family leaking in from an unrelated style", plain)
	}
}

func TestGutterIndentForReservesGutterSpaceForListsQuoteCode(t *testing.T) {
	cases := map[BlockKind]float64{
		BlockParagraph:    0,
		BlockHeading1:     0,
		BlockBulletItem:   20,
		BlockNumberedItem: 20,
		BlockQuote:        16,
		BlockCode:         8,
	}
	for kind, want := range cases {
		if got := gutterIndentFor(kind); got != want {
			t.Fatalf("gutterIndentFor(%v) = %v, want %v", kind, got, want)
		}
	}
}

func TestIndentForAddsStyleIndentExtraOnTopOfGutter(t *testing.T) {
	if got, want := indentFor(BlockParagraph, normalStyle()), 0.0; got != want {
		t.Fatalf("indentFor(paragraph, Normal) = %v, want %v", got, want)
	}
	styled := Style{IndentExtra: 30}
	if got, want := indentFor(BlockParagraph, styled), 30.0; got != want {
		t.Fatalf("indentFor(paragraph, {IndentExtra: 30}) = %v, want %v (no gutter reservation to add to)", got, want)
	}
	if got, want := indentFor(BlockQuote, styled), 16.0+30.0; got != want {
		t.Fatalf("indentFor(quote, {IndentExtra: 30}) = %v, want %v (quote's own 16 gutter + style's 30)", got, want)
	}
}

func TestLineHeightForScalesByStyleMultiplier(t *testing.T) {
	for _, name := range []string{"Normal", "Heading 1", "Heading 2", "Heading 3"} {
		style := builtinStyles[name]
		if got, want := lineHeightFor(style), lineHeight*style.LineHeightMultiplier; got != want {
			t.Fatalf("lineHeightFor(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestPageTopIncreasesByPageHeightPlusGap(t *testing.T) {
	d := newDocument()
	_, h := d.pageDimensions()
	if got, want := d.pageTop(0), 0.0; got != want {
		t.Fatalf("pageTop(0) = %v, want %v", got, want)
	}
	if got, want := d.pageTop(1), h+pageGap; got != want {
		t.Fatalf("pageTop(1) = %v, want %v", got, want)
	}
	if got, want := d.pageTop(2), 2*(h+pageGap); got != want {
		t.Fatalf("pageTop(2) = %v, want %v", got, want)
	}
}

func TestPageContentBottomStaysWithinThePage(t *testing.T) {
	d := newDocument()
	_, h := d.pageDimensions()
	got := d.pageContentBottom(0)
	want := h - pageMarginBottom
	if got != want {
		t.Fatalf("pageContentBottom(0) = %v, want %v", got, want)
	}
	// Always strictly less than the next page's own top, so content
	// never lays out into the gap between two pages.
	if got >= d.pageTop(1) {
		t.Fatalf("pageContentBottom(0) = %v should be before pageTop(1) = %v", got, d.pageTop(1))
	}
}

func TestPagesSpanningCoversTheVisibleRange(t *testing.T) {
	d := newDocument()
	_, h := d.pageDimensions()
	// Scrolled to the very top, a short viewport: only page 0 visible.
	first, last := d.pagesSpanning(0, 400)
	if first != 0 || last != 0 {
		t.Fatalf("pagesSpanning(0, 400) = (%d, %d), want (0, 0)", first, last)
	}

	// Scrolled past page 0 entirely, viewport spanning into page 2.
	first, last = d.pagesSpanning(d.pageTop(1)+10, h+pageGap+50)
	if first != 1 || last != 2 {
		t.Fatalf("pagesSpanning(pageTop(1)+10, ...) = (%d, %d), want (1, 2)", first, last)
	}
}

func TestColumnLeftDegeneratesToLeftMarginForOneColumn(t *testing.T) {
	d := newDocument()
	w, _ := d.pageDimensions()
	if got, want := d.columnLeft(1, 0), leftMargin; got != want {
		t.Fatalf("columnLeft(1, 0) = %v, want %v (single-column documents must lay out exactly as before columns existed)", got, want)
	}
	if got, want := d.columnContentWidth(1), w-leftMargin-pageMarginRight; got != want {
		t.Fatalf("columnContentWidth(1) = %v, want %v", got, want)
	}
}

func TestColumnLeftSpacesColumnsWithGapBetween(t *testing.T) {
	d := newDocument()
	pw, _ := d.pageDimensions()
	n := 3
	w := d.columnContentWidth(n)
	for c := 0; c < n; c++ {
		want := leftMargin + float64(c)*(w+columnGap)
		if got := d.columnLeft(n, c); got != want {
			t.Fatalf("columnLeft(%d, %d) = %v, want %v", n, c, got, want)
		}
	}
	// Every column, plus the gaps between them, must fit exactly within
	// the page's own content width -- no column bleeds into the right
	// margin or overlaps its neighbor.
	lastColumnRight := d.columnLeft(n, n-1) + w
	wantRight := pw - pageMarginRight
	if lastColumnRight != wantRight {
		t.Fatalf("last column's right edge = %v, want %v (pageWidth - pageMarginRight)", lastColumnRight, wantRight)
	}
}

func TestPageForYMatchesPageTop(t *testing.T) {
	d := newDocument()
	if got, want := d.pageForY(0), 0; got != want {
		t.Fatalf("pageForY(0) = %d, want %d", got, want)
	}
	if got, want := d.pageForY(d.pageTop(2)+10), 2; got != want {
		t.Fatalf("pageForY(pageTop(2)+10) = %d, want %d", got, want)
	}
}

// TestHitTestBreaksYTiesByX simulates two side-by-side columns sharing
// the same Y range -- column count is a per-block property now (see
// blocks.go's BlockMeta.ColumnCount), so there's no single page-wide
// count hitTest's caller could resolve a click's X against ahead of
// time the way pageForY resolves the page. hitTest must instead
// disambiguate a same-Y click using the actual character positions
// already computed for it.
func TestHitTestBreaksYTiesByX(t *testing.T) {
	d := newDocument()
	n := 3
	col0Left, col1Left, col2Left := d.columnLeft(n, 0), d.columnLeft(n, 1), d.columnLeft(n, 2)
	lay := &layout{Chars: []charLayout{
		{X: col0Left, Y: 100, Line: 0, Page: 0, Column: 0},
		{X: col1Left, Y: 100, Line: 1, Page: 0, Column: 1},
		{X: col2Left, Y: 100, Line: 2, Page: 0, Column: 2},
	}}

	for _, tc := range []struct {
		clickX   float64
		wantChar int
	}{
		{col0Left + 2, 0},
		{col1Left + 2, 1},
		{col2Left + 2, 2},
	} {
		if got := hitTest(lay, 0, tc.clickX, 100); got != tc.wantChar {
			t.Fatalf("hitTest(clickX=%v, clickY=100) = %d, want %d (nearest column's character, despite every column sharing Y=100)", tc.clickX, got, tc.wantChar)
		}
	}
}

func TestPageAtIsAlwaysZeroWhilePageless(t *testing.T) {
	d := newTestDoc("x")
	_, h := d.pageDimensions()
	deepY := h*3 + 100 // well into what paged view would call page 3

	if got, want := d.pageAt(deepY), d.pageForY(deepY); got != want {
		t.Fatalf("paged pageAt(%v) = %d, want pageForY's %d", deepY, got, want)
	}
	d.Pageless = true
	if got := d.pageAt(deepY); got != 0 {
		t.Fatalf("pageless pageAt(%v) = %d, want 0 (one endless page)", deepY, got)
	}
}

func TestPageDimensionsDefaultsToLetter(t *testing.T) {
	d := newDocument()
	w, h := d.pageDimensions()
	if want := pageSizePresets[pageSizeLetter]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions() on a fresh document = %vx%v, want Letter %vx%v", w, h, want[0], want[1])
	}
}

func TestPageDimensionsResolvesA4AndCustom(t *testing.T) {
	d := newDocument()
	d.PageSize = "a4"
	w, h := d.pageDimensions()
	if want := pageSizePresets[pageSizeA4]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions(a4) = %vx%v, want %vx%v", w, h, want[0], want[1])
	}

	d.PageSize = "custom"
	d.PageW, d.PageH = 500, 700
	if w, h := d.pageDimensions(); w != 500 || h != 700 {
		t.Fatalf("pageDimensions(custom, 500x700) = %vx%v, want 500x700", w, h)
	}
}

func TestPageDimensionsCustomFallsBackToLetterWhenUnset(t *testing.T) {
	d := newDocument()
	d.PageSize = "custom" // PageW/PageH never set -- degenerate 0x0 must not happen
	w, h := d.pageDimensions()
	if want := pageSizePresets[pageSizeLetter]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions(custom, unset dims) = %vx%v, want the Letter fallback %vx%v", w, h, want[0], want[1])
	}
}

func TestParsePageSizeNameDegradesUnrecognizedToLetter(t *testing.T) {
	for _, s := range []string{"letter", ""} {
		if got := parsePageSizeName(s); got != pageSizeLetter {
			t.Fatalf("parsePageSizeName(%q) = %v, want letter", s, got)
		}
	}
	if got := parsePageSizeName("a4"); got != pageSizeA4 {
		t.Fatalf("parsePageSizeName(a4) = %v, want a4", got)
	}
	if got := parsePageSizeName("custom"); got != pageSizeCustom {
		t.Fatalf("parsePageSizeName(custom) = %v, want custom", got)
	}
	if got := parsePageSizeName("bogus"); got != pageSizeLetter {
		t.Fatalf("parsePageSizeName(bogus) = %v, want the Letter fallback", got)
	}
}
