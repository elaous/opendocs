// templates.go is task #94's own document templates: a handful of
// built-in starting points (Meeting Notes, Resume, Business Letter,
// Project Report) an otherwise-blank new document can be pre-filled
// from, the same "New Document" flow (the document manager panel's
// own NewDocument, editor/docmanager) just given a non-empty starting
// Blocks/text
// instead of the usual single empty paragraph. No user-authored/saved
// templates here -- v1 scope is the fixed built-in set below, the same
// "ship a curated list, not a whole subsystem" cut task #73's default
// bullet symbol and task #105's bundled dictionaries both already took.
package model

import "strings"

// TemplateLine is one logical line of a Template's own starting
// content: Kind/Level mirror BlockMeta's own fields (see its doc
// comment), Text is that line's plain, unformatted starting content.
type TemplateLine struct {
	Kind  BlockKind
	Level int
	Text  string
}

// Template is one built-in starting point ApplyTemplate can populate a
// fresh document with.
type Template struct {
	ID          string
	Name        string
	Description string
	Lines       []TemplateLine
}

func line(kind BlockKind, text string) TemplateLine {
	return TemplateLine{Kind: kind, Text: text}
}

func bullet(level int, text string) TemplateLine {
	return TemplateLine{Kind: BlockBulletItem, Level: level, Text: text}
}

// BuiltinTemplates lists every template the Templates panel offers, in
// display order.
var BuiltinTemplates = []Template{
	{
		ID:          "meeting-notes",
		Name:        "Meeting Notes",
		Description: "Agenda, action items, and notes for a meeting.",
		Lines: []TemplateLine{
			line(BlockHeading1, "Meeting Notes"),
			line(BlockParagraph, "Date:    Attendees:"),
			line(BlockHeading2, "Agenda"),
			bullet(0, "First agenda item"),
			bullet(0, "Second agenda item"),
			line(BlockHeading2, "Action Items"),
			bullet(0, "Action item -- owner, due date"),
			line(BlockHeading2, "Notes"),
			line(BlockParagraph, ""),
		},
	},
	{
		ID:          "resume",
		Name:        "Resume",
		Description: "Experience, education, and skills sections.",
		Lines: []TemplateLine{
			line(BlockHeading1, "Your Name"),
			line(BlockParagraph, "email@example.com    (555) 555-5555    City, State"),
			line(BlockHeading2, "Experience"),
			line(BlockParagraph, "Job Title, Company -- Start-End"),
			bullet(0, "Accomplishment or responsibility"),
			line(BlockHeading2, "Education"),
			line(BlockParagraph, "Degree, School -- Year"),
			line(BlockHeading2, "Skills"),
			bullet(0, "Skill"),
		},
	},
	{
		ID:          "business-letter",
		Name:        "Business Letter",
		Description: "Return address, date, recipient, and closing.",
		Lines: []TemplateLine{
			line(BlockParagraph, "Your Name"),
			line(BlockParagraph, "Your Address"),
			line(BlockParagraph, "City, State ZIP"),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Date"),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Recipient Name"),
			line(BlockParagraph, "Recipient Address"),
			line(BlockParagraph, "City, State ZIP"),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Dear [Recipient],"),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Body paragraph goes here."),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Sincerely,"),
			line(BlockParagraph, ""),
			line(BlockParagraph, "Your Name"),
		},
	},
	{
		ID:          "project-report",
		Name:        "Project Report",
		Description: "Executive summary, background, findings, and recommendations.",
		Lines: []TemplateLine{
			line(BlockHeading1, "Project Report"),
			line(BlockParagraph, "Prepared by:    Date:"),
			line(BlockHeading2, "Executive Summary"),
			line(BlockParagraph, ""),
			line(BlockHeading2, "Background"),
			line(BlockParagraph, ""),
			line(BlockHeading2, "Findings"),
			bullet(0, "Finding"),
			line(BlockHeading2, "Recommendations"),
			bullet(0, "Recommendation"),
		},
	},
}

// TemplateByID looks up one of BuiltinTemplates by its own ID.
func TemplateByID(id string) (Template, bool) {
	for _, t := range BuiltinTemplates {
		if t.ID == id {
			return t, true
		}
	}
	return Template{}, false
}

// ApplyTemplate fills d -- assumed freshly created by
// NewDocumentWithReplica, still just its one empty paragraph -- with
// t's own starting content: every line's text, newline-joined, in one
// Insert (so Blocks grows to exactly len(t.Lines) entries the same way
// any newline-containing insert already does -- see Insert's own doc
// comment), then each new block's Kind/Level is overwritten to match
// t.Lines in order. Cursor/selection end up at the very end of the
// inserted text, same as typing it all by hand would leave them --
// callers that want the cursor back at the top (the natural place to
// start filling in a template) call ResetCursorTo(0) themselves
// afterward.
func ApplyTemplate(d *Document, t Template) {
	texts := make([]string, len(t.Lines))
	for i, l := range t.Lines {
		texts[i] = l.Text
	}
	d.Insert(strings.Join(texts, "\n"))
	for i, l := range t.Lines {
		if i >= len(d.Blocks) {
			break
		}
		d.Blocks[i].Kind = l.Kind
		d.Blocks[i].Level = l.Level
	}
}
