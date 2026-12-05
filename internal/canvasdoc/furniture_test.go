package canvasdoc

import (
	"testing"

	canvas "github.com/elaous/gojiberry/canvas/xango"
)

func headerParts(t *testing.T, state State, n int) [3]string {
	t.Helper()
	node := runningHeader(state, n)
	if node.Tag != canvas.TagHeader {
		t.Fatalf("tag = %q, want %q", node.Tag, canvas.TagHeader)
	}
	return node.Props.(canvas.HeaderProps).Parts
}

func footerProps(t *testing.T, state State, n int) canvas.FooterProps {
	t.Helper()
	node := runningFooter(state, n)
	if node.Tag != canvas.TagFooter {
		t.Fatalf("tag = %q, want %q", node.Tag, canvas.TagFooter)
	}
	return node.Props.(canvas.FooterProps)
}

func TestRunningHeaderFillsFields(t *testing.T) {
	state := State{Pages: 8, DocTitle: "Zine", RunHeader: "{title}\t\tp {page}/{pages}"}
	got := headerParts(t, state, 2)
	want := [3]string{"Zine", "", "p 3/8"}
	if got != want {
		t.Fatalf("parts = %q, want %q", got, want)
	}
}

func TestRunningHeaderFirstSheet(t *testing.T) {
	state := State{Pages: 4, RunHeader: "body", FirstDiffers: true, FirstHeader: "cover"}
	if got := headerParts(t, state, 0); got[1] != "cover" {
		t.Fatalf("first sheet centre = %q, want cover", got[1])
	}
	if got := headerParts(t, state, 2); got[1] != "body" {
		t.Fatalf("third sheet centre = %q, want body", got[1])
	}
}

func TestRunningHeaderEvenSheets(t *testing.T) {
	state := State{Pages: 4, RunHeader: "odd", EvenDiffers: true, EvenHeader: "even"}
	if got := headerParts(t, state, 1); got[1] != "even" {
		t.Fatalf("second sheet centre = %q, want even", got[1])
	}
	if got := headerParts(t, state, 0); got[1] != "odd" {
		t.Fatalf("first sheet centre = %q, want odd", got[1])
	}
}

func TestRunningHeaderFirstWinsOverEven(t *testing.T) {
	state := State{Pages: 4, FirstDiffers: true, FirstHeader: "cover", EvenDiffers: true, EvenHeader: "even"}
	if got := headerParts(t, state, 0); got[1] != "cover" {
		t.Fatalf("first sheet centre = %q, want cover", got[1])
	}
}

func TestRunningHeaderDefaultText(t *testing.T) {
	node := runningHeader(State{Pages: 2}, 0)
	if got := node.Props.(canvas.HeaderProps).Text; got != "Gojiberry editor" {
		t.Fatalf("text = %q, want the sample header", got)
	}
}

func TestRunningFooterFillsFields(t *testing.T) {
	state := State{Pages: 8, RunFooter: "\t{page} of {pages}\t"}
	got := footerProps(t, state, 4).Parts
	want := [3]string{"", "5 of 8", ""}
	if got != want {
		t.Fatalf("parts = %q, want %q", got, want)
	}
}

func TestRunningFooterFirstAndEven(t *testing.T) {
	state := State{Pages: 4, RunFooter: "odd", FirstDiffers: true, FirstFooter: "cover", EvenDiffers: true, EvenFooter: "even"}
	cases := map[int]string{0: "cover", 1: "even", 2: "odd", 3: "even"}
	for n, want := range cases {
		if got := footerProps(t, state, n).Parts[1]; got != want {
			t.Errorf("sheet %d centre = %q, want %q", n, got, want)
		}
	}
}

func TestRunningFooterDefaultIsPageNumber(t *testing.T) {
	props := footerProps(t, State{Pages: 2}, 0)
	if len(props.Children) != 1 || props.Children[0].Tag != canvas.TagPageNumber {
		t.Fatalf("children = %+v, want one page number", props.Children)
	}
}
