package model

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
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("Subtitle")
	d.Blocks[1].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("Sub-subtitle")
	d.Blocks[2].Kind = BlockHeading3

	got := d.ExportMarkdown()
	want := "# Title\n\n## Subtitle\n\n### Sub-subtitle\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownBulletAndNumberedLists(t *testing.T) {
	d := newDocument()
	d.Insert("first")
	d.Blocks[0].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("nested")
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].Level = 1
	d.NewlineSmart()
	d.Insert("one")
	d.Blocks[2].Kind = BlockNumberedItem
	d.NewlineSmart()
	d.Insert("two")
	d.Blocks[3].Kind = BlockNumberedItem

	got := d.ExportMarkdown()
	want := "- first\n\n  - nested\n\n1. one\n\n2. two\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownQuoteBlockContinuesMarkerAcrossSoftBreaks(t *testing.T) {
	d := newDocument()
	d.Insert("line one")
	d.Insert(string(SoftLineBreak))
	d.Insert("line two")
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

func TestExportMarkdownImageBlockWithCaption(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	got := d.ExportMarkdown()
	if !strings.Contains(got, "![A red square](data:image/png;base64,AAAA)") {
		t.Fatalf("ExportMarkdown() = %q, want the caption as alt text", got)
	}
	if !strings.Contains(got, "*A red square*") {
		t.Fatalf("ExportMarkdown() = %q, want a separate visible italic caption line", got)
	}
}

func TestExportMarkdownTableBlockRendersARealPipeTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	got := d.ExportMarkdown()
	want := "| A1 | B1 |\n| --- | --- |\n| A2 | B2 |\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownTableCellEscapesPipeAndConvertsSoftBreakToBR(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 1)
	d.Insert("a|b")
	d.Insert(string(SoftLineBreak))
	d.Insert("c")

	got := d.ExportMarkdown()
	if !strings.Contains(got, `a\|b<br>c`) {
		t.Fatalf(`ExportMarkdown() = %q, want it to contain "a\|b<br>c"`, got)
	}
}

func TestExportMarkdownMergedCellCoversAsBlankColumns(t *testing.T) {
	// A GFM pipe table has no colspan/rowspan syntax at all
	// (renderMarkdownTable's own doc comment) -- a covered cell must
	// render as an empty column, not repeat the owner's own content
	// into it.
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 0, 1)

	got := d.ExportMarkdown()
	want := "| merged |  |\n| --- | --- |\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownInlineFormatting(t *testing.T) {
	d := newTestDoc("bold italic strike under super")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)
	d.Anchor, d.Cursor = 5, 11 // "italic"
	d.ToggleSelectionFormatAllCursors(FormatItalic)
	d.Anchor, d.Cursor = 12, 18 // "strike"
	d.ToggleSelectionFormatAllCursors(FormatStrikethrough)
	d.Anchor, d.Cursor = 19, 24 // "under"
	d.ToggleSelectionFormatAllCursors(FormatUnderline)
	d.Anchor, d.Cursor = 25, 30 // "super"
	d.ToggleSelectionFormatAllCursors(FormatSuperscript)

	got := d.ExportMarkdown()
	want := "**bold** *italic* ~~strike~~ <u>under</u> <sup>super</sup>\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownSubscript(t *testing.T) {
	d := newTestDoc("H2O")
	d.Anchor, d.Cursor = 1, 2 // "2"
	d.ToggleSelectionFormatAllCursors(FormatSubscript)

	got := d.ExportMarkdown()
	want := "H<sub>2</sub>O\n"
	if got != want {
		t.Fatalf("ExportMarkdown() = %q, want %q", got, want)
	}
}

func TestExportMarkdownLink(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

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

func TestExportSelectionMarkdownNoSelectionReturnsEmpty(t *testing.T) {
	d := newTestDoc("hello world")
	if got := d.ExportSelectionMarkdown(); got != "" {
		t.Fatalf("ExportSelectionMarkdown() = %q, want empty with no selection", got)
	}
}

func TestExportSelectionMarkdownPartialSelectionWithinOneBlock(t *testing.T) {
	d := newTestDoc("hello bold world")
	d.Anchor, d.Cursor = 6, 10 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)

	d.Anchor, d.Cursor = 0, 10 // "hello bold" -- stops mid-word before " world"
	got := d.ExportSelectionMarkdown()
	want := "hello **bold**\n"
	if got != want {
		t.Fatalf("ExportSelectionMarkdown() = %q, want %q", got, want)
	}
}

