package native

import (
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/goxgio"
)

// TestFormatMarginMatchesRealNumberFormatting proves formatMargin
// formats the same way editor/styleeditor.go's own formatNumber does
// (strconv.FormatFloat(v, 'g', -1, 64)) -- confirmed directly against a
// couple of representative values, including one (2.0) whose 'g'
// formatting drops the trailing ".0" the same way a real margin field
// showing a whole-inch value should.
func TestFormatMarginMatchesRealNumberFormatting(t *testing.T) {
	cases := []struct {
		v    float64
		want string
	}{
		{0.5, "0.5"},
		{2.0, "2"},
		{1.25, "1.25"},
	}
	for _, c := range cases {
		if got := formatMargin(c.v); got != c.want {
			t.Errorf("formatMargin(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// TestParseMarginOrFallsBackOnBadInput proves parseMarginOr keeps the
// margin's own current resolved value on a blank/unparseable field
// rather than clobbering it with zero -- mirrors
// parseStyleNumberOr's own "a bad number field doesn't clobber a good
// value" rule.
func TestParseMarginOrFallsBackOnBadInput(t *testing.T) {
	if got, want := parseMarginOr("1.5", 1.0), 1.5; got != want {
		t.Errorf("parseMarginOr(%q, %v) = %v, want %v", "1.5", 1.0, got, want)
	}
	if got, want := parseMarginOr("", 1.0), 1.0; got != want {
		t.Errorf("parseMarginOr(%q, %v) = %v, want %v (fallback for a blank field)", "", 1.0, got, want)
	}
	if got, want := parseMarginOr("not a number", 2.5), 2.5; got != want {
		t.Errorf("parseMarginOr(%q, %v) = %v, want %v (fallback for an unparseable field)", "not a number", 2.5, got, want)
	}
}

// TestOpenMarginsPanelSeedsMarginsStateFromRealDocument proves
// OpenMarginsPanel reads doc.Doc's own real, current resolved margins
// -- not a hardcoded default -- into ms, converted to inches and
// formatted the same way formatMargin does.
func TestOpenMarginsPanelSeedsMarginsStateFromRealDocument(t *testing.T) {
	doc := NewDocState("margins-open-test")
	doc.Doc.SetMargins(0.5, 1.5, 2.0, 0.75)

	renderer := goxgio.New()
	ms := &MarginsState{}
	OpenMarginsPanel(renderer, doc, ms)

	if ms.Left != "0.5" {
		t.Errorf("ms.Left = %q, want %q", ms.Left, "0.5")
	}
	if ms.Top != "1.5" {
		t.Errorf("ms.Top = %q, want %q", ms.Top, "1.5")
	}
	if ms.Right != "2" {
		t.Errorf("ms.Right = %q, want %q", ms.Right, "2")
	}
	if ms.Bottom != "0.75" {
		t.Errorf("ms.Bottom = %q, want %q", ms.Bottom, "0.75")
	}
}

// TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout proves
// OpenMarginsPanel's own use of goxgio.Renderer.SetValue actually
// reaches the real widget.Editor, even when called (as
// WireToolbarMarginsButton always does) before the panel has ever been
// laid out -- the exact gap SetValue was built to close, see
// marginspanel.go's own package doc comment. Typing "x" right after
// confirms it landed *before* the seed: WireMarginsPanel's own "change"
// handler reports the post-edit text as "x0.5", not just "x" -- the
// same prepend-before-a-seed proof
// TestToolbarColorInputsFireThroughRealTyping already establishes for
// toolbar-color/toolbar-highlight (if SetValue hadn't taken effect the
// field would still be blank and the result would just be "x").
func TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("margins-seed-before-layout-test")
	doc.Doc.SetMargins(0.5, 1.5, 2.0, 0.75)
	ms := &MarginsState{}
	WireMarginsPanel(renderer, doc, ms, func() {})

	// Called with no prior Layout of the panel at all -- exactly how
	// WireToolbarMarginsButton's own click handler calls it.
	OpenMarginsPanel(renderer, doc, ms)

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	frame := func() {
		RenderMarginsPanel(gtx, th, renderer)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Focus("margins-left") {
		t.Fatal(`Focus("margins-left"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "x"})
	gtx.Reset()
	frame()

	if ms.Left != "x0.5" {
		t.Fatalf("ms.Left after typing \"x\" = %q, want %q (SetValue's own \"0.5\" seed, with \"x\" typed before it)", ms.Left, "x0.5")
	}
}

// TestMarginsPanelCloseButtonFiresThroughRealClick proves
// WireMarginsPanel's own close wiring works end to end against the
// real, unmodified MarginsPanel tree -- mirrors
// TestFindPanelCloseButtonFiresThroughRealClick/
// TestHistoryPanelCloseButtonFiresThroughRealClick.
func TestMarginsPanelCloseButtonFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("margins-close-test")
	ms := &MarginsState{}
	var closed int
	WireMarginsPanel(renderer, doc, ms, func() { closed++ })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 400)},
		}
		RenderMarginsPanel(gtx, th, renderer)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()
	if closed != 0 {
		t.Fatal("onClose fired before any click")
	}

	if !renderer.Click("margins-close") {
		t.Fatal(`Click("margins-close"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if closed != 1 {
		t.Fatalf("after clicking Close, closed = %d, want 1", closed)
	}
}

// TestToolbarMarginsButtonOpensAndSeedsMarginsPanel proves
// WireToolbarMarginsButton works end to end against ToolbarNode(): a
// real click on "toolbar-margins" fires onOpen and populates ms from
// the real document -- mirrors
// TestToolbarFindButtonOpensFindPanel/TestToolbarHistoryButtonOpensHistoryPanel.
func TestToolbarMarginsButtonOpensAndSeedsMarginsPanel(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("margins-toolbar-open-test")
	doc.Doc.SetMargins(0.25, 0.25, 0.25, 0.25)
	ms := &MarginsState{}
	var opened bool
	WireToolbarMarginsButton(renderer, doc, ms, func() { opened = true })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 400)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()
	if opened {
		t.Fatal("onOpen fired before any click")
	}

	if !renderer.Click("toolbar-margins") {
		t.Fatal(`Click("toolbar-margins"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if !opened {
		t.Fatal("WireToolbarMarginsButton's onOpen never fired after a real click on \"toolbar-margins\"")
	}
	if ms.Left != "0.25" {
		t.Fatalf("ms.Left after the real toolbar-margins click = %q, want %q", ms.Left, "0.25")
	}
}

// TestMarginsSaveAppliesRealMarginsAndRecordsUndo proves
// margins-save fires through a real click, actually mutates doc's real
// margins via model.Document.SetMargins, and records a real undo point
// -- mirrors TestFindReplaceButtonsMutateDocumentAndRecordUndo.
func TestMarginsSaveAppliesRealMarginsAndRecordsUndo(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("margins-save-test")
	ms := &MarginsState{Left: "0.5", Top: "1", Right: "1.5", Bottom: "2"}
	WireMarginsPanel(renderer, doc, ms, func() {})

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 400)},
		}
		RenderMarginsPanel(gtx, th, renderer)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see toolbar_formatting_test.go
	if !renderer.Click("margins-save") {
		t.Fatal(`Click("margins-save"): no clickable registered for that id after the first Layout`)
	}
	frame()

	left := doc.Doc.EffectiveMarginLeft() / 96.0
	if left != 0.5 {
		t.Fatalf("EffectiveMarginLeft() in inches = %v, want 0.5", left)
	}
	bottom := doc.Doc.EffectiveMarginBottom() / 96.0
	if bottom != 2 {
		t.Fatalf("EffectiveMarginBottom() in inches = %v, want 2", bottom)
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after margins-save (a real undo point)", len(doc.History()), historyBefore+1)
	}
}
