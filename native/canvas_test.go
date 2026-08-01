package native

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"
)

// testPNGDataURL builds a real, genuinely decodable "data:image/png;
// base64,..." URL for a solid-col image of size w x h -- unlike the
// portable editor/model package's own test fixtures (testImageSrc,
// "data:image/png;base64,notarealpayload"), which never need to
// actually decode since model-level tests only ever exercise layout
// math (BlockMeta.ImageSrc's own doc comment: "no image decode ...
// required" for that), native's own DrawImage genuinely decodes real
// bytes, so its tests need a real payload.
func testPNGDataURL(t *testing.T, w, h int, col color.NRGBA) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, col)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// testSplitPNGDataURL builds a real, genuinely decodable w x h PNG whose
// left half (x < w/2) is leftCol and whose right half (x >= w/2) is
// rightCol -- used by the crop/rotation tests below (canvas_test.go,
// task #107 Phase 32) to prove DrawImageTransformed's source-rect and
// rotation math sample and place real sub-regions correctly, not just
// that *an* image paints somewhere (testPNGDataURL's solid fill can't
// distinguish "sampled the right half" from "sampled the whole image").
func testSplitPNGDataURL(t *testing.T, w, h int, leftCol, rightCol color.NRGBA) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w/2 {
				img.SetNRGBA(x, y, leftCol)
			} else {
				img.SetNRGBA(x, y, rightCol)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// TestDecodeDataURLImageDecodesRealPNGBytes proves decodeDataURLImage
// round-trips a real PNG all the way through base64/image.Decode, not
// just that it returns ok=true for well-formed input -- the decoded
// image.Image's own Bounds() must match the real size it was encoded
// at.
func TestDecodeDataURLImageDecodesRealPNGBytes(t *testing.T) {
	src := testPNGDataURL(t, 12, 8, color.NRGBA{R: 255, A: 255})
	img, ok := decodeDataURLImage(src)
	if !ok {
		t.Fatal("decodeDataURLImage ok = false for a real, well-formed PNG data URL")
	}
	b := img.Bounds()
	if b.Dx() != 12 || b.Dy() != 8 {
		t.Fatalf("decoded image bounds = %v, want 12x8", b)
	}
}

// TestDecodeDataURLImageRejectsMalformedInput confirms the two real
// failure shapes degrade to ok=false rather than panicking -- no
// ";base64," marker at all (a plain string, or a non-base64 data:
// URL this app never actually produces), and a data: URL whose
// payload doesn't decode to a real base64 string.
func TestDecodeDataURLImageRejectsMalformedInput(t *testing.T) {
	cases := []string{
		"",
		"not a data url at all",
		"data:image/png,plain-no-base64-marker",
		"data:image/png;base64,not-valid-base64!!!",
	}
	for _, src := range cases {
		if _, ok := decodeDataURLImage(src); ok {
			t.Errorf("decodeDataURLImage(%q) ok = true, want false", src)
		}
	}
}

// TestImageOpForCachesEvenAFailedDecode confirms a src that fails to
// decode is still recorded in the cache (as a zero paint.ImageOp) so a
// second call doesn't re-attempt the same doomed decode -- directly
// observable here since the cache is a plain map: exactly one entry
// exists after two calls with the identical bad src, not a fresh
// (still-failing) decode attempt each time.
func TestImageOpForCachesEvenAFailedDecode(t *testing.T) {
	th := material.NewTheme()
	c := NewGioCanvas(th.Shaper)

	const badSrc = "not a real data url"
	if _, ok := c.imageOpFor(badSrc); ok {
		t.Fatal("imageOpFor ok = true for a malformed src, want false")
	}
	if len(c.images) != 1 {
		t.Fatalf("len(c.images) = %d after one failed decode, want 1 (cached as a failure, not left unrecorded)", len(c.images))
	}
	if _, ok := c.imageOpFor(badSrc); ok {
		t.Fatal("imageOpFor ok = true on a second call for the same malformed src, want false")
	}
	if len(c.images) != 1 {
		t.Fatalf("len(c.images) = %d after a second call with the same src, want still 1 (no duplicate cache entry)", len(c.images))
	}
}

// TestImageOpForCachesARealDecodedImage confirms the success path
// caches too: two calls with the same real, decodable src both
// succeed and report the identical decoded size, and the cache holds
// exactly one entry for it.
func TestImageOpForCachesARealDecodedImage(t *testing.T) {
	th := material.NewTheme()
	c := NewGioCanvas(th.Shaper)
	src := testPNGDataURL(t, 20, 10, color.NRGBA{G: 255, A: 255})

	iop1, ok := c.imageOpFor(src)
	if !ok {
		t.Fatal("imageOpFor ok = false for a real PNG data URL")
	}
	if got := iop1.Size(); got.X != 20 || got.Y != 10 {
		t.Fatalf("imageOpFor size = %v, want 20x10", got)
	}
	if len(c.images) != 1 {
		t.Fatalf("len(c.images) = %d after one real decode, want 1", len(c.images))
	}

	iop2, ok := c.imageOpFor(src)
	if !ok {
		t.Fatal("imageOpFor ok = false on a second call for the same real src")
	}
	if iop2.Size() != iop1.Size() {
		t.Fatalf("imageOpFor size changed across calls: %v then %v", iop1.Size(), iop2.Size())
	}
	if len(c.images) != 1 {
		t.Fatalf("len(c.images) = %d after a second call with the same src, want still 1", len(c.images))
	}
}

// TestDrawImagePaintsRealPixelsIntoTheGivenRect proves DrawImage
// actually paints, through a real headless GPU window (the same
// rigor render_document_test.go's own pixel-diff tests already
// establish, not a mock): a blank frame establishes the baseline, then
// a real solid-red PNG drawn at a known rect must both (1) differ from
// blank and (2) land a genuinely red pixel at the rect's own center --
// not just "something non-blank happened somewhere," the same
// "assert the position, not just the presence" bar
// TestClickPlacesCursorAtTheRealHitTestPosition's own doc comment sets
// for interaction tests in this package.
func TestDrawImagePaintsRealPixelsIntoTheGivenRect(t *testing.T) {
	w, err := headless.NewWindow(200, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(paint func(gtx layout.Context)) *image.RGBA {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(200, 200)}}
		paint(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 200, 200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	blank := frame(func(gtx layout.Context) {})

	src := testPNGDataURL(t, 4, 4, color.NRGBA{R: 255, A: 255})
	canvas := NewGioCanvas(th.Shaper)
	got := frame(func(gtx layout.Context) {
		canvas.Begin(gtx)
		canvas.DrawImage(src, 50, 50, 60, 40)
	})

	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to a blank frame: DrawImage never actually painted")
	}

	cx, cy := 50+60/2, 50+40/2
	r, g, b, a := got.At(cx, cy).RGBA()
	// RGBA() returns 16-bit-per-channel premultiplied values; opaque
	// red's own high byte lands at 0xff regardless (r>>8), same
	// reasoning render_test.go's own pixel assertions already use.
	if r>>8 < 200 || g>>8 > 60 || b>>8 > 60 || a>>8 < 200 {
		t.Fatalf("pixel at the drawn rect's own center = rgba(%d,%d,%d,%d), want approximately opaque red", r>>8, g>>8, b>>8, a>>8)
	}
}

// nonWhiteBounds scans img for every pixel that isn't (near-)white and
// returns their tight bounding box -- used by the alignment/baseline
// tests below to find where a real shaped glyph run actually painted,
// not a guessed position. ok=false with nothing found.
func nonWhiteBounds(img *image.RGBA) (r image.Rectangle, ok bool) {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if cr>>8 < 250 || cg>>8 < 250 || cb>>8 < 250 {
				ok = true
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if !ok {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// TestFillTextAlignmentPositionsTheRealGlyphBounds proves
// SetTextAlign's own three values against the real painted pixel
// bounds of a real shaped run, not the production code's own internal
// width math re-asserted against itself: default ("left") starts the
// ink at x, "right" ends it at x, and "center" straddles x at the
// ink's own real horizontal midpoint -- each checked with a real
// headless-GPU screenshot (nonWhiteBounds), the same rigor
// TestDrawImagePaintsRealPixelsIntoTheGivenRect already established
// for DrawImage.
func TestFillTextAlignmentPositionsTheRealGlyphBounds(t *testing.T) {
	w, err := headless.NewWindow(300, 100)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	const x, y = 150.0, 50.0

	frame := func(paint func(c *GioCanvas)) image.Rectangle {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(300, 100)}}
		canvas.Begin(gtx)
		canvas.SetFillStyle("rgb(255, 255, 255)")
		canvas.ClearRect(0, 0, 300, 100)
		canvas.SetFillStyle("rgb(0, 0, 0)")
		paint(canvas)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 100))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		b, ok := nonWhiteBounds(img)
		if !ok {
			t.Fatal("nothing painted -- FillText never reached the canvas")
		}
		return b
	}

	const tolerance = 3 // real font hinting/antialiasing, not exact-pixel math

	left := frame(func(c *GioCanvas) { c.FillText("Hello", x, y) })
	if d := left.Min.X - x; d < -tolerance || d > tolerance {
		t.Errorf("default (left) align: ink starts at x=%d, want close to %v (diff %v)", left.Min.X, x, d)
	}

	right := frame(func(c *GioCanvas) {
		c.SetTextAlign("right")
		c.FillText("Hello", x, y)
	})
	if d := right.Max.X - x; d < -tolerance || d > tolerance {
		t.Errorf("right align: ink ends at x=%d, want close to %v (diff %v)", right.Max.X, x, d)
	}

	center := frame(func(c *GioCanvas) {
		c.SetTextAlign("center")
		c.FillText("Hello", x, y)
	})
	mid := (center.Min.X + center.Max.X) / 2
	if d := float64(mid) - x; d < -tolerance || d > tolerance {
		t.Errorf("center align: ink's own horizontal midpoint = %d, want close to %v (diff %v)", mid, x, d)
	}

	// The three alignments must actually differ from each other for
	// this test to mean anything -- "Hello" is wide enough at this
	// canvas's own default font size that a same-x draw under each
	// alignment lands at genuinely different left edges.
	if left.Min.X == right.Min.X || left.Min.X == center.Min.X {
		t.Fatalf("left/right/center all painted at the same X (%d/%d/%d) -- SetTextAlign had no effect", left.Min.X, right.Min.X, center.Min.X)
	}
}

