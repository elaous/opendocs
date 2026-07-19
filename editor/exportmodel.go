// exportmodel.go holds Export's pure data-model logic -- producing
// Markdown/Text/HTML/RTF serializations of the document, with no
// js/wasm dependency (export.go, wasm-only, is the toolbar button and
// browser download trigger on top of this). Markdown was a natural
// first export format: this editor's own Markdown-shortcut input
// (blocks.go's tryMarkdownShortcut) already establishes headings/
// bullets/numbered items/quotes/code blocks as "#"/"-"/"1."/">"/"```",
// so exporting is close to the inverse of that existing parse, not a
// new format to design from scratch. Text/HTML/RTF each reuse
// Markdown's own buffer-walking shape (see ExportMarkdown's own doc
// comment) with their own tradeoffs -- see each ExportX function's
// own doc comment. RTF is the last plain-text format hand-written
// this way; EPUB (exportepubmodel.go) is a real zip container but
// still needs no third-party library either, since archive/zip plus
// its own XHTML/XML content are squarely inside stdlib's territory --
// see that file's own doc comment. PDF/DOCX remain the only formats
// tracked (not yet started) as genuinely needing an external library,
// in the roadmap.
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
		case BlockTableCell:
			// v1 doesn't render the table's own cell content into
			// Markdown -- BlockTableCell's own doc comment (blocks.go)
			// explains why a table spans multiple consecutive blocks,
			// a shape none of ExportX's per-block loops have a
			// precedent for consuming as a unit. A single placeholder
			// (once, for the table's own first cell -- every other
			// cell is skipped outright) at least marks where the table
			// was, the same "content over presentation" line images/
			// code already draw here, just further.
			if b.TableRow == 0 && b.TableCol == 0 {
				sb.WriteString("[Table]\n\n")
			}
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
		if b.Kind == BlockTableCell {
			// See ExportMarkdown's own BlockTableCell case for why this
			// is a single placeholder rather than the table's real
			// content.
			if b.TableRow == 0 && b.TableCol == 0 {
				sb.WriteString("[Table]\n\n")
			}
			continue
		}
		text := strings.ReplaceAll(d.textRange(line.Start, line.End), string(softLineBreak), "\n")
		sb.WriteString(text + "\n\n")
	}
	return strings.TrimRight(sb.String(), "\n") + "\n"
}

