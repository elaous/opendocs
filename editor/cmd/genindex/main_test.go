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

// TestRenderTopLevelSplitsOnTopLevelSiblingsOnly proves the one
// property renderTopLevel actually needs: a newline lands between
// each of a fragment's own top-level children (and nowhere inside any
// one child's own subtree), and the concatenated, newline-stripped
// result matches gox.RenderString's own plain single-line output byte
// for byte -- this is a readability change, not a rendering one.
func TestRenderTopLevelSplitsOnTopLevelSiblingsOnly(t *testing.T) {
	root := gox.Frag(
		gox.El("div", []gox.Attr{gox.A("id", "a")}, gox.Text("one")),
		gox.El("div", []gox.Attr{gox.A("id", "b")},
			gox.El("span", nil, gox.Text("nested")),
			gox.El("span", nil, gox.Text("sibling")),
		),
	)
	got, err := renderTopLevel(root)
	if err != nil {
		t.Fatalf("renderTopLevel: %v", err)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("renderTopLevel: got %d lines, want 2 (one per top-level child): %q", len(lines), got)
	}
	if lines[0] != `<div id="a">one</div>` {
		t.Errorf("line 1 = %q, want the first top-level child rendered whole on its own line", lines[0])
	}
	// The second child's own two <span> siblings must NOT have gained a
	// newline between them -- only the top-level split matters.
	if strings.Contains(lines[1], "\n") || !strings.Contains(lines[1], "<span>nested</span><span>sibling</span>") {
		t.Errorf("line 2 = %q, want the second top-level child's own nested <span> siblings still adjacent, no newline introduced between them", lines[1])
	}

	want, err := gox.RenderString(root)
	if err != nil {
		t.Fatalf("gox.RenderString: %v", err)
	}
	if strings.Join(lines, "") != want {
		t.Errorf("renderTopLevel with its newlines stripped = %q, want gox.RenderString's own plain output %q (same bytes, just split differently)", strings.Join(lines, ""), want)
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
