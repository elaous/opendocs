// pageelementsmodel.go is task #84's own pure logic -- page numbers
// and a running header/footer, the two "page elements" that don't
// need anything beyond a per-document string/enum and a per-page
// substitution pass (main.gox's own drawPageElements does the actual
// canvas drawing, once per visible page, right alongside the page
// border/margin-guide strokes drawPages already draws there).
//
// Deliberately not attempted here: **footnotes**, the third item this
// task's own title names. A footnote needs (1) an inline reference
// mark anchored to a text position (the same kind of per-character
// metadata CommentID already is -- straightforward on its own), but
// also (2) its own content rendered at the *bottom of whichever page
// the reference happens to land on*, which means the page's own
// available content height has to shrink to make room for however
// many footnotes that page ends up with -- a layout-engine concern
// (layoutDocument itself would need to know about footnote heights
// mid-flow), not just a fixed-position draw call the way a header/
// footer/page-number is. That's materially bigger and riskier than
// this slice, the same "self-contained anchor vs. core-pipeline
// surgery" tradeoff commentmodel.go's own doc comment draws between
// comments (v1, shipped) and track changes (still open) -- left as
// its own follow-up task rather than attempted alongside page
// numbers/header/footer here.
//
// Also not attempted: per-section header/footer variation (Word's
// "different first page" / "different odd and even pages" -- a
// running header/footer here is the same text on every page, no
// per-section model at all).
package editor

import "strconv"
import "strings"

// pageNumberPosition is document.PageNumberPosition's own parsed
// form -- one of six page corners, or off. Empty means off, the same
// "empty means disabled" footing BackgroundMode already takes.
type pageNumberPosition string

const (
	PageNumberOff          pageNumberPosition = ""
	PageNumberTopLeft      pageNumberPosition = "top-left"
	PageNumberTopCenter    pageNumberPosition = "top-center"
	PageNumberTopRight     pageNumberPosition = "top-right"
	PageNumberBottomLeft   pageNumberPosition = "bottom-left"
	PageNumberBottomCenter pageNumberPosition = "bottom-center"
	PageNumberBottomRight  pageNumberPosition = "bottom-right"
)

// ParsePageNumberPosition maps the picker's string values to a
// pageNumberPosition, unrecognized strings degrading to off -- the
// same graceful-degrade parseBackgroundMode/parsePageSizeName already
// establish for their own string-backed enums.
func ParsePageNumberPosition(s string) pageNumberPosition {
	switch pageNumberPosition(s) {
	case PageNumberTopLeft, PageNumberTopCenter, PageNumberTopRight,
		PageNumberBottomLeft, PageNumberBottomCenter, PageNumberBottomRight:
		return pageNumberPosition(s)
	default:
		return PageNumberOff
	}
}

// pageNumberFormat is document.PageNumberFormat's own parsed form.
type pageNumberFormat string

const (
	pageNumberFormatPlain   pageNumberFormat = "n"
	pageNumberFormatPage    pageNumberFormat = "page-n"
	pageNumberFormatOfTotal pageNumberFormat = "n-of-total"
)

// ParsePageNumberFormat degrades an unrecognized value to
// pageNumberFormatPlain (just the number) -- the simplest, always-
// meaningful default, the same way parsePageSizeName degrades to
// Letter.
func ParsePageNumberFormat(s string) pageNumberFormat {
	switch pageNumberFormat(s) {
	case pageNumberFormatPage, pageNumberFormatOfTotal:
		return pageNumberFormat(s)
	default:
		return pageNumberFormatPlain
	}
}

// FormatPageNumber renders page (0-indexed, the same indexing
// pagesSpanning/pageTop already use) out of total pages per format --
// page+1 throughout, since a document's own first page reads as "1"
// to a reader, not "0".
func FormatPageNumber(format pageNumberFormat, page, total int) string {
	n := strconv.Itoa(page + 1)
	switch format {
	case pageNumberFormatPage:
		return "Page " + n
	case pageNumberFormatOfTotal:
		return n + " of " + strconv.Itoa(total)
	default:
		return n
	}
}

// ResolveHeaderFooterText substitutes "{page}"/"{pages}" tokens in a
// header/footer template with page's own 1-based number and the
// document's own total page count -- the one piece of per-page
// variation a running header/footer gets without a real per-section
// model (see this file's own top doc comment). An empty template
// resolves to "" without a ReplaceAll pass, so a document that never
// set a header/footer pays nothing extra per page drawn.
func ResolveHeaderFooterText(template string, page, total int) string {
	if template == "" {
		return ""
	}
	s := strings.ReplaceAll(template, "{page}", strconv.Itoa(page+1))
	s = strings.ReplaceAll(s, "{pages}", strconv.Itoa(total))
	return s
}