// TestFillTextBaselineMiddleShiftsInkBelowTheDefaultAlphabeticBaseline
// proves SetTextBaseline("middle") genuinely uses the shaped run's own
// real font-metric Ascent/Descent (canvas.go's own doc comment on
// FillText), not a guessed constant offset: "Hello" has no descenders,
// so the default alphabetic baseline puts the ink's own bottom edge
// right at y; middle baseline centers the run's own real em-box on y
// instead, which -- since a real font's ascent is always taller than
// its cap height -- measurably shifts the ink's own vertical center
// below where the alphabetic draw's own vertical center sits.
func TestFillTextBaselineMiddleShiftsInkBelowTheDefaultAlphabeticBaseline(t *testing.T) {
	w, err := headless.NewWindow(300, 100)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	const x, y = 20.0, 50.0

	frame := func(paint func(c *GioCanvas)) image.Rectangle {
		canvas := NewGioCanvas(th.Shaper)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(300, 100)}}
		canvas.Begin(gtx)
		canvas.SetFillStyle("rgb(255, 255, 255)")
		canvas.ClearRect(0, 0, 300, 100)
		canvas.SetFillStyle("rgb(0, 0, 0)")
		paint(canvas)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 100))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		b, ok := nonWhiteBounds(img)
		if !ok {
			t.Fatal("nothing painted -- FillText never reached the canvas")
		}
		return b
	}

	alphabetic := frame(func(c *GioCanvas) { c.FillText("Hello", x, y) })
	const tolerance = 3
	if d := alphabetic.Max.Y - y; d < -tolerance || d > tolerance {
		t.Errorf("default (alphabetic) baseline: ink's own bottom edge = %d, want close to %v (diff %v) -- \"Hello\" has no descenders, so its bottom edge should sit right at the baseline", alphabetic.Max.Y, y, d)
	}

	middle := frame(func(c *GioCanvas) {
		c.SetTextBaseline("middle")
		c.FillText("Hello", x, y)
	})

	alphaCenter := (alphabetic.Min.Y + alphabetic.Max.Y) / 2
	middleCenter := (middle.Min.Y + middle.Max.Y) / 2
	if middleCenter <= alphaCenter {
		t.Errorf("middle baseline's own ink vertical center (%d) is not below alphabetic's own (%d) -- SetTextBaseline(\"middle\") had no real effect", middleCenter, alphaCenter)
	}
}