// ExportHTML serializes d's entire content to a standalone HTML
// document -- task #72's third export format. Unlike Markdown/TXT,
// bullet/numbered lists need *real* nested <ul>/<ol> markup (a browser
// or any other HTML consumer expects valid nesting, not Markdown's
// flat "  - " indent convention), so this walks blocks with a stack of
// currently-open list tags -- one entry per nesting depth -- instead
// of Markdown's simple per-line prefix: openList/closeList/closeItem
// below are the standard flat-leveled-items-to-nested-list machinery.
// Inline formatting reuses the same maximal-run-grouping idea
// exportInlineMarkdown already establishes (exportInlineHTML), just
// wrapping each run in HTML tags and HTML-escaping instead.
func (d *document) ExportHTML() string {
	lines := d.logicalLines()
	var body strings.Builder
	var stack []BlockKind // stack[i] = the list kind (Bullet/Numbered) open at nesting depth i

	closeItem := func() { body.WriteString("</li>") }
	closeList := func() {
		kind := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if kind == BlockNumberedItem {
			body.WriteString("</ol>\n")
		} else {
			body.WriteString("</ul>\n")
		}
	}
	openList := func(kind BlockKind) {
		if kind == BlockNumberedItem {
			body.WriteString("<ol>\n")
		} else {
			body.WriteString("<ul>\n")
		}
		stack = append(stack, kind)
	}
	closeAllLists := func() {
		for len(stack) > 0 {
			closeItem()
			closeList()
		}
	}

	for li, b := range d.Blocks {
		line := lines[li]
		if b.Kind != BlockBulletItem && b.Kind != BlockNumberedItem {
			closeAllLists()
			switch b.Kind {
			case BlockHeading1:
				body.WriteString("<h1>" + exportInlineHTML(d, line.Start, line.End) + "</h1>\n")
			case BlockHeading2:
				body.WriteString("<h2>" + exportInlineHTML(d, line.Start, line.End) + "</h2>\n")
			case BlockHeading3:
				body.WriteString("<h3>" + exportInlineHTML(d, line.Start, line.End) + "</h3>\n")
			case BlockQuote:
				body.WriteString("<blockquote><p>" + exportInlineHTML(d, line.Start, line.End) + "</p></blockquote>\n")
			case BlockCode:
				// No inline formatting/escaping-of-syntax inside a code
				// block -- just HTML-escape the literal characters (a
				// stray "<" must not become a tag), the same "verbatim"
				// treatment ExportMarkdown's own fenced block takes.
				body.WriteString("<pre><code>" + escapeHTMLText(d.textRange(line.Start, line.End)) + "</code></pre>\n")
			case BlockImage:
				body.WriteString("<img src=\"" + escapeHTMLAttr(b.ImageSrc) + "\" alt=\"\">\n")
			case BlockTableCell:
				// See ExportMarkdown's own BlockTableCell case for why
				// this is a single placeholder rather than a real <table>.
				if b.TableRow == 0 && b.TableCol == 0 {
					body.WriteString("<p><em>[Table]</em></p>\n")
				}
			default:
				body.WriteString("<p>" + exportInlineHTML(d, line.Start, line.End) + "</p>\n")
			}
			continue
		}

		// A list block: depth/level comparison decides whether this
		// item goes deeper (a new nested list, inside the still-open
		// parent <li>), stays a sibling at the current depth (close the
		// previous <li>, start a new one), or dedents (close lists back
		// up to the target depth first). See this func's own doc
		// comment for why Markdown's flat-prefix approach can't just be
		// reused here.
		depth := len(stack)
		level := b.Level
		if level >= depth {
			for len(stack) <= level {
				openList(b.Kind)
			}
		} else {
			for len(stack)-1 > level {
				closeItem()
				closeList()
			}
			closeItem()
			if stack[len(stack)-1] != b.Kind {
				// The same nesting depth switched from a bullet to a
				// numbered list (or back) -- close and reopen the list
				// tag itself so it matches this item's own kind, or a
				// numbered item would render inside a <ul> claiming to
				// be a bullet.
				closeList()
				openList(b.Kind)
			}
		}
		body.WriteString("<li>" + exportInlineHTML(d, line.Start, line.End))
	}
	closeAllLists()

	return "<!doctype html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<title>" +
		escapeHTMLText(documentTitle(d)) + "</title>\n</head>\n<body>\n" +
		body.String() + "</body>\n</html>\n"
}

// exportInlineHTML renders d's characters in [lo, hi) as HTML inline
// content -- the same maximal-charFormat-run grouping
// exportInlineMarkdown already establishes, just wrapping each run in
// HTML tags (wrapHTMLRun) and HTML-escaping plain text
// (escapeHTMLText) instead of Markdown's own syntax/escaping. A soft
// line break becomes a literal <br>, HTML's own inline-break element,
// rather than Markdown's two-trailing-spaces convention.
func exportInlineHTML(d *document, lo, hi int) string {
	var sb strings.Builder
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			sb.WriteString("<br>\n")
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		sb.WriteString(wrapHTMLRun(escapeHTMLText(d.textRange(i, j)), f))
		i = j
	}
	return sb.String()
}

