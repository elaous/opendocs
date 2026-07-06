package main

import "testing"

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
