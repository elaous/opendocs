package export

import (
	"strconv"
	"strings"
)

// RTF renders a Snapshot to RTF -- the last plain-text format written
// by hand: RTF is fundamentally ASCII text with backslash "control
// words" rather than a binary format, so no third-party dependency is
// needed. Each block becomes its own `{\pard ... \par}` group -- RTF
// scopes a formatting control word (`\b`, `\i`, ...) to the enclosing
// `{}` group, so closing a block's own group already resets its
// formatting for whatever comes after, with no explicit "\b0"-style
// reset needed. Unlike Markdown/HTML, list items get no real nesting
// or native list numbering (RTF's own `\pn` list machinery is real
// complexity this editor's bullet/numbered blocks don't need): a
// bullet item is a hanging-indent paragraph with a literal `\bullet`
// character, and a numbered item writes its own literal "N." the same
// way Markdown already does, both indented by Level. Image blocks
// don't embed the actual image data (real RTF image embedding is a
// hex dump of the raw decoded bytes plus width/height in twips -- a
// meaningfully separate feature, not attempted here) and fall back to
// the same "[Image]" placeholder PlainText uses.
type RTF struct{}

func (RTF) Export(snap Snapshot) ([]byte, error) {
	var body strings.Builder
	for _, b := range snap.Blocks {
		switch b.Kind {
		case Image:
			caption := ""
			if b.ImageCaption != "" {
				caption = " " + escapeRTFText(b.ImageCaption)
			}
			body.WriteString(`{\pard\i [Image]` + caption + `\par}` + "\n")
			continue
		case TableCell:
			if b.TableRow == 0 && b.TableCol == 0 {
				body.WriteString(`{\pard\i [Table]\par}` + "\n")
			}
			continue
		case Code:
			// \f1 (the fonttbl's own monospace entry) for the verbatim
			// text -- no inline-run formatting or escaping-of-syntax,
			// the same "code is content, not markup" treatment every
			// other format's own code-block case already takes.
			body.WriteString(`{\pard\f1 ` + escapeRTFText(rawCodeText(b.Segments)) + `\par}` + "\n")
			continue
		}

		var pre string
		switch b.Kind {
		case Heading1:
			pre = `{\pard\sa200\b\fs36 `
		case Heading2:
			pre = `{\pard\sa200\b\fs32 `
		case Heading3:
			pre = `{\pard\sa200\b\fs28 `
		case BulletItem:
			pre = `{\pard\fi-240\li` + strconv.Itoa(360*(b.Level+1)) + `\bullet\tab `
		case NumberedItem:
			pre = `{\pard\fi-240\li` + strconv.Itoa(360*(b.Level+1)) + " " +
				strconv.Itoa(b.NumberedIndex) + `.\tab `
		case Quote:
			pre = `{\pard\li720\i `
		default:
			pre = `{\pard `
		}
		body.WriteString(pre + rtfInline(b.Segments) + `\par}` + "\n")
	}
	return []byte(`{\rtf1\ansi\deff0{\fonttbl{\f0 Helvetica;}{\f1 Courier New;}}\fs24` + "\n" +
		body.String() + "}\n"), nil
}

// rtfInline renders segs as RTF inline content, wrapping each run in
// RTF control words (wrapRTFRun) and RTF-escaping plain text
// (escapeRTFText). A soft line break becomes `\line`, RTF's own
// same-paragraph line break (distinct from `\par`, which starts a new
// paragraph).
func rtfInline(segs []Segment) string {
	var sb strings.Builder
	for _, seg := range segs {
		if seg.SoftBreak {
			sb.WriteString(`\line` + "\n")
			continue
		}
		sb.WriteString(wrapRTFRun(escapeRTFText(seg.Text), seg.Format))
	}
	return sb.String()
}

// wrapRTFRun wraps text in f's own formatting control words, each run
// in its own `{}` group (see RTF.Export's own doc comment for why
// that makes an explicit reset unnecessary). A link becomes a real
// RTF hyperlink field (`\field`/`\fldinst HYPERLINK`/`\fldrslt`) with
// the visible text as its own result, formatted the same way any
// other run's own Format would be -- so a bold link still renders
// bold.
func wrapRTFRun(text string, f Format) string {
	if text == "" {
		return text
	}
	formatted := wrapRTFRunFormatting(text, f)
	if f.Href != "" {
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
func wrapRTFRunFormatting(text string, f Format) string {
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
	if f.Subscript {
		prefix += `\sub `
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
// that don't understand \u at all -- editor's own rune-based buffer
// never stores a codepoint needing a surrogate pair, so \u alone is
// always sufficient here, no surrogate-pair case to handle.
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
