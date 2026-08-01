package native

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// findPanelTestDoc builds a plain *model.Document with real, searchable
// text -- no undo history/DocState involved, since FindState's own
// methods (unlike ReplaceCurrent/ReplaceAll's callers in WireFindPanel)
// only ever touch a *model.Document directly, mirroring
// recomputeFindMatches' own ed.doc-scoped signature.
func findPanelTestDoc(text string) *model.Document {
	d := model.NewDocumentWithReplica("findpanel-test")
	d.Insert(text)
	d.ResetCursorTo(0)
	return d
}

// TestFindStateRecomputeFindsRealMatches proves Recompute finds every
// real occurrence of a literal query against a real document's text,
// case-insensitively by default.
func TestFindStateRecomputeFindsRealMatches(t *testing.T) {
	d := findPanelTestDoc("The cat sat on the mat. CAT.")
	fs := &FindState{Query: "cat"}
	fs.Recompute(d)

	if len(fs.Matches) != 2 {
		t.Fatalf("len(Matches) = %d, want 2 (case-insensitive \"cat\"/\"CAT\")", len(fs.Matches))
	}
	if fs.Current != 0 {
		t.Fatalf("Current = %d, want 0 (cursor at 0, first match at or after it)", fs.Current)
	}
}

// TestFindStateRecomputeLandsCurrentAtOrAfterCursor proves Recompute's
// own "land on whichever match is at or after the cursor" rule, not
// always the first match in the document -- mirrors
// recomputeFindMatches' own doc comment.
func TestFindStateRecomputeLandsCurrentAtOrAfterCursor(t *testing.T) {
	d := findPanelTestDoc("cat cat cat")
	d.ResetCursorTo(4) // exactly the second "cat"'s own Start (indices 4-7)
	fs := &FindState{Query: "cat"}
	fs.Recompute(d)

	if len(fs.Matches) != 3 {
		t.Fatalf("len(Matches) = %d, want 3", len(fs.Matches))
	}
	if fs.Current != 1 {
		t.Fatalf("Current = %d, want 1 (the second \"cat\", the first match whose Start is at or after cursor 4)", fs.Current)
	}
}

// TestFindStateEmptyQueryMatchesNothing proves an empty query produces
// no matches and Current stays -1, mirroring FindMatches' own "an
// empty query matches nothing" doc comment.
func TestFindStateEmptyQueryMatchesNothing(t *testing.T) {
	d := findPanelTestDoc("some real text")
	fs := &FindState{Query: ""}
	fs.Recompute(d)

	if len(fs.Matches) != 0 {
		t.Fatalf("len(Matches) = %d, want 0 for an empty query", len(fs.Matches))
	}
	if fs.Current != -1 {
		t.Fatalf("Current = %d, want -1", fs.Current)
	}
}

// TestFindStateMatchCaseTogglesResults proves MatchCase actually
// changes which matches Recompute finds -- off finds both "cat" and
// "CAT", on finds only the exact-case one.
func TestFindStateMatchCaseTogglesResults(t *testing.T) {
	d := findPanelTestDoc("cat CAT")

	fs := &FindState{Query: "cat", MatchCase: false}
	fs.Recompute(d)
	if len(fs.Matches) != 2 {
		t.Fatalf("MatchCase off: len(Matches) = %d, want 2", len(fs.Matches))
	}

	fs.MatchCase = true
	fs.Recompute(d)
	if len(fs.Matches) != 1 {
		t.Fatalf("MatchCase on: len(Matches) = %d, want 1", len(fs.Matches))
	}
	if fs.Matches[0].Start != 0 {
		t.Fatalf("MatchCase on: match Start = %d, want 0 (the lowercase \"cat\")", fs.Matches[0].Start)
	}
}

// TestFindStateWholeWordTogglesResults proves WholeWord excludes a
// match that's only part of a longer word.
func TestFindStateWholeWordTogglesResults(t *testing.T) {
	d := findPanelTestDoc("cat concatenate")

	fs := &FindState{Query: "cat", WholeWord: false}
	fs.Recompute(d)
	if len(fs.Matches) != 2 {
		t.Fatalf("WholeWord off: len(Matches) = %d, want 2 (\"cat\" plus the \"cat\" inside \"concatenate\")", len(fs.Matches))
	}

	fs.WholeWord = true
	fs.Recompute(d)
	if len(fs.Matches) != 1 {
		t.Fatalf("WholeWord on: len(Matches) = %d, want 1", len(fs.Matches))
	}
}

