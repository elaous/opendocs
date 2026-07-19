// exportpdfmodel.go holds ExportPDF, task #72's sixth export format
// and the first one that genuinely needs a third-party library: PDF
// is a real fixed-layout page-description format (fonts must be
// embedded as real glyph programs, text is drawn at explicit
// coordinates, pagination is the exporter's own job) with nothing in
// the standard library covering it, unlike RTF (exportmodel.go) and
// EPUB (exportepubmodel.go) which turned out to be plain-text/zip-of-
// small-files formats stdlib already covers. Uses
// github.com/signintech/gopdf (confirmed to build under both native
// and GOOS=js GOARCH=wasm), plus the Go project's own "Go" TrueType
// family (golang.org/x/image/font/gofont/...) embedded directly as Go
// byte slices -- gopdf always needs a real TTF registered (it has no
// built-in standard-14 font glyphs the way some PDF libraries do), and
// there is no font file anywhere in this repo to point it at, so this
// sidesteps needing one entirely.
//
// Unlike the canvas-rendered editor view (layout.go), this does its
// own word-wrapping and pagination from scratch: layout.go's line-
// breaking is fundamentally tied to a real DOM Context2D's own
// MeasureText, not reusable against gopdf's own TTF-glyph metrics.
// The wrapping/drawing pipeline here (pdfTokenize/wrapPDFTokens/
// drawPDFWrappedBlock) is deliberately simple -- greedy space-
// delimited wrap, no hyphenation, no justification -- proportionate to
// every other ExportX's own "content over presentation, not a layout-
// engine reimplementation" scope. Multi-column blocks
// (BlockMeta.ColumnCount) render as plain single-column text: real
// multi-column PDF layout is a meaningfully separate feature, not
// attempted here.
//
// Inline fidelity is intentionally narrower than Markdown/HTML/RTF's
// own: Bold/Italic (via the four registered "go" style variants),
// Underline/Strikethrough (drawn as a manual Line() under/through each
// run's own measured span, since gopdf's Text/Cell draw glyphs only,
// no built-in decoration), and Link (a real clickable
// AddExternalLink annotation over the run's own bounding box) are all
// supported; Superscript renders as plain same-size, same-baseline
// text -- real superscript needs accurate font-metric-based baseline
// shifting this package doesn't attempt to compute, so it's dropped
// rather than approximated badly, the same "flag what's simplified"
// posture ExportRTF's own image-placeholder tradeoff already takes.
// Color/Highlight are dropped too, matching every other ExportX (none
// of Markdown/HTML/RTF render them either).
package main

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strconv"
	"strings"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	pdfFontFamily     = "go"
	pdfMonoFontFamily = "gomono"

	// Font sizes deliberately match ExportRTF's own \fsNN convention
	// (in half-points there -- \fs24/\fs36/\fs32/\fs28 -- so 12/18/16/
	// 14pt here) so the two formats read as the same document at a
	// glance rather than each inventing its own type scale.
	pdfBaseFontSize   = 12.0
	pdfHeading1Size   = 18.0
	pdfHeading2Size   = 16.0
	pdfHeading3Size   = 14.0
	pdfLineHeightMult = 1.35

	// pdfListIndentPerLevel/pdfQuoteIndent also mirror ExportRTF's own
	// numbers (360/720 twips, 20 twips per point, is 18pt/36pt).
	pdfListIndentPerLevel = 18.0
	pdfQuoteIndent        = 36.0

	pdfUnderlineOffset     = 0.85 // * fontSize, below the line's own top
	pdfStrikethroughOffset = 0.5
	pdfLineStrokeWidth     = 0.6
)

// pxToPt converts one of this editor's own CSS-px geometry values
// (document.marginLeft(), pageDimensions, ...) to PDF points at the same 96dpi
// CSS convention gopdf's own conversionUnitPX constant assumes (72/96
// = 0.75) -- so Letter's 816px page width becomes exactly 612pt
// (8.5in), matching a real Letter page, not an approximation.
func pxToPt(px float64) float64 {
	return px * 0.75
}

