// history.go is task #118's command history: a short, human-readable
// description of each recorded edit plus the wall-clock time it
// happened, derived by diffing consecutive marshalDocument snapshots
// -- the exact same pair of strings undo.go's own Record already
// receives. This is a best-effort heuristic, not a real command log:
// dozens of call sites across this app's toolbar/menu/keyboard-
// shortcut surface can mutate a document, and none of them currently
// reports its own intent anywhere Record could read it (undo.go's own
// doc comment explains why: one call site -- save(), reached by every
// mutating action -- not O(commands), is undo's whole point, and
// History rides the same call site for the same reason). Diffing the
// two serialized snapshots gets a readable label with zero changes to
// any of those call sites, at the cost of being approximate rather
// than exact: a few less-common simultaneous changes (e.g. typing
// text while also toggling Bold in one coalesced burst) only surface
// their single most prominent signal, not every one of them at once.
package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// HistoryEntry is one recorded step in the document's own command
// history.
type HistoryEntry struct {
	Description string
	At          time.Time
}

// DescribeChange derives one HistoryEntry's own Description by
// diffing prev and next -- two marshalDocument outputs, prev being
// the older one. An empty prev (nothing to diff against -- the very
// first checkpoint) is described as "Started document" rather than
// attempting a diff against nothing; invalid JSON on either side (should
// never happen given both come from marshalDocument, but Record's own
// caller passes arbitrary strings) falls back to the generic "Edited
// document" rather than panicking.
//
// Checked in priority order, each returning as soon as it finds a
// real difference: structural block changes (image/table inserted or
// removed, a block added/removed/changed kind -- the clearest signal,
// checked first since a block-level edit usually also changes the
// text length below it would otherwise get credit for, e.g. Enter
// inserting both a new paragraph and the "\n" character that splits
// it); then the total text content (typed/deleted/replaced); then
// per-character formatting (Bold/Italic/.../link/color/highlight/
// comment/style, whichever single field's own rune-weighted count
// changed); then document-level settings (page size, margins, tags,
// styles, header/footer, background, frames); then a final generic
// fallback.
func DescribeChange(prev, next string) string {
	if prev == "" {
		return "Started document"
	}
	var p, n serializedDocument
	if json.Unmarshal([]byte(prev), &p) != nil || json.Unmarshal([]byte(next), &n) != nil {
		return "Edited document"
	}

	if desc, ok := describeBlockChange(p, n); ok {
		return desc
	}
	if desc, ok := describeTextChange(p, n); ok {
		return desc
	}
	if desc, ok := describeFormatChange(p, n); ok {
		return desc
	}
	if desc, ok := describeSettingsChange(p, n); ok {
		return desc
	}
	return "Edited document"
}

// blockKindLabel is BlockKind's own reader-facing noun phrase, "a"/
// "an" included, for use after a verb like "Added"/"Removed"/"Changed
// to".
func blockKindLabel(k BlockKind) string {
	switch k {
	case BlockHeading1:
		return "a Heading 1"
	case BlockHeading2:
		return "a Heading 2"
	case BlockHeading3:
		return "a Heading 3"
	case BlockBulletItem:
		return "a bullet point"
	case BlockNumberedItem:
		return "a numbered item"
	case BlockQuote:
		return "a quote block"
	case BlockCode:
		return "a code block"
	case BlockImage:
		return "an image"
	case BlockTableCell:
		return "a table"
	case BlockFormField:
		return "a form field"
	case BlockFormula:
		return "a formula"
	default:
		return "a paragraph"
	}
}

func countBlockKind(blocks []BlockMeta, k BlockKind) int {
	n := 0
	for _, b := range blocks {
		if b.Kind == k {
			n++
		}
	}
	return n
}

// describeBlockChange handles image/table structural changes and any
// other block count/kind difference -- see DescribeChange's own doc
// comment for why these are checked first.
func describeBlockChange(p, n serializedDocument) (string, bool) {
	if d := countBlockKind(n.Blocks, BlockImage) - countBlockKind(p.Blocks, BlockImage); d != 0 {
		if d > 0 {
			return "Inserted an image", true
		}
		return "Removed an image", true
	}

	if d := countBlockKind(n.Blocks, BlockFormField) - countBlockKind(p.Blocks, BlockFormField); d != 0 {
		if d > 0 {
			return "Inserted a form field", true
		}
		return "Removed a form field", true
	}

	pTable, nTable := countBlockKind(p.Blocks, BlockTableCell), countBlockKind(n.Blocks, BlockTableCell)
	if pTable != nTable {
		switch {
		case pTable == 0 && nTable > 0:
			return "Inserted a table", true
		case pTable > 0 && nTable == 0:
			return "Removed a table", true
		case nTable > pTable:
			return "Added a table row or column", true
		default:
			return "Removed a table row or column", true
		}
	}

	if len(p.Blocks) != len(n.Blocks) {
		grew := len(n.Blocks) > len(p.Blocks)
		shorter, longer := n.Blocks, p.Blocks
		if grew {
			shorter, longer = p.Blocks, n.Blocks
		}
		idx := len(shorter)
		for i := 0; i < len(shorter); i++ {
			if shorter[i].Kind != longer[i].Kind {
				idx = i
				break
			}
		}
		kind := BlockParagraph
		if idx < len(longer) {
			kind = longer[idx].Kind
		}
		if grew {
			return "Added " + blockKindLabel(kind), true
		}
		return "Removed " + blockKindLabel(kind), true
	}

	for i := range n.Blocks {
		if p.Blocks[i].Kind != n.Blocks[i].Kind {
			return "Changed to " + blockKindLabel(n.Blocks[i].Kind), true
		}
	}
	return "", false
}