// TestFindStateRegexModeFindsPatternMatches proves Regex mode compiles
// and matches a real regular expression rather than a literal
// substring, and that an invalid pattern surfaces as RegexErr with no
// matches, mirroring FindMatchesRegex's own doc comment.
func TestFindStateRegexModeFindsPatternMatches(t *testing.T) {
	d := findPanelTestDoc("cat1 cat2 dog3")

	fs := &FindState{Query: `cat\d`, Regex: true}
	fs.Recompute(d)
	if fs.RegexErr != nil {
		t.Fatalf("RegexErr = %v, want nil for a valid pattern", fs.RegexErr)
	}
	if len(fs.Matches) != 2 {
		t.Fatalf("len(Matches) = %d, want 2", len(fs.Matches))
	}

	fs.Query = `cat(`
	fs.Recompute(d)
	if fs.RegexErr == nil {
		t.Fatal("RegexErr = nil, want a compile error for an unbalanced group")
	}
	if len(fs.Matches) != 0 {
		t.Fatalf("len(Matches) = %d, want 0 after a failed compile", len(fs.Matches))
	}
}

// TestFindStateGotoCurrentSelectsTheRealMatch proves GotoCurrent
// actually moves the document's own real selection (Anchor/Cursor) to
// the current match -- the exact mechanism that lets native reuse its
// existing selection-highlight paint layer with no new rendering code,
// see this file's own package doc comment.
func TestFindStateGotoCurrentSelectsTheRealMatch(t *testing.T) {
	d := findPanelTestDoc("find this word")
	fs := &FindState{Query: "this"}
	fs.Recompute(d)
	fs.GotoCurrent(d)

	lo, hi := d.Selection()
	if lo != 5 || hi != 9 {
		t.Fatalf("Selection() = (%d, %d), want (5, 9) (\"this\")", lo, hi)
	}
}

// TestFindStateNextPrevWrap proves Next/Prev step through every match
// and wrap around at either end.
func TestFindStateNextPrevWrap(t *testing.T) {
	d := findPanelTestDoc("a a a")
	fs := &FindState{Query: "a"}
	fs.Recompute(d)
	if len(fs.Matches) != 3 {
		t.Fatalf("len(Matches) = %d, want 3", len(fs.Matches))
	}
	fs.Current = 0

	fs.Next(d)
	if fs.Current != 1 {
		t.Fatalf("after Next, Current = %d, want 1", fs.Current)
	}
	fs.Next(d)
	if fs.Current != 2 {
		t.Fatalf("after second Next, Current = %d, want 2", fs.Current)
	}
	fs.Next(d)
	if fs.Current != 0 {
		t.Fatalf("after Next past the last match, Current = %d, want 0 (wrap)", fs.Current)
	}
	fs.Prev(d)
	if fs.Current != 2 {
		t.Fatalf("after Prev from the first match, Current = %d, want 2 (wrap)", fs.Current)
	}
}

// TestFindStateToggleScopeFiltersToSelection proves ToggleScope
// captures the current selection once and Recompute then only reports
// matches entirely inside it -- mirrors toggleFindScope's own doc
// comment.
func TestFindStateToggleScopeFiltersToSelection(t *testing.T) {
	d := findPanelTestDoc("cat cat cat")
	d.Anchor, d.Cursor = 4, 11 // "cat cat" (the second and third "cat")

	fs := &FindState{Query: "cat"}
	fs.ToggleScope(d)
	if !fs.ScopeSelection {
		t.Fatal("ScopeSelection = false, want true after ToggleScope with a real selection live")
	}
	if len(fs.Matches) != 2 {
		t.Fatalf("len(Matches) = %d, want 2 (only the matches inside the captured selection)", len(fs.Matches))
	}

	fs.ToggleScope(d)
	if fs.ScopeSelection {
		t.Fatal("ScopeSelection = true, want false after a second ToggleScope")
	}
	if len(fs.Matches) != 3 {
		t.Fatalf("len(Matches) = %d, want 3 after scope is turned back off", len(fs.Matches))
	}
}