// ExportPDF serializes d to a paginated PDF document.
func (d *document) ExportPDF() ([]byte, error) {
	w, h := d.pageDimensions()
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: pxToPt(w), H: pxToPt(h)}})
	if err := registerPDFFonts(&pdf); err != nil {
		return nil, err
	}
	pdf.SetMargins(pxToPt(d.marginLeft()), pxToPt(d.marginTop()), pxToPt(d.marginRight()), pxToPt(d.marginBottom()))
	pdf.AddPage()

	contentWidth := pxToPt(w) - pxToPt(d.marginLeft()) - pxToPt(d.marginRight())

	lines := d.logicalLines()
	for li, b := range d.Blocks {
		line := lines[li]
		if err := renderPDFBlock(&pdf, d, b, li, line, contentWidth); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if _, err := pdf.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// registerPDFFonts loads the Go font family's four style variants
// (Regular/Bold/Italic/BoldItalic, all embedded as Go byte slices via
// golang.org/x/image/font/gofont -- no font file on disk needed) under
// one family name gopdf.SetFont switches between via its own style
// string, plus a separate monospace family for code blocks.
func registerPDFFonts(pdf *gopdf.GoPdf) error {
	variants := []struct {
		data  []byte
		style int
	}{
		{goregular.TTF, gopdf.Regular},
		{gobold.TTF, gopdf.Bold},
		{goitalic.TTF, gopdf.Italic},
		{gobolditalic.TTF, gopdf.Bold | gopdf.Italic},
	}
	for _, v := range variants {
		if err := pdf.AddTTFFontDataWithOption(pdfFontFamily, v.data, gopdf.TtfOption{Style: v.style}); err != nil {
			return err
		}
	}
	return pdf.AddTTFFontData(pdfMonoFontFamily, gomono.TTF)
}

// pdfToken is one drawable unit of a wrapped line: either a run of
// text sharing one document.charFormat (further split on spaces from
// exportInlineMarkdown/HTML/RTF's own maximal-run grouping, since
// wrapping needs to break at word boundaries, not format-run
// boundaries), or a forced break standing in for a soft line break.
type pdfToken struct {
	text    string
	format  charFormat
	isBreak bool
}

// pdfTokenize walks d's characters in [lo, hi) the same maximal-run
// way exportInlineMarkdown/HTML/RTF already do, further splitting each
// run's own text into word/whitespace-run tokens so wrapPDFTokens can
// break lines between them.
func pdfTokenize(d *document, lo, hi int) []pdfToken {
	var tokens []pdfToken
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			tokens = append(tokens, pdfToken{isBreak: true})
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		for _, word := range splitOnSpaceRuns(d.textRange(i, j)) {
			tokens = append(tokens, pdfToken{text: word, format: f})
		}
		i = j
	}
	return tokens
}

// splitOnSpaceRuns splits s into alternating word/whitespace tokens
// (e.g. "a bb  c" -> ["a", " ", "bb", "  ", "c"]), never splitting
// within a run of the same kind -- wrapPDFTokens breaks lines only
// between these tokens, keeping every word intact.
func splitOnSpaceRuns(s string) []string {
	if s == "" {
		return nil
	}
	var words []string
	var cur strings.Builder
	runes := []rune(s)
	inSpace := runes[0] == ' '
	for _, r := range runes {
		isSpace := r == ' '
		if isSpace != inSpace {
			words = append(words, cur.String())
			cur.Reset()
			inSpace = isSpace
		}
		cur.WriteRune(r)
	}
	words = append(words, cur.String())
	return words
}

// setPDFTokenFont selects f's own effective style -- forceBold/
// forceItalic apply a block-level style (e.g. a heading is always
// bold) on top of, not instead of, the run's own Bold/Italic, the same
// way ExportRTF's paragraph-level `\b`/`\i` prefix and its own
// run-level wrapRTFRunFormatting compose. mono ignores all of that:
// a code block's text is always plain monospace, no inline formatting
// applied, matching every other ExportX's own "code is verbatim
// content" treatment.
func setPDFTokenFont(pdf *gopdf.GoPdf, f charFormat, mono, forceBold, forceItalic bool, size float64) error {
	if mono {
		return pdf.SetFont(pdfMonoFontFamily, "", size)
	}
	style := ""
	if forceBold || f.Bold {
		style += "B"
	}
	if forceItalic || f.Italic {
		style += "I"
	}
	return pdf.SetFont(pdfFontFamily, style, size)
}

// wrapPDFTokens greedily packs tokens into lines no wider than width,
// measuring each token with its own real font (setPDFTokenFont+
// MeasureTextWidth) rather than a single block-wide font, so a bold or
// italic run's own (typically wider) glyphs are measured accurately
// instead of assuming the block's plain-text metrics -- unlike
// gopdf's own SplitTextWithWordWrap, which only ever wraps a single
// plain string against one already-set font. A leading whitespace
// token on a new line is dropped (matching normal word-processor
// wrap); a trailing one is trimmed off the line just closed. isBreak
// tokens force a line break regardless of remaining width. An empty
// token stream still produces one (empty) line, so an empty block
// still consumes its own blank line -- the same "every block gets a
// line" invariant every other ExportX's block loop keeps.
func wrapPDFTokens(pdf *gopdf.GoPdf, tokens []pdfToken, width float64, mono, forceBold, forceItalic bool, size float64) ([][]pdfToken, error) {
	var lines [][]pdfToken
	var cur []pdfToken
	var curWidth float64
	for _, tok := range tokens {
		if tok.isBreak {
			lines = append(lines, trimTrailingSpaceToken(cur))
			cur, curWidth = nil, 0
			continue
		}
		if err := setPDFTokenFont(pdf, tok.format, mono, forceBold, forceItalic, size); err != nil {
			return nil, err
		}
		w, err := pdf.MeasureTextWidth(tok.text)
		if err != nil {
			return nil, err
		}
		if curWidth+w > width && len(cur) > 0 {
			lines = append(lines, trimTrailingSpaceToken(cur))
			cur, curWidth = nil, 0
			if strings.TrimSpace(tok.text) == "" {
				continue
			}
		}
		cur = append(cur, tok)
		curWidth += w
	}
	lines = append(lines, trimTrailingSpaceToken(cur))
	return lines, nil
}

