package export

import "strings"

// PlainText renders a Snapshot to plain text -- the simplest format by
// design: no concept of headings, lists, quotes, code fences, or
// inline formatting (bold/italic/links/...), so every one of those is
// dropped outright rather than approximated with some plain-text
// stand-in syntax, leaving just each block's own characters and a
// blank line between blocks. A soft line break becomes a plain newline
// (plain text has no separate "hard break" concept the way Markdown's
// own two-trailing-spaces convention needs) -- including inside a code
// block, unlike every other format here: PlainText applies this
// conversion uniformly across every block kind, it never special-cases
// Code the way Markdown/HTML/RTF/DOCX's own verbatim-reconstruction
// does.
type PlainText struct{}

func (PlainText) Export(snap Snapshot) ([]byte, error) {
	var sb strings.Builder
	for _, b := range snap.Blocks {
		switch b.Kind {
		case Image:
			if b.ImageCaption != "" {
				sb.WriteString("[Image] " + b.ImageCaption + "\n\n")
			} else {
				sb.WriteString("[Image]\n\n")
			}
			continue
		case TableCell:
			if b.TableRow == 0 && b.TableCol == 0 {
				sb.WriteString("[Table]\n\n")
			}
			continue
		}
		sb.WriteString(plainTextInline(b.Segments) + "\n\n")
	}
	return []byte(strings.TrimRight(sb.String(), "\n") + "\n"), nil
}

// plainTextInline concatenates segs' own text with no formatting
// applied at all, converting a soft break to a real newline.
func plainTextInline(segs []Segment) string {
	var sb strings.Builder
	for _, seg := range segs {
		if seg.SoftBreak {
			sb.WriteByte('\n')
			continue
		}
		sb.WriteString(seg.Text)
	}
	return sb.String()
}