// TestFindStateReplaceCurrentMutatesDocument proves ReplaceCurrent
// actually rewrites the document's own text and reports true, and that
// a stale Current (nothing to replace) reports false and leaves the
// document untouched.
func TestFindStateReplaceCurrentMutatesDocument(t *testing.T) {
	d := findPanelTestDoc("see the cat run")
	fs := &FindState{Query: "cat", Replacement: "dog"}
	fs.Recompute(d)

	if !fs.ReplaceCurrent(d) {
		t.Fatal("ReplaceCurrent returned false with a valid Current")
	}
	if got, want := d.String(), "see the dog run"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}

	fs.Current = -1
	before := d.String()
	if fs.ReplaceCurrent(d) {
		t.Fatal("ReplaceCurrent returned true with an invalid Current")
	}
	if d.String() != before {
		t.Fatalf("document changed after a no-op ReplaceCurrent: got %q, want %q", d.String(), before)
	}
}

// TestFindStateReplaceAllMutatesEveryMatch proves ReplaceAll rewrites
// every match at once and reports true, false with nothing to replace.
func TestFindStateReplaceAllMutatesEveryMatch(t *testing.T) {
	d := findPanelTestDoc("cat cat cat")
	fs := &FindState{Query: "cat", Replacement: "dog"}
	fs.Recompute(d)

	if !fs.ReplaceAll(d) {
		t.Fatal("ReplaceAll returned false with real matches live")
	}
	if got, want := d.String(), "dog dog dog"; got != want {
		t.Fatalf("d.String() = %q, want %q", got, want)
	}

	if fs.ReplaceAll(d) {
		t.Fatal("ReplaceAll returned true with no matches left ('cat' was fully replaced)")
	}
}

// findNodeByID walks n depth-first for the descendant whose own "id"
// attribute equals id, or the zero Node (Kind == gox.KindElement's own
// zero value, Tag=="") if none matches -- a read-only counterpart to
// this package's own setNodeClassActive/replaceChildByID, used here
// only to make test assertions against FindPanelNode's own output.
func findNodeByID(n gox.Node, id string) (gox.Node, bool) {
	if idOf(n) == id {
		return n, true
	}
	for _, c := range n.Children {
		if found, ok := findNodeByID(c, id); ok {
			return found, true
		}
	}
	return gox.Node{}, false
}

func classOf(n gox.Node) string {
	for _, a := range n.Attrs {
		if a.Name == "class" {
			return a.Value
		}
	}
	return ""
}

func textOf(n gox.Node) string {
	var b strings.Builder
	if n.Kind == gox.KindText {
		b.WriteString(n.Text)
	}
	for _, c := range n.Children {
		b.WriteString(textOf(c))
	}
	return b.String()
}

// TestFindPanelNodeReflectsToggleState proves FindPanelNode actually
// derives each toggle button's own "active" class from fs, not a
// static shell -- checked directly against the returned gox.Node tree
// rather than a pixel diff, since a class attribute is exact where
// pixels would only be suggestive.
func TestFindPanelNodeReflectsToggleState(t *testing.T) {
	fs := &FindState{MatchCase: true, Regex: true}
	n := FindPanelNode(fs)

	mc, ok := findNodeByID(n, "find-match-case")
	if !ok {
		t.Fatal(`no node with id "find-match-case" in FindPanelNode's own tree`)
	}
	if !strings.Contains(classOf(mc), "active") {
		t.Fatalf("find-match-case class = %q, want it to contain \"active\" (MatchCase is true)", classOf(mc))
	}

	ww, ok := findNodeByID(n, "find-whole-word")
	if !ok {
		t.Fatal(`no node with id "find-whole-word" in FindPanelNode's own tree`)
	}
	if strings.Contains(classOf(ww), "active") {
		t.Fatalf("find-whole-word class = %q, want no \"active\" (WholeWord is false)", classOf(ww))
	}

	rx, ok := findNodeByID(n, "find-regex")
	if !ok {
		t.Fatal(`no node with id "find-regex" in FindPanelNode's own tree`)
	}
	if !strings.Contains(classOf(rx), "active") {
		t.Fatalf("find-regex class = %q, want it to contain \"active\" (Regex is true)", classOf(rx))
	}
	if !strings.Contains(classOf(rx), "find-toggle") {
		t.Fatalf("find-regex class = %q, want it to still contain the real \"find-toggle\" class from ui.FindPanel()", classOf(rx))
	}
}

