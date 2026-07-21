// marginsmodel.go is task #85's own pure logic -- per-document page
// margins (left/top/right/bottom), letting a document override the
// fixed 96px (1in) default every page used regardless of page size
// before this task existed. marginLeft/marginTop/marginRight/
// marginBottom are what every other margin-aware function in this
// package (columnContentWidth/columnLeft/pageContentBottom in this
// same file, layoutDocument, drawPages/drawPageElements, ExportPDF,
// defaultFrame) now calls instead of reaching for a bare package
// constant, the same "ask the document, don't assume a fixed number"
// shift task #56's own PageSize/pageDimensions already made for page
// dimensions themselves.
package editor

const (
	// defaultMargin is every page's own left/top/right/bottom margin
	// before this task existed (and still is, for a document that's
	// never touched the Margins panel) -- 96px, CSS 96dpi's own 1in,
	// the same convention pageSizePresets' own pixel dimensions
	// already use.
	defaultMargin = 96.0
	// pxPerInch is that same CSS 96dpi convention -- the Margins
	// panel itself reads/writes inches (a more natural unit to type
	// than a raw pixel count, the same choice the page-size picker's
	// own "Custom page width/height" prompt already makes), converted
	// at this fixed ratio.
	pxPerInch = 96.0
)

// PxToInches/inchesToPx convert between this editor's own internal
// CSS-px geometry and the Margins panel's own inch fields.
func PxToInches(px float64) float64 { return px / pxPerInch }
func inchesToPx(in float64) float64 { return in * pxPerInch }

// resolveMargin returns v if it's a real override (> 0) or
// defaultMargin otherwise -- the same "0/empty means unset, fall back
// to a sane default" footing PageW/PageH/BackgroundMode already take,
// so an older save (or a document that's never opened the Margins
// panel) keeps today's fixed-1in behavior unchanged.
func resolveMargin(v float64) float64 {
	if v > 0 {
		return v
	}
	return defaultMargin
}

func (d *document) EffectiveMarginLeft() float64   { return resolveMargin(d.MarginLeft) }
func (d *document) EffectiveMarginTop() float64    { return resolveMargin(d.MarginTop) }
func (d *document) EffectiveMarginRight() float64  { return resolveMargin(d.MarginRight) }
func (d *document) EffectiveMarginBottom() float64 { return resolveMargin(d.MarginBottom) }

// SetMargins applies four new margins, given in inches (the Margins
// panel's own unit) -- a non-positive value degrades to 0 (meaning
// "use the default"), the same graceful-degrade posture a bad width/
// height already takes in the page-size picker's own custom-size
// prompt. There's no way to set a genuine 0 (edge-to-edge) margin
// through this -- the same limit PageW/PageH's own 0-means-unset
// footing already has, not attempted here either.
func (d *document) SetMargins(leftIn, topIn, rightIn, bottomIn float64) {
	d.MarginLeft = marginPxOrZero(leftIn)
	d.MarginTop = marginPxOrZero(topIn)
	d.MarginRight = marginPxOrZero(rightIn)
	d.MarginBottom = marginPxOrZero(bottomIn)
}

func marginPxOrZero(in float64) float64 {
	if in <= 0 {
		return 0
	}
	return inchesToPx(in)
}
