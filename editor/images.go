//go:build js && wasm

package editor

import (
	"encoding/base64"
	"strings"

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
	// image-replace-file-input (task #119) is the "Replace Image…"
	// context-menu action's own file picker -- opened directly by
	// canvascontextmenu.go (no toolbar button of its own), same
	// change-handler shape as image-file-input above but calling
	// replaceImageFile instead of insertImageFile.
	replaceInput := ed.element("image-replace-file-input")
	ed.on("image-replace-file-input", "change", func() {
		files := replaceInput.AsInput().Files()
		if len(files) == 0 {
			return
		}
		ed.replaceImageFile(browser.WrapFile(files[0]), func() {
			replaceInput.SetValue("")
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

// replaceImageFile decodes file into a data URL the same way
// insertImageFile does, then swaps it into the image block the
// primary cursor is currently on (model.Document.ReplaceImageSrc)
// once its natural dimensions are known -- the "Replace Image…"
// context-menu action's own effect (task #119), the read-the-edited-
// file-back-in half of the "download, edit externally, replace" round
// trip downloadCurrentImage (below) starts. done resets the hidden
// <input>'s own value, same reasoning insertImageFile's own done
// parameter documents.
func (ed *editor) replaceImageFile(file browser.File, done func()) {
	go func() {
		src, err := ed.readImageSrc(file)
		if err != nil {
			return
		}
		img := ed.imageFor(src)
		replaced := false
		replaceOnce := func() {
			if replaced || img.NaturalWidth() == 0 {
				return
			}
			replaced = true
			ed.doc.ReplaceImageSrc(src, float64(img.NaturalWidth()), float64(img.NaturalHeight()))
			if done != nil {
				done()
			}
			ed.redraw()
			ed.save()
		}
		img.OnLoad(replaceOnce)
		if img.Complete() {
			replaceOnce()
		}
	}()
}

// openImageCaptionPrompt prompts for the image block under the
// primary cursor's own caption/legend text (task #158), prefilled
// with current -- the same Window.Prompt pattern tag.go's own
// openBlockTagPrompt and comment.go's own editComment both use for a
// single text field. Per Window.Prompt's own doc comment, both
// Cancel and an explicitly-blanked confirm return "", so (like
// openBlockTagPrompt) an empty answer is treated as "no change," not
// "clear" -- "Clear Caption" is its own separate context-menu item
// (canvascontextmenu.go) for that.
func (ed *editor) openImageCaptionPrompt(current string) {
	ed.promptText("Caption for this image", current, func(answer string, ok bool) {
		if !ok || answer == "" {
			return
		}
		ed.doc.SetImageCaption(answer)
		ed.redraw()
		ed.save()
	})
}

// downloadCurrentImage triggers a browser download of the image block
// the primary cursor is currently on -- the "Download Image" context-
// menu action (task #119, the write-the-file-out half of "edit with
// an external editor": a browser sandbox has no way to hand a file
// straight to an arbitrary OS app and get the edited result back
// automatically, so this downloads the image so the user can open/
// edit it in whatever app they like, then Replace Image… (above)
// brings the edited file back into this exact same block. A no-op off
// an image line, the same convention SetImageFloat/StepImageRotation/
// SetImageClip already take. ImageSrc is already a data: URL -- unlike
// export.go's downloadFile/downloadBinaryFile, no Blob/object-URL
// round trip is needed, since a data: URL is itself already a valid
// <a download> href.
func (ed *editor) downloadCurrentImage() {
	li := model.LineContaining(ed.doc.LogicalLines(), ed.doc.Cursor)
	if li < 0 || li >= len(ed.doc.Blocks) || ed.doc.Blocks[li].Kind != model.BlockImage {
		return
	}
	anchor := ed.document.CreateElement("a").AsAnchor()
	anchor.SetHref(ed.doc.Blocks[li].ImageSrc)
	anchor.SetDownload("image" + imageExtensionFromDataURL(ed.doc.Blocks[li].ImageSrc))
	anchor.Click()
}

// imageExtensionFromDataURL returns a file extension (with leading
// dot, e.g. ".jpg") matching src's own "data:image/xxx;base64,..."
// mime type, or ".png" as a safe fallback when the mime type is
// missing or unrecognized -- downloadCurrentImage's own filename
// doesn't need to be exact (the user can rename it), just plausible
// enough that opening it in a file manager or another app picks a
// sensible handler.
func imageExtensionFromDataURL(src string) string {
	const prefix = "data:image/"
	if !strings.HasPrefix(src, prefix) {
		return ".png"
	}
	rest := src[len(prefix):]
	semi := strings.IndexByte(rest, ';')
	if semi < 0 {
		return ".png"
	}
	switch mime := rest[:semi]; mime {
	case "jpeg":
		return ".jpg"
	case "png", "gif", "webp", "bmp":
		return "." + mime
	default:
		return ".png"
	}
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
