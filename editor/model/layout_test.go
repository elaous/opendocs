package model

import (
	"fmt"
	"strings"
	"testing"
)

// px formats a font size exactly the way fontFor's own fmt.Sprintf
// does ("%g"), so a test can check a specific size actually appears in
// the CSS font string rather than reimplementing float formatting.
func px(size float64) string {
	return fmt.Sprintf("%g", size)
}

func TestFontForHeadingsAreBiggerAndAlwaysBold(t *testing.T) {
	plain := FontFor(BlockParagraph, NormalStyle(), CharFormat{})
	if strings.Contains(plain, "bold") {
		t.Fatalf("fontFor(paragraph, Normal, {}) = %q, should not be bold", plain)
	}

	h1 := FontFor(BlockHeading1, builtinStyles["Heading 1"], CharFormat{})
	if !strings.Contains(h1, "bold") {
		t.Fatalf("fontFor(heading1, Heading 1, {}) = %q, headings are always bold even with no explicit Bold format", h1)
	}
	if !strings.Contains(h1, px(FontSize*1.6)) {
		t.Fatalf("fontFor(heading1, Heading 1, {}) = %q, want it sized at fontSize*1.6 (%v)", h1, FontSize*1.6)
	}

	h2 := FontFor(BlockHeading2, builtinStyles["Heading 2"], CharFormat{})
	if !strings.Contains(h2, px(FontSize*1.35)) {
		t.Fatalf("fontFor(heading2, Heading 2, {}) = %q, want it sized at fontSize*1.35 (%v)", h2, FontSize*1.35)
	}

	h3 := FontFor(BlockHeading3, builtinStyles["Heading 3"], CharFormat{})
	if !strings.Contains(h3, px(FontSize*1.15)) {
		t.Fatalf("fontFor(heading3, Heading 3, {}) = %q, want it sized at fontSize*1.15 (%v)", h3, FontSize*1.15)
	}
}

func TestFontForQuoteIsAlwaysItalicCodeIsMonospace(t *testing.T) {
	// BlockQuote's italic and BlockCode's monospace are Kind-intrinsic
	// quirks that apply regardless of the style in effect -- Normal here
	// to prove neither depends on the style carrying Italic itself.
	quote := FontFor(BlockQuote, NormalStyle(), CharFormat{})
	if !strings.Contains(quote, "italic") {
		t.Fatalf("fontFor(quote, Normal, {}) = %q, quotes are always italic even with no explicit Italic format", quote)
	}
	code := FontFor(BlockCode, NormalStyle(), CharFormat{})
	if !strings.Contains(code, "monospace") {
		t.Fatalf("fontFor(code, Normal, {}) = %q, want the monospace family", code)
	}
}

func TestFontForCharFormatOverridesAndSuperscriptShrinks(t *testing.T) {
	bold := FontFor(BlockParagraph, NormalStyle(), CharFormat{Bold: true})
	if !strings.Contains(bold, "bold") {
		t.Fatalf("fontFor(paragraph, Normal, {Bold: true}) = %q, want bold", bold)
	}
	italic := FontFor(BlockParagraph, NormalStyle(), CharFormat{Italic: true})
	if !strings.Contains(italic, "italic") {
		t.Fatalf("fontFor(paragraph, Normal, {Italic: true}) = %q, want italic", italic)
	}
	sup := FontFor(BlockParagraph, NormalStyle(), CharFormat{Superscript: true})
	if !strings.Contains(sup, px(FontSize*0.65)) {
		t.Fatalf("fontFor(paragraph, Normal, {Superscript: true}) = %q, want shrunk to fontSize*0.65 (%v) so layout reserves the narrower width a smaller glyph needs", sup, FontSize*0.65)
	}
	sub := FontFor(BlockParagraph, NormalStyle(), CharFormat{Subscript: true})
	if !strings.Contains(sub, px(FontSize*0.65)) {
		t.Fatalf("fontFor(paragraph, Normal, {Subscript: true}) = %q, want shrunk to fontSize*0.65 (%v), the same shrink Superscript gets", sub, FontSize*0.65)
	}
}

