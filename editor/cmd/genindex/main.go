// Command genindex renders editor/ui's component tree and splices it
// into editor/index.html between the GENERATED:BEGIN/GENERATED:END
// markers, the same "checked-in, regenerate on change" convention
// goxc's own main.gox -> main.gox.go transpilation uses. index.html
// itself has to keep existing as a real file on disk either way --
// go test's own httptest.FileServer (and any other static-file
// server) can only serve what's actually there -- so unlike a
// request-time SSR handler, this renders once, ahead of time, rather
// than per request.
//
// Only the <body> content lives in editor/ui/*.gox now: the <head>
// (doctype, title, Google Fonts preconnect/link, the inline theme
// <style> block, and the wasm_exec.js <script> tag) stays hand-
// written in index.html directly, since none of it is interactive
// UI main.gox looks up by element id the way the toolbar/panels are.
//
// Run via `go generate ./...` (see the //go:generate directive in
// editor/main.gox) or directly: `go run ./cmd/genindex`.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/elaous/gojiberry/gox"

	"github.com/elaous/OnDesign/editor/ui"
)

const (
	beginMarker = "<!-- GENERATED:BEGIN via `go run ./cmd/genindex` from editor/ui/*.gox -- DO NOT EDIT below, edit editor/ui/*.gox instead -->"
	endMarker   = "<!-- GENERATED:END -->"
	indexPath   = "index.html"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "genindex:", err)
		os.Exit(1)
	}
}

func run() error {
	body, err := renderTopLevel(ui.Body())
	if err != nil {
		return fmt.Errorf("rendering editor/ui.Body: %w", err)
	}

	original, err := os.ReadFile(indexPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", indexPath, err)
	}

	spliced, err := spliceGenerated(string(original), body)
	if err != nil {
		return fmt.Errorf("%s: %w", indexPath, err)
	}

	return os.WriteFile(indexPath, []byte(spliced), 0o644)
}

// renderTopLevel renders root -- ui.Body()'s own shape, a gox.Frag of
// ~30 top-level sibling elements (SignInGate, Toolbar, FindPanel, ...)
// -- one child per line, rather than gox.RenderString's own single
// unbroken line for the whole tree (previously the whole GENERATED
// region: one ~60,000-character line, unreadable/unreviewable in
// GitHub's own web UI or most editors). Safe specifically because it
// only ever inserts a newline *between* these top-level siblings, never
// inside any one child's own subtree: gox.RenderString itself is
// untouched (not just here, but for every other caller in this repo
// and gojiberry's own other consumers), so no single component's
// internal markup changes by even one byte -- the real risk a blanket
// "pretty-print every tag" pass would carry, since a newline between
// two *inline* siblings (an icon span immediately followed by a label
// span, say) renders as a real, visible gap in an ordinary browser,
// where the only newlines added here sit between block-level `<div
// id="...">` containers whose own inter-sibling whitespace was already
// collapsed to nothing regardless. Falls back to gox.RenderString's
// own single-line behavior for anything that isn't a plain fragment
// (defensive -- not expected to trigger given ui.Body's own shape, but
// this function has no business assuming it forever will).
func renderTopLevel(root gox.Node) (string, error) {
	if root.Kind != gox.KindFragment {
		return gox.RenderString(root)
	}
	parts := make([]string, len(root.Children))
	for i, child := range root.Children {
		s, err := gox.RenderString(child)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return strings.Join(parts, "\n"), nil
}

// spliceGenerated replaces whatever sits between beginMarker and
// endMarker in original with body, leaving everything outside that
// range (the hand-written <head>, and the marker comments themselves)
// untouched. Pulled out of run as a pure function so it's unit-
// testable without touching the real filesystem.
func spliceGenerated(original, body string) (string, error) {
	before, rest, ok := strings.Cut(original, beginMarker)
	if !ok {
		return "", fmt.Errorf("missing %q marker", beginMarker)
	}
	_, after, ok := strings.Cut(rest, endMarker)
	if !ok {
		return "", fmt.Errorf("missing %q marker", endMarker)
	}

	var out strings.Builder
	out.WriteString(before)
	out.WriteString(beginMarker)
	out.WriteString("\n")
	out.WriteString(body)
	out.WriteString("\n  ")
	out.WriteString(endMarker)
	out.WriteString(after)
	return out.String(), nil
}
