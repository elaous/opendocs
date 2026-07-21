package editor

import (
	"strings"
	"testing"
)

func TestParseBackgroundModeDegradesUnrecognizedToNone(t *testing.T) {
	tests := []struct {
		in   string
		want BackgroundMode
	}{
		{"fixed", backgroundFixed},
		{"random", backgroundRandom},
		{"", backgroundNone},
		{"bogus", backgroundNone},
	}
	for _, tc := range tests {
		if got := ParseBackgroundMode(tc.in); got != tc.want {
			t.Errorf("parseBackgroundMode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBackgroundImageForPageNoneOrEmptyPoolReturnsEmpty(t *testing.T) {
	if got := BackgroundImageForPage(backgroundNone, []string{"a", "b"}, 0); got != "" {
		t.Fatalf("backgroundImageForPage(backgroundNone, ...) = %q, want empty", got)
	}
	if got := BackgroundImageForPage(backgroundFixed, nil, 0); got != "" {
		t.Fatalf("backgroundImageForPage(backgroundFixed, nil, 0) = %q, want empty", got)
	}
	if got := BackgroundImageForPage(backgroundRandom, []string{}, 3); got != "" {
		t.Fatalf("backgroundImageForPage(backgroundRandom, [], 3) = %q, want empty", got)
	}
}

func TestBackgroundImageForPageFixedAlwaysUsesFirstImage(t *testing.T) {
	images := []string{"data:a", "data:b", "data:c"}
	for page := 0; page < 5; page++ {
		if got := BackgroundImageForPage(backgroundFixed, images, page); got != "data:a" {
			t.Fatalf("backgroundImageForPage(backgroundFixed, images, %d) = %q, want %q (always the first image)", page, got, "data:a")
		}
	}
}

func TestBackgroundImageForPageRandomIsDeterministicAcrossCalls(t *testing.T) {
	images := []string{"data:a", "data:b", "data:c", "data:d"}
	for page := 0; page < 10; page++ {
		first := BackgroundImageForPage(backgroundRandom, images, page)
		second := BackgroundImageForPage(backgroundRandom, images, page)
		if first != second {
			t.Fatalf("backgroundImageForPage(backgroundRandom, images, %d) returned %q then %q -- must be stable across repeated calls (redraws), not re-rolled", page, first, second)
		}
		found := false
		for _, img := range images {
			if img == first {
				found = true
			}
		}
		if !found {
			t.Fatalf("backgroundImageForPage(backgroundRandom, images, %d) = %q, want one of %v", page, first, images)
		}
	}
}

func TestBackgroundImageForPageRandomVariesAcrossPages(t *testing.T) {
	// Not a strict requirement (a hash can coincidentally repeat), but
	// with 4 images and 20 pages, seeing every image show up at least
	// once is a reasonable sanity check that this isn't secretly
	// backgroundFixed's own "always index 0" behavior.
	images := []string{"data:a", "data:b", "data:c", "data:d"}
	seen := map[string]bool{}
	for page := 0; page < 20; page++ {
		seen[BackgroundImageForPage(backgroundRandom, images, page)] = true
	}
	if len(seen) < 2 {
		t.Fatalf("backgroundImageForPage(backgroundRandom, ...) only ever returned %d distinct image(s) across 20 pages, want more variety: %v", len(seen), seen)
	}
}

func TestSetBackgroundModeParsesAndNormalizes(t *testing.T) {
	d := newDocument()
	d.SetBackgroundMode("random")
	if d.BackgroundMode != "random" {
		t.Fatalf("d.BackgroundMode = %q, want %q", d.BackgroundMode, "random")
	}
	d.SetBackgroundMode("nonsense")
	if d.BackgroundMode != "" {
		t.Fatalf("d.BackgroundMode = %q after an unrecognized mode, want empty (degrades to none)", d.BackgroundMode)
	}
}

func TestAddAndRemoveBackgroundImage(t *testing.T) {
	d := newDocument()
	d.AddBackgroundImage("data:a")
	d.AddBackgroundImage("data:b")
	if len(d.BackgroundImages) != 2 {
		t.Fatalf("len(d.BackgroundImages) = %d, want 2", len(d.BackgroundImages))
	}
	d.AddBackgroundImage("") // no-op
	if len(d.BackgroundImages) != 2 {
		t.Fatalf("AddBackgroundImage(\"\") should be a no-op, got len=%d", len(d.BackgroundImages))
	}

	d.RemoveBackgroundImage(0)
	if len(d.BackgroundImages) != 1 || d.BackgroundImages[0] != "data:b" {
		t.Fatalf("after RemoveBackgroundImage(0), d.BackgroundImages = %v, want [data:b]", d.BackgroundImages)
	}

	d.RemoveBackgroundImage(5) // out of range, no-op
	if len(d.BackgroundImages) != 1 {
		t.Fatalf("RemoveBackgroundImage(5) (out of range) should be a no-op, got len=%d", len(d.BackgroundImages))
	}
	d.RemoveBackgroundImage(-1) // out of range, no-op
	if len(d.BackgroundImages) != 1 {
		t.Fatalf("RemoveBackgroundImage(-1) (out of range) should be a no-op, got len=%d", len(d.BackgroundImages))
	}
}

func TestCoverFitScalesToFillAndCentersOverflow(t *testing.T) {
	// A wide image (200x100) covering a taller-relative-to-width box
	// (100x100) must scale by height (the binding dimension for
	// "cover"), overflowing width and getting horizontally centered.
	w, h, ox, oy := CoverFit(200, 100, 100, 100)
	if w != 200 || h != 100 {
		t.Fatalf("coverFit(200,100,100,100) draw size = %v,%v, want 200,100 (scale=1, height is the binding dimension)", w, h)
	}
	if ox != -50 || oy != 0 {
		t.Fatalf("coverFit(200,100,100,100) offset = %v,%v, want -50,0 (centered, overflowing width by 100px total)", ox, oy)
	}

	// A tall image (100x200) covering a wide box (200x100): width is
	// the binding dimension this time.
	w, h, ox, oy = CoverFit(100, 200, 200, 100)
	if w != 200 || h != 400 {
		t.Fatalf("coverFit(100,200,200,100) draw size = %v,%v, want 200,400", w, h)
	}
	if ox != 0 || oy != -150 {
		t.Fatalf("coverFit(100,200,200,100) offset = %v,%v, want 0,-150", ox, oy)
	}
}

func TestCoverFitDegenerateInputsReturnZero(t *testing.T) {
	for _, tc := range [][4]float64{{0, 100, 100, 100}, {100, 0, 100, 100}, {100, 100, 0, 100}, {100, 100, 100, 0}, {-1, 100, 100, 100}} {
		w, h, ox, oy := CoverFit(tc[0], tc[1], tc[2], tc[3])
		if w != 0 || h != 0 || ox != 0 || oy != 0 {
			t.Fatalf("coverFit%v = %v,%v,%v,%v, want all zero for a degenerate input", tc, w, h, ox, oy)
		}
	}
}

func TestBackgroundRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello")
	d.SetBackgroundMode("random")
	d.AddBackgroundImage("data:a")
	d.AddBackgroundImage("data:b")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-bg")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.BackgroundMode != "random" {
		t.Fatalf("got.BackgroundMode = %q, want %q", got.BackgroundMode, "random")
	}
	if len(got.BackgroundImages) != 2 || got.BackgroundImages[0] != "data:a" || got.BackgroundImages[1] != "data:b" {
		t.Fatalf("got.BackgroundImages = %v, want [data:a data:b]", got.BackgroundImages)
	}

	plain := newTestDoc("just some plain text")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, "backgroundMode") || strings.Contains(data, "backgroundImages") {
		t.Fatalf("marshalDocument output includes background fields for a document that never used them: %s", data)
	}
}