func TestFontForStyleBoldItalicSizeCascade(t *testing.T) {
	// A style carrying its own Bold/Italic/FontSizeMultiplier (as a
	// custom style might, independent of any built-in) should cascade
	// into the font string exactly as a heading's built-in values do.
	custom := Style{FontSizeMultiplier: 2, Bold: true, Italic: true}
	got := FontFor(BlockParagraph, custom, CharFormat{})
	if !strings.Contains(got, "bold") || !strings.Contains(got, "italic") {
		t.Fatalf("fontFor(paragraph, custom{Bold,Italic}, {}) = %q, want both bold and italic", got)
	}
	if !strings.Contains(got, px(FontSize*2)) {
		t.Fatalf("fontFor(paragraph, custom{FontSizeMultiplier:2}, {}) = %q, want sized at fontSize*2 (%v)", got, FontSize*2)
	}
}

func TestResolveZoomFixedLeavesCurrentUnchanged(t *testing.T) {
	if got := ResolveZoom(ZoomFixed, 0.5, 900, 700, 816, 1056); got != 0.5 {
		t.Fatalf("resolveZoom(zoomFixed, 0.5, ...) = %v, want 0.5 unchanged", got)
	}
}

func TestResolveZoomFitWidthDividesAvailableByPageWidth(t *testing.T) {
	if got, want := ResolveZoom(ZoomFitWidth, 1, 408, 700, 816, 1056), 0.5; got != want {
		t.Fatalf("resolveZoom(zoomFitWidth, avail=408, pageW=816) = %v, want %v", got, want)
	}
}

func TestResolveZoomFitHeightDividesAvailableByPageHeight(t *testing.T) {
	if got, want := ResolveZoom(ZoomFitHeight, 1, 900, 528, 816, 1056), 0.5; got != want {
		t.Fatalf("resolveZoom(zoomFitHeight, avail=528, pageH=1056) = %v, want %v", got, want)
	}
}

func TestResolveZoomFitWidthFallsBackToCurrentWithNoAvailableWidth(t *testing.T) {
	// Before the DOM has laid out at all, Body().ClientWidth() can
	// report 0 -- resolveZoom must not divide by (or into) that and
	// produce a zero/degenerate zoom.
	if got := ResolveZoom(ZoomFitWidth, 1, 0, 700, 816, 1056); got != 1 {
		t.Fatalf("resolveZoom(zoomFitWidth, avail=0) = %v, want current (1) unchanged", got)
	}
}

func TestResolveZoomIgnoresPageDimensionOfZero(t *testing.T) {
	if got := ResolveZoom(ZoomFitWidth, 1, 900, 700, 0, 1056); got != 1 {
		t.Fatalf("resolveZoom(zoomFitWidth, pageW=0) = %v, want current unchanged, not a divide-by-zero result", got)
	}
	if got := ResolveZoom(ZoomFitHeight, 1, 900, 700, 816, 0); got != 1 {
		t.Fatalf("resolveZoom(zoomFitHeight, pageH=0) = %v, want current unchanged, not a divide-by-zero result", got)
	}
}

func TestFontForStyleFontFamilyCascade(t *testing.T) {
	// A style's own FontFamily wins over the plain sans-serif default
	// and BlockCode's monospace, but a character's explicit override
	// still wins over the style.
	styled := Style{FontSizeMultiplier: 1, FontFamily: "Lora"}
	got := FontFor(BlockParagraph, styled, CharFormat{})
	if !strings.Contains(got, "Lora") {
		t.Fatalf("fontFor(paragraph, style{FontFamily:Lora}, {}) = %q, want it to include the style's own family", got)
	}

	gotCode := FontFor(BlockCode, styled, CharFormat{})
	if !strings.Contains(gotCode, "Lora") || strings.Contains(gotCode, "monospace") {
		t.Fatalf("fontFor(code, style{FontFamily:Lora}, {}) = %q, want the style's family to win over BlockCode's own monospace default", gotCode)
	}

	overridden := FontFor(BlockParagraph, styled, CharFormat{FontFamily: "monospace"})
	if !strings.Contains(overridden, "monospace") || strings.Contains(overridden, "Lora") {
		t.Fatalf("fontFor(paragraph, style{FontFamily:Lora}, {FontFamily:monospace}) = %q, want the character's own explicit override to win over the style", overridden)
	}

	plain := FontFor(BlockParagraph, NormalStyle(), CharFormat{})
	if strings.Contains(plain, "Lora") {
		t.Fatalf("fontFor(paragraph, Normal, {}) = %q, want no family leaking in from an unrelated style", plain)
	}
}

