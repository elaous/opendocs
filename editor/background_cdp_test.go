//go:build cdp

package editor

// background_cdp_test.go is the chromedp port of
// e2e/verify_background.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// writeSolidColorPNGCDP writes a 40x40 solid-color PNG to path -- the
// Go counterpart of verify_background.ts's own
// solidColorPNGBase64+setInputFiles({buffer: ...}): chromedp's
// SetUploadFiles needs a real file on disk, not raw bytes, so this
// writes one directly via image/png instead of round-tripping through
// an in-page <canvas>.toDataURL the way the Playwright script does.
func writeSolidColorPNGCDP(t *testing.T, path string, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := range 40 {
		for x := range 40 {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Fatalf("closing %s: %v", path, err)
		}
	}()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encoding PNG to %s: %v", path, err)
	}
}

// TestBackgroundEndToEndCDP mirrors verify_background.ts: the mode
// picker (None/Fixed/Random), the Add Image file picker's own live
// thumbnail list with Remove, and that a Fixed background actually
// paints behind page content -- read back as a real canvas pixel, not
// just #doc-state's own backgroundMode=/backgroundImages= counters.
func TestBackgroundEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	resetScrollCDP(t, ed, b)

	// A point in the page's own right margin, outside the 96px content
	// band on every side, so it stays plain background-fill white
	// regardless of anything else drawn on the page.
	const sampleX, sampleY = 780, 400
	pixelJS := fmt.Sprintf(`document.getElementById('editor-canvas').getContext('2d').getImageData(%d, %d, 1, 1).data`, sampleX, sampleY)
	pagePixel := func() (r, g, bl int) {
		var rgb []int
		js := `(() => { const d = ` + pixelJS + `; return [d[0], d[1], d[2]]; })()`
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &rgb)); err != nil {
			t.Fatalf("reading the page pixel: %v", err)
		}
		return rgb[0], rgb[1], rgb[2]
	}

	r, g, bl := pagePixel()
	checkCDP(t, r == 255 && g == 255 && bl == 255, "expected a plain white page with no background configured, got rgb(%d,%d,%d)", r, g, bl)

	// --- Opening the panel shows its own empty state, and the mode
	// picker starts on "None" for a fresh document. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-background", chromedp.ByID),
		chromedp.WaitVisible(`#background-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("opening the Background panel: %v", err)
	}
	emptyState := textContentCDP(t, ed, "#background-list")
	checkCDP(t, strings.Contains(emptyState, "No background images yet"), "the panel should show its own empty state with no images yet")
	checkCDP(t, inputValueCDP(t, ed, "#background-mode") == "", `a fresh document should start on Background mode "None"`)

	// --- Adding an image via the hidden file input lands it in the
	// list as a thumbnail. ---
	pngPath := filepath.Join(t.TempDir(), "red.png")
	writeSolidColorPNGCDP(t, pngPath, color.RGBA{R: 220, G: 20, B: 20, A: 255})
	if err := chromedp.Run(ed.ctx, chromedp.SetUploadFiles("#background-file-input", []string{pngPath}, chromedp.ByID)); err != nil {
		t.Fatalf("uploading the background image: %v", err)
	}
	var haveOneImage bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('doc-state').textContent.match(/ backgroundImages=(\d+)/) || [])[1] === '1'`,
		&haveOneImage, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the image to be added: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".background-item") == 1, "the panel should list exactly one background image after adding one")

	// --- Switching to Fixed mode with one image in the pool actually
	// paints it behind the page content. ---
	selectOptionCDP(t, ed, "#background-mode", "fixed")
	var fixedApplied bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('doc-state').textContent.includes('backgroundMode=fixed')`,
		&fixedApplied, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for Fixed mode to apply: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "backgroundMode") == "fixed", "expected backgroundMode=fixed, got %s", field(state, "backgroundMode"))
	checkCDP(t, field(state, "backgroundImages") == "1", "expected backgroundImages=1, got %s", field(state, "backgroundImages"))

	var redPainted bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(() => { const d = `+pixelJS+`; return d[0] > 150 && d[1] < 100 && d[2] < 100; })()`,
		&redPainted, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the red background to paint: %v", err)
	}
	r, g, bl = pagePixel()
	checkCDP(t, r > 150 && g < 100 && bl < 100, "expected the red background image to paint behind the page, got rgb(%d,%d,%d)", r, g, bl)

	// --- The background is stable across an unrelated redraw. ---
	// Click the canvas first: selectOptionCDP above leaves real DOM
	// focus sitting on the <select> itself, and a Home keypress
	// delivered there resets the SELECT's own value to its first
	// option (silently reverting Background mode back to None) rather
	// than moving the editor's own text cursor -- caught by this step
	// failing with the background gone, not assumed away.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, kb.Home)
	// A real sleep past model.undoCoalesceWindow (700ms), not just a
	// courtesy pause: chromedp's own near-zero-latency, all-local
	// execution can reach this point well under 700ms after the
	// original clearDoc's own last edit above, and undo.go's own
	// Record() would then coalesce this "type x" into that same
	// earlier group -- one real, and much bigger, symptom that was
	// only caught by running against a live browser: Ctrl+Z below
	// jumped all the way back to the pre-clearDoc "Welcome to
	// OpenDocs" seed text (and cleared the background along with it)
	// instead of undoing only the 'x'. A real Playwright run naturally
	// clears this window through its own round-trip latency across the
	// panel/upload/select steps above; chromedp's speed doesn't, so it
	// has to be waited out explicitly here.
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting past the undo coalesce window: %v", err)
	}
	typeTextCDP(t, ed, "x")
	pressKey(t, ed, "z", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after the redraw: %v", err)
	}
	r, g, bl = pagePixel()
	checkCDP(t, r > 150 && g < 100 && bl < 100, "expected the background image to still be there after an unrelated redraw, got rgb(%d,%d,%d)", r, g, bl)

	// --- Switching back to None removes it. ---
	selectOptionCDP(t, ed, "#background-mode", "")
	var whiteAgain bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(() => { const d = `+pixelJS+`; return d[0] === 255 && d[1] === 255 && d[2] === 255; })()`,
		&whiteAgain, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the background to clear: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "backgroundMode") == "", "expected backgroundMode= (None), got %s", field(state, "backgroundMode"))

	// --- Reopening the panel still shows the image in the pool --
	// BackgroundImages isn't cleared by switching modes, only by
	// Remove. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#background-close", chromedp.ByID),
		chromedp.WaitNotVisible("#background-panel", chromedp.ByID),
		chromedp.Click("#toolbar-background", chromedp.ByID),
		chromedp.WaitVisible(`#background-panel:not(.hidden)`),
	); err != nil {
		t.Fatalf("reopening the Background panel: %v", err)
	}
	checkCDP(t, inputValueCDP(t, ed, "#background-mode") == "", "reopening the panel should reflect the mode picker's own current value, not a stale one")
	checkCDP(t, countCDP(t, ed, ".background-item") == 1, "switching mode back to None should not itself remove the pooled image")

	// --- Remove clears it back to the empty state. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click(`.background-item button`)); err != nil {
		t.Fatalf("clicking Remove: %v", err)
	}
	var zeroImages bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('doc-state').textContent.match(/ backgroundImages=(\d+)/) || [])[1] === '0'`,
		&zeroImages, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the image to be removed: %v", err)
	}
	checkCDP(t, countCDP(t, ed, ".background-item") == 0, "Remove should clear the image from the panel")
	emptyState = textContentCDP(t, ed, "#background-list")
	checkCDP(t, strings.Contains(emptyState, "No background images yet"), "the panel should show its own empty state once the last image is removed")

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#background-close", chromedp.ByID),
		chromedp.WaitNotVisible("#background-panel", chromedp.ByID),
	); err != nil {
		t.Fatalf("closing the Background panel: %v", err)
	}

	reportCDP(t, ed)
}