// trimTrailingSpaceToken drops a line's own trailing whitespace-only
// token (its width would otherwise count against nothing -- there's
// no glyph after it worth right-padding for), the same "trim, don't
// preserve, boundary whitespace" idea softLineBreak handling already
// takes in wrapPDFTokens.
func trimTrailingSpaceToken(line []pdfToken) []pdfToken {
	if n := len(line); n > 0 && strings.TrimSpace(line[n-1].text) == "" {
		return line[:n-1]
	}
	return line
}

// renderPDFBlock draws one block: resolving its own font size/style/
// indent/prefix by BlockKind (mirroring ExportRTF's own per-Kind
// switch), tokenizing and wrapping its text, then drawing each wrapped
// line via drawPDFWrappedBlock. BlockImage skips text wrapping
// entirely in favor of renderPDFImage.
func renderPDFBlock(pdf *gopdf.GoPdf, d *document, b BlockMeta, li int, line lineRange, contentWidth float64) error {
	if b.Kind == BlockImage {
		return renderPDFImage(pdf, d, b, contentWidth)
	}
	if b.Kind == BlockTableCell {
		// See exportmodel.go's ExportMarkdown's own BlockTableCell case
		// for why this is a single placeholder rather than the table's
		// real content -- every cell after the first draws nothing at
		// all (unlike BlockImage, there's no equivalent "draw this
		// block's own content" call to make for it).
		if b.TableRow != 0 || b.TableCol != 0 {
			return nil
		}
		tokens := []pdfToken{{text: "[Table]", format: charFormat{Italic: true}}}
		wrapped, err := wrapPDFTokens(pdf, tokens, contentWidth, false, false, true, pdfBaseFontSize)
		if err != nil {
			return err
		}
		return drawPDFWrappedBlock(pdf, wrapped, pxToPt(d.marginLeft()), pdfBaseFontSize, false, false, true, "", 0)
	}

	fontSize := pdfBaseFontSize
	var forceBold, forceItalic, mono bool
	var indent, hang float64
	var prefix string

	switch b.Kind {
	case BlockHeading1:
		fontSize, forceBold = pdfHeading1Size, true
	case BlockHeading2:
		fontSize, forceBold = pdfHeading2Size, true
	case BlockHeading3:
		fontSize, forceBold = pdfHeading3Size, true
	case BlockQuote:
		forceItalic, indent = true, pdfQuoteIndent
	case BlockBulletItem:
		indent = pdfListIndentPerLevel * float64(b.Level+1)
		hang = pdfListIndentPerLevel
		prefix = "•"
	case BlockNumberedItem:
		indent = pdfListIndentPerLevel * float64(b.Level+1)
		hang = pdfListIndentPerLevel
		prefix = strconv.Itoa(numberedItemIndex(d.Blocks, li)) + "."
	case BlockCode:
		mono = true
	}

	tokens := pdfTokenize(d, line.Start, line.End)
	wrapped, err := wrapPDFTokens(pdf, tokens, contentWidth-indent, mono, forceBold, forceItalic, fontSize)
	if err != nil {
		return err
	}
	return drawPDFWrappedBlock(pdf, wrapped, pxToPt(d.marginLeft())+indent, fontSize, mono, forceBold, forceItalic, prefix, hang)
}

