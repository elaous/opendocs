package main

import (
	"strings"
	"testing"
)

func TestExportMarkdownPlainParagraph(t *testing.T) {
	d := newTestDoc("hello world")
	got := d.ExportMarkdown()
	want := "hello world\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownHeadings(t *testing.T) {
	d := newDocument()
	d.insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.newlineSmart()
	d.insert("Subtitle")
	d.Blocks[1].Kind = BlockHeading2
	d.newlineSmart()
	d.insert("Sub-subtitle")
	d.Blocks[2].Kind = BlockHeading3

	got := d.ExportMarkdown()
	want := "# Title\n\n## Subtitle\n\n### Sub-subtitle\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownBulletAndNumberedLists(t *testing.T) {
	d := newDocument()
	d.insert("first")
	d.Blocks[0].Kind = BlockBulletItem
	d.newlineSmart()
	d.insert("nested")
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].Level = 1
	d.newlineSmart()
	d.insert("one")
	d.Blocks[2].Kind = BlockNumberedItem
	d.newlineSmart()
	d.insert("two")
	d.Blocks[3].Kind = BlockNumberedItem

	got := d.ExportMarkdown()
	want := "- first\n\n  - nested\n\n1. one\n\n2. two\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownQuoteBlockContinuesMarkerAcrossSoftBreaks(t *testing.T) {
	d := newDocument()
	d.insert("line one")
	d.insert(string(softLineBreak))
	d.insert("line two")
	d.Blocks[0].Kind = BlockQuote

	got := d.ExportMarkdown()
	want := "> line one  \n> line two\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownCodeBlockIsVerbatim(t *testing.T) {
	d := newTestDoc("func f() *bold* not emphasis")
	d.Blocks[0].Kind = BlockCode

	got := d.ExportMarkdown()
	want := "```\nfunc f() *bold* not emphasis\n```\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownImageBlock(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)

	got := d.ExportMarkdown()
	if !strings.Contains(got, "![](data:image/png;base64,AAAA)") {
		t.Fatalf("ExportMarkdown() = %q, want it to contain the image markdown", got)
	}
}

func TestExportMarkdownInlineFormatting(t *testing.T) {
	d := newTestDoc("bold italic strike under super")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.toggleSelectionFormatAllCursors(formatBold)
	d.Anchor, d.Cursor = 5, 11 // "italic"
	d.toggleSelectionFormatAllCursors(formatItalic)
	d.Anchor, d.Cursor = 12, 18 // "strike"
	d.toggleSelectionFormatAllCursors(formatStrikethrough)
	d.Anchor, d.Cursor = 19, 24 // "under"
	d.toggleSelectionFormatAllCursors(formatUnderline)
	d.Anchor, d.Cursor = 25, 30 // "super"
	d.toggleSelectionFormatAllCursors(formatSuperscript)

	got := d.ExportMarkdown()
	want := "**bold** *italic* ~~strike~~ <u>under</u> <sup>super</sup>\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownLink(t *testing.T) {
	d := newDocument()
	d.insertLink("gojiberry", "https://github.com/elaous/gojiberry")

	got := d.ExportMarkdown()
	want := "[gojiberry](https://github.com/elaous/gojiberry)\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownEscapesSpecialCharacters(t *testing.T) {
	d := newTestDoc("1 * 2 [not a link] `not code`")
	got := d.ExportMarkdown()
	want := "1 \\* 2 \\[not a link\\] \\`not code\\`\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportTextPlainParagraph(t *testing.T) {
	d := newTestDoc("hello world")
	got := d.ExportText()
	want := "hello world\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextDropsAllBlockAndInlineFormatting(t *testing.T) {
	d := newDocument()
	d.insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.Anchor, d.Cursor = 0, 5
	d.toggleSelectionFormatAllCursors(formatBold)
	d.Cursor, d.Anchor = 5, 5
	d.newlineSmart()
	d.insert("bullet item")
	d.Blocks[1].Kind = BlockBulletItem
	d.newlineSmart()
	d.insert("func f() {}")
	d.Blocks[2].Kind = BlockCode

	got := d.ExportText()
	want := "Title\n\nbullet item\n\nfunc f() {}\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextSoftLineBreakBecomesPlainNewline(t *testing.T) {
	d := newDocument()
	d.insert("line one")
	d.insert(string(softLineBreak))
	d.insert("line two")

	got := d.ExportText()
	want := "line one\nline two\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextImageBlockBecomesPlaceholder(t *testing.T) {
	d := newDocument()
	d.insert("before")
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	// InsertImage's own cursor already lands on a fresh empty paragraph
	// right after the image -- no newlineSmart needed before inserting
	// "after" (see InsertImage's own doc comment).
	d.insert("after")

	got := d.ExportText()
	want := "before\n\n[Image]\n\nafter\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextMultipleBlocksSeparatedByBlankLine(t *testing.T) {
	d := newDocument()
	d.insert("first")
	d.newlineSmart()
	d.insert("second")

	got := d.ExportText()
	want := "first\n\nsecond\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}