func TestGutterIndentForReservesGutterSpaceForListsQuoteCode(t *testing.T) {
	// Bullet/numbered reserve markerTextGapPx (task #230's fix) on top
	// of their own base 20 -- the marker glyph itself still draws at
	// the un-padded position, so this padding is what actually leaves
	// a visible gap before the text starts.
	cases := map[BlockKind]float64{
		BlockParagraph:    0,
		BlockHeading1:     0,
		BlockBulletItem:   20 + markerTextGapPx,
		BlockNumberedItem: 20 + markerTextGapPx,
		BlockQuote:        16,
		BlockCode:         8,
	}
	for kind, want := range cases {
		if got := GutterIndentFor(kind, 0); got != want {
			t.Fatalf("gutterIndentFor(%v, 0) = %v, want %v", kind, got, want)
		}
	}
}

func TestGutterIndentForBulletItemStepsWithLevel(t *testing.T) {
	if got, want := GutterIndentFor(BlockBulletItem, 0), 20.0+markerTextGapPx; got != want {
		t.Fatalf("gutterIndentFor(bullet, 0) = %v, want %v", got, want)
	}
	if got, want := GutterIndentFor(BlockBulletItem, 1), 40.0+markerTextGapPx; got != want {
		t.Fatalf("gutterIndentFor(bullet, 1) = %v, want %v (one bulletLevelIndentPx step)", got, want)
	}
	if got, want := GutterIndentFor(BlockBulletItem, 2), 60.0+markerTextGapPx; got != want {
		t.Fatalf("gutterIndentFor(bullet, 2) = %v, want %v (two steps)", got, want)
	}
	// A numbered item's own gutter doesn't step with level -- nesting
	// is a bullet-list-only concept (this file's own doc comment).
	if got, want := GutterIndentFor(BlockNumberedItem, 2), 20.0+markerTextGapPx; got != want {
		t.Fatalf("gutterIndentFor(numbered, 2) = %v, want %v (level ignored)", got, want)
	}
}

func TestIndentForAddsStyleIndentExtraOnTopOfGutter(t *testing.T) {
	if got, want := IndentFor(BlockParagraph, NormalStyle(), 0), 0.0; got != want {
		t.Fatalf("indentFor(paragraph, Normal, 0) = %v, want %v", got, want)
	}
	styled := Style{IndentExtra: 30}
	if got, want := IndentFor(BlockParagraph, styled, 0), 30.0; got != want {
		t.Fatalf("indentFor(paragraph, {IndentExtra: 30}, 0) = %v, want %v (no gutter reservation to add to)", got, want)
	}
	if got, want := IndentFor(BlockQuote, styled, 0), 16.0+30.0; got != want {
		t.Fatalf("indentFor(quote, {IndentExtra: 30}, 0) = %v, want %v (quote's own 16 gutter + style's 30)", got, want)
	}
	if got, want := IndentFor(BlockBulletItem, styled, 1), 40.0+markerTextGapPx+30.0; got != want {
		t.Fatalf("indentFor(bullet, {IndentExtra: 30}, level 1) = %v, want %v (level-1 gutter 40 + gap + style's 30)", got, want)
	}
}