func textOfRuns(runs []Run) string {
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(r.Text)
	}
	return sb.String()
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// describeTextChange compares the two snapshots' own full text
// content once block structure is ruled out as the cause.
func describeTextChange(p, n serializedDocument) (string, bool) {
	pText, nText := textOfRuns(p.Runs), textOfRuns(n.Runs)
	if pText == nText {
		return "", false
	}
	pLen, nLen := len([]rune(pText)), len([]rune(nText))
	if nLen > pLen {
		d := nLen - pLen
		return fmt.Sprintf("Typed %d character%s", d, plural(d)), true
	}
	if pLen > nLen {
		d := pLen - nLen
		return fmt.Sprintf("Deleted %d character%s", d, plural(d)), true
	}
	return "Replaced text", true
}

// runeCountWhere sums the rune length of every run's own Text for
// which match reports true -- e.g. every Bold run's own character
// count, so a format toggle over a 3-character selection registers as
// a count delta of 3, not 1.
func runeCountWhere(runs []Run, match func(Run) bool) int {
	n := 0
	for _, r := range runs {
		if match(r) {
			n += len([]rune(r.Text))
		}
	}
	return n
}

// describeFormatChange checks each per-character formatting field in
// turn (rune-weighted count over the whole document) and reports
// whichever one actually changed -- the first match wins, in the
// fixed order below, so a call that happens to touch two fields at
// once (rare, given Record's own coalescing already merges same-burst
// edits) still gets one clear label rather than an ambiguous one.
func describeFormatChange(p, n serializedDocument) (string, bool) {
	boolFields := []struct {
		name string
		get  func(Run) bool
	}{
		{"Bold", func(r Run) bool { return r.Bold }},
		{"Italic", func(r Run) bool { return r.Italic }},
		{"Underline", func(r Run) bool { return r.Underline }},
		{"Strikethrough", func(r Run) bool { return r.Strikethrough }},
		{"Superscript", func(r Run) bool { return r.Superscript }},
		{"Subscript", func(r Run) bool { return r.Subscript }},
	}
	for _, f := range boolFields {
		pc, nc := runeCountWhere(p.Runs, f.get), runeCountWhere(n.Runs, f.get)
		if pc != nc {
			if nc > pc {
				return "Applied " + f.name, true
			}
			return "Removed " + f.name, true
		}
	}

	if pc, nc := runeCountWhere(p.Runs, hasHref), runeCountWhere(n.Runs, hasHref); pc != nc {
		if nc > pc {
			return "Added a link", true
		}
		return "Removed a link", true
	}
	if pc, nc := runeCountWhere(p.Runs, hasColor), runeCountWhere(n.Runs, hasColor); pc != nc {
		return "Changed text color", true
	}
	if pc, nc := runeCountWhere(p.Runs, hasHighlight), runeCountWhere(n.Runs, hasHighlight); pc != nc {
		return "Changed highlight color", true
	}
	if pc, nc := runeCountWhere(p.Runs, hasCommentID), runeCountWhere(n.Runs, hasCommentID); pc != nc {
		if nc > pc {
			return "Added a comment", true
		}
		return "Deleted a comment", true
	}
	if pc, nc := runeCountWhere(p.Runs, hasStyleName), runeCountWhere(n.Runs, hasStyleName); pc != nc {
		return "Changed style", true
	}
	return "", false
}

func hasHref(r Run) bool      { return r.Href != "" }
func hasColor(r Run) bool     { return r.Color != "" }
func hasHighlight(r Run) bool { return r.Highlight != "" }
func hasCommentID(r Run) bool { return r.CommentID != "" }
func hasStyleName(r Run) bool { return r.StyleName != "" }

// describeSettingsChange covers every document-level (not per-
// character, not per-block) field serializedDocument carries --
// checked last, since these are the least common edits by far.
func describeSettingsChange(p, n serializedDocument) (string, bool) {
	switch {
	case len(p.Comments) != len(n.Comments):
		if len(n.Comments) > len(p.Comments) {
			return "Added a comment", true
		}
		return "Deleted a comment", true
	case len(p.Tags) != len(n.Tags):
		if len(n.Tags) > len(p.Tags) {
			return "Added a tag", true
		}
		return "Removed a tag", true
	case len(p.Styles) != len(n.Styles):
		if len(n.Styles) > len(p.Styles) {
			return "Added a style", true
		}
		return "Removed a style", true
	case !equalStringSlices(p.BulletSymbols, n.BulletSymbols):
		return "Changed bullet symbols", true
	case p.Pageless != n.Pageless:
		return "Toggled pageless view", true
	case p.PageSize != n.PageSize || p.PageW != n.PageW || p.PageH != n.PageH:
		return "Changed page size", true
	case p.PageNumberPosition != n.PageNumberPosition || p.PageNumberFormat != n.PageNumberFormat:
		return "Changed page numbering", true
	case p.HeaderText != n.HeaderText:
		return "Changed the header", true
	case p.FooterText != n.FooterText:
		return "Changed the footer", true
	case p.MarginLeft != n.MarginLeft || p.MarginTop != n.MarginTop ||
		p.MarginRight != n.MarginRight || p.MarginBottom != n.MarginBottom:
		return "Changed margins", true
	case p.BackgroundMode != n.BackgroundMode || len(p.BackgroundImages) != len(n.BackgroundImages):
		return "Changed background image", true
	case len(p.ColumnFrames) != len(n.ColumnFrames) || len(p.PageFrames) != len(n.PageFrames):
		return "Changed layout frames", true
	}
	return "", false
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
