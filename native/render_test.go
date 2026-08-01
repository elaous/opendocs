package native

import (
	"bytes"
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// TestOutlinePanelRendersThroughGoxgio drives ui.OutlinePanel() --
// a real, unmodified OnDesign UI component, not a synthetic node built
// for this test -- through goxgio.Renderer via Gio's own headless GPU
// backend, so it runs without a display server or compositor. This is
// the first genuine proof that OnDesign's real UI renders through
// goxgio at all, closing the gap the mobile-backend ROADMAP entry
// flagged: every prior phase proved goxgio itself worked (against
// synthetic nodes or the gio-counter-demo example's own Counter), but
// none of them ever imported a real editor/ui/*.gox component.
func TestOutlinePanelRendersThroughGoxgio(t *testing.T) {
	w, err := headless.NewWindow(300, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(n gox.Node) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 200)},
		}
		dims := renderer.Layout(gtx, th, n)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	// Baseline: an empty div, laid out through the exact same
	// Renderer/window/theme -- establishes what a "nothing painted"
	// frame actually looks like here (whatever the headless backend's
	// own clear color is), so the real assertion below is "OutlinePanel
	// painted something more than that," not a guess at a specific
	// clear color.
	blank, _ := frame(gox.El("div", nil))

	got, dims := frame(OutlinePanelNode())

	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Fatalf("Dimensions = %+v, want a non-zero layout: OutlinePanel's own heading/close-button/div children should have laid out to some real size", dims)
	}
	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to an empty div: OutlinePanel's own heading (\"Outline\") and close button (\"×\") text never actually got painted")
	}
}

// TestSpecialCharPanelRendersThroughGoxgio drives ui.SpecialCharPanel()
// -- the second real, unmodified OnDesign UI component tried on
// native. OutlinePanel only exercised div/button/h3; SpecialCharPanel
// additionally has a real <select>+<option> (goxgio's own custom
// dropdown widget, the one tag with no widget/material equivalent)
// and an <input type="text"> (goxgio's editor-backed text field),
// closing the remaining tag-coverage gap in what's actually been
// proven against a real component rather than synthetic nodes.
func TestSpecialCharPanelRendersThroughGoxgio(t *testing.T) {
	w, err := headless.NewWindow(300, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(n gox.Node) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 200)},
		}
		dims := renderer.Layout(gtx, th, n)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	blank, _ := frame(gox.El("div", nil))

	got, dims := frame(SpecialCharPanelNode())

	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Fatalf("Dimensions = %+v, want a non-zero layout: SpecialCharPanel's own select/input/grid children should have laid out to some real size", dims)
	}
	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to an empty div: SpecialCharPanel's own heading, select trigger, and input placeholder text never actually got painted")
	}
}

// TestOutlineCloseButtonFiresThroughRealClick proves the interactivity
// WireOutlinePanelClose adds actually works end to end against
// OutlinePanelNode() -- OnDesign's real, still-unmodified outline
// panel -- driven through goxgio's Renderer.On (ID-based delegation,
// since OutlinePanel has no onClick prop of its own to wire directly),
// using the same real-click mechanism (Renderer.Click, Gio's own
// widget.Clickable.Click()) every other button-click test in this
// thread already relies on. This is the first proof that a control on
// a real editor/ui/*.gox component, mounted unmodified through
// goxgio, can actually do something on native.
func TestOutlineCloseButtonFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(300, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var closed bool
	WireOutlinePanelClose(renderer, func() { closed = true })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 200)},
		}
		renderer.Layout(gtx, th, OutlinePanelNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if closed {
		t.Fatal("onClose fired before any click")
	}

	if !renderer.Click("outline-close") {
		t.Fatal(`Click("outline-close"): no clickable registered for that id after the first Layout -- OutlinePanel's own close button should have id "outline-close"`)
	}
	frame()

	if !closed {
		t.Fatal("WireOutlinePanelClose's onClose never fired after a real click on OutlinePanel's own close button, via goxgio's ID-based Renderer.On delegation")
	}
}

