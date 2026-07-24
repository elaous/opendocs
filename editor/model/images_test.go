package model

import "testing"

const testImageSrc = "data:image/png;base64,notarealpayload"

func TestInsertImageConvertsAnEmptyParagraphInPlace(t *testing.T) {
	d := newDocument() // one empty paragraph block
	d.InsertImage(testImageSrc, 100, 60)

	if got := len(d.Blocks); got != 2 {
		t.Fatalf("len(Blocks) = %d, want 2 (the image line plus a fresh paragraph after)", got)
	}
	if d.Blocks[0].Kind != BlockImage || d.Blocks[0].ImageSrc != testImageSrc {
		t.Fatalf("Blocks[0] = %+v, want the image block", d.Blocks[0])
	}
	if d.Blocks[0].ImageW != 100 || d.Blocks[0].ImageH != 60 {
		t.Fatalf("Blocks[0] dims = %vx%v, want 100x60", d.Blocks[0].ImageW, d.Blocks[0].ImageH)
	}
	if d.Blocks[1].Kind != BlockParagraph {
		t.Fatalf("Blocks[1].Kind = %v, want a fresh paragraph after the image", d.Blocks[1].Kind)
	}
	if li := LineContaining(d.LogicalLines(), d.Cursor); li != 1 {
		t.Fatalf("cursor on line %d, want 1 (the paragraph after the image)", li)
	}
	if got := len(d.LogicalLines()); got != len(d.Blocks) {
		t.Fatalf("len(logicalLines()) = %d != len(Blocks) = %d, the invariant must hold", got, len(d.Blocks))
	}
}

func TestInsertImageSplitsANonEmptyLineAroundTheImage(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // between "hello" and " world"

	d.InsertImage(testImageSrc, 200, 150)

	if got, want := d.String(), "hello\n\n world"; got != want {
		t.Fatalf("text = %q, want %q (line split around an empty image line)", got, want)
	}
	if got := len(d.Blocks); got != 3 {
		t.Fatalf("len(Blocks) = %d, want 3", got)
	}
	if d.Blocks[0].Kind != BlockParagraph || d.Blocks[1].Kind != BlockImage || d.Blocks[2].Kind != BlockParagraph {
		t.Fatalf("kinds = %v/%v/%v, want paragraph/image/paragraph", d.Blocks[0].Kind, d.Blocks[1].Kind, d.Blocks[2].Kind)
	}
	if d.Blocks[1].ImageSrc != testImageSrc {
		t.Fatalf("Blocks[1].ImageSrc = %q, want the inserted src", d.Blocks[1].ImageSrc)
	}
	if li := LineContaining(d.LogicalLines(), d.Cursor); li != 2 {
		t.Fatalf("cursor on line %d, want 2 (the tail after the image)", li)
	}
}

func TestInsertImageRejectsInvalidInput(t *testing.T) {
	d := newTestDoc("untouched")
	d.InsertImage("", 100, 100)
	d.InsertImage(testImageSrc, 0, 100)
	d.InsertImage(testImageSrc, 100, -1)
	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(Blocks) = %d after invalid inserts, want the original 1", got)
	}
}

func TestImageDisplaySizeScalesDownToFitNeverUp(t *testing.T) {
	meta := BlockMeta{ImageW: 1000, ImageH: 500}
	w, h := ImageDisplaySize(meta, 250)
	if w != 250 || h != 125 {
		t.Fatalf("imageDisplaySize(1000x500, avail 250) = %vx%v, want 250x125 (scaled down proportionally)", w, h)
	}
	w, h = ImageDisplaySize(BlockMeta{ImageW: 100, ImageH: 80}, 250)
	if w != 100 || h != 80 {
		t.Fatalf("imageDisplaySize(100x80, avail 250) = %vx%v, want natural size (never scaled up)", w, h)
	}
	if w, h = ImageDisplaySize(BlockMeta{}, 250); w != 0 || h != 0 {
		t.Fatalf("imageDisplaySize(no image) = %vx%v, want 0x0", w, h)
	}
}

func TestImageRowHeightFloorsAtALineAndUsesScaledHeight(t *testing.T) {
	if got, want := ImageRowHeight(BlockMeta{ImageW: 400, ImageH: 300}, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(400x300, avail 624) = %v, want %v (natural height fits)", got, want)
	}
	if got, want := ImageRowHeight(BlockMeta{ImageW: 1248, ImageH: 600}, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(1248x600, avail 624) = %v, want %v (scaled to half)", got, want)
	}
	if got, want := ImageRowHeight(BlockMeta{ImageW: 100, ImageH: 4}, 624), LineHeight; got != want {
		t.Fatalf("imageRowHeight(sliver) = %v, want the %v floor", got, want)
	}
}