// TestDrawImageIsANoOpForNonPositiveSize confirms the same "paint
// nothing, don't crash" guard FillRect's own w<=0/h<=0 check already
// has -- a caller passing a non-positive size (e.g. a not-yet-decoded
// image whose ImageDisplaySize would report 0) must not panic.
func TestDrawImageIsANoOpForNonPositiveSize(t *testing.T) {
	w, err := headless.NewWindow(100, 100)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	src := testPNGDataURL(t, 4, 4, color.NRGBA{B: 255, A: 255})

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(100, 100)}}
	canvas.Begin(gtx)
	canvas.DrawImage(src, 10, 10, 0, 0)
	canvas.DrawImage(src, 10, 10, -5, 20)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame (should have no ops from either no-op DrawImage call): %v", err)
	}
}

// TestDrawImageTransformedCropsToTheGivenSourceRect proves
// DrawImageTransformed's (sx, sy, sw, sh) genuinely selects a
// sub-region of the source image rather than always sampling the
// whole thing scaled down: a source image whose left half is red and
// right half is blue, cropped to only its left half, must paint the
// destination rect entirely red -- if the crop were ignored (or
// silently sampled the whole image), blue would leak into the
// destination too.
func TestDrawImageTransformedCropsToTheGivenSourceRect(t *testing.T) {
	w, err := headless.NewWindow(200, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	src := testSplitPNGDataURL(t, 20, 10, color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255})
	canvas := NewGioCanvas(th.Shaper)

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(200, 200)}}
	canvas.Begin(gtx)
	// Crop to only the left (red) half of the 20x10 source.
	canvas.DrawImageTransformed(src, 0, 0, 10, 10, 50, 50, 60, 40, 0)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 200, 200))
	if err := w.Screenshot(got); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}

	for _, pt := range []image.Point{{55, 55}, {80, 70}, {105, 85}} {
		r, g, b, a := got.At(pt.X, pt.Y).RGBA()
		if r>>8 < 200 || g>>8 > 60 || b>>8 > 60 || a>>8 < 200 {
			t.Errorf("pixel at %v = rgba(%d,%d,%d,%d), want approximately opaque red (crop should exclude the source's own right/blue half entirely)", pt, r>>8, g>>8, b>>8, a>>8)
		}
	}
}