// drawPDFWrappedBlock draws tokenLines starting at x0 (the block's own
// left edge, past any list/quote indent), page-breaking before each
// line via SetNewY exactly like gopdf's own README documents (checked
// once per line, not once per block, so a block taller than a full
// page still splits across pages rather than overflowing one). Cell's
// own "current x,y is upper-left corner" semantics (unlike Text's
// baseline-relative ones) let each token's own y stay the line's plain
// top coordinate, no font-ascent estimate needed.
func drawPDFWrappedBlock(pdf *gopdf.GoPdf, tokenLines [][]pdfToken, x0, fontSize float64, mono, forceBold, forceItalic bool, prefix string, hang float64) error {
	lineHeight := fontSize * pdfLineHeightMult
	for li, tokens := range tokenLines {
		pdf.SetNewY(pdf.GetY(), lineHeight)
		y := pdf.GetY()

		if li == 0 && prefix != "" {
			if err := setPDFTokenFont(pdf, charFormat{}, mono, forceBold, forceItalic, fontSize); err != nil {
				return err
			}
			pw, err := pdf.MeasureTextWidth(prefix)
			if err != nil {
				return err
			}
			pdf.SetXY(x0-hang, y)
			if err := pdf.Cell(&gopdf.Rect{W: pw, H: lineHeight}, prefix); err != nil {
				return err
			}
		}

		x := x0
		for _, tok := range tokens {
			if err := setPDFTokenFont(pdf, tok.format, mono, forceBold, forceItalic, fontSize); err != nil {
				return err
			}
			w, err := pdf.MeasureTextWidth(tok.text)
			if err != nil {
				return err
			}
			pdf.SetXY(x, y)
			if err := pdf.Cell(&gopdf.Rect{W: w, H: lineHeight}, tok.text); err != nil {
				return err
			}
			isLink := tok.format.StyleName == "Link" && tok.format.Href != ""
			if !mono && (tok.format.Underline || isLink) {
				// A link gets the same underline treatment even when
				// its own run isn't explicitly underlined: HTML's <a>/
				// RTF's HYPERLINK field both read as links because the
				// browser/Word styles that tag/field automatically --
				// a PDF link annotation has no such reader-side
				// convention, so without this a clickable region would
				// otherwise be visually indistinguishable from plain
				// text.
				pdf.SetLineWidth(pdfLineStrokeWidth)
				pdf.Line(x, y+fontSize*pdfUnderlineOffset, x+w, y+fontSize*pdfUnderlineOffset)
			}
			if !mono && tok.format.Strikethrough {
				pdf.SetLineWidth(pdfLineStrokeWidth)
				pdf.Line(x, y+fontSize*pdfStrikethroughOffset, x+w, y+fontSize*pdfStrikethroughOffset)
			}
			if !mono && isLink {
				pdf.AddExternalLink(tok.format.Href, x, y, w, lineHeight)
			}
			x += w
		}
		pdf.SetY(y + lineHeight)
	}
	return nil
}

// renderPDFImage draws a BlockImage's own decoded picture, scaled down
// (preserving aspect ratio) to fit contentWidth when it would
// otherwise overflow it -- gopdf's own ImageFrom takes a decoded
// image.Image directly, so the data: URL (already just base64 bytes,
// see BlockMeta.ImageSrc's own doc comment) only needs an ordinary
// stdlib image.Decode, no third-party decoder. An undecodable image
// (a format image.Decode doesn't recognize, e.g. an SVG) falls back to
// the same "[Image]" placeholder ExportText/ExportRTF already use
// rather than failing the whole export over one image.
func renderPDFImage(pdf *gopdf.GoPdf, d *document, b BlockMeta, contentWidth float64) error {
	img, err := decodeDataURLImage(b.ImageSrc)
	if err != nil {
		wrapped, werr := wrapPDFTokens(pdf, []pdfToken{{text: "[Image]"}}, contentWidth, false, false, true, pdfBaseFontSize)
		if werr != nil {
			return werr
		}
		return drawPDFWrappedBlock(pdf, wrapped, pxToPt(d.marginLeft()), pdfBaseFontSize, false, false, true, "", 0)
	}

	w, h := pxToPt(b.ImageW), pxToPt(b.ImageH)
	if w <= 0 || h <= 0 {
		bounds := img.Bounds()
		w, h = float64(bounds.Dx()), float64(bounds.Dy())
	}
	if w > contentWidth {
		h *= contentWidth / w
		w = contentWidth
	}

	pdf.SetNewY(pdf.GetY(), h)
	y := pdf.GetY()
	if err := pdf.ImageFrom(img, pxToPt(d.marginLeft()), y, &gopdf.Rect{W: w, H: h}); err != nil {
		return err
	}
	pdf.SetY(y + h + pdfBaseFontSize*pdfLineHeightMult*0.3)
	return nil
}

// decodeDataURLImage decodes b.ImageSrc's own base64 payload (the part
// after the data: URL's first comma -- see InsertImage/ReadAsDataURL,
// the only place ImageSrc is ever produced) into an image.Image via
// the standard library's own format sniffing (image.Decode, backed by
// the blank-imported image/png, image/jpeg, and image/gif decoders).
func decodeDataURLImage(dataURL string) (image.Image, error) {
	_, b64, ok := strings.Cut(dataURL, ",")
	if !ok {
		b64 = dataURL
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	return img, err
}
