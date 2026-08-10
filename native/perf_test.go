// perf_test.go adds native's own first real `go test -bench` coverage
// (task #107, Phase 60) -- the missing half of the "worth a go test
// -bench ... before it stops being fine" posture this package's own
// doc comments have repeatedly deferred to (render_document.go's own
// spellRanges/grammarIssues doc comments, persist.go's own "one
// synchronous write per call ... worth debouncing once perf actually
// matters"), never actually built until now. Mirrors
// gojiberry/buffer/gapbuffer_bench_test.go's own shape: a realistic
// document size (not a toy one- or two-character case, which would
// hide any real per-character cost), plain testing.B loops, no GPU/
// headless.Window involved -- LayoutDocument only needs a
// model.TextMeasurer (GioCanvas.MeasureTextWidth, CPU-side text
// shaping via th.Shaper, no real window), and RenderDocument only
// needs a real layout.Context wrapping a real op.Ops (canvas.Begin
// just stores it -- see that method's own doc comment); nothing here
// calls w.Frame, so no actual GPU rasterization ever happens, keeping
// these benchmarks measuring this package's own CPU cost, not the
// software-Mesa rasterizer xvfb-run wires up for every other headless-
// GPU test in this package.
//
// Run via `go test -run '^$' -bench=. .` (or -bench=BenchmarkRenderDocument
// for just one) -- `-run '^$'` matters here the same reason
// editor/perf_test.go's own doc comment gives: `go test -bench=...`
// alone still runs every real Test function in this package too
// (several seconds of headless-GPU tests) unless told not to.
//
// The real numbers this first run turned up (60-paragraph/~5,900-
// character benchDocument, this sandbox's own CPU): BenchmarkLayoutDocument
// ~18ms/op; BenchmarkRenderDocumentWithSpellGrammarCheck ~530ms/op and
// BenchmarkRenderDocumentWithoutSpellGrammarCheck ~520ms/op --
// essentially the same, meaning canvas.spell/canvas.grammar's own
// per-character range lookups are cheap in practice, not the real
// bottleneck their own doc comments might suggest; BenchmarkPersist
// ~30ms/op. The real, disclosed finding here: RenderDocument itself is
// ~30x LayoutDocument's own cost for the identical document, and
// FillText (canvas.go) is the reason why -- it re-shapes text via
// c.shaper.LayoutString on every single call, and RenderDocument calls
// it once per character (not once per same-format run), so a ~5,900-
// character document pays ~5,900 individual real text-shaping calls
// every frame. A real future optimization (batching same-format runs
// into one FillText call instead of one per rune) is now something
// this benchmark can actually prove out a before/after number for,
// rather than a change made on intuition alone -- left as a disclosed
// follow-up, not attempted this phase (which is scoped to adding
// measurement, not to a rendering-path rewrite this late in the
// thread).
package native

import (
	"image"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/opendocs/editor/model"
)

// benchParagraphs/benchSentencesPerParagraph build a realistic
// multi-page document -- large enough that layout/paint cost isn't
// dominated by fixed per-call overhead, small enough that a benchmark
// run stays in the sub-second range per iteration. Each paragraph
// includes one real misspelled word (see buildBenchDocument's own doc
// comment) so BenchmarkRenderDocumentWithSpellGrammarCheck's own
// squiggle-drawing pass has real matches to walk, not an empty
// spellRanges slice that would understate its real per-character cost.
const (
	benchParagraphs            = 60
	benchSentencesPerParagraph = 4
)

// buildBenchDocument returns a fresh *model.Document of
// benchParagraphs paragraphs, each benchSentencesPerParagraph ordinary
// sentences plus one real misspelling ("wrold", never a dictionary
// word against model.DictFor("en") -- the same real one-edit-distance
// case TestSpellGrammarPreviewAtReturnsMisspelledSuggestion already
// uses) and one real double space (a real model.GrammarCheckRanges
// trigger, doubleSpaceIssues) -- so a document built this way exercises
// both squiggle passes' own real per-character match logic, not just
// their own "no matches, skip" fast path.
func buildBenchDocument() *model.Document {
	d := model.NewDocumentWithReplica("perf-bench")
	var b strings.Builder
	for p := 0; p < benchParagraphs; p++ {
		for s := 0; s < benchSentencesPerParagraph; s++ {
			b.WriteString("The quick brown fox jumps over the lazy dog. ")
		}
		b.WriteString("This wrold has a  double space too.\n")
	}
	d.Insert(b.String())
	d.ResetCursorTo(0)
	return d
}