// TestDrawImageTransformedRotatesClockwiseAboutTheDestinationCenter
// empirically confirms drawImageOp's rotation direction matches
// BlockMeta.ImageRotation's own documented "clockwise" semantic --
// the theoretical derivation in drawImageOp's own doc comment (Gio's
// Rotate composed after centering, in this file's y-down screen
// space) predicts a positive rotationDegrees visually rotates
// clockwise, but that prediction is only trustworthy once checked
// against a real painted frame, the same "verify, don't just derive"
// rigor every other test in this file already applies. A landscape
// source image (left half red, right half blue) rotated 90 degrees
// into a portrait destination box: rotating a rectangle 90 degrees
// clockwise moves its left edge to the top, so the red half must land
// in the top portion of the destination and the blue half in the
// bottom portion.
func TestDrawImageTransformedRotatesClockwiseAboutTheDestinationCenter(t *testing.T) {
	w, err := headless.NewWindow(200, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	// 40x20 landscape source: left half (x<20) red, right half blue.
	src := testSplitPNGDataURL(t, 40, 20, color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255})
	canvas := NewGioCanvas(th.Shaper)

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(200, 200)}}
	canvas.Begin(gtx)
	// Destination is a portrait box (20 wide, 40 tall) at (0,0)-(20,40),
	// matching the post-rotation swap ImageDisplaySize's own math
	// already performs for a 90/270 rotation.
	canvas.DrawImageTransformed(src, 0, 0, 40, 20, 0, 0, 20, 40, 90)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 200, 200))
	if err := w.Screenshot(got); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}

	top := got.At(10, 5)
	bottom := got.At(10, 35)
	tr, tg, tb, ta := top.RGBA()
	if tr>>8 < 200 || tg>>8 > 60 || tb>>8 > 60 || ta>>8 < 200 {
		t.Errorf("top pixel (10,5) = rgba(%d,%d,%d,%d), want approximately opaque red (the source's own left half should rotate to the top under a 90-degree clockwise rotation)", tr>>8, tg>>8, tb>>8, ta>>8)
	}
	br, bg, bb, ba := bottom.RGBA()
	if br>>8 > 60 || bg>>8 > 60 || bb>>8 < 200 || ba>>8 < 200 {
		t.Errorf("bottom pixel (10,35) = rgba(%d,%d,%d,%d), want approximately opaque blue (the source's own right half should rotate to the bottom under a 90-degree clockwise rotation)", br>>8, bg>>8, bb>>8, ba>>8)
	}
}