// TestSpecialCharFontChangeFiresThroughRealClick proves
// WireSpecialCharPanelFont works end to end against
// SpecialCharPanelNode() -- OnDesign's real, still-unmodified
// special-character panel. Its font picker ships with a single
// "Common Symbols" option (value ""), so this drives the exact same
// open-then-select-a-row mechanism gojiberry's own
// TestSelectOpensAndFiresOnChangeOnRealClicks established for
// <select>/<option> (Renderer.Click on the trigger id to open, then on
// "<select id>\x00<option value>" to pick a row), rather than needing
// real pointer coordinates.
func TestSpecialCharFontChangeFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(300, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var fired bool
	var lastValue string
	WireSpecialCharPanelFont(renderer, func(value string) {
		fired = true
		lastValue = value
	})

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 200)},
		}
		renderer.Layout(gtx, th, SpecialCharPanelNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if fired {
		t.Fatal("onFontChange fired before any click")
	}

	if !renderer.Click("specialchar-font") {
		t.Fatal(`Click("specialchar-font"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if !renderer.Click("specialchar-font\x00") {
		t.Fatal(`Click("specialchar-font\x00"): no clickable registered for the "Common Symbols" (value "") option row -- the dropdown should be open after the previous click`)
	}
	frame()

	if !fired {
		t.Fatal("WireSpecialCharPanelFont's onFontChange never fired after a real click on the \"Common Symbols\" option row")
	}
	if lastValue != "" {
		t.Fatalf(`onFontChange value = %q, want "" (the only option's own value)`, lastValue)
	}
}

// TestSpecialCharSearchFiresThroughRealTyping proves
// WireSpecialCharPanelSearch works end to end against
// SpecialCharPanelNode() -- OnDesign's real, still-unmodified
// special-character panel -- using goxgio's Renderer.Focus (since,
// unlike the font select, a text field can't be driven by identity
// alone: it needs real input focus before a typed key.EditEvent means
// anything) followed by a real typed key.EditEvent, the same
// dispatch gojiberry's own TestFocusFiresOnChangeWithoutAnyPointerClick
// established. This is the first proof that Focus works against a
// text field buried inside a real multi-child panel, not just a
// single isolated input.
func TestSpecialCharSearchFiresThroughRealTyping(t *testing.T) {
	w, err := headless.NewWindow(300, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var fired bool
	var lastQuery string
	WireSpecialCharPanelSearch(renderer, func(query string) {
		fired = true
		lastQuery = query
	})

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(300, 200)},
	}
	frame := func() {
		renderer.Layout(gtx, th, SpecialCharPanelNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if fired {
		t.Fatal("onSearch fired before any input")
	}

	if !renderer.Focus("specialchar-search") {
		t.Fatal(`Focus("specialchar-search"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "arrow"})
	gtx.Reset()
	frame()

	if !fired {
		t.Fatal("WireSpecialCharPanelSearch's onSearch never fired from a real typed key.EditEvent after Focus, against the real SpecialCharPanel tree")
	}
	if lastQuery != "arrow" {
		t.Fatalf("onSearch query = %q, want \"arrow\"", lastQuery)
	}
}

// TestLanguagePanelRendersThroughGoxgio drives ui.LanguagePanel() --
// the third real, unmodified OnDesign UI component tried on native.
// Neither OutlinePanel nor SpecialCharPanel has a checkbox, a <label>
// wrapping other elements, or a <select> with more than one real
// option; LanguagePanel has all three.
func TestLanguagePanelRendersThroughGoxgio(t *testing.T) {
	w, err := headless.NewWindow(300, 250)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(n gox.Node) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 250)},
		}
		dims := renderer.Layout(gtx, th, n)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 250))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	blank, _ := frame(gox.El("div", nil))

	got, dims := frame(LanguagePanelNode())

	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Fatalf("Dimensions = %+v, want a non-zero layout: LanguagePanel's own checkbox/select/status/Save children should have laid out to some real size", dims)
	}
	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to an empty div: LanguagePanel's own heading, checkbox label, and select trigger text never actually got painted")
	}
}

// TestLanguagePanelControlsFireThroughRealInteraction proves
// WireLanguagePanel works end to end against LanguagePanelNode() --
// exercising all three of its wired controls with real interaction:
// toggling the checkbox, picking a genuinely different <select>
// option ("fr", not the one "started selected"), and clicking Save.
// Unlike SpecialCharPanel's single-option font picker, this select
// has four real options, so onLanguageChange's own value can be
// checked against something meaningfully different from whatever was
// selected before.
func TestLanguagePanelControlsFireThroughRealInteraction(t *testing.T) {
	w, err := headless.NewWindow(300, 250)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var toggled, saved bool
	var lastEnabled bool
	var lastLanguage string
	WireLanguagePanel(renderer,
		func(enabled bool) { toggled = true; lastEnabled = enabled },
		func(value string) { lastLanguage = value },
		func() { saved = true },
	)

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(300, 250)},
		}
		renderer.Layout(gtx, th, LanguagePanelNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if toggled || lastLanguage != "" || saved {
		t.Fatal("a handler fired before any interaction")
	}

	if !renderer.Toggle("settings-spellcheck-enabled") {
		t.Fatal(`Toggle("settings-spellcheck-enabled"): no checkbox registered for that id after the first Layout`)
	}
	frame()
	if !toggled {
		t.Fatal("onSpellcheckToggle never fired after a real click on the checkbox")
	}
	if !lastEnabled {
		t.Fatalf("onSpellcheckToggle enabled = %v, want true (checkbox starts unchecked, one real click should check it)", lastEnabled)
	}

	if !renderer.Click("settings-spellcheck-language") {
		t.Fatal(`Click("settings-spellcheck-language"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if !renderer.Click("settings-spellcheck-language\x00fr") {
		t.Fatal(`Click("settings-spellcheck-language\x00fr"): no clickable registered for the "French" option row -- the dropdown should be open after the previous click`)
	}
	frame()
	if lastLanguage != "fr" {
		t.Fatalf("onLanguageChange value = %q, want \"fr\"", lastLanguage)
	}

	if !renderer.Click("settings-spellcheck-save") {
		t.Fatal(`Click("settings-spellcheck-save"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if !saved {
		t.Fatal("onSave never fired after a real click on the Save button")
	}
}

// TestToolbarRendersThroughGoxgio drives ui.Toolbar() -- the app's
// real primary toolbar, by far the largest and densest real component
// tried on native so far (317 lines, dozens of buttons/selects
// against every panel-relevant one before it). It's the first proof
// that goxgio's tag coverage holds up against a tree this size and
// shape, not just the handful of small, hand-picked panels tried
// before it.
func TestToolbarRendersThroughGoxgio(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(n gox.Node) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		dims := renderer.Layout(gtx, th, n)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 200))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	blank, _ := frame(gox.El("div", nil))

	got, dims := frame(ToolbarNode())

	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Fatalf("Dimensions = %+v, want a non-zero layout: Toolbar's own many buttons/selects should have laid out to some real size", dims)
	}
	if bytes.Equal(blank.Pix, got.Pix) {
		t.Fatal("frame pixels identical to an empty div: Toolbar's own buttons never actually got painted")
	}
}

// TestToolbarOutlineButtonReopensOutlinePanel proves
// WireToolbarOutlineButton works end to end against ToolbarNode() --
// closing the "no way to reopen OutlinePanel" gap flagged since Phase
// 4/5: a real click on the toolbar's own "Document outline" button
// fires onOpenOutline, using its real id and the same real-click
// mechanism (Renderer.Click) every other button-click test in this
// thread relies on.
func TestToolbarOutlineButtonReopensOutlinePanel(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var opened bool
	WireToolbarOutlineButton(renderer, func() { opened = true })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if opened {
		t.Fatal("onOpenOutline fired before any click")
	}

	if !renderer.Click("toolbar-outline") {
		t.Fatal(`Click("toolbar-outline"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if !opened {
		t.Fatal("WireToolbarOutlineButton's onOpenOutline never fired after a real click on the toolbar's own \"Document outline\" button")
	}
}

// TestToolbarUndoRedoFireThroughRealClicks proves WireToolbarUndoRedo
// works end to end against ToolbarNode(): real clicks on the toolbar's
// own Undo and Redo buttons fire onUndo/onRedo independently (a click
// on Undo doesn't also fire onRedo and vice versa).
func TestToolbarUndoRedoFireThroughRealClicks(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var undone, redone int
	WireToolbarUndoRedo(renderer, func() { undone++ }, func() { redone++ })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if undone != 0 || redone != 0 {
		t.Fatal("a handler fired before any click")
	}

	if !renderer.Click("toolbar-undo") {
		t.Fatal(`Click("toolbar-undo"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if undone != 1 || redone != 0 {
		t.Fatalf("after clicking Undo: undone=%d redone=%d, want 1 and 0", undone, redone)
	}

	if !renderer.Click("toolbar-redo") {
		t.Fatal(`Click("toolbar-redo"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if undone != 1 || redone != 1 {
		t.Fatalf("after clicking Redo: undone=%d redone=%d, want 1 and 1", undone, redone)
	}
}

// TestToolbarUndoRedoRevertsRealDocument goes one step further than
// TestToolbarUndoRedoFireThroughRealClicks: it wires the real
// toolbar-undo/toolbar-redo buttons to an actual DocState (doc.go, a
// real model.Document/model.UndoState, the same pair
// cmd/native/main.go itself wires up), not counting closures, and
// confirms a real click through the real, unmodified Toolbar tree
// genuinely reverts the document's own real content -- the same
// end-to-end shape as every other "FiresThroughReal*" test in this
// file, extended to prove real behavior sits behind the click, not
// just that the click registers. Sleeps past model.UndoState's own
// 700ms undoCoalesceWindow before the second edit -- see doc_test.go's
// TestDocStateUndoRedoRevertsRealContent for why, the exact same real
// coalescing property, not a workaround for a bug.
func TestToolbarUndoRedoRevertsRealDocument(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-undo")
	seeded := doc.Doc.String()
	time.Sleep(750 * time.Millisecond)

	doc.Doc.ResetCursorTo(doc.Doc.Len())
	doc.Doc.Insert(" More text.")
	doc.RecordUndoPoint()
	edited := doc.Doc.String()
	if edited == seeded {
		t.Fatalf("second Insert had no effect: still %q", edited)
	}

	WireToolbarUndoRedo(renderer, func() { doc.Undo() }, func() { doc.Redo() })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if got := doc.Doc.String(); got != edited {
		t.Fatalf("before any click, Doc.String() = %q, want the edited text %q", got, edited)
	}

	if !renderer.Click("toolbar-undo") {
		t.Fatal(`Click("toolbar-undo"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if got := doc.Doc.String(); got != seeded {
		t.Fatalf("after clicking real Undo: Doc.String() = %q, want seed text %q", got, seeded)
	}

	if !renderer.Click("toolbar-redo") {
		t.Fatal(`Click("toolbar-redo"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if got := doc.Doc.String(); got != edited {
		t.Fatalf("after clicking real Redo: Doc.String() = %q, want the edited text %q", got, edited)
	}
}

// TestToolbarButtonsAllFireThroughRealClicks exhaustively proves
// WireToolbarButtons's table against the real, unmodified Toolbar tree:
// every single id in toolbarButtonIDs must resolve to a real clickable
// (catching a typo against toolbar.gox's own source, not just a
// hand-picked sample), and each must fire onClick exactly once from one
// real click apiece.
func TestToolbarButtonsAllFireThroughRealClicks(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	clicks := map[string]int{}
	WireToolbarButtons(renderer, func(id string) { clicks[id]++ })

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

	frame() // registers every button's own Clickable

	var missing []string
	for _, id := range toolbarButtonIDs {
		if !renderer.Click(id) {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("Click() found no registered clickable for %d/%d button ids: %v", len(missing), len(toolbarButtonIDs), missing)
	}

	frame() // drains every pending click, firing onClick for each

	var wrong []string
	for _, id := range toolbarButtonIDs {
		if clicks[id] != 1 {
			wrong = append(wrong, id)
		}
	}
	if len(wrong) > 0 {
		t.Fatalf("onClick fired an unexpected number of times (want exactly 1 each) for: %v (counts: %v)", wrong, clicks)
	}
}

// toolbarFirstOptionValues is each real <select> in Toolbar()'s own
// first <option> value, copied directly from toolbar.gox -- used to
// drive TestToolbarSelectsAllFireThroughRealPicks's own open-then-
// pick-a-real-row sequence without needing every select's own full
// option list here.
var toolbarFirstOptionValues = map[string]string{
	"toolbar-style":           "Normal",
	"toolbar-fontsize":        "0",
	"toolbar-lineheight":      "0",
	"toolbar-spacebefore":     "0",
	"toolbar-firstlineindent": "0",
	"toolbar-columngap":       "24",
	"toolbar-pagesize":        "letter",
	"toolbar-zoom":            "fit-width",
	"toolbar-float":           "none",
	"toolbar-wrap":            "box",
}

// TestToolbarSelectsAllFireThroughRealPicks exhaustively proves
// WireToolbarValueChanges against every real <select> in Toolbar
// (10 of them, each with several genuinely distinct options, unlike
// SpecialCharPanel's own single-option font picker): the same
// open-trigger-then-click-a-row mechanism
// TestSelectOpensAndFiresOnChangeOnRealClicks established in gojiberry
// itself, driven here against every select id in one pass.
func TestToolbarSelectsAllFireThroughRealPicks(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	changes := map[string]string{}
	WireToolbarValueChanges(renderer, func(id, value string) { changes[id] = value })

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

	for id, want := range toolbarFirstOptionValues {
		if !renderer.Click(id) {
			t.Fatalf(`Click(%q): no clickable registered for that id after the first Layout`, id)
		}
		frame()

		rowKey := id + "\x00" + want
		if !renderer.Click(rowKey) {
			t.Fatalf(`Click(%q): no clickable registered for %s's own first option row -- the dropdown should be open after the previous click`, rowKey, id)
		}
		frame()

		if changes[id] != want {
			t.Fatalf("onChange for %q = %q, want %q", id, changes[id], want)
		}
	}
}

// TestToolbarColorInputsFireThroughRealTyping proves
// WireToolbarValueChanges against Toolbar's own two type="color"
// <input>s (toolbar-color/toolbar-highlight) -- goxgio has no
// dedicated color-picker widget, so these behave as plain text fields,
// driven the same Focus-then-type way
// TestSpecialCharSearchFiresThroughRealTyping already established for
// a text field buried inside a real multi-child panel.
func TestToolbarColorInputsFireThroughRealTyping(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	changes := map[string]string{}
	WireToolbarValueChanges(renderer, func(id, value string) { changes[id] = value })

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	frame := func() {
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()

	// Both inputs carry a real seeded "value" attribute from
	// toolbar.gox (a starting hex color) -- widget.Editor.SetText
	// explicitly resets the caret to position 0 after seeding
	// ("Reset xoff and move the caret to the beginning", per its own
	// doc comment), so a typed key.EditEvent lands *before* that seed,
	// not into an empty field the way every other text-field test in
	// this thread gets to assume.
	seeds := map[string]string{
		"toolbar-color":     "#111827",
		"toolbar-highlight": "#fff59d",
	}
	for _, id := range []string{"toolbar-color", "toolbar-highlight"} {
		if !renderer.Focus(id) {
			t.Fatalf(`Focus(%q): no editor registered for that id after the first Layout`, id)
		}
		gtx.Reset()
		frame()

		router.Queue(key.EditEvent{Text: "x"})
		gtx.Reset()
		frame()

		want := "x" + seeds[id]
		if changes[id] != want {
			t.Fatalf("onChange for %q = %q, want %q", id, changes[id], want)
		}
	}
}

// TestAllRemainingPanelsRenderThroughGoxgio drives every panels.go
// NodeFunc -- the 24 real editor/ui panels not individually featured
// elsewhere in this file -- through goxgio.Renderer, proving goxgio's
// tag coverage holds against the full breadth of editor/ui, not just
// the hand-picked ones (OutlinePanel/SpecialCharPanel/LanguagePanel/
// Toolbar in render.go, HistoryPanel in historypanel.go, FindPanel in
// findpanel.go, MarginsPanel in marginspanel.go, SettingsPanel in
// settingspanel.go) already covered individually. One table-driven
// test with a t.Run subtest per panel (so a single panel's own failure
// is individually attributable) rather than 24 near-identical
// top-level test functions -- see panels.go's own doc comment for the
// fuller reasoning.
func TestAllRemainingPanelsRenderThroughGoxgio(t *testing.T) {
	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(n gox.Node) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 900)},
		}
		dims := renderer.Layout(gtx, th, n)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 900))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	blank, _ := frame(gox.El("div", nil))

	// These three are genuinely, permanently empty <div id="..."> nodes
	// in the real .gox source (commentpanel.gox/linkpanel.gox) -- hover
	// tooltips (comment/spell-grammar/link preview) whose real content
	// is injected as raw innerHTML by showCommentPreview/
	// showSpellGrammarPreview/showLinkPreview at hover time, entirely
	// outside the component tree these NodeFuncs return. A zero-size,
	// blank-identical render is the *correct* result for them, not a
	// failure -- unlike every other panel here, which always has some
	// static heading/label/button content of its own regardless of
	// runtime state.
	expectEmpty := map[string]bool{
		"CommentPreview":      true,
		"SpellGrammarPreview": true,
		"LinkPreview":         true,
	}

	for _, p := range remainingPanels {
		p := p
		t.Run(p.Name, func(t *testing.T) {
			got, dims := frame(p.Node())
			identical := bytes.Equal(blank.Pix, got.Pix)
			if expectEmpty[p.Name] {
				if !identical || dims.Size != (image.Point{}) {
					t.Fatalf("%s is expected to render as a permanently empty placeholder div (real content is injected by JS at hover time, outside this tree) -- got Dimensions = %+v, identical-to-blank = %v", p.Name, dims, identical)
				}
				return
			}
			if dims.Size.X == 0 || dims.Size.Y == 0 {
				t.Fatalf("Dimensions = %+v, want non-zero", dims)
			}
			if identical {
				t.Fatal("frame pixels identical to an empty div -- nothing actually got painted")
			}
		})
	}
}