func TestExportSelectionMarkdownSpansMultipleBlocksPreservingEachOwnPrefix(t *testing.T) {
	d := newDocument()
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("body text")

	d.Anchor, d.Cursor = 0, len(d.String())
	got := d.ExportSelectionMarkdown()
	want := "# Title\n\nbody text\n"
	if got != want {
		t.Fatalf("ExportSelectionMarkdown() = %q, want %q", got, want)
	}
}

func TestExportSelectionMarkdownClipsFirstAndLastBlockToTheSelection(t *testing.T) {
	d := newDocument()
	d.Insert("one two")
	d.NewlineSmart()
	d.Insert("three four")
	d.NewlineSmart()
	d.Insert("five six")

	// Select from inside the first block through inside the last one --
	// "two" (skipping "one "), all of "three four", and "five" (skipping
	// " six") -- confirming both edge blocks are clipped to the
	// selection, not included whole.
	lo := len("one ")
	hi := len("one two") + 1 + len("three four") + 1 + len("five")
	d.Anchor, d.Cursor = lo, hi
	got := d.ExportSelectionMarkdown()
	want := "two\n\nthree four\n\nfive\n"
	if got != want {
		t.Fatalf("ExportSelectionMarkdown() = %q, want %q", got, want)
	}
}

func TestExportSelectionMarkdownSkipsImageBlocksInAMultiBlockSelection(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // between "hello" and " world"
	d.InsertImage(testImageSrc, 200, 150)

	d.Anchor, d.Cursor = 0, len(d.String())
	got := d.ExportSelectionMarkdown()
	want := "hello\n\n world\n"
	if got != want {
		t.Fatalf("ExportSelectionMarkdown() = %q, want %q (image block contributes nothing)", got, want)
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
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.Anchor, d.Cursor = 0, 5
	d.ToggleSelectionFormatAllCursors(FormatBold)
	d.Cursor, d.Anchor = 5, 5
	d.NewlineSmart()
	d.Insert("bullet item")
	d.Blocks[1].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("func f() {}")
	d.Blocks[2].Kind = BlockCode

	got := d.ExportText()
	want := "Title\n\nbullet item\n\nfunc f() {}\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextSoftLineBreakBecomesPlainNewline(t *testing.T) {
	d := newDocument()
	d.Insert("line one")
	d.Insert(string(SoftLineBreak))
	d.Insert("line two")

	got := d.ExportText()
	want := "line one\nline two\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextImageBlockBecomesPlaceholder(t *testing.T) {
	d := newDocument()
	d.Insert("before")
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	// InsertImage's own cursor already lands on a fresh empty paragraph
	// right after the image -- no newlineSmart needed before inserting
	// "after" (see InsertImage's own doc comment).
	d.Insert("after")

	got := d.ExportText()
	want := "before\n\n[Image]\n\nafter\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextImageBlockWithCaption(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	got := d.ExportText()
	if !strings.Contains(got, "[Image] A red square") {
		t.Fatalf("ExportText() = %q, want the caption appended after the placeholder", got)
	}
}

func TestExportTextTableBlockRendersAnASCIIGrid(t *testing.T) {
	d := newDocument()
	d.Insert("before")
	d.InsertTable(2, 2)
	// setCellText assumes the table starts at block 0 -- not true here
	// (the "before" paragraph is block 0), so this resolves the
	// table's own bounds from the cursor InsertTable already left on
	// cell (0,0) instead.
	start, _, cols, ok := d.TableBoundsAt(d.LineOf(d.Cursor))
	if !ok {
		t.Fatal("cursor should be inside the freshly-inserted table")
	}
	setCell := func(row, col int, text string) {
		li := start + row*cols + col
		pos := d.LogicalLines()[li].Start
		d.Cursor, d.Anchor = pos, pos
		d.Insert(text)
	}
	setCell(0, 0, "A1")
	setCell(0, 1, "B1")
	setCell(1, 0, "A2")
	setCell(1, 1, "B2")
	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.Insert("after")

	got := d.ExportText()
	want := "before\n\n" +
		"+----+----+\n" +
		"| A1 | B1 |\n" +
		"+----+----+\n" +
		"| A2 | B2 |\n" +
		"+----+----+\n" +
		"\nafter\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextMergedCellCoversAsBlankColumn(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 0, 1)

	got := d.ExportText()
	want := "+--------+--+\n| merged |  |\n+--------+--+\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportTextMultipleBlocksSeparatedByBlankLine(t *testing.T) {
	d := newDocument()
	d.Insert("first")
	d.NewlineSmart()
	d.Insert("second")

	got := d.ExportText()
	want := "first\n\nsecond\n"
	if got != want {
		t.Fatalf("ExportText() = %q, want %q", got, want)
	}
}

func TestExportHTMLPlainParagraph(t *testing.T) {
	d := newTestDoc("hello world")
	got := d.ExportHTML()
	if !strings.Contains(got, "<p>hello world</p>") {
		t.Fatalf("ExportHTML() = %q, want it to contain a <p> with the text", got)
	}
	if !strings.HasPrefix(got, "<!doctype html>") {
		t.Fatalf("ExportHTML() = %q, want it to start with <!doctype html>", got)
	}
}

func TestExportHTMLHeadingsAndTitle(t *testing.T) {
	d := newTestDoc("My Doc")
	d.Blocks[0].Kind = BlockHeading1

	got := d.ExportHTML()
	if !strings.Contains(got, "<h1>My Doc</h1>") {
		t.Fatalf("ExportHTML() = %q, want it to contain <h1>My Doc</h1>", got)
	}
	if !strings.Contains(got, "<title>My Doc</title>") {
		t.Fatalf("ExportHTML() = %q, want the <title> derived from the document's own text", got)
	}
}

func TestExportHTMLNestedBulletThenNumberedList(t *testing.T) {
	d := newDocument()
	d.Insert("first")
	d.Blocks[0].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("nested")
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].Level = 1
	d.NewlineSmart()
	d.Insert("one")
	d.Blocks[2].Kind = BlockNumberedItem
	d.NewlineSmart()
	d.Insert("two")
	d.Blocks[3].Kind = BlockNumberedItem

	got := d.ExportHTML()
	want := "<ul>\n<li>first<ul>\n<li>nested</li></ul>\n</li></ul>\n<ol>\n<li>one</li><li>two</li></ol>\n"
	if !strings.Contains(got, want) {
		t.Fatalf("ExportHTML() = %q, want it to contain properly nested lists %q", got, want)
	}
}

