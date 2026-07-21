package editor

import (
	"strings"
	"testing"
)

func TestToggleSelectionFormatAllCursorsStrikethrough(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	d.ToggleSelectionFormatAllCursors(FormatStrikethrough)
	if f := d.FmtAt(0); !f.Strikethrough {
		t.Fatalf("fmtAt(0) after toggle = %+v, want Strikethrough true", f)
	}
	if f := d.FmtAt(6); f.Strikethrough {
		t.Fatalf("fmtAt(6) outside the selection = %+v, want untouched", f)
	}

	d.ToggleSelectionFormatAllCursors(FormatStrikethrough)
	if f := d.FmtAt(0); f.Strikethrough {
		t.Fatalf("fmtAt(0) after toggling back = %+v, want Strikethrough false", f)
	}
}

func TestSetSelectionColorAndHighlightSetAndClear(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	d.SetSelectionColorAllCursors("#ff0000")
	d.SetSelectionHighlightAllCursors("#fff59d")
	if f := d.FmtAt(0); f.Color != "#ff0000" || f.Highlight != "#fff59d" {
		t.Fatalf("fmtAt(0) after set = %+v, want Color #ff0000, Highlight #fff59d", f)
	}
	if f := d.FmtAt(6); f.Color != "" || f.Highlight != "" {
		t.Fatalf("fmtAt(6) outside the selection = %+v, want untouched", f)
	}

	// Empty string clears the overrides -- a set, not a toggle.
	d.SetSelectionColorAllCursors("")
	d.SetSelectionHighlightAllCursors("")
	if f := d.FmtAt(0); f.Color != "" || f.Highlight != "" {
		t.Fatalf("fmtAt(0) after clear = %+v, want both overrides gone", f)
	}
}

func TestFontForUnaffectedByStrikethroughColorHighlight(t *testing.T) {
	// These three render as manual draw-pass extras (main.gox), not
	// through the CSS font string fontFor builds -- confirming that
	// keeps their concerns separate from Bold/Italic/size/family, which
	// do belong in the font string.
	got := FontFor(BlockParagraph, NormalStyle(), CharFormat{Strikethrough: true, Color: "#ff0000", Highlight: "#fff59d"})
	plain := FontFor(BlockParagraph, NormalStyle(), CharFormat{})
	if got != plain {
		t.Fatalf("fontFor with Strikethrough/Color/Highlight set = %q, want identical to the plain case %q", got, plain)
	}
}

func TestFormattingRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("formatting")
	d.toggleSelectionFormat(0, 4, FormatStrikethrough)
	d.setSelectionColor(0, 4, "#ff0000")
	d.setSelectionHighlight(0, 4, "#fff59d")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-fmt")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if f := got.FmtAt(0); !f.Strikethrough || f.Color != "#ff0000" || f.Highlight != "#fff59d" {
		t.Fatalf("fmtAt(0) after round trip = %+v, want Strikethrough true, Color #ff0000, Highlight #fff59d", f)
	}
	if f := got.FmtAt(5); f.Strikethrough || f.Color != "" || f.Highlight != "" {
		t.Fatalf("fmtAt(5) after round trip = %+v, want no overrides", f)
	}

	// A document that never used these fields omits them from the JSON
	// entirely, keeping older saves byte-compatible.
	plain := newTestDoc("no formatting here")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	for _, field := range []string{"strikethrough", "color", "highlight"} {
		if strings.Contains(data, field) {
			t.Fatalf("marshalDocument output includes %q for a document that never used it: %s", field, data)
		}
	}
}

func TestRunsMergesOnlyMatchingStrikethroughColorHighlight(t *testing.T) {
	d := newTestDoc("abcd")
	d.setSelectionColor(0, 2, "#ff0000") // "ab" red
	// "cd" stays default -- different Color means runs() must not merge
	// it with "ab" into one run.
	got := d.Runs()
	if len(got) != 2 {
		t.Fatalf("runs() = %+v, want 2 runs (differing Color prevents merging)", got)
	}
	if got[0].Text != "ab" || got[0].Color != "#ff0000" {
		t.Fatalf("runs()[0] = %+v, want {Text: ab, Color: #ff0000}", got[0])
	}
	if got[1].Text != "cd" || got[1].Color != "" {
		t.Fatalf("runs()[1] = %+v, want {Text: cd, Color: \"\"}", got[1])
	}
}