// wrapHTMLRun wraps text in f's own formatting tags, nested in the
// same outermost-in order wrapMarkdownRun already uses for its own
// syntax (bold outermost, the link innermost) -- not semantically
// required for independent HTML tags the way Markdown's own
// ***bold italic*** convention needs a fixed order, but keeping the
// two exporters' nesting order identical is one less thing to hold in
// your head reading them side by side.
func wrapHTMLRun(text string, f charFormat) string {
	if text == "" {
		return text
	}
	if f.StyleName == "Link" && f.Href != "" {
		text = "<a href=\"" + escapeHTMLAttr(f.Href) + "\">" + text + "</a>"
	}
	if f.Underline {
		text = "<u>" + text + "</u>"
	}
	if f.Superscript {
		text = "<sup>" + text + "</sup>"
	}
	if f.Strikethrough {
		text = "<s>" + text + "</s>"
	}
	if f.Italic {
		text = "<em>" + text + "</em>"
	}
	if f.Bold {
		text = "<strong>" + text + "</strong>"
	}
	return text
}

// escapeHTMLText escapes the three characters that would otherwise
// change HTML's own parse (an unescaped "<" starting a tag, "&"
// starting an entity) so the user's own typed content -- including a
// literal "<" or "&" -- round-trips as plain text rather than
// silently vanishing or breaking the exported document's markup.
func escapeHTMLText(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			sb.WriteString("&amp;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// escapeHTMLAttr escapes the characters that matter inside a
// double-quoted HTML attribute value (an href or an image src) --
// narrower than escapeHTMLText since attribute text is never parsed
// as markup, only ever terminated early by an unescaped '"'.
func escapeHTMLAttr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	return strings.ReplaceAll(s, "\"", "&quot;")
}

// ExportRTF serializes d's entire content to RTF -- task #72's fourth
// export format, and (unlike PDF/DOCX/EPUB, real binary/zip container
// formats needing a real third-party library -- see the roadmap) the
// last one hand-written from scratch the same way Markdown/Text/HTML
// are: RTF is fundamentally ASCII text with backslash "control words"
// rather than a binary format, so no new dependency is needed.
// Each block becomes its own `{\pard ... \par}` group -- RTF scopes a
// formatting control word (`\b`, `\i`, ...) to the enclosing `{}`
// group, so closing a block's own group already resets its formatting
// for whatever comes after, with no explicit "\b0"-style reset needed.
// Unlike Markdown/HTML, list items get no real nesting or native list
// numbering (RTF's own `\pn` list machinery is real complexity this
// editor's bullet/numbered blocks don't need): a bullet item is a
// hanging-indent paragraph with a literal `\bullet` character, and a
// numbered item writes its own literal "N." the same way
// ExportMarkdown already does, both indented by `Level`. Image blocks
// don't embed the actual image data (real RTF image embedding is a
// hex dump of the raw decoded bytes plus width/height in twips -- a
// meaningfully separate feature, not attempted here) and fall back to
// the same "[Image]" placeholder ExportText uses.
func (d *document) ExportRTF() string {
	lines := d.logicalLines()
	var body strings.Builder
	for li, b := range d.Blocks {
		line := lines[li]
		switch b.Kind {
		case BlockImage:
			body.WriteString(`{\pard\i [Image]\par}` + "\n")
			continue
		case BlockTableCell:
			// See ExportMarkdown's own BlockTableCell case for why this
			// is a single placeholder rather than the table's real
			// content.
			if b.TableRow == 0 && b.TableCol == 0 {
				body.WriteString(`{\pard\i [Table]\par}` + "\n")
			}
			continue
		case BlockCode:
			// \f1 (the fonttbl's own monospace entry) for the verbatim
			// text -- no inline-run formatting or escaping-of-syntax,
			// the same "code is content, not markup" treatment every
			// other ExportX format's own code-block case already takes.
			body.WriteString(`{\pard\f1 ` + escapeRTFText(d.textRange(line.Start, line.End)) + `\par}` + "\n")
			continue
		}

		var pre string
		switch b.Kind {
		case BlockHeading1:
			pre = `{\pard\sa200\b\fs36 `
		case BlockHeading2:
			pre = `{\pard\sa200\b\fs32 `
		case BlockHeading3:
			pre = `{\pard\sa200\b\fs28 `
		case BlockBulletItem:
			pre = `{\pard\fi-240\li` + strconv.Itoa(360*(b.Level+1)) + `\bullet\tab `
		case BlockNumberedItem:
			pre = `{\pard\fi-240\li` + strconv.Itoa(360*(b.Level+1)) + " " +
				strconv.Itoa(numberedItemIndex(d.Blocks, li)) + `.\tab `
		case BlockQuote:
			pre = `{\pard\li720\i `
		default:
			pre = `{\pard `
		}
		body.WriteString(pre + exportInlineRTF(d, line.Start, line.End) + `\par}` + "\n")
	}
	return `{\rtf1\ansi\deff0{\fonttbl{\f0 Helvetica;}{\f1 Courier New;}}\fs24` + "\n" +
		body.String() + "}\n"
}

// exportInlineRTF renders d's characters in [lo, hi) as RTF inline
// content -- the same maximal-charFormat-run grouping
// exportInlineMarkdown/exportInlineHTML already establish, wrapping
// each run in RTF control words (wrapRTFRun) and RTF-escaping plain
// text (escapeRTFText) instead of Markdown/HTML's own syntax. A soft
// line break becomes `\line`, RTF's own same-paragraph line break
// (distinct from `\par`, which starts a new paragraph).
func exportInlineRTF(d *document, lo, hi int) string {
	var sb strings.Builder
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			sb.WriteString(`\line` + "\n")
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		sb.WriteString(wrapRTFRun(escapeRTFText(d.textRange(i, j)), f))
		i = j
	}
	return sb.String()
}

