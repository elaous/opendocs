package model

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

func TestToggleSelectionFormatAllCursorsHyphenatable(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 0, 5 // "hello"

	d.ToggleSelectionFormatAllCursors(FormatHyphenatable)
	if f := d.FmtAt(0); !f.Hyphenatable {
		t.Fatalf("fmtAt(0) after toggle = %+v, want Hyphenatable true", f)
	}
	if f := d.FmtAt(6); f.Hyphenatable {
		t.Fatalf("fmtAt(6) outside the selection = %+v, want untouched", f)
	}

	d.ToggleSelectionFormatAllCursors(FormatHyphenatable)
	if f := d.FmtAt(0); f.Hyphenatable {
		t.Fatalf("fmtAt(0) after toggling back = %+v, want Hyphenatable false", f)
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

func TestClearSelectionFormatAllCursorsResetsVisualFieldsOnly(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 11, FormatBold)
	d.toggleSelectionFormat(0, 11, FormatItalic)
	d.setSelectionColor(0, 11, "#ff0000")
	d.setSelectionHighlight(0, 11, "#fff59d")
	d.SetSelectionFontSize(0, 11, 24)
	d.setSelectionFontFamily(0, 11, "Georgia")
	d.toggleCharacterStyle(0, 11, "Link")
	d.toggleSelectionFormat(0, 11, FormatHyphenatable)
	f := d.FmtAt(0)
	f.Href = "https://example.com"
	f.CommentID = "c1"
	d.SetFmtAt(0, f)

	d.Anchor, d.Cursor = 0, 5 // "hello"
	d.ClearSelectionFormatAllCursors()

	got := d.FmtAt(0)
	want := CharFormat{Href: "https://example.com", CommentID: "c1", Hyphenatable: true}
	if got != want {
		t.Fatalf("fmtAt(0) after ClearSelectionFormatAllCursors = %+v, want %+v (Href/CommentID/Hyphenatable untouched, everything else reset)", got, want)
	}

	// "world" (outside the selection) is untouched.
	if f := d.FmtAt(6); !f.Bold || !f.Italic || f.Color != "#ff0000" {
		t.Fatalf("fmtAt(6) outside the selection = %+v, want untouched", f)
	}
}

func TestClearSelectionFormatAllCursorsAcrossMultipleCursors(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, FormatBold)  // "hello"
	d.toggleSelectionFormat(6, 11, FormatBold) // "world"

	d.Anchor, d.Cursor = 0, 5
	d.ExtraCursors = []Cursor{{Pos: 11, Anchor: 6}}
	d.ClearSelectionFormatAllCursors()

	if f := d.FmtAt(0); f.Bold {
		t.Fatalf("fmtAt(0) after clearing across both cursors = %+v, want Bold false", f)
	}
	if f := d.FmtAt(6); f.Bold {
		t.Fatalf("fmtAt(6) after clearing across both cursors = %+v, want Bold false", f)
	}
}

func TestClearSelectionFormatAllCursorsAlsoResetsParagraphStyleToNormal(t *testing.T) {
	d := newTestDoc("hello\nworld")
	d.Anchor, d.Cursor = 0, d.Len() // both blocks
	d.SetBlockStyle("Heading 1")
	for li, b := range d.Blocks {
		if b.StyleName != "Heading 1" {
			t.Fatalf("block %d StyleName = %q before clearing, want Heading 1 (test setup)", li, b.StyleName)
		}
	}

	d.Anchor, d.Cursor = 0, 5 // "hello", block 0 only
	d.ClearSelectionFormatAllCursors()

	if got := d.Blocks[0].StyleName; got != "Normal" {
		t.Fatalf("block 0 StyleName after clearing its own selection = %q, want Normal", got)
	}
	if got := d.Blocks[1].StyleName; got != "Heading 1" {
		t.Fatalf("block 1 StyleName = %q, want untouched Heading 1 (its own selection was never cleared)", got)
	}
}

func TestClearSelectionFormatAllCursorsWithNoSelectionLeavesParagraphStyleAlone(t *testing.T) {
	d := newTestDoc("hello world")
	d.SetBlockStyle("Heading 2")
	d.Anchor, d.Cursor = 5, 5 // collapsed cursor, no selection
	d.ClearSelectionFormatAllCursors()
	if got := d.Blocks[0].StyleName; got != "Heading 2" {
		t.Fatalf("StyleName after ClearSelectionFormatAllCursors with no selection = %q, want untouched Heading 2 (matches clearSelectionFormat's own no-op-with-no-selection rule)", got)
	}
}

