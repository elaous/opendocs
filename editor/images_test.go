package main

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
	if li := lineContaining(d.logicalLines(), d.Cursor); li != 1 {
		t.Fatalf("cursor on line %d, want 1 (the paragraph after the image)", li)
	}
	if got := len(d.logicalLines()); got != len(d.Blocks) {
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
	if li := lineContaining(d.logicalLines(), d.Cursor); li != 2 {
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
	w, h := imageDisplaySize(meta, 250)
	if w != 250 || h != 125 {
		t.Fatalf("imageDisplaySize(1000x500, avail 250) = %vx%v, want 250x125 (scaled down proportionally)", w, h)
	}
	w, h = imageDisplaySize(BlockMeta{ImageW: 100, ImageH: 80}, 250)
	if w != 100 || h != 80 {
		t.Fatalf("imageDisplaySize(100x80, avail 250) = %vx%v, want natural size (never scaled up)", w, h)
	}
	if w, h = imageDisplaySize(BlockMeta{}, 250); w != 0 || h != 0 {
		t.Fatalf("imageDisplaySize(no image) = %vx%v, want 0x0", w, h)
	}
}

func TestImageRowHeightFloorsAtALineAndUsesScaledHeight(t *testing.T) {
	if got, want := imageRowHeight(BlockMeta{ImageW: 400, ImageH: 300}, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(400x300, avail 624) = %v, want %v (natural height fits)", got, want)
	}
	if got, want := imageRowHeight(BlockMeta{ImageW: 1248, ImageH: 600}, 624), 300.0; got != want {
		t.Fatalf("imageRowHeight(1248x600, avail 624) = %v, want %v (scaled to half)", got, want)
	}
	if got, want := imageRowHeight(BlockMeta{ImageW: 100, ImageH: 4}, 624), lineHeight; got != want {
		t.Fatalf("imageRowHeight(sliver) = %v, want the %v floor", got, want)
	}
}

func TestImageBlockRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.InsertImage(testImageSrc, 320, 240)

	data, err := marshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := unmarshalDocument(data, "replica-img")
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
	d.selectAll()
	d.backspace()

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