// wrapRTFRun wraps text in f's own formatting control words, each run
// in its own `{}` group (see ExportRTF's own doc comment for why that
// makes an explicit reset unnecessary). A link becomes a real RTF
// hyperlink field (`\field`/`\fldinst HYPERLINK`/`\fldrslt`) with the
// visible text as its own result, formatted the same way any other
// run's own charFormat would be -- so a bold link still renders bold.
func wrapRTFRun(text string, f charFormat) string {
	if text == "" {
		return text
	}
	formatted := wrapRTFRunFormatting(text, f)
	if f.StyleName == "Link" && f.Href != "" {
		return `{\field{\*\fldinst HYPERLINK "` + escapeRTFText(f.Href) + `"}{\fldrslt ` + formatted + `}}`
	}
	return formatted
}

// wrapRTFRunFormatting wraps text in whichever of f's own bold/
// italic/underline/strikethrough/superscript control words apply,
// all inside one shared `{}` group -- RTF control words are
// space-terminated (or terminated by the group's own closing brace),
// so `\b \i text` inside one group is bold-and-italic together,
// unlike Markdown's own nested-nesting-per-attribute syntax.
func wrapRTFRunFormatting(text string, f charFormat) string {
	var prefix string
	if f.Bold {
		prefix += `\b `
	}
	if f.Italic {
		prefix += `\i `
	}
	if f.Underline {
		prefix += `\ul `
	}
	if f.Strikethrough {
		prefix += `\strike `
	}
	if f.Superscript {
		prefix += `\super `
	}
	if prefix == "" {
		return text
	}
	return "{" + prefix + text + "}"
}

// escapeRTFText escapes RTF's own three syntactically-significant
// ASCII characters (a literal backslash/brace would otherwise be
// parsed as the start of a control word or a group boundary) and
// encodes every non-ASCII rune as RTF's own `\uN?` Unicode escape --
// RTF is fundamentally a 7-bit ASCII format, so a literal "café" or
// "→" byte sequence isn't valid content at all, only ASCII text and
// backslash-escapes are. N is the codepoint as a signed 16-bit
// integer (RTF's own convention, however unintuitive for a codepoint
// past 32767) followed by a plain "?" fallback character for readers
// that don't understand \u at all -- this editor's own rune-based
// buffer never stores a codepoint needing a surrogate pair (see
// model.go), so \u alone is always sufficient here, no surrogate-pair
// case to handle.
func escapeRTFText(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r == '\\' || r == '{' || r == '}':
			sb.WriteByte('\\')
			sb.WriteRune(r)
		case r > 127:
			sb.WriteString(`\u` + strconv.Itoa(int(int16(r))) + `?`)
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
