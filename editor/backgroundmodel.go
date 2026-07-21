// backgroundmodel.go is task #82's own pure logic -- a per-page
// background image, in one of three modes: a single fixed image
// behind every page, or one picked per page from a list ("random
// from list" -- see backgroundImageForPage's own doc comment for why
// that's a deterministic pick, not a literal reroll on every redraw).
// "By page tag" (the third mode task #82's own title names) isn't
// attempted here: this app has no per-page metadata at all today
// (pages are a derived, computed-by-layout concept -- see
// document.pagesSpanning/pageTop -- not a stored array with room for
// a tag field), and building one just for this would mean building
// task #83's own Tag system as a side effect rather than as its own
// feature. Fixed/random cover the two modes that need nothing beyond
// a document-level image list; by-tag is deferred to whenever #83
// actually lands (see docs/ROADMAP.md's own entry for this task).
package editor

// BackgroundMode is document.BackgroundMode's own parsed form.
type BackgroundMode string

const (
	backgroundNone   BackgroundMode = ""
	backgroundFixed  BackgroundMode = "fixed"
	backgroundRandom BackgroundMode = "random"
)

// ParseBackgroundMode maps the Settings picker's string values to a
// backgroundMode, unrecognized strings degrading to backgroundNone --
// the same graceful-degrade parsePageSizeName/normalizeAlignment
// already establish for their own string-backed enums.
func ParseBackgroundMode(s string) BackgroundMode {
	switch BackgroundMode(s) {
	case backgroundFixed, backgroundRandom:
		return BackgroundMode(s)
	default:
		return backgroundNone
	}
}

// BackgroundImageForPage returns the background image src (a data:
// URL, the same self-contained scheme BlockMeta.ImageSrc already
// uses) page should render, given mode and the document's own image
// pool -- "" when backgrounds are off or the pool is empty, meaning
// "draw nothing" to the caller. Fixed mode always uses the pool's own
// first image (images[0]); random mode picks one per page via
// pageBackgroundHash rather than images[rand.Intn(len(images))]
// re-rolled on every call: the same page must always render the same
// background across repeated redraws (window resize, scroll, typing
// elsewhere in the document all trigger a redraw) -- a background
// that changed underneath the reader on every repaint would read as
// broken, not "random."
func BackgroundImageForPage(mode BackgroundMode, images []string, page int) string {
	if mode == backgroundNone || len(images) == 0 {
		return ""
	}
	if mode == backgroundFixed {
		return images[0]
	}
	return images[pageBackgroundHash(page, len(images))]
}

// pageBackgroundHash deterministically maps page to an index in
// [0, n) that looks scattered across consecutive pages (not just
// page%n's own visible cycling pattern) -- a plain multiplicative
// hash (Knuth's own constant), not a real PRNG: this only ever needs
// to look "random enough" across a handful of pages, not pass any
// statistical test. n <= 0 always resolves to 0 (the caller's own
// len(images) == 0 guard means this never actually matters, but a
// pure function shouldn't divide by a non-positive n regardless).
func pageBackgroundHash(page, n int) int {
	if n <= 0 {
		return 0
	}
	h := uint32(page+1) * 2654435761
	return int(h % uint32(n))
}

// SetBackgroundMode sets document.BackgroundMode to the parsed,
// canonical form of mode -- the Settings panel's own Background mode
// picker's effect.
func (d *document) SetBackgroundMode(mode string) {
	d.BackgroundMode = string(ParseBackgroundMode(mode))
}

// AddBackgroundImage appends src to document.BackgroundImages -- a
// no-op for an empty src. The background image manager panel's own
// "add image" file-picker result.
func (d *document) AddBackgroundImage(src string) {
	if src == "" {
		return
	}
	d.BackgroundImages = append(d.BackgroundImages, src)
}

// RemoveBackgroundImage removes the image at index i from
// document.BackgroundImages -- a no-op for an out-of-range index. The
// background image manager panel's own per-thumbnail "remove" button.
func (d *document) RemoveBackgroundImage(i int) {
	if i < 0 || i >= len(d.BackgroundImages) {
		return
	}
	d.BackgroundImages = append(d.BackgroundImages[:i], d.BackgroundImages[i+1:]...)
}

// CoverFit scales an image of natural size (imgW, imgH) up or down to
// fully cover a box of size (boxW, boxH) -- CSS's own
// "background-size: cover" (fill the box entirely, cropping whichever
// dimension overflows), the opposite tradeoff from
// imageDisplaySize's own "contain, never crop" scaling for an in-flow
// image. Returns the image's own drawn size (always >= the box in
// both dimensions) and the offset (<= 0 in whichever dimension
// overflows) that centers it within the box -- main.gox's own
// drawPageBackground draws at exactly this rect, clipped to the box
// so the overflow never paints outside it. A degenerate (<=0) input
// in any dimension returns all zeros rather than dividing by zero.
func CoverFit(imgW, imgH, boxW, boxH float64) (drawW, drawH, offsetX, offsetY float64) {
	if imgW <= 0 || imgH <= 0 || boxW <= 0 || boxH <= 0 {
		return 0, 0, 0, 0
	}
	scale := boxW / imgW
	if hScale := boxH / imgH; hScale > scale {
		scale = hScale
	}
	drawW, drawH = imgW*scale, imgH*scale
	offsetX = (boxW - drawW) / 2
	offsetY = (boxH - drawH) / 2
	return drawW, drawH, offsetX, offsetY
}
