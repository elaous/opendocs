//go:build js && wasm

package editor

import (
	"encoding/base64"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// wrapModeName names a WrapContour flag the way #doc-state (and the
// toolbar Wrap picker's values) spell it.
func wrapModeName(contour bool) string {
	if contour {
		return "contour"
	}
	return "box"
}

// wireImages wires the toolbar's image-related controls: the Float/
// Wrap selects that govern how already-inserted images sit relative
// to surrounding text, and the file-picker button/hidden <input> pair
// that's one of insertImageFile's three call sites (paste and drag-
// drop, wired in wire() itself alongside the rest of the canvas/
// clipboard plumbing, are the other two).
func (ed *editor) wireImages() {
	floatSelect := ed.element("toolbar-float")
	ed.on("toolbar-float", "change", func() {
		ed.doc.SetImageFloat(model.ParseImageFloat(floatSelect.GetValue()))
		ed.redraw()
		ed.save()
	})
	wrapSelect := ed.element("toolbar-wrap")
	ed.on("toolbar-wrap", "change", func() {
		ed.doc.SetImageWrapContour(wrapSelect.GetValue() == "contour")
		ed.redraw()
		ed.save()
	})
	imageInput := ed.element("image-file-input")
	ed.on("toolbar-insert-image", "click", func() {
		imageInput.Click()
	})
	ed.on("image-file-input", "change", func() {
		files := imageInput.AsInput().Files()
		if len(files) == 0 {
			return
		}
		ed.insertImageFile(browser.WrapFile(files[0]), func() {
			imageInput.SetValue("") // so re-picking the same file fires change again
		})
	})
}

func (ed *editor) imageFor(src string) *html.ImageElement {
	if img, ok := ed.images[src]; ok {
		if img.Complete() {
			// A reloaded document starts with an empty contour cache
			// even when the <img> itself is still cached and loaded --
			// OnLoad won't re-fire, so rescan here.
			ed.ensureContour(src, img)
		}
		return img
	}
	img := ed.document.CreateElement("img").AsImage()
	ed.images[src] = img
	img.OnLoad(func() {
		ed.ensureContour(src, img)
		ed.redrawPreservingScroll()
	})
	img.SetSrc(src)
	return img
}

// readImageSrc reads file into a data URL -- the plain, direct
// ReadAsDataURL path by default, or (task #130, opt-in via the
// Settings panel's own "Strip image metadata" checkbox,
// AppConfig.StripImageMetadata) a slower ReadAsArrayBuffer + strip +
// re-encode path that removes any EXIF/XMP/IPTC metadata (GPS
// location data especially, but also camera serial number, owner
// name, or anything else a user didn't intend to publish) before the
// bytes ever become the data URL InsertImage stores. A no-op strip
// for a non-JPEG file, or a JPEG with nothing to strip -- see
// model.StripImageMetadata's own doc comment.
func (ed *editor) readImageSrc(file browser.File) (string, error) {
	if !ed.config.StripImageMetadata {
		return file.ReadAsDataURL()
	}
	raw, err := file.ReadAsArrayBuffer()
	if err != nil {
		return "", err
	}
	cleaned := model.StripImageMetadata(raw)
	return "data:" + file.Type() + ";base64," + base64.StdEncoding.EncodeToString(cleaned), nil
}

// insertImageFile decodes file into a data URL and, once its natural
// dimensions are known (InsertImage stores those on the BlockMeta so
// layout stays pure math), inserts it as an image block at the
// current cursor -- the one path behind the toolbar's file picker,
// pasting an image, and dropping one onto the canvas (see wire()'s own
// three call sites). Reading happens off the main goroutine --
// ReadAsDataURL/ReadAsArrayBuffer both block on a FileReader round
// trip. done, if non-nil, runs once the image is actually inserted;
// the file-picker call site uses it to reset the <input>'s own value
// so re-picking the same file fires change again -- paste/drop have
// nothing analogous to reset, so they pass nil.
func (ed *editor) insertImageFile(file browser.File, done func()) {
	go func() {
		src, err := ed.readImageSrc(file)
		if err != nil {
			return
		}
		img := ed.imageFor(src)
		// Insert exactly once whether decode finishes before or after
		// this code runs: OnLoad covers the still-decoding case, the
		// Complete() check covers an already-decoded one (a cache hit,
		// or a decode that beat us here) where load has already fired
		// and won't again. Both paths can race on a fast decode -- the
		// flag keeps the insert single. WASM is single-threaded, so the
		// flag needs no lock.
		inserted := false
		insertOnce := func() {
			if inserted || img.NaturalWidth() == 0 {
				return
			}
			inserted = true
			ed.doc.InsertImage(src, float64(img.NaturalWidth()), float64(img.NaturalHeight()))
			if done != nil {
				done()
			}
			ed.redraw()
			ed.save()
		}
		img.OnLoad(insertOnce)
		if img.Complete() {
			insertOnce()
		}
	}()
}

// ensureContour scans img's alpha channel into the document's contour
// cache (see document.contours) if it isn't there already.
func (ed *editor) ensureContour(src string, img *html.ImageElement) {
	if _, ok := ed.doc.Contours[src]; ok {
		return
	}
	ed.doc.Contours[src] = scanAlphaBands(ed.document, img)
}

// alphaThreshold is the alpha value (0-255) above which a pixel counts
// as opaque for contour wrap -- generous enough that anti-aliased
// shape edges count, without soft drop-shadow haze pushing text away.
const alphaThreshold = 16

// scanAlphaBands reads img's pixels back through an offscreen canvas
// and reduces them to per-band opaque X extents (alphaBand, natural
// pixel space): the image is sliced into at most 64 horizontal bands,
// and each band records the leftmost/rightmost pixel whose alpha
// crosses alphaThreshold anywhere within it. A fully transparent band
// contributes nothing, so text may flow straight through it. One-time
// per src (see ensureContour); the scan is O(pixels) on a decode-sized
// canvas, well under a frame for document-scale images.
func scanAlphaBands(doc *html.Document, img *html.ImageElement) []model.AlphaBand {
	w, h := img.NaturalWidth(), img.NaturalHeight()
	if w <= 0 || h <= 0 {
		return nil
	}
	canvas := doc.CreateElement("canvas").AsCanvas()
	canvas.SetWidth(w)
	canvas.SetHeight(h)
	ctx := canvas.GetContext2D()
	ctx.DrawImage(img.JSValue(), 0, 0)
	pix := ctx.GetImageData(0, 0, w, h).Pix

	bandRows := h / 64
	if bandRows < 1 {
		bandRows = 1
	}
	var bands []model.AlphaBand
	for y0 := 0; y0 < h; y0 += bandRows {
		y1 := y0 + bandRows
		if y1 > h {
			y1 = h
		}
		lo, hi := w, 0
		for y := y0; y < y1; y++ {
			row := y * w * 4
			for x := 0; x < w; x++ {
				if pix[row+x*4+3] > alphaThreshold {
					if x < lo {
						lo = x
					}
					if x+1 > hi {
						hi = x + 1
					}
				}
			}
		}
		if hi > lo {
			bands = append(bands, model.AlphaBand{
				Y0: float64(y0), Y1: float64(y1),
				Lo: float64(lo), Hi: float64(hi),
			})
		}
	}
	return bands
}