func TestImageRowHeightGrowsForANonFloatingCaptionOnly(t *testing.T) {
	base := BlockMeta{ImageW: 400, ImageH: 300}
	if got, want := ImageRowHeight(base, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(no caption) = %v, want %v", got, want)
	}

	captioned := base
	captioned.ImageCaption = "a legend"
	if got, want := ImageRowHeight(captioned, 624), 300.0+ImageCaptionExtraHeight; got != want {
		t.Fatalf("imageRowHeight(captioned, in-flow) = %v, want %v (natural height plus the caption strip)", got, want)
	}

	floating := captioned
	floating.ImageFloat = FloatLeft
	if got, want := ImageRowHeight(floating, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(captioned, floating) = %v, want %v (a float's caption doesn't grow its row)", got, want)
	}
}

func TestSetImageCaptionOnlyAffectsImageLines(t *testing.T) {
	d := newTestDoc("text line")
	d.SetImageCaption("nope")
	if d.Blocks[0].ImageCaption != "" {
		t.Fatalf("SetImageCaption on a text line changed it: %+v", d.Blocks[0])
	}

	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A photo of a cat")
	if d.Blocks[0].ImageCaption != "A photo of a cat" {
		t.Fatalf("SetImageCaption on the image line didn't stick: %+v", d.Blocks[0])
	}

	d.ClearImageCaption()
	if d.Blocks[0].ImageCaption != "" {
		t.Fatalf("ClearImageCaption left %q, want empty", d.Blocks[0].ImageCaption)
	}
}

func TestImageCaptionRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("caption text")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-caption")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].ImageCaption != "caption text" {
		t.Fatalf("ImageCaption didn't round-trip: %+v", got.Blocks[0])
	}
}

func TestImageBlockRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 320, 240)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-img")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].Kind != BlockImage {
		t.Fatalf("Blocks[0].Kind = %v after round trip, want BlockImage", got.Blocks[0].Kind)
	}
	if got.Blocks[0].ImageSrc != testImageSrc || got.Blocks[0].ImageW != 320 || got.Blocks[0].ImageH != 240 {
		t.Fatalf("Blocks[0] image fields = %+v, want src + 320x240 to survive", got.Blocks[0])
	}
}

func TestResetBlockIfEmptyDocClearsImageFields(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.SelectAll()
	d.Backspace()

	if d.Len() != 0 {
		t.Fatalf("document should be empty, got %q", d.String())
	}
	b := d.Blocks[0]
	if b.Kind != BlockParagraph || b.ImageSrc != "" || b.ImageW != 0 || b.ImageH != 0 {
		t.Fatalf("surviving block = %+v, want a clean paragraph with no image leftovers", b)
	}
}

func TestBlockImageKindStringRoundTrips(t *testing.T) {
	if got := BlockImage.String(); got != "image" {
		t.Fatalf("BlockImage.String() = %q, want image", got)
	}
	if got := parseBlockKind("image"); got != BlockImage {
		t.Fatalf("parseBlockKind(image) = %v, want BlockImage", got)
	}
}

func TestRowIntervalsFullSpanWithNoExclusions(t *testing.T) {
	got := RowIntervals(96, 720, 100, 122, nil)
	if len(got) != 1 || got[0] != [2]float64{96, 720} {
		t.Fatalf("rowIntervals(no exclusions) = %v, want the single full span", got)
	}
}

func TestRowIntervalsSubtractsOverlappingExclusionWithStandoff(t *testing.T) {
	// A left float: text keeps only the span right of it (plus standoff).
	ex := []Frame{{X: 96, Y: 90, W: 200, H: 100}}
	got := RowIntervals(96, 720, 100, 122, ex)
	if len(got) != 1 {
		t.Fatalf("rowIntervals(left float) = %v, want one right-side span", got)
	}
	if want := [2]float64{96 + 200 + floatStandoff, 720}; got[0] != want {
		t.Fatalf("right-side span = %v, want %v (float right edge + standoff)", got[0], want)
	}

	// A centered float splits the row into two spans.
	center := []Frame{{X: 300, Y: 90, W: 200, H: 100}}
	got = RowIntervals(96, 720, 100, 122, center)
	if len(got) != 2 {
		t.Fatalf("rowIntervals(centered float) = %v, want two spans", got)
	}
	if got[0] != [2]float64{96, 300 - floatStandoff} || got[1] != [2]float64{500 + floatStandoff, 720} {
		t.Fatalf("split spans = %v, want [96 292] and [508 720]", got)
	}
}