func TestExportHTMLQuoteAndCodeBlock(t *testing.T) {
	d := newTestDoc("a quote")
	d.Blocks[0].Kind = BlockQuote

	got := d.ExportHTML()
	if !strings.Contains(got, "<blockquote><p>a quote</p></blockquote>") {
		t.Fatalf("ExportHTML() = %q, want a <blockquote>", got)
	}

	d2 := newTestDoc("<script>bad</script>")
	d2.Blocks[0].Kind = BlockCode
	got2 := d2.ExportHTML()
	if !strings.Contains(got2, "<pre><code>&lt;script&gt;bad&lt;/script&gt;</code></pre>") {
		t.Fatalf("ExportHTML() = %q, want an HTML-escaped <pre><code> block", got2)
	}
}

func TestExportHTMLImageBlock(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)

	got := d.ExportHTML()
	if !strings.Contains(got, `<img src="data:image/png;base64,AAAA" alt="">`) {
		t.Fatalf("ExportHTML() = %q, want it to contain the image tag", got)
	}
}

func TestExportHTMLImageBlockWithCaptionGetsFigureAndAlt(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	got := d.ExportHTML()
	if !strings.Contains(got, `<img src="data:image/png;base64,AAAA" alt="A red square">`) {
		t.Fatalf("ExportHTML() = %q, want the caption as real alt text", got)
	}
	if !strings.Contains(got, "<figure>") || !strings.Contains(got, "<figcaption>A red square</figcaption>") {
		t.Fatalf("ExportHTML() = %q, want a <figure>/<figcaption> wrapping the captioned image", got)
	}
}

func TestExportHTMLTableBlockRendersARealTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	got := d.ExportHTML()
	want := "<table>\n<tr><th>A1</th><th>B1</th></tr>\n<tr><td>A2</td><td>B2</td></tr>\n</table>\n"
	if !strings.Contains(got, want) {
		t.Fatalf("ExportHTML() = %q, want it to contain %q", got, want)
	}
}

func TestExportHTMLMergedCellGetsColspanAndRowspanAttributes(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 1, 1)

	got := d.ExportHTML()
	want := `<table>` + "\n" + `<tr><th colspan="2" rowspan="2">merged</th></tr>` + "\n" + `<tr></tr>` + "\n" + `</table>` + "\n"
	if !strings.Contains(got, want) {
		t.Fatalf("ExportHTML() = %q, want it to contain %q", got, want)
	}
}

func TestExportHTMLInlineFormattingAndEscaping(t *testing.T) {
	d := newTestDoc("bold & <risky>")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)

	got := d.ExportHTML()
	if !strings.Contains(got, "<strong>bold</strong> &amp; &lt;risky&gt;") {
		t.Fatalf("ExportHTML() = %q, want bold wrapped and special characters escaped", got)
	}
}

func TestExportHTMLSubscript(t *testing.T) {
	d := newTestDoc("H2O")
	d.Anchor, d.Cursor = 1, 2 // "2"
	d.ToggleSelectionFormatAllCursors(FormatSubscript)

	got := d.ExportHTML()
	if !strings.Contains(got, "H<sub>2</sub>O") {
		t.Fatalf("ExportHTML() = %q, want H<sub>2</sub>O", got)
	}
}

func TestExportHTMLLink(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

	got := d.ExportHTML()
	if !strings.Contains(got, `<a href="https://github.com/elaous/gojiberry">gojiberry</a>`) {
		t.Fatalf("ExportHTML() = %q, want an <a> tag", got)
	}
}

func TestExportRTFPlainParagraphAndHeader(t *testing.T) {
	d := newTestDoc("hello world")
	got := d.ExportRTF()
	if !strings.HasPrefix(got, `{\rtf1\ansi\deff0`) {
		t.Fatalf("ExportRTF() = %q, want it to start with the RTF header", got)
	}
	if !strings.Contains(got, `{\pard hello world\par}`) {
		t.Fatalf("ExportRTF() = %q, want a plain paragraph group", got)
	}
	if !strings.HasSuffix(got, "}\n") {
		t.Fatalf("ExportRTF() = %q, want the document group properly closed", got)
	}
}

func TestExportRTFHeadingIsBoldAndLarger(t *testing.T) {
	d := newTestDoc("Title")
	d.Blocks[0].Kind = BlockHeading1

	got := d.ExportRTF()
	if !strings.Contains(got, `{\pard\sa200\b\fs36 Title\par}`) {
		t.Fatalf("ExportRTF() = %q, want a bold, larger-fs heading paragraph", got)
	}
}

func TestExportRTFBulletAndNumberedLists(t *testing.T) {
	d := newDocument()
	d.Insert("first")
	d.Blocks[0].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("nested")
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].Level = 1
	d.NewlineSmart()
	d.Insert("one")
	d.Blocks[2].Kind = BlockNumberedItem

	got := d.ExportRTF()
	if !strings.Contains(got, `{\pard\fi-240\li360\bullet\tab first\par}`) {
		t.Fatalf("ExportRTF() = %q, want a level-0 bullet paragraph", got)
	}
	if !strings.Contains(got, `{\pard\fi-240\li720\bullet\tab nested\par}`) {
		t.Fatalf("ExportRTF() = %q, want a level-1 bullet paragraph indented further", got)
	}
	if !strings.Contains(got, `{\pard\fi-240\li360 1.\tab one\par}`) {
		t.Fatalf("ExportRTF() = %q, want a numbered item with a literal \"1.\"", got)
	}
}

func TestExportRTFQuoteAndCodeBlock(t *testing.T) {
	d := newTestDoc("a quote")
	d.Blocks[0].Kind = BlockQuote
	got := d.ExportRTF()
	if !strings.Contains(got, `{\pard\li720\i a quote\par}`) {
		t.Fatalf("ExportRTF() = %q, want an indented italic quote paragraph", got)
	}

	d2 := newTestDoc("func f() {}")
	d2.Blocks[0].Kind = BlockCode
	got2 := d2.ExportRTF()
	if !strings.Contains(got2, `{\pard\f1 func f() \{\}\par}`) {
		t.Fatalf("ExportRTF() = %q, want a monospace code paragraph with escaped braces", got2)
	}
}

