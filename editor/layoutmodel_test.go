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
	plain := fontFor(BlockParagraph, charFormat{})
	if strings.Contains(plain, "bold") {
		t.Fatalf("fontFor(paragraph, {}) = %q, should not be bold", plain)
	}

	h1 := fontFor(BlockHeading1, charFormat{})
	if !strings.Contains(h1, "bold") {
		t.Fatalf("fontFor(heading1, {}) = %q, headings are always bold even with no explicit Bold format", h1)
	}
	if !strings.Contains(h1, px(fontSize*1.6)) {
		t.Fatalf("fontFor(heading1, {}) = %q, want it sized at fontSize*1.6 (%v)", h1, fontSize*1.6)
	}

	h2 := fontFor(BlockHeading2, charFormat{})
	if !strings.Contains(h2, px(fontSize*1.35)) {
		t.Fatalf("fontFor(heading2, {}) = %q, want it sized at fontSize*1.35 (%v)", h2, fontSize*1.35)
	}

	h3 := fontFor(BlockHeading3, charFormat{})
	if !strings.Contains(h3, px(fontSize*1.15)) {
		t.Fatalf("fontFor(heading3, {}) = %q, want it sized at fontSize*1.15 (%v)", h3, fontSize*1.15)
	}
}

func TestFontForQuoteIsAlwaysItalicCodeIsMonospace(t *testing.T) {
	quote := fontFor(BlockQuote, charFormat{})
	if !strings.Contains(quote, "italic") {
		t.Fatalf("fontFor(quote, {}) = %q, quotes are always italic even with no explicit Italic format", quote)
	}
	code := fontFor(BlockCode, charFormat{})
	if !strings.Contains(code, "monospace") {
		t.Fatalf("fontFor(code, {}) = %q, want the monospace family", code)
	}
}

func TestFontForCharFormatOverridesAndSuperscriptShrinks(t *testing.T) {
	bold := fontFor(BlockParagraph, charFormat{Bold: true})
	if !strings.Contains(bold, "bold") {
		t.Fatalf("fontFor(paragraph, {Bold: true}) = %q, want bold", bold)
	}
	italic := fontFor(BlockParagraph, charFormat{Italic: true})
	if !strings.Contains(italic, "italic") {
		t.Fatalf("fontFor(paragraph, {Italic: true}) = %q, want italic", italic)
	}
	sup := fontFor(BlockParagraph, charFormat{Superscript: true})
	if !strings.Contains(sup, px(fontSize*0.65)) {
		t.Fatalf("fontFor(paragraph, {Superscript: true}) = %q, want shrunk to fontSize*0.65 (%v) so layout reserves the narrower width a smaller glyph needs", sup, fontSize*0.65)
	}
}

func TestIndentForReservesGutterSpaceForListsQuoteCode(t *testing.T) {
	cases := map[BlockKind]float64{
		BlockParagraph:    0,
		BlockHeading1:     0,
		BlockBulletItem:   20,
		BlockNumberedItem: 20,
		BlockQuote:        16,
		BlockCode:         8,
	}
	for kind, want := range cases {
		if got := indentFor(kind); got != want {
			t.Fatalf("indentFor(%v) = %v, want %v", kind, got, want)
		}
	}
}

func TestLineHeightForHeadingsAreTallerThanPlainText(t *testing.T) {
	cases := map[BlockKind]float64{
		BlockParagraph:  lineHeight,
		BlockBulletItem: lineHeight,
		BlockHeading1:   lineHeight * 1.6,
		BlockHeading2:   lineHeight * 1.35,
		BlockHeading3:   lineHeight * 1.15,
	}
	for kind, want := range cases {
		if got := lineHeightFor(kind); got != want {
			t.Fatalf("lineHeightFor(%v) = %v, want %v", kind, got, want)
		}
	}
}

func TestPageTopIncreasesByPageHeightPlusGap(t *testing.T) {
	if got, want := pageTop(0), 0.0; got != want {
		t.Fatalf("pageTop(0) = %v, want %v", got, want)
	}
	if got, want := pageTop(1), pageHeight+pageGap; got != want {
		t.Fatalf("pageTop(1) = %v, want %v", got, want)
	}
	if got, want := pageTop(2), 2*(pageHeight+pageGap); got != want {
		t.Fatalf("pageTop(2) = %v, want %v", got, want)
	}
}

func TestPageContentBottomStaysWithinThePage(t *testing.T) {
	got := pageContentBottom(0)
	want := pageHeight - pageMarginBottom
	if got != want {
		t.Fatalf("pageContentBottom(0) = %v, want %v", got, want)
	}
	// Always strictly less than the next page's own top, so content
	// never lays out into the gap between two pages.
	if got >= pageTop(1) {
		t.Fatalf("pageContentBottom(0) = %v should be before pageTop(1) = %v", got, pageTop(1))
	}
}

func TestPagesSpanningCoversTheVisibleRange(t *testing.T) {
	// Scrolled to the very top, a short viewport: only page 0 visible.
	first, last := pagesSpanning(0, 400)
	if first != 0 || last != 0 {
		t.Fatalf("pagesSpanning(0, 400) = (%d, %d), want (0, 0)", first, last)
	}

	// Scrolled past page 0 entirely, viewport spanning into page 2.
	first, last = pagesSpanning(pageTop(1)+10, pageHeight+pageGap+50)
	if first != 1 || last != 2 {
		t.Fatalf("pagesSpanning(pageTop(1)+10, ...) = (%d, %d), want (1, 2)", first, last)
	}
}

func TestColumnLeftDegeneratesToLeftMarginForOneColumn(t *testing.T) {
	if got, want := columnLeft(1, 0), leftMargin; got != want {
		t.Fatalf("columnLeft(1, 0) = %v, want %v (single-column documents must lay out exactly as before columns existed)", got, want)
	}
	if got, want := columnContentWidth(1), pageWidth-leftMargin-pageMarginRight; got != want {
		t.Fatalf("columnContentWidth(1) = %v, want %v", got, want)
	}
}

func TestColumnLeftSpacesColumnsWithGapBetween(t *testing.T) {
	n := 3
	w := columnContentWidth(n)
	for c := 0; c < n; c++ {
		want := leftMargin + float64(c)*(w+columnGap)
		if got := columnLeft(n, c); got != want {
			t.Fatalf("columnLeft(%d, %d) = %v, want %v", n, c, got, want)
		}
	}
	// Every column, plus the gaps between them, must fit exactly within
	// the page's own content width -- no column bleeds into the right
	// margin or overlaps its neighbor.
	lastColumnRight := columnLeft(n, n-1) + w
	wantRight := pageWidth - pageMarginRight
	if lastColumnRight != wantRight {
		t.Fatalf("last column's right edge = %v, want %v (pageWidth - pageMarginRight)", lastColumnRight, wantRight)
	}
}

func TestPageForYMatchesPageTop(t *testing.T) {
	if got, want := pageForY(0), 0; got != want {
		t.Fatalf("pageForY(0) = %d, want %d", got, want)
	}
	if got, want := pageForY(pageTop(2)+10), 2; got != want {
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
	n := 3
	col0Left, col1Left, col2Left := columnLeft(n, 0), columnLeft(n, 1), columnLeft(n, 2)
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