func TestRowIntervalsIgnoresExclusionsOutsideTheBand(t *testing.T) {
	ex := []Frame{{X: 96, Y: 300, W: 200, H: 100}} // well below the band
	got := RowIntervals(96, 720, 100, 122, ex)
	if len(got) != 1 || got[0] != [2]float64{96, 720} {
		t.Fatalf("rowIntervals(non-overlapping band) = %v, want the untouched span", got)
	}
}

func TestRowIntervalsDropsSliversAndCanBeEmpty(t *testing.T) {
	// A float leaving a 10px sliver on its left: the sliver is dropped.
	ex := []Frame{{X: 96 + 10 + floatStandoff, Y: 90, W: 300, H: 100}}
	got := RowIntervals(96, 720, 100, 122, ex)
	if len(got) != 1 || got[0][0] <= 200 {
		t.Fatalf("rowIntervals(sliver left) = %v, want only the right span", got)
	}

	// A float (plus standoff) swallowing the whole span: no intervals.
	huge := []Frame{{X: 0, Y: 90, W: 1000, H: 100}}
	if got := RowIntervals(96, 720, 100, 122, huge); len(got) != 0 {
		t.Fatalf("rowIntervals(full-width float) = %v, want empty", got)
	}
}

func TestFloatExclusionPlacesAgainstFrameEdgesOrCenter(t *testing.T) {
	frame := Frame{X: 96, Y: 96, W: 624, H: 864}
	meta := BlockMeta{Kind: BlockImage, ImageW: 200, ImageH: 100}

	meta.ImageFloat = FloatLeft
	if ex := FloatExclusion(meta, frame, 300); ex.X != 96 || ex.Y != 300 || ex.W != 200 || ex.H != 100 {
		t.Fatalf("floatExclusion(left) = %+v", ex)
	}
	meta.ImageFloat = FloatRight
	if ex := FloatExclusion(meta, frame, 300); ex.X != 96+624-200 {
		t.Fatalf("floatExclusion(right).X = %v, want against the right edge", ex.X)
	}
	meta.ImageFloat = FloatCenter
	if ex := FloatExclusion(meta, frame, 300); ex.X != 96+(624-200)/2 {
		t.Fatalf("floatExclusion(center).X = %v, want centered", ex.X)
	}
}

func TestSetImageFloatOnlyAffectsImageLines(t *testing.T) {
	d := newTestDoc("text line")
	d.SetImageFloat(FloatCenter)
	if d.Blocks[0].ImageFloat != FloatNone {
		t.Fatalf("SetImageFloat on a text line changed it: %+v", d.Blocks[0])
	}

	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	// Cursor is on the paragraph after the image -- move it onto the
	// image line first, the same thing clicking the image does.
	d.Cursor, d.Anchor = 0, 0
	d.SetImageFloat(FloatCenter)
	if d.Blocks[0].ImageFloat != FloatCenter {
		t.Fatalf("SetImageFloat on the image line didn't stick: %+v", d.Blocks[0])
	}
}

func TestImageFloatRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageFloat(FloatRight)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-float")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.Blocks[0].ImageFloat != FloatRight {
		t.Fatalf("ImageFloat didn't round-trip: %+v", got.Blocks[0])
	}
}

func TestParseImageFloatRoundTrips(t *testing.T) {
	for _, f := range []ImageFloat{FloatNone, FloatLeft, FloatRight, FloatCenter} {
		if got := ParseImageFloat(f.String()); got != f {
			t.Fatalf("parseImageFloat(%q) = %v, want %v", f.String(), got, f)
		}
	}
	if got := ParseImageFloat("bogus"); got != FloatNone {
		t.Fatalf("parseImageFloat(bogus) = %v, want floatNone", got)
	}
}