func TestExportRTFImageBlockBecomesPlaceholder(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)

	got := d.ExportRTF()
	if !strings.Contains(got, `{\pard\i [Image]\par}`) {
		t.Fatalf("ExportRTF() = %q, want an italic [Image] placeholder", got)
	}
}

func TestExportRTFImageBlockWithCaptionAppendedAfterPlaceholder(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	got := d.ExportRTF()
	if !strings.Contains(got, `{\pard\i [Image] A red square\par}`) {
		t.Fatalf("ExportRTF() = %q, want the caption appended after the italic [Image] placeholder", got)
	}
}

func TestExportRTFTableBlockRendersARealTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	got := d.ExportRTF()
	if strings.Contains(got, "[Table]") {
		t.Fatalf("ExportRTF() = %q, want no [Table] placeholder now that real tables render", got)
	}
	if want := strings.Count(got, `\row`); want != 2 {
		t.Fatalf("ExportRTF() has %d \\row markers, want 2 (one per table row): %s", want, got)
	}
	if want := strings.Count(got, `\cellx`); want != 4 {
		t.Fatalf("ExportRTF() has %d \\cellx markers, want 4 (2x2): %s", want, got)
	}
	for _, want := range []string{"A1", "B1", "A2", "B2"} {
		if !strings.Contains(got, want) {
			t.Errorf("ExportRTF() = %q, want it to contain cell text %q", got, want)
		}
	}
}

func TestExportRTFMergedCellGetsMergeControlWords(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 1, 1)

	got := d.ExportRTF()
	for _, want := range []string{`\clmgf`, `\clmrg`, `\clvmgf`, `\clvmrg`, "merged"} {
		if !strings.Contains(got, want) {
			t.Errorf("ExportRTF() = %q, want it to contain %q", got, want)
		}
	}
}

func TestExportRTFInlineFormatting(t *testing.T) {
	d := newTestDoc("bold italic strike under super")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)
	d.Anchor, d.Cursor = 5, 11 // "italic"
	d.ToggleSelectionFormatAllCursors(FormatItalic)
	d.Anchor, d.Cursor = 12, 18 // "strike"
	d.ToggleSelectionFormatAllCursors(FormatStrikethrough)
	d.Anchor, d.Cursor = 19, 24 // "under"
	d.ToggleSelectionFormatAllCursors(FormatUnderline)
	d.Anchor, d.Cursor = 25, 30 // "super"
	d.ToggleSelectionFormatAllCursors(FormatSuperscript)

	got := d.ExportRTF()
	want := `{\b bold} {\i italic} {\strike strike} {\ul under} {\super super}`
	if !strings.Contains(got, want) {
		t.Fatalf("ExportRTF() = %q, want it to contain %q", got, want)
	}
}

func TestExportRTFSubscript(t *testing.T) {
	d := newTestDoc("H2O")
	d.Anchor, d.Cursor = 1, 2 // "2"
	d.ToggleSelectionFormatAllCursors(FormatSubscript)

	got := d.ExportRTF()
	want := `{\sub 2}`
	if !strings.Contains(got, want) {
		t.Fatalf("ExportRTF() = %q, want it to contain %q", got, want)
	}
}

func TestExportRTFLink(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

	got := d.ExportRTF()
	want := `{\field{\*\fldinst HYPERLINK "https://github.com/elaous/gojiberry"}{\fldrslt gojiberry}}`
	if !strings.Contains(got, want) {
		t.Fatalf("ExportRTF() = %q, want it to contain the hyperlink field %q", got, want)
	}
}

func TestExportRTFEscapesSpecialAndNonASCIICharacters(t *testing.T) {
	d := newTestDoc(`back\slash and café`)
	got := d.ExportRTF()
	if !strings.Contains(got, `back\\slash and caf\u233?`) {
		t.Fatalf("ExportRTF() = %q, want backslash and non-ASCII escaping", got)
	}
}