// BenchmarkLayoutDocument measures model.LayoutDocument's own real
// per-call cost against buildBenchDocument's own realistic document --
// the whole-document layout pass render_document.go's own
// RenderDocumentWidget and every hover.go update*Hover function all
// call at least once per real frame/pointer-move.
func BenchmarkLayoutDocument(b *testing.B) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := buildBenchDocument()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		model.LayoutDocument(canvas, d)
	}
}

// BenchmarkRenderDocumentWithSpellGrammarCheck measures RenderDocument's
// own real per-frame cost with both squiggle passes live
// (canvas.SetSpellCheck/SetGrammarCheck) -- render_document.go's own
// doc comments already flag these as recomputing model.SpellCheckRanges/
// GrammarCheckRanges fresh every single call, with no incremental
// tracking against the document's own last-seen text the way
// editor/spellcheck.go's own spellRanges cache avoids on the real web
// build. The real measured numbers (this file's own package doc
// comment) say that recompute cost turns out small relative to
// RenderDocument's own total -- worth knowing before assuming it's the
// thing to optimize first.
func BenchmarkRenderDocumentWithSpellGrammarCheck(b *testing.B) {
	th := material.NewTheme()
	dict, ok := model.DictFor("en")
	if !ok {
		b.Fatal(`model.DictFor("en") returned ok=false`)
	}
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetSpellCheck(dict, nil)
	canvas.SetGrammarCheck(true, nil)
	d := buildBenchDocument()
	lay := model.LayoutDocument(canvas, d)
	size := pageBenchConstraint(d)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: size}}
		RenderDocument(gtx, canvas, d, lay, 0)
	}
}

// BenchmarkRenderDocumentWithoutSpellGrammarCheck mirrors
// BenchmarkRenderDocumentWithSpellGrammarCheck exactly, minus
// SetSpellCheck/SetGrammarCheck -- run side by side (`go test -bench=. -benchmem .`),
// the gap between the two ns/op figures is real, isolated
// spellcheck+grammar squiggle-pass cost (canvas.spell.dict == nil
// short-circuits the whole spellRanges slice to nil the same way the
// "off" half of TestRenderDocumentPaintsSpellcheckSquiggle already
// proves) -- measured small in practice; see this file's own package
// doc comment for where RenderDocument's own real cost actually goes
// instead.
func BenchmarkRenderDocumentWithoutSpellGrammarCheck(b *testing.B) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := buildBenchDocument()
	lay := model.LayoutDocument(canvas, d)
	size := pageBenchConstraint(d)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: size}}
		RenderDocument(gtx, canvas, d, lay, 0)
	}
}

// pageBenchConstraint sizes a benchmark's own gtx.Constraints to the
// document's real page width/height (model.Document.PageDimensions),
// the same real dimensions render_document_test.go's own tests already
// constrain to -- an undersized viewport wouldn't change RenderDocument's
// own per-character cost (it walks every character regardless of
// on-screen clipping, this package has no viewport-culling of its own
// yet), but keeps this benchmark's own gtx shaped the way a real frame
// actually would be, not an arbitrary placeholder value.
func pageBenchConstraint(d *model.Document) image.Point {
	w, h := d.PageDimensions()
	return image.Pt(int(w), int(h))
}

// BenchmarkPersist measures DocState.persist's own real per-call disk-
// write cost (temp file write plus os.Rename) against
// buildBenchDocument's own realistic document size -- the baseline
// task #107 Phase 61 (debouncing persist.go's own currently-synchronous
// "one write per RecordUndoPoint/Undo/Redo call" behavior) will compare
// its own fix against. Uses b.TempDir/t.Setenv-style isolation via
// XDG_CONFIG_HOME (TestMain's own package-wide override already
// applies here too, since Benchmark functions share the same test
// binary as every Test in this package), so this never writes to a
// real user's actual config directory either.
func BenchmarkPersist(b *testing.B) {
	ds := &DocState{Doc: buildBenchDocument()}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ds.persist(); err != nil {
			b.Fatalf("persist: %v", err)
		}
	}
}