func TestContourExclusionsScalesBandsAndSkipsTransparentSlices(t *testing.T) {
	// A 200x200 "diamond-ish" image displayed at half size (avail 100
	// forces scale 0.5): three bands, the middle widest, plus a fully
	// transparent leading band that must contribute no rect at all.
	frame := Frame{X: 100, Y: 96, W: 100, H: 864}
	meta := BlockMeta{
		Kind: BlockImage, ImageW: 200, ImageH: 200,
		ImageFloat: FloatLeft, WrapContour: true,
	}
	bands := []AlphaBand{
		{Y0: 0, Y1: 50, Lo: 0, Hi: 0},       // transparent -- skipped
		{Y0: 50, Y1: 100, Lo: 80, Hi: 120},  // narrow top
		{Y0: 100, Y1: 150, Lo: 20, Hi: 180}, // wide middle
	}
	got := ContourExclusions(meta, frame, 300, bands)
	if len(got) != 2 {
		t.Fatalf("contourExclusions = %v, want 2 rects (transparent band skipped)", got)
	}
	if got[0] != (Frame{X: 100 + 40, Y: 300 + 25, W: 20, H: 25}) {
		t.Fatalf("narrow band rect = %+v, want scaled 0.5 offsets from the float origin", got[0])
	}
	if got[1] != (Frame{X: 100 + 10, Y: 300 + 50, W: 80, H: 25}) {
		t.Fatalf("wide band rect = %+v", got[1])
	}
}

func TestContourExclusionsFallsBackToBoundingBoxWithoutBands(t *testing.T) {
	frame := Frame{X: 96, Y: 96, W: 624, H: 864}
	meta := BlockMeta{Kind: BlockImage, ImageW: 200, ImageH: 100, ImageFloat: FloatCenter, WrapContour: true}
	got := ContourExclusions(meta, frame, 300, nil)
	if len(got) != 1 || got[0] != FloatExclusion(meta, frame, 300) {
		t.Fatalf("contourExclusions(no bands) = %v, want just the bounding box", got)
	}
}

func TestDeleteImageBlockRemovesTheImageAndKeepsTheFollowingParagraph(t *testing.T) {
	d := newDocument() // one empty paragraph block
	d.InsertImage(testImageSrc, 100, 60)
	d.Cursor, d.Anchor = 0, 0 // onto the image line, off the paragraph after it

	d.DeleteImageBlock()

	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(Blocks) = %d, want 1 (only the paragraph after the image survives)", got)
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("Blocks[0].Kind = %v, want BlockParagraph -- the image's own block, not its neighbor's, must be the one removed", d.Blocks[0].Kind)
	}
	if got := len(d.LogicalLines()); got != len(d.Blocks) {
		t.Fatalf("len(logicalLines()) = %d != len(Blocks) = %d, the invariant must hold", got, len(d.Blocks))
	}
}

func TestDeleteImageBlockOnALastImageKeepsThePrecedingParagraph(t *testing.T) {
	d := newTestDoc("hello")
	d.Cursor, d.Anchor = 5, 5 // end of "hello"
	d.InsertImage(testImageSrc, 100, 60)
	// InsertImage always leaves a fresh empty paragraph after the image
	// (cursor lands on it, at position 7); backspace once to merge that
	// empty paragraph back into the image's own line, so the image ends
	// up last -- the fallback branch this test targets.
	d.Backspace()

	if got := len(d.Blocks); got != 2 || d.Blocks[1].Kind != BlockImage {
		t.Fatalf("setup: Blocks = %+v, want [paragraph, image] with the image last", d.Blocks)
	}

	d.DeleteImageBlock() // cursor is already on the image's own line after the merge

	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(Blocks) = %d, want 1 (only \"hello\"'s paragraph survives)", got)
	}
	if d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("Blocks[0].Kind = %v, want BlockParagraph", d.Blocks[0].Kind)
	}
	if got, want := d.String(), "hello"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestDeleteImageBlockOnTheOnlyBlockCollapsesToAnEmptyParagraph(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 60)
	// Drop the trailing paragraph directly rather than through backspace:
	// backspacing it away would empty the whole document and trip
	// resetBlockIfEmptyDoc's own normalization first, which is exactly
	// the fallback this test means to exercise in deleteImageBlock
	// itself, in isolation.
	d.buf.DeleteAt(0, d.Len())
	d.Blocks = d.Blocks[:1]
	d.Cursor, d.Anchor = 0, 0

	if got := len(d.Blocks); got != 1 || d.Blocks[0].Kind != BlockImage {
		t.Fatalf("setup: Blocks = %+v, want a single image block", d.Blocks)
	}

	d.DeleteImageBlock()

	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(Blocks) = %d, want 1 (the block collapses in place, never disappears)", got)
	}
	if b := d.Blocks[0]; b.Kind != BlockParagraph || b.ImageSrc != "" {
		t.Fatalf("Blocks[0] = %+v, want a clean empty paragraph", b)
	}
}