func TestLineHeightForScalesByStyleMultiplier(t *testing.T) {
	for _, name := range []string{"Normal", "Heading 1", "Heading 2", "Heading 3"} {
		style := builtinStyles[name]
		if got, want := LineHeightFor(style), LineHeight*style.LineHeightMultiplier; got != want {
			t.Fatalf("lineHeightFor(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestFrameTopBaselineIsUnchangedForAnOrdinaryRow(t *testing.T) {
	// rh == LineHeight is the ordinary-paragraph case (the overwhelming
	// majority of rows): FrameTopBaseline must return frameY completely
	// unchanged, so a document that never has an oversized row lands
	// byte-identical to before task #159's fix -- no visible shift for
	// the common case, only for a row taller than LineHeight.
	frameY := 96.0
	if got := FrameTopBaseline(frameY, LineHeight); got != frameY {
		t.Fatalf("FrameTopBaseline(%v, LineHeight) = %v, want %v unchanged", frameY, got, frameY)
	}
}

func TestFrameTopBaselineCapsATallRowsOverhangAtTheOrdinaryAmount(t *testing.T) {
	// task #159: a non-floating image's row height can be many times a
	// normal text row's -- landing its baseline at the frame's own Y
	// directly (the bug) leaves RowBoxTop's own overhang above frameY
	// scaling with rh, pushing a tall row's top edge far above the
	// frame, off the page entirely. FrameTopBaseline caps that overhang
	// at exactly what an ordinary row (rh == LineHeight) already has --
	// frameY-FontSize -- for every rh above LineHeight, regardless of
	// how much taller rh actually gets.
	frameY := 96.0
	wantBoxTop := frameY - FontSize
	for _, rh := range []float64{LineHeight + 1, 40, 300, 800, 5000} {
		baseline := FrameTopBaseline(frameY, rh)
		if got := RowBoxTop(baseline, rh); got != wantBoxTop {
			t.Fatalf("RowBoxTop(FrameTopBaseline(%v, %v), %v) = %v, want %v (the same overhang an ordinary row already has, regardless of rh)", frameY, rh, rh, got, wantBoxTop)
		}
	}
}

func TestPageTopIncreasesByPageHeightPlusGap(t *testing.T) {
	d := newDocument()
	_, h := d.PageDimensions()
	if got, want := d.PageTop(0), 0.0; got != want {
		t.Fatalf("pageTop(0) = %v, want %v", got, want)
	}
	if got, want := d.PageTop(1), h+pageGap; got != want {
		t.Fatalf("pageTop(1) = %v, want %v", got, want)
	}
	if got, want := d.PageTop(2), 2*(h+pageGap); got != want {
		t.Fatalf("pageTop(2) = %v, want %v", got, want)
	}
}

func TestPageContentBottomStaysWithinThePage(t *testing.T) {
	d := newDocument()
	_, h := d.PageDimensions()
	got := d.PageContentBottom(0)
	want := h - d.EffectiveMarginBottom()
	if got != want {
		t.Fatalf("pageContentBottom(0) = %v, want %v", got, want)
	}
	// Always strictly less than the next page's own top, so content
	// never lays out into the gap between two pages.
	if got >= d.PageTop(1) {
		t.Fatalf("pageContentBottom(0) = %v should be before pageTop(1) = %v", got, d.PageTop(1))
	}
}

func TestPagesSpanningCoversTheVisibleRange(t *testing.T) {
	d := newDocument()
	_, h := d.PageDimensions()
	// Scrolled to the very top, a short viewport: only page 0 visible.
	first, last := d.PagesSpanning(0, 400)
	if first != 0 || last != 0 {
		t.Fatalf("pagesSpanning(0, 400) = (%d, %d), want (0, 0)", first, last)
	}

	// Scrolled past page 0 entirely, viewport spanning into page 2.
	first, last = d.PagesSpanning(d.PageTop(1)+10, h+pageGap+50)
	if first != 1 || last != 2 {
		t.Fatalf("pagesSpanning(pageTop(1)+10, ...) = (%d, %d), want (1, 2)", first, last)
	}
}

func TestColumnLeftDegeneratesToLeftMarginForOneColumn(t *testing.T) {
	d := newDocument()
	w, _ := d.PageDimensions()
	if got, want := d.ColumnLeft(1, 0, DefaultColumnGap), d.EffectiveMarginLeft(); got != want {
		t.Fatalf("columnLeft(1, 0, DefaultColumnGap) = %v, want %v (single-column documents must lay out exactly as before columns existed)", got, want)
	}
	if got, want := d.ColumnContentWidth(1, DefaultColumnGap), w-d.EffectiveMarginLeft()-d.EffectiveMarginRight(); got != want {
		t.Fatalf("columnContentWidth(1, DefaultColumnGap) = %v, want %v", got, want)
	}
}

func TestColumnLeftSpacesColumnsWithGapBetween(t *testing.T) {
	d := newDocument()
	pw, _ := d.PageDimensions()
	n := 3
	w := d.ColumnContentWidth(n, DefaultColumnGap)
	for c := 0; c < n; c++ {
		want := d.EffectiveMarginLeft() + float64(c)*(w+DefaultColumnGap)
		if got := d.ColumnLeft(n, c, DefaultColumnGap); got != want {
			t.Fatalf("columnLeft(%d, %d, DefaultColumnGap) = %v, want %v", n, c, got, want)
		}
	}
	// Every column, plus the gaps between them, must fit exactly within
	// the page's own content width -- no column bleeds into the right
	// margin or overlaps its neighbor.
	lastColumnRight := d.ColumnLeft(n, n-1, DefaultColumnGap) + w
	wantRight := pw - d.EffectiveMarginRight()
	if lastColumnRight != wantRight {
		t.Fatalf("last column's right edge = %v, want %v (pageWidth - marginRight)", lastColumnRight, wantRight)
	}
}

func TestPageForYMatchesPageTop(t *testing.T) {
	d := newDocument()
	if got, want := d.pageForY(0), 0; got != want {
		t.Fatalf("pageForY(0) = %d, want %d", got, want)
	}
	if got, want := d.pageForY(d.PageTop(2)+10), 2; got != want {
		t.Fatalf("pageForY(pageTop(2)+10) = %d, want %d", got, want)
	}
}

// TestHitTestBreaksYTiesByX simulates two side-by-side columns sharing
// the same Y range -- column count is a per-block property now (see
// blocks.go's BlockMeta.ColumnCount), so there's no single page-wide
// count hitTest's caller could resolve a click's X against ahead of
// time the way pageForY resolves the page. hitTest must instead
// disambiguate a same-Y click using the actual character positions
// already computed for it.
func TestHitTestBreaksYTiesByX(t *testing.T) {
	d := newDocument()
	n := 3
	col0Left, col1Left, col2Left := d.ColumnLeft(n, 0, DefaultColumnGap), d.ColumnLeft(n, 1, DefaultColumnGap), d.ColumnLeft(n, 2, DefaultColumnGap)
	lay := &Layout{Chars: []CharLayout{
		{X: col0Left, Y: 100, Line: 0, Page: 0, Column: 0},
		{X: col1Left, Y: 100, Line: 1, Page: 0, Column: 1},
		{X: col2Left, Y: 100, Line: 2, Page: 0, Column: 2},
	}}

	for _, tc := range []struct {
		clickX   float64
		wantChar int
	}{
		{col0Left + 2, 0},
		{col1Left + 2, 1},
		{col2Left + 2, 2},
	} {
		if got := HitTest(lay, 0, tc.clickX, 100); got != tc.wantChar {
			t.Fatalf("hitTest(clickX=%v, clickY=100) = %d, want %d (nearest column's character, despite every column sharing Y=100)", tc.clickX, got, tc.wantChar)
		}
	}
}

func TestPageAtIsAlwaysZeroWhilePageless(t *testing.T) {
	d := newTestDoc("x")
	_, h := d.PageDimensions()
	deepY := h*3 + 100 // well into what paged view would call page 3

	if got, want := d.PageAt(deepY), d.pageForY(deepY); got != want {
		t.Fatalf("paged pageAt(%v) = %d, want pageForY's %d", deepY, got, want)
	}
	d.Pageless = true
	if got := d.PageAt(deepY); got != 0 {
		t.Fatalf("pageless pageAt(%v) = %d, want 0 (one endless page)", deepY, got)
	}
}

func TestPageDimensionsDefaultsToLetter(t *testing.T) {
	d := newDocument()
	w, h := d.PageDimensions()
	if want := pageSizePresets[pageSizeLetter]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions() on a fresh document = %vx%v, want Letter %vx%v", w, h, want[0], want[1])
	}
}

func TestPageDimensionsResolvesA4AndCustom(t *testing.T) {
	d := newDocument()
	d.PageSize = "a4"
	w, h := d.PageDimensions()
	if want := pageSizePresets[pageSizeA4]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions(a4) = %vx%v, want %vx%v", w, h, want[0], want[1])
	}

	d.PageSize = "custom"
	d.PageW, d.PageH = 500, 700
	if w, h := d.PageDimensions(); w != 500 || h != 700 {
		t.Fatalf("pageDimensions(custom, 500x700) = %vx%v, want 500x700", w, h)
	}
}

func TestPageDimensionsCustomFallsBackToLetterWhenUnset(t *testing.T) {
	d := newDocument()
	d.PageSize = "custom" // PageW/PageH never set -- degenerate 0x0 must not happen
	w, h := d.PageDimensions()
	if want := pageSizePresets[pageSizeLetter]; w != want[0] || h != want[1] {
		t.Fatalf("pageDimensions(custom, unset dims) = %vx%v, want the Letter fallback %vx%v", w, h, want[0], want[1])
	}
}

func TestParsePageSizeNameDegradesUnrecognizedToLetter(t *testing.T) {
	for _, s := range []string{"letter", ""} {
		if got := ParsePageSizeName(s); got != pageSizeLetter {
			t.Fatalf("parsePageSizeName(%q) = %v, want letter", s, got)
		}
	}
	if got := ParsePageSizeName("a4"); got != pageSizeA4 {
		t.Fatalf("parsePageSizeName(a4) = %v, want a4", got)
	}
	if got := ParsePageSizeName("custom"); got != pageSizeCustom {
		t.Fatalf("parsePageSizeName(custom) = %v, want custom", got)
	}
	if got := ParsePageSizeName("bogus"); got != pageSizeLetter {
		t.Fatalf("parsePageSizeName(bogus) = %v, want the Letter fallback", got)
	}
}

func TestNormalizeAlignmentDegradesUnrecognizedToLeft(t *testing.T) {
	for _, s := range []string{"", "bogus"} {
		if got := NormalizeAlignment(s); got != AlignLeft {
			t.Fatalf("normalizeAlignment(%q) = %v, want left", s, got)
		}
	}
	for _, s := range []string{AlignCenter, AlignRight, AlignJustify} {
		if got := NormalizeAlignment(s); got != s {
			t.Fatalf("normalizeAlignment(%q) = %v, want unchanged", s, got)
		}
	}
}

func TestApplyRowAlignmentLeftIsANoOp(t *testing.T) {
	chars := []CharLayout{{X: 100, Line: 0}, {X: 110, Line: 0}}
	got := ApplyRowAlignment(chars, []rune("ab"), []int{0}, []string{AlignLeft}, []float64{100}, []float64{120}, []float64{200})
	if got[0].X != 100 || got[1].X != 110 {
		t.Fatalf("left alignment changed positions: %+v", got)
	}
}

func TestApplyRowAlignmentCenterShiftsByHalfTheExtraSpace(t *testing.T) {
	chars := []CharLayout{{X: 100, Line: 0}, {X: 110, Line: 0}}
	// Content spans [100,120), available width 200 -- 180px of slack,
	// so center shifts everything by half of that, 90.
	got := ApplyRowAlignment(chars, []rune("ab"), []int{0}, []string{AlignCenter}, []float64{100}, []float64{120}, []float64{200})
	if got[0].X != 190 || got[1].X != 200 {
		t.Fatalf("center alignment = %+v, want X shifted by 90", got)
	}
}

func TestApplyRowAlignmentRightShiftsByTheFullExtraSpace(t *testing.T) {
	chars := []CharLayout{{X: 100, Line: 0}, {X: 110, Line: 0}}
	got := ApplyRowAlignment(chars, []rune("ab"), []int{0}, []string{AlignRight}, []float64{100}, []float64{120}, []float64{200})
	if got[0].X != 280 || got[1].X != 290 {
		t.Fatalf("right alignment = %+v, want X shifted by 180", got)
	}
}

func TestApplyRowAlignmentAlreadyFullWidthRowIsANoOp(t *testing.T) {
	// Content already fills (here, exactly matches) the available
	// width -- no slack to redistribute, regardless of alignment.
	chars := []CharLayout{{X: 100, Line: 0}, {X: 110, Line: 0}}
	got := ApplyRowAlignment(chars, []rune("ab"), []int{0}, []string{AlignCenter}, []float64{100}, []float64{300}, []float64{200})
	if got[0].X != 100 || got[1].X != 110 {
		t.Fatalf("a full-width row was still shifted: %+v", got)
	}
}

func TestApplyRowAlignmentJustifyStretchesInteriorSpacesOnANonLastRow(t *testing.T) {
	// Two visual rows of the same paragraph (logical line 0): row 0 is
	// "a bc" (one interior space, index 1) -- not the paragraph's last
	// row (row 1, "d", also belongs to logical line 0) -- so it gets
	// justified; row 1 doesn't (see the sibling "leaves the last row"
	// test below).
	runes := []rune("a bcd")
	chars := []CharLayout{
		{X: 100, Line: 0}, // 'a'
		{X: 110, Line: 0}, // ' '
		{X: 120, Line: 0}, // 'b'
		{X: 130, Line: 0}, // 'c'
		{X: 200, Line: 1}, // 'd'
	}
	got := ApplyRowAlignment(chars, runes, []int{0, 0}, []string{AlignJustify},
		[]float64{100, 200}, []float64{140, 210}, []float64{220, 50})
	// Row 0: content spans [100,140), available width 220 -- 180px of
	// slack, one interior space (index 1) to absorb it. A space's own
	// stretch pushes what comes *after* it, not its own glyph position
	// (invisible either way) -- 'a' and the space itself stay put,
	// 'b'/'c' shift by the full 180.
	if got[0].X != 100 || got[1].X != 110 {
		t.Fatalf("justify moved a character at or before the stretched space: %+v", got)
	}
	if got[2].X != 300 || got[3].X != 310 {
		t.Fatalf("justify = %+v, want 'b'/'c' shifted by the full 180px slack", got)
	}
	if got[4].X != 200 {
		t.Fatalf("row 1 changed even though only row 0 had slack to redistribute: %+v", got)
	}
}

func TestApplyRowAlignmentJustifyLeavesTheLastRowOfAParagraphUnstretched(t *testing.T) {
	runes := []rune("a b")
	chars := []CharLayout{
		{X: 100, Line: 0}, {X: 110, Line: 0}, {X: 120, Line: 0},
	}
	// A single row that is also the (only, so also last) row of
	// logical line 0.
	got := ApplyRowAlignment(chars, runes, []int{0}, []string{AlignJustify}, []float64{100}, []float64{130}, []float64{200})
	if got[0].X != 100 || got[1].X != 110 || got[2].X != 120 {
		t.Fatalf("justify stretched the paragraph's own last row: %+v", got)
	}
}

func TestApplyRowAlignmentJustifyWithNoInteriorSpaceIsANoOp(t *testing.T) {
	// Row 0 ("abc", no space at all) isn't the paragraph's last row --
	// confirming "nothing to stretch" is a distinct code path from
	// "this is the paragraph's last row" above.
	runes := []rune("abcX")
	chars := []CharLayout{
		{X: 100, Line: 0}, {X: 110, Line: 0}, {X: 120, Line: 0},
		{X: 200, Line: 1},
	}
	got := ApplyRowAlignment(chars, runes, []int{0, 0}, []string{AlignJustify},
		[]float64{100, 200}, []float64{130, 210}, []float64{200, 50})
	if got[0].X != 100 || got[1].X != 110 || got[2].X != 120 {
		t.Fatalf("justify with no interior space changed positions: %+v", got)
	}
}
