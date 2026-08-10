package main

import (
	"strings"
	"testing"

	"github.com/elaous/gojiberry/gox"

	"github.com/elaous/OnDesign/editor/ui"
)

func TestSpliceGeneratedReplacesOnlyMarkedRegion(t *testing.T) {
	original := "<head>keep me</head>\n<body>\n" + beginMarker + "\nstale\n  " + endMarker + "\n</body>"
	got, err := spliceGenerated(original, "fresh")
	if err != nil {
		t.Fatalf("spliceGenerated: %v", err)
	}
	want := "<head>keep me</head>\n<body>\n" + beginMarker + "\nfresh\n  " + endMarker + "\n</body>"
	if got != want {
		t.Errorf("spliceGenerated:\n got: %q\nwant: %q", got, want)
	}
}

func TestSpliceGeneratedMissingMarkers(t *testing.T) {
	if _, err := spliceGenerated("<body></body>", "fresh"); err == nil {
		t.Error("spliceGenerated with no markers: want error, got nil")
	}
	onlyBegin := "<body>" + beginMarker + "</body>"
	if _, err := spliceGenerated(onlyBegin, "fresh"); err == nil {
		t.Error("spliceGenerated with only beginMarker: want error, got nil")
	}
}

// TestUIBodyRendersOnManyLinesNotOne is a regression check for the
// task that motivated gojiberry's own gox.RenderIndented (see that
// package's pretty.go and pretty_test.go for the actual line-breaking
// logic and its own thorough tests): ui.Body()'s rendered output --
// what genindex splices into index.html -- must land on many lines,
// not the single ~31,000/~60,000-character line earlier revisions of
// this generator produced. This only checks the property genindex
// itself cares about (many lines, none absurdly long); the breaking
// rules themselves are gojiberry's own responsibility and already
// covered there.
func TestUIBodyRendersOnManyLinesNotOne(t *testing.T) {
	body, err := gox.RenderIndented(ui.Body())
	if err != nil {
		t.Fatalf("gox.RenderIndented(ui.Body()): %v", err)
	}
	lines := strings.Split(body, "\n")
	if len(lines) < 100 {
		t.Errorf("ui.Body() rendered onto only %d lines, want it broken up much further (regression toward one giant line)", len(lines))
	}
	// The longest line actually observed once this test was written was
	// SettingsPanel's own row of un-tooltip-wrapped <label> elements
	// (~2,565 characters) -- well short of the original ~31,000/~60,000
	// character single line this whole task started from. 3,500 leaves
	// headroom for that panel growing a little without immediately
	// failing this test, while still catching a real regression back
	// toward one giant line.
	const maxReasonableLineLen = 3500
	for i, line := range lines {
		if len(line) > maxReasonableLineLen {
			t.Errorf("line %d is %d characters long (over the %d-character sanity cap): %.80q...", i, len(line), maxReasonableLineLen, line)
		}
	}
}

// TestUIBodyRenderIndentedHasNoFewerNonSpaceBytesThanRenderString is a
// byte-fidelity check for the real tree genindex actually renders.
// The naive "strip every newline and the run of spaces after it, then
// compare" approach gojiberry/gox's own pretty_test.go uses for
// synthetic trees doesn't work here: ui.Body() includes bootScript's
// own <script> tag, whose Raw content is real multi-line JavaScript
// source with genuine leading-space indentation of its own -- blindly
// trimming leading spaces off every line would also eat that script's
// real indentation, not just whitespace RenderIndented itself added,
// producing a false mismatch despite RenderIndented correctly falling
// back to RenderString verbatim for any subtree with a Text/Raw child
// (which a <script> always has -- see pretty.go's own
// hasTextOrRawChild). So instead this checks the one thing that would
// actually catch RenderIndented corrupting real content: it must
// never contain *fewer* non-space, non-newline bytes than
// RenderString's own plain output (inserting pure whitespace can only
// ever add bytes, never remove or alter any of the real ones).
func TestUIBodyRenderIndentedHasNoFewerNonSpaceBytesThanRenderString(t *testing.T) {
	indented, err := gox.RenderIndented(ui.Body())
	if err != nil {
		t.Fatalf("gox.RenderIndented(ui.Body()): %v", err)
	}
	plain, err := gox.RenderString(ui.Body())
	if err != nil {
		t.Fatalf("gox.RenderString(ui.Body()): %v", err)
	}
	strip := func(s string) string {
		return strings.NewReplacer("\n", "", " ", "").Replace(s)
	}
	if strip(indented) != strip(plain) {
		t.Errorf("gox.RenderIndented(ui.Body()) and gox.RenderString(ui.Body()) differ once every space and newline is removed from both -- RenderIndented changed real content, not just whitespace")
	}
}

// TestUIBodyRendersKnownElements is a light sanity check, not a
// substitute for the real e2e suite (editor_test.go and friends,
// which exercise every one of these elements through a real browser)
// -- just confirming editor/ui.Body() renders without error and still
// contains a handful of ids from each panel it composes, so an
// obviously broken change here (a typo'd id, a panel dropped from
// Body's own call list) fails fast under `go test` instead of only
// showing up as an e2e failure or a missing button in the browser.
func TestUIBodyRendersKnownElements(t *testing.T) {
	out, err := gox.RenderString(ui.Body())
	if err != nil {
		t.Fatalf("gox.RenderString(ui.Body()): %v", err)
	}
	for _, id := range []string{
		"toolbar", "find-panel", "link-panel", "link-preview",
		"shortcuts-panel", "outline-panel", "specialchar-panel",
		"bulletlist-panel", "settings-panel", "plugins-panel",
		"style-editor", "canvas-wrap", "editor-canvas",
		"editor-hidden-input", "doc-state",
	} {
		if !strings.Contains(out, `id="`+id+`"`) {
			t.Errorf("ui.Body() output missing id=%q", id)
		}
	}
}