func TestDeleteImageBlockIsANoOpOffAnImageLine(t *testing.T) {
	d := newTestDoc("hello")
	before := append([]BlockMeta(nil), d.Blocks...)
	d.DeleteImageBlock()
	if got := d.String(); got != "hello" {
		t.Fatalf("text = %q after no-op delete, want unchanged \"hello\"", got)
	}
	if len(d.Blocks) != len(before) {
		t.Fatalf("Blocks changed on a non-image line: %+v", d.Blocks)
	}
}

func TestSetImageWrapContourOnlyAffectsImageLines(t *testing.T) {
	d := newTestDoc("text")
	d.SetImageWrapContour(true)
	if d.Blocks[0].WrapContour {
		t.Fatalf("SetImageWrapContour on a text line changed it")
	}
	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageWrapContour(true)
	if !d.Blocks[0].WrapContour {
		t.Fatalf("SetImageWrapContour on the image line didn't stick: %+v", d.Blocks[0])
	}
}

func TestImageDisplaySizeAppliesCropBeforeScaling(t *testing.T) {
	meta := BlockMeta{ImageW: 1000, ImageH: 500, ImageClipLeft: 0.1, ImageClipRight: 0.1, ImageClipTop: 0.2}
	// Cropped size is 800x400 (20% off width, 20% off height); fits
	// within avail 900 untouched.
	w, h := ImageDisplaySize(meta, 900)
	if w != 800 || h != 400 {
		t.Fatalf("imageDisplaySize(cropped, avail 900) = %vx%v, want 800x400", w, h)
	}
	// Same crop, but avail forces a further proportional scale-down.
	w, h = ImageDisplaySize(meta, 400)
	if w != 400 || h != 200 {
		t.Fatalf("imageDisplaySize(cropped, avail 400) = %vx%v, want 400x200 (scaled to fit)", w, h)
	}
}

func TestImageDisplaySizeSwapsDimensionsForSidewaysRotation(t *testing.T) {
	meta := BlockMeta{ImageW: 1000, ImageH: 500, ImageRotation: 90}
	w, h := ImageDisplaySize(meta, 2000)
	if w != 500 || h != 1000 {
		t.Fatalf("imageDisplaySize(rotated 90, avail 2000) = %vx%v, want 500x1000 (swapped)", w, h)
	}
	meta.ImageRotation = 270
	if w, h = ImageDisplaySize(meta, 2000); w != 500 || h != 1000 {
		t.Fatalf("imageDisplaySize(rotated 270, avail 2000) = %vx%v, want 500x1000 (swapped)", w, h)
	}
	meta.ImageRotation = 180
	if w, h = ImageDisplaySize(meta, 2000); w != 1000 || h != 500 {
		t.Fatalf("imageDisplaySize(rotated 180, avail 2000) = %vx%v, want unswapped", w, h)
	}
	// A rotated image still scales against its swapped width when that
	// exceeds availWidth.
	meta.ImageRotation = 90
	if w, h = ImageDisplaySize(meta, 250); w != 250 || h != 500 {
		t.Fatalf("imageDisplaySize(rotated 90, avail 250) = %vx%v, want 250x500", w, h)
	}
}

func TestImageDisplaySizeFullCropCollapsesToZero(t *testing.T) {
	meta := BlockMeta{ImageW: 1000, ImageH: 500, ImageClipLeft: 0.6, ImageClipRight: 0.6}
	if w, h := ImageDisplaySize(meta, 900); w != 0 || h != 0 {
		t.Fatalf("imageDisplaySize(over-cropped) = %vx%v, want 0x0", w, h)
	}
}

func TestStepImageRotationCyclesThroughFourQuartersAndWrapsAndIsImageOnly(t *testing.T) {
	d := newTestDoc("text line")
	d.StepImageRotation()
	if d.Blocks[0].ImageRotation != 0 {
		t.Fatalf("StepImageRotation on a text line changed it: %+v", d.Blocks[0])
	}

	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	for _, want := range []int{90, 180, 270, 0} {
		d.StepImageRotation()
		if got := d.Blocks[0].ImageRotation; got != want {
			t.Fatalf("ImageRotation = %d, want %d", got, want)
		}
	}
}

