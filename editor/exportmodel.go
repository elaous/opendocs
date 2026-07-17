// exportmodel.go holds Export's pure data-model logic -- producing a
// Markdown serialization of the document, with no js/wasm dependency
// (export.go, wasm-only, is the toolbar button and browser download
// trigger on top of this). Markdown is a natural first export format:
// this editor's own Markdown-shortcut input (blocks.go's
// tryMarkdownShortcut) already establishes headings/bullets/numbered
// items/quotes/code blocks as "#"/"-"/"1."/">"/"```", so exporting is
// close to the inverse of that existing parse, not a new format to
// design from scratch.
package main

import (
	"strconv"
	"strings"
)

// ExportMarkdown serializes d's entire content to Markdown, one block
// at a time -- the same buffer-walking pattern outline() already
// establishes (logicalLines() paired index-for-index with Blocks).
// Block-level layout properties with no Markdown equivalent
// (alignment, indent, column count, line spacing) are intentionally
// dropped: Markdown captures structure and inline formatting, not
// visual layout, the same "content over presentation" line a plain
// TXT export would draw even more starkly.
func (d *document) ExportMarkdown() string {
	lines := d.logicalLines()
	var sb strings.Builder
	for li, b := range d.Blocks {
		line := lines[li]
		switch b.Kind {
		case BlockImage:
			// A BlockImage line's own text content is always empty --
			// the image itself is BlockMeta.ImageSrc, already a data:
			// URL (see InsertImage), which Markdown's own image syntax
			// can reference directly with no separate asset step.
			sb.WriteString("![](" + b.ImageSrc + ")\n\n")
			continue
		case BlockCode:
			// No inline-formatting or escaping inside a fenced code
			// block -- its content is verbatim by definition, the same
			// way the editor's own rendering never applies charFormat
			// styling to BlockCode text either.
			sb.WriteString("```\n" + d.textRange(line.Start, line.End) + "\n```\n\n")
			continue
		}

		var prefix string
		switch b.Kind {
		case BlockHeading1:
			prefix = "# "
		case BlockHeading2:
			prefix = "## "
		case BlockHeading3:
			prefix = "### "
		case BlockBulletItem:
			prefix = strings.Repeat("  ", b.Level) + "- "
		case BlockNumberedItem:
			prefix = strings.Repeat("  ", b.Level) + strconv.Itoa(numberedItemIndex(d.Blocks, li)) + ". "
		case BlockQuote:
			prefix = "> "
		}

		content := exportInlineMarkdown(d, line.Start, line.End)
		if b.Kind == BlockQuote {
			// A soft-broken line within a quote is still the same
			// quote -- continue the "> " marker on its own next line
			// too, or every line after the first would silently fall
			// out of the blockquote in a real Markdown renderer.
			content = strings.ReplaceAll(content, "\n", "\n> ")
		}
		sb.WriteString(prefix + content + "\n\n")
	}
	return strings.TrimRight(sb.String(), "\n") + "\n"
}

// exportInlineMarkdown renders d's characters in [lo, hi) as Markdown
// inline content: broken into maximal runs of identical charFormat
// (the same "merge adjacent identical formatting" idea runs() already
// uses for the whole document, scoped to one block's own line here),
// each wrapped in whatever syntax its own formatting needs. A soft
// line break (softLineBreak) becomes Markdown's own hard-break
// convention (two trailing spaces then a newline) rather than ending
// the block outright, since it's still the same paragraph.
func exportInlineMarkdown(d *document, lo, hi int) string {
	var sb strings.Builder
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			sb.WriteString("  \n")
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		sb.WriteString(wrapMarkdownRun(escapeMarkdownText(d.textRange(i, j)), f))
		i = j
	}
	return sb.String()
}

// wrapMarkdownRun wraps text in f's own formatting syntax. Bold and
// italic nest outermost-in as **bold** / *italic* the same order
// every common Markdown flavor expects for combined emphasis
// (***bold italic***); Underline/Superscript have no native Markdown
// syntax at all, so they fall back to inline HTML the way GitHub's
// own Markdown renderer (and most others) already accept passed
// through unescaped.
func wrapMarkdownRun(text string, f charFormat) string {
	if text == "" {
		return text
	}
	if f.StyleName == "Link" && f.Href != "" {
		text = "[" + text + "](" + f.Href + ")"
	}
	if f.Underline {
		text = "<u>" + text + "</u>"
	}
	if f.Superscript {
		text = "<sup>" + text + "</sup>"
	}
	if f.Strikethrough {
		text = "~~" + text + "~~"
	}
	if f.Italic {
		text = "*" + text + "*"
	}
	if f.Bold {
		text = "**" + text + "**"
	}
	return text
}

// escapeMarkdownText backslash-escapes characters Markdown would
// otherwise parse as syntax, so the user's own typed content (e.g. a
// literal "*" or "[") round-trips as plain text rather than silently
// becoming emphasis or a broken link when the exported file is later
// rendered.
func escapeMarkdownText(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case '\\', '*', '_', '`', '[', ']':
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// ExportText serializes d's entire content to plain text -- task #72's
// second export format, and the simplest by design: TXT has no
// concept of headings, lists, quotes, code fences, or inline
// formatting (bold/italic/links/...), so every one of those is
// dropped outright rather than approximated with some plain-text
// stand-in syntax, leaving just each block's own characters and a
// blank line between blocks -- closer to logicalLines() joined by
// blank lines than a real serialization format, the same "content
// over presentation" tradeoff ExportMarkdown's own doc comment
// describes taken one step further. A soft line break stays a plain
// newline (TXT has no separate "hard break" concept the way
// Markdown's own two-trailing-spaces convention needs), and an image
// block's always-empty line (see BlockImage's own doc comment)
// becomes a "[Image]" placeholder rather than silently vanishing into
// a blank line.
func (d *document) ExportText() string {
	lines := d.logicalLines()
	var sb strings.Builder
	for li, b := range d.Blocks {
		line := lines[li]
		if b.Kind == BlockImage {
			sb.WriteString("[Image]\n\n")
			continue
		}
		text := strings.ReplaceAll(d.textRange(line.Start, line.End), string(softLineBreak), "\n")
		sb.WriteString(text + "\n\n")
	}
	return strings.TrimRight(sb.String(), "\n") + "\n"
}
