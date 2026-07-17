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