func TestSetImageClipClampsAndIsImageOnly(t *testing.T) {
	d := newTestDoc("text")
	d.SetImageClip(0.5, 0.5, 0.5, 0.5)
	if m := d.Blocks[0]; m.ImageClipTop != 0 || m.ImageClipRight != 0 || m.ImageClipBottom != 0 || m.ImageClipLeft != 0 {
		t.Fatalf("SetImageClip on a text line changed it: %+v", m)
	}

	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0

	d.SetImageClip(0.1, 0.2, 0.3, 0.4)
	m := d.Blocks[0]
	if m.ImageClipTop != 0.1 || m.ImageClipRight != 0.2 || m.ImageClipBottom != 0.3 || m.ImageClipLeft != 0.4 {
		t.Fatalf("SetImageClip didn't stick: %+v", m)
	}

	// Opposing edges that would sum past 1 get scaled down proportionally
	// instead of leaving the image at zero or negative size.
	d.SetImageClip(0.8, 0, 0.4, 0)
	m = d.Blocks[0]
	if got, want := m.ImageClipTop, 0.8/1.2; got != want {
		t.Fatalf("ImageClipTop = %v, want %v (scaled down)", got, want)
	}
	if got, want := m.ImageClipBottom, 0.4/1.2; got != want {
		t.Fatalf("ImageClipBottom = %v, want %v (scaled down)", got, want)
	}

	// Individual out-of-range values are clamped to [0, 1] first.
	d.SetImageClip(-1, 2, 0, 0)
	m = d.Blocks[0]
	if m.ImageClipTop != 0 || m.ImageClipRight != 1 {
		t.Fatalf("SetImageClip clamp = %+v, want top=0 right=1", m)
	}
}

func TestImageClipAndRotationRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageClip(0.1, 0.2, 0.3, 0.4)
	d.StepImageRotation()

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-clip")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	m := got.Blocks[0]
	if m.ImageClipTop != 0.1 || m.ImageClipRight != 0.2 || m.ImageClipBottom != 0.3 || m.ImageClipLeft != 0.4 {
		t.Fatalf("clip didn't round-trip: %+v", m)
	}
	if m.ImageRotation != 90 {
		t.Fatalf("rotation didn't round-trip: %+v", m)
	}
}

func TestReplaceImageSrcKeepsEveryOtherImagePropertyAndIsImageOnly(t *testing.T) {
	d := newTestDoc("text line")
	d.ReplaceImageSrc(testImageSrc, 50, 50)
	if d.Blocks[0].ImageSrc != "" {
		t.Fatalf("ReplaceImageSrc on a text line changed it: %+v", d.Blocks[0])
	}

	d = newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageFloat(FloatRight)
	d.SetImageWrapContour(true)
	d.SetImageClip(0.1, 0.2, 0.3, 0.4)
	d.StepImageRotation()

	const replacementSrc = "data:image/png;base64,differentpayload"
	d.ReplaceImageSrc(replacementSrc, 300, 150)

	m := d.Blocks[0]
	if m.ImageSrc != replacementSrc || m.ImageW != 300 || m.ImageH != 150 {
		t.Fatalf("ReplaceImageSrc didn't stick: %+v", m)
	}
	if m.ImageFloat != FloatRight || !m.WrapContour {
		t.Fatalf("ReplaceImageSrc changed float/wrap: %+v", m)
	}
	if m.ImageClipTop != 0.1 || m.ImageClipRight != 0.2 || m.ImageClipBottom != 0.3 || m.ImageClipLeft != 0.4 {
		t.Fatalf("ReplaceImageSrc changed crop: %+v", m)
	}
	if m.ImageRotation != 90 {
		t.Fatalf("ReplaceImageSrc changed rotation: %+v", m)
	}
}

func TestReplaceImageSrcRejectsInvalidInput(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0

	d.ReplaceImageSrc("", 50, 50)
	d.ReplaceImageSrc(testImageSrc, 0, 50)
	d.ReplaceImageSrc(testImageSrc, 50, -1)

	if m := d.Blocks[0]; m.ImageSrc != testImageSrc || m.ImageW != 100 || m.ImageH != 100 {
		t.Fatalf("invalid ReplaceImageSrc calls changed the block: got %+v, want the original src/100x100", m)
	}
}

func TestWrapContourRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 100, 100)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageWrapContour(true)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-wrap")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if !got.Blocks[0].WrapContour {
		t.Fatalf("WrapContour didn't round-trip: %+v", got.Blocks[0])
	}
	if got.Contours == nil {
		t.Fatalf("a loaded document must start with a non-nil contour cache for the editor's scan to fill")
	}
}