// TestFindPanelNodeShowsCountAndError proves FindPanelNode injects a
// real "current/total" count and a real regex error message, mirroring
// updateFindCount's own two cases.
func TestFindPanelNodeShowsCountAndError(t *testing.T) {
	fs := &FindState{Matches: make([]model.FindMatch, 3), Current: 1}
	n := FindPanelNode(fs)
	count, ok := findNodeByID(n, "find-count")
	if !ok {
		t.Fatal(`no node with id "find-count"`)
	}
	if got, want := textOf(count), "2/3"; got != want {
		t.Fatalf("find-count text = %q, want %q", got, want)
	}

	fs2 := &FindState{RegexErr: errRegexTest{}}
	n2 := FindPanelNode(fs2)
	count2, _ := findNodeByID(n2, "find-count")
	if got, want := textOf(count2), "--"; got != want {
		t.Fatalf("find-count text with a regex error = %q, want %q", got, want)
	}
	errNode, _ := findNodeByID(n2, "find-error")
	if got, want := textOf(errNode), "bad pattern"; got != want {
		t.Fatalf("find-error text = %q, want %q", got, want)
	}
}

type errRegexTest struct{}

func (errRegexTest) Error() string { return "bad pattern" }

// findPanelFrame lays out ToolbarNode() and (if visible) FindPanelNode
// through renderer/router against w -- the combined tree a real click
// on "toolbar-find" needs to reach, since WireToolbarFindButton is
// registered against the toolbar and WireFindPanel against the panel.
func findPanelFrame(t *testing.T, w *headless.Window, renderer *goxgio.Renderer, th *material.Theme, router *input.Router, fs *FindState, visible bool) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	renderer.Layout(gtx, th, ToolbarNode())
	if visible {
		renderer.Layout(gtx, th, FindPanelNode(fs))
	}
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestToolbarFindButtonOpensFindPanel proves WireToolbarFindButton
// works end to end against the real, unmodified Toolbar tree -- mirrors
// TestToolbarHistoryButtonOpensHistoryPanel exactly.
func TestToolbarFindButtonOpensFindPanel(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("find-toolbar-open-test")
	fs := &FindState{}
	var opened bool
	WireToolbarFindButton(renderer, doc, fs, func() { opened = true })

	var router input.Router
	findPanelFrame(t, w, renderer, th, &router, fs, false)

	if opened {
		t.Fatal("onOpen fired before any click")
	}
	if !renderer.Click("toolbar-find") {
		t.Fatal(`Click("toolbar-find"): no clickable registered for that id after the first Layout`)
	}
	findPanelFrame(t, w, renderer, th, &router, fs, false)

	if !opened {
		t.Fatal("WireToolbarFindButton's onOpen never fired after a real click on \"toolbar-find\"")
	}
}

// TestFindPanelCloseButtonFiresThroughRealClick proves WireFindPanel's
// own close wiring works end to end against the real, rebuilt
// FindPanelNode tree, and that it really clears fs's own matches/
// current/scope -- mirrors TestHistoryPanelCloseButtonFiresThroughRealClick.
func TestFindPanelCloseButtonFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("find-close-test")
	fs := &FindState{Query: "native", Matches: make([]model.FindMatch, 2), Current: 0, ScopeSelection: true}
	var closed int
	WireFindPanel(renderer, doc, fs, func() { closed++ })

	var router input.Router
	findPanelFrame(t, w, renderer, th, &router, fs, true)
	if closed != 0 {
		t.Fatal("onClose fired before any click")
	}

	if !renderer.Click("find-close") {
		t.Fatal(`Click("find-close"): no clickable registered for that id after the first Layout`)
	}
	findPanelFrame(t, w, renderer, th, &router, fs, true)

	if closed != 1 {
		t.Fatalf("after clicking Close, closed = %d, want 1", closed)
	}
	if fs.Matches != nil || fs.Current != -1 || fs.ScopeSelection {
		t.Fatalf("fs after Close = %+v, want Matches nil, Current -1, ScopeSelection false", fs)
	}
}