// TestDrawImageCoverClipsOverflowToTheGivenBox proves DrawImageCover
// (task #107, Phase 36) genuinely separates its scale target (which
// deliberately overflows the box in one dimension, model.CoverFit's
// own real "cover" math) from its clip target (the box itself) --
// exactly the distinction DrawImageTransformed's own drawImageOp can't
// make (that function always clips to the same rect it scales into).
// A 100x50 solid-red source "covering" a 60x60 box scales to 120x60
// (CoverFit picks the larger of the two axis scales, 60/50=1.2, over
// 60/100=0.6) centered on the box, so the left/right thirds of that
// scaled image fall outside the box and must never appear on screen --
// only a real red pixel at the box's own center, and no red pixel
// anywhere strictly outside the box's own bounds.
func TestDrawImageCoverClipsOverflowToTheGivenBox(t *testing.T) {
	w, err := headless.NewWindow(200, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	src := testPNGDataURL(t, 100, 50, color.NRGBA{R: 255, A: 255})
	canvas := NewGioCanvas(th.Shaper)

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(200, 200)}}
	canvas.Begin(gtx)
	const boxX, boxY, boxSize = 50, 50, 60
	canvas.DrawImageCover(src, boxX, boxY, boxSize, boxSize)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 200, 200))
	if err := w.Screenshot(got); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}

	cx, cy := boxX+boxSize/2, boxY+boxSize/2
	r, g, b, a := got.At(cx, cy).RGBA()
	if r>>8 < 200 || g>>8 > 60 || b>>8 > 60 || a>>8 < 200 {
		t.Fatalf("pixel at the box's own center (%d, %d) = rgba(%d,%d,%d,%d), want approximately opaque red", cx, cy, r>>8, g>>8, b>>8, a>>8)
	}

	for _, pt := range []image.Point{
		{boxX - 5, cy},           // left of the box, where the scaled image's own overflow would otherwise paint
		{boxX + boxSize + 5, cy}, // right of the box, same reasoning
	} {
		r, g, b, _ := got.At(pt.X, pt.Y).RGBA()
		if r>>8 > 200 && g>>8 < 60 && b>>8 < 60 {
			t.Errorf("pixel at %v (strictly outside the box) is opaque red -- DrawImageCover painted past its own clip rect", pt)
		}
	}
}
