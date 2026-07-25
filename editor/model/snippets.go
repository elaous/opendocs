// snippets.go is task #102's own built-in snippets: smaller, reusable
// pre-formatted block content -- a dictionary entry, a bibliography
// citation, a numbered reference, an attributed quote -- inserted at
// the current cursor position, unlike templates.go's own Templates
// (a whole document's starting content, task #94). Same "ship a
// curated, fixed built-in list, not a whole authoring subsystem" cut
// templates.go's own doc comment already took for the same underlying
// reason: no user-authored/saved snippets here, v1 scope is the list
// below.
package model

import "strings"

// SnippetLine mirrors TemplateLine's own shape exactly (Kind/Level
// from BlockMeta, Text the line's plain, unformatted content) -- kept
// as its own type rather than reusing TemplateLine so Templates and
// Snippets stay free to diverge later (a Snippet gaining its own
// per-line fields Templates never needs, say) without a shared type
// forcing them to agree.
type SnippetLine struct {
	Kind  BlockKind
	Level int
	Text  string
}

// Snippet is one built-in, reusable block (or short run of blocks)
// InsertSnippet can insert at the current cursor.
type Snippet struct {
	ID          string
	Name        string
	Category    string
	Description string
	Lines       []SnippetLine
}

func snippetLine(kind BlockKind, text string) SnippetLine {
	return SnippetLine{Kind: kind, Text: text}
}

// BuiltinSnippets lists every snippet the Snippets panel offers, in
// display order -- one dictionary entry, two bibliography citation
// styles (APA and MLA, the two most commonly asked for), a numbered
// reference/footnote entry, and an attributed block quote, matching
// this task's own "dictionary, bibliography, reference, and quote
// entries" framing.
var BuiltinSnippets = []Snippet{
	{
		ID:          "dictionary-entry",
		Name:        "Dictionary Entry",
		Category:    "Dictionary",
		Description: "A term, its part of speech, and a definition.",
		Lines: []SnippetLine{
			snippetLine(BlockParagraph, "term (part of speech)"),
			snippetLine(BlockParagraph, "Definition goes here."),
		},
	},
	{
		ID:          "bibliography-apa",
		Name:        "Bibliography Entry (APA)",
		Category:    "Bibliography",
		Description: "Author, year, title, and publisher -- APA style.",
		Lines: []SnippetLine{
			snippetLine(BlockParagraph, "Author, A. A. (Year). Title of work. Publisher."),
		},
	},
	{
		ID:          "bibliography-mla",
		Name:        "Bibliography Entry (MLA)",
		Category:    "Bibliography",
		Description: "Author, title, publisher, and year -- MLA style.",
		Lines: []SnippetLine{
			snippetLine(BlockParagraph, "Author Last, First. Title of Work. Publisher, Year."),
		},
	},
	{
		ID:          "reference-footnote",
		Name:        "Reference / Footnote",
		Category:    "Reference",
		Description: "A numbered reference entry.",
		Lines: []SnippetLine{
			snippetLine(BlockParagraph, "[1] Author, Title, Publisher, Year, p. 00."),
		},
	},
	{
		ID:          "block-quote",
		Name:        "Block Quote",
		Category:    "Quote",
		Description: "A quoted passage with its own attribution line.",
		Lines: []SnippetLine{
			snippetLine(BlockQuote, "Quoted text goes here."),
			snippetLine(BlockParagraph, "— Attribution, Source"),
		},
	},
}

// SnippetByID looks up one of BuiltinSnippets by its own ID.
func SnippetByID(id string) (Snippet, bool) {
	for _, s := range BuiltinSnippets {
		if s.ID == id {
			return s, true
		}
	}
	return Snippet{}, false
}

// InsertSnippet inserts s's own Lines at d's current primary cursor
// position, exactly mirroring InsertTable's own two-branch shape and
// newline accounting: reusing an empty paragraph in place needs
// len(s.Lines) newlines (one trailing "\n" beyond a plain join, so the
// original empty line's own empty suffix becomes its own fresh blank
// paragraph after the snippet); splitting a non-blank line needs one
// more leading "\n" on top of that (matching InsertTable's own
// `"\n"+strings.Repeat("\n", n)`) so the cursor's own before/after text
// stays intact as its own unchanged blocks -- in that branch the
// original suffix text itself is what follows the snippet, there's no
// separate blank trailing paragraph, exactly like
// TestInsertTableSplitsANonEmptyLine's own four-block shape.
//
// Collapses multi-cursor selections to the primary cursor first, the
// same "insert a whole new structural element" precedent InsertTable/
// InsertFormula both already set -- there's no sane multi-cursor
// reading of "insert a bibliography entry at N places at once."
// Cursor ends up at the start of that fresh trailing paragraph, ready
// to keep writing right after the inserted snippet.
func InsertSnippet(d *Document, s Snippet) {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)

	texts := make([]string, len(s.Lines))
	for i, l := range s.Lines {
		texts[i] = l.Text
	}

	var start int
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		start = li
		d.Insert(strings.Join(texts, "\n") + "\n")
	} else {
		start = li + 1
		d.Insert("\n" + strings.Join(texts, "\n") + "\n")
	}

	for i, l := range s.Lines {
		idx := start + i
		if idx >= len(d.Blocks) {
			break
		}
		d.Blocks[idx].Kind = l.Kind
		d.Blocks[idx].Level = l.Level
	}
}