func TestSelectionFormatReturnsFirstCharacterVisualFieldsOnly(t *testing.T) {
	d := newTestDoc("hello world")
	d.toggleSelectionFormat(0, 5, FormatBold)
	d.setSelectionColor(0, 5, "#ff0000")
	f := d.FmtAt(0)
	f.Href = "https://example.com"
	f.CommentID = "c1"
	d.SetFmtAt(0, f)

	d.Anchor, d.Cursor = 0, 5
	got, ok := d.SelectionFormat()
	if !ok {
		t.Fatalf("SelectionFormat() ok = false, want true for a non-empty selection")
	}
	want := CharFormat{Bold: true, Color: "#ff0000"}
	if got != want {
		t.Fatalf("SelectionFormat() = %+v, want %+v (Href/CommentID excluded)", got, want)
	}
}

func TestSelectionFormatEmptySelectionIsNotOK(t *testing.T) {
	d := newTestDoc("hello world")
	d.Anchor, d.Cursor = 3, 3
	if _, ok := d.SelectionFormat(); ok {
		t.Fatalf("SelectionFormat() ok = true for an empty (caret-only) selection, want false")
	}
}

func TestApplySelectionFormatAllCursorsPaintsButKeepsHrefAndCommentID(t *testing.T) {
	d := newTestDoc("hello world")
	// "world" carries a link and a comment; copying Bold from "hello"
	// onto it must not disturb either.
	d.toggleCharacterStyle(6, 11, "Link")
	f := d.FmtAt(6)
	f.Href = "https://example.com"
	f.CommentID = "c1"
	d.SetFmtAt(6, f)

	d.Anchor, d.Cursor = 0, 5
	copied, ok := d.SelectionFormat()
	if !ok {
		t.Fatalf("SelectionFormat() ok = false, want true")
	}
	d.toggleSelectionFormat(0, 5, FormatBold) // "hello" becomes bold *after* the copy above -- copied snapshot shouldn't see it
	copied2, _ := d.SelectionFormat()
	if !copied2.Bold {
		t.Fatalf("sanity check: re-reading SelectionFormat() after toggling Bold should see Bold true")
	}

	d.Anchor, d.Cursor = 6, 11 // "world"
	d.ApplySelectionFormatAllCursors(copied2)

	got := d.FmtAt(6)
	if !got.Bold {
		t.Fatalf("fmtAt(6) after ApplySelectionFormatAllCursors = %+v, want Bold true (painted)", got)
	}
	// StyleName is a *visual* field, overwritten by the copied
	// (unstyled) source same as Bold/Color/etc. -- Href/CommentID are
	// the two fields that never get overwritten, since they're data
	// associations, not visual formatting (the same split
	// clearSelectionFormat already draws).
	if got.StyleName != "" {
		t.Fatalf("fmtAt(6) after ApplySelectionFormatAllCursors = %+v, want StyleName overwritten to \"\" (the copied source's own value)", got)
	}
	if got.Href != "https://example.com" || got.CommentID != "c1" {
		t.Fatalf("fmtAt(6) after ApplySelectionFormatAllCursors = %+v, want Href/CommentID untouched", got)
	}
	if copied.Bold {
		t.Fatalf("the earlier SelectionFormat() snapshot mutated after Bold was toggled later -- want it frozen at copy time")
	}
}

func TestApplySelectionFormatAllCursorsAcrossMultipleCursors(t *testing.T) {
	d := newTestDoc("hello world")
	f := CharFormat{Bold: true, Color: "#00ff00"}

	d.Anchor, d.Cursor = 0, 5
	d.ExtraCursors = []Cursor{{Pos: 11, Anchor: 6}}
	d.ApplySelectionFormatAllCursors(f)

	if got := d.FmtAt(0); !got.Bold || got.Color != "#00ff00" {
		t.Fatalf("fmtAt(0) = %+v, want Bold true, Color #00ff00", got)
	}
	if got := d.FmtAt(6); !got.Bold || got.Color != "#00ff00" {
		t.Fatalf("fmtAt(6) = %+v, want Bold true, Color #00ff00", got)
	}
	if got := d.FmtAt(5); got.Bold {
		t.Fatalf("fmtAt(5) (the space, outside both cursors' selections) = %+v, want untouched", got)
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

func TestSubscriptRoundTripsThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("formatting")
	d.toggleSelectionFormat(0, 4, FormatSubscript)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-sub")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if f := got.FmtAt(0); !f.Subscript {
		t.Fatalf("fmtAt(0) after round trip = %+v, want Subscript true", f)
	}
	if f := got.FmtAt(5); f.Subscript {
		t.Fatalf("fmtAt(5) after round trip = %+v, want no Subscript override", f)
	}

	// omitempty keeps a document that never used Subscript byte-compatible
	// with older saves, same as Strikethrough.
	plain := newTestDoc("no formatting here")
	data, err = MarshalDocument(plain)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, "subscript") {
		t.Fatalf("marshalDocument output includes %q for a document that never used it: %s", "subscript", data)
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