// TestFindQueryTypingFindsRealMatches proves search-as-you-type end to
// end: a real key.EditEvent typed into the real "find-query" input,
// routed through WireFindPanel's own "change" handler, updates fs's
// own real Matches against doc's real text -- the same Focus-then-type
// mechanics TestToolbarColorInputsFireThroughRealTyping already
// established, but for an input with no seeded "value" (find-query has
// none in findpanel.gox, only a placeholder), so the typed text is the
// whole query, not a suffix landing before a seed.
func TestFindQueryTypingFindsRealMatches(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("find-query-typing-test")
	doc.Doc.SelectAll()
	doc.Doc.Delete()
	doc.Doc.Insert("hello native world")
	doc.Doc.ResetCursorTo(0)
	fs := &FindState{}
	WireFindPanel(renderer, doc, fs, func() {})

	// A real widget.Editor's own input routing needs the identical Ops
	// threaded (and Reset, not recreated) across frames to keep working
	// -- the same reason TestToolbarColorInputsFireThroughRealTyping
	// reuses one gtx/router across every frame call rather than building
	// a fresh one each time the way findPanelFrame's own click-only
	// tests do (a plain Click() doesn't need that continuity).
	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	frame := func() {
		renderer.Layout(gtx, th, ToolbarNode())
		renderer.Layout(gtx, th, FindPanelNode(fs))
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Focus("find-query") {
		t.Fatal(`Focus("find-query"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "native"})
	gtx.Reset()
	frame()

	if fs.Query != "native" {
		t.Fatalf("fs.Query = %q, want %q", fs.Query, "native")
	}
	if len(fs.Matches) != 1 {
		t.Fatalf("len(fs.Matches) = %d, want 1 (\"native\" appears once in the real document text)", len(fs.Matches))
	}
	lo, hi := doc.Doc.Selection()
	if doc.Doc.TextRange(lo, hi) != "native" {
		t.Fatalf("real document selection = %q, want %q (GotoCurrent should have selected the real match)", doc.Doc.TextRange(lo, hi), "native")
	}
}

// TestFindReplaceButtonsMutateDocumentAndRecordUndo proves
// find-replace-one/find-replace-all fire through real clicks, actually
// mutate doc's real text, and record a real undo point each -- mirrors
// TestToolbarFormattingRecordsARealUndoPoint's own posture.
func TestFindReplaceButtonsMutateDocumentAndRecordUndo(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("find-replace-test")
	doc.Doc.SelectAll()
	doc.Doc.Delete()
	doc.Doc.Insert("cat cat cat")
	doc.Doc.ResetCursorTo(0)
	fs := &FindState{Query: "cat", Replacement: "dog"}
	fs.Recompute(doc.Doc)
	WireFindPanel(renderer, doc, fs, func() {})

	var router input.Router
	findPanelFrame(t, w, renderer, th, &router, fs, true)

	historyBefore := len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see toolbar_formatting_test.go
	if !renderer.Click("find-replace-one") {
		t.Fatal(`Click("find-replace-one"): no clickable registered for that id after the first Layout`)
	}
	findPanelFrame(t, w, renderer, th, &router, fs, true)

	if !strings.HasPrefix(doc.Doc.String(), "dog cat") {
		t.Fatalf("doc.Doc.String() = %q, want it to start with %q after Replace", doc.Doc.String(), "dog cat")
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after find-replace-one (a real undo point)", len(doc.History()), historyBefore+1)
	}

	historyBefore = len(doc.History())
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see toolbar_formatting_test.go
	if !renderer.Click("find-replace-all") {
		t.Fatal(`Click("find-replace-all"): no clickable registered for that id after the first Layout`)
	}
	findPanelFrame(t, w, renderer, th, &router, fs, true)

	if strings.Contains(doc.Doc.String(), "cat") {
		t.Fatalf("doc.Doc.String() = %q, want no \"cat\" left after Replace All", doc.Doc.String())
	}
	if len(doc.History()) != historyBefore+1 {
		t.Fatalf("len(doc.History()) = %d, want %d after find-replace-all (a real undo point)", len(doc.History()), historyBefore+1)
	}
}
