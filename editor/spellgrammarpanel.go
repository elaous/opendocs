//go:build js && wasm

// spellgrammarpanel.go is the browser-side half of task #160's own
// "dedicated spelling/grammar panel": a single scrollable list of
// every flagged span in the document at once (spellRanges/
// grammarIssues combined, sorted by position), each entry click-to-
// jump-to plus its own inline Fix button -- for reviewing a whole
// document's issues in one pass, in addition to (not instead of) the
// hover tooltip/Tab-to-fix spellgrammarinline.go already gives one
// span at a time. Mirrors comment.go's own renderComments/filter-tab
// shape (task #137) almost exactly, just three tabs instead of four
// and no per-user "To Me" concept.
package editor

import (
	"sort"

	"github.com/elaous/OnDesign/editor/model"
)

const (
	// spellGrammarFilterAll is also ed.spellGrammarFilter's own zero
	// value, so newEditor needs no explicit seed the way
	// commentsFilter needs model.DefaultCommentFilter -- an unopened
	// panel (or one that's never touched a filter tab) already starts
	// on "All" for free.
	spellGrammarFilterAll      = ""
	spellGrammarFilterSpelling = "spelling"
	spellGrammarFilterGrammar  = "grammar"
)

// spellGrammarFilterTabIDs maps each filter value onto its own tab
// button's id -- the single place that mapping lives, the same
// commentFilterTabIDs shape comment.go uses for its own four tabs.
var spellGrammarFilterTabIDs = map[string]string{
	spellGrammarFilterAll:      "spellgrammar-filter-all",
	spellGrammarFilterSpelling: "spellgrammar-filter-spelling",
	spellGrammarFilterGrammar:  "spellgrammar-filter-grammar",
}

// spellGrammarEntry is one row the panel lists -- a misspelled word's
// own range and top suggestion, or a grammar issue's own range/
// message/suggestion, normalized to one shape so the panel can sort
// and render both kinds identically.
type spellGrammarEntry struct {
	kind       string // "spelling" or "grammar"
	lo, hi     int
	snippet    string
	message    string
	suggestion string
	// hasFix is true whenever applying suggestion is a real action -- a
	// spelling entry with no dictionary candidate at all has neither, but
	// a grammar entry's own empty Suggestion ("Repeated word", grammar.go)
	// still means something: delete the flagged span, describeGrammarFix's
	// own "nothing (removes the repeated text)" case (grammarcheck.go's
	// context-menu equivalent of this panel's own Fix button).
	hasFix bool
}

// wireSpellGrammarPanel hooks up the toolbar's own button, the
// panel's Close control, and its three filter tabs.
func (ed *editor) wireSpellGrammarPanel() {
	ed.on("toolbar-spellgrammar", "click", ed.openSpellGrammarPanel)
	ed.on("spellgrammar-close", "click", func() {
		ed.element("spellgrammar-panel").ClassListAdd("hidden")
	})
	for filter, id := range spellGrammarFilterTabIDs {
		filter := filter
		ed.on(id, "click", func() { ed.setSpellGrammarFilter(filter) })
	}
	ed.element(spellGrammarFilterTabIDs[ed.spellGrammarFilter]).ClassListAdd("active")
}

// openSpellGrammarPanel renders the list fresh (in case the document
// changed since it was last open, the same reasoning openOutlinePanel/
// openCommentsPanel's own doc comments give) and shows the panel.
func (ed *editor) openSpellGrammarPanel() {
	releaseJSFuncs(ed.spellGrammarListFuncs)
	ed.spellGrammarListFuncs = nil
	ed.renderSpellGrammarPanel()
	ed.element("spellgrammar-panel").ClassListRemove("hidden")
}

// setSpellGrammarFilter switches which of the three tabs is active
// and re-renders the list against it -- the same shape
// setCommentsFilter (comment.go) uses for its own four tabs.
func (ed *editor) setSpellGrammarFilter(filter string) {
	ed.spellGrammarFilter = filter
	for f, id := range spellGrammarFilterTabIDs {
		if f == filter {
			ed.element(id).ClassListAdd("active")
		} else {
			ed.element(id).ClassListRemove("active")
		}
	}
	releaseJSFuncs(ed.spellGrammarListFuncs)
	ed.spellGrammarListFuncs = nil
	ed.renderSpellGrammarPanel()
}

// spellGrammarEntries builds one spellGrammarEntry per current
// spellRanges/grammarIssues entry (regardless of the active filter --
// filtering happens in renderSpellGrammarPanel, so the empty-state
// message there can still say "no issues at all" vs. "none match this
// filter"), sorted by position so the list reads top-to-bottom the
// same way the document does.
func (ed *editor) spellGrammarEntries() []spellGrammarEntry {
	var entries []spellGrammarEntry
	if dict, ok := ed.activeSpellDict(); ok {
		for _, r := range ed.spellRanges() {
			word := ed.doc.TextRange(r[0], r[1])
			suggestion := ""
			if s := model.SpellSuggestions(word, dict, ed.customSpellWords(), 1); len(s) > 0 {
				suggestion = s[0]
			}
			entries = append(entries, spellGrammarEntry{
				kind: "spelling", lo: r[0], hi: r[1], snippet: word,
				suggestion: suggestion, hasFix: suggestion != "",
			})
		}
	}
	for _, iss := range ed.grammarIssues() {
		entries = append(entries, spellGrammarEntry{
			kind: "grammar", lo: iss.Range[0], hi: iss.Range[1],
			snippet: ed.doc.TextRange(iss.Range[0], iss.Range[1]),
			message: iss.Message, suggestion: iss.Suggestion, hasFix: true,
		})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].lo < entries[j].lo })
	return entries
}

// renderSpellGrammarPanel rebuilds #spellgrammar-list from scratch
// against spellGrammarEntries, filtered by ed.spellGrammarFilter.
//
// Deliberately does not release spellGrammarListFuncs itself: fixBtn's
// own handler below calls this synchronously from inside its own
// still-executing click -- see documentmanager.go's
// closeDocManagerMenu doc comment for the same hazard in more detail.
// openSpellGrammarPanel/setSpellGrammarFilter release before their own
// (safe, non-reentrant) calls here instead.
func (ed *editor) renderSpellGrammarPanel() {
	list := ed.element("spellgrammar-list")
	list.SetInnerHTML("")
	all := ed.spellGrammarEntries()
	var filtered []spellGrammarEntry
	for _, e := range all {
		if ed.spellGrammarFilter == spellGrammarFilterAll || e.kind == ed.spellGrammarFilter {
			filtered = append(filtered, e)
		}
	}
	if len(filtered) == 0 {
		empty := ed.document.CreateElement("div")
		if len(all) == 0 {
			empty.SetTextContent("No spelling or grammar issues found")
		} else {
			empty.SetTextContent("No issues match this filter")
		}
		empty.ClassListAdd("outline-empty")
		list.AppendChild(empty)
		return
	}
	for _, e := range filtered {
		e := e
		item := ed.document.CreateElement("div")
		item.ClassListAdd("comment-item")

		kind := ed.document.CreateElement("div")
		kind.ClassListAdd("comment-author")
		if e.kind == "spelling" {
			kind.SetTextContent("Spelling")
		} else {
			kind.SetTextContent("Grammar")
		}
		item.AppendChild(kind)

		text := ed.document.CreateElement("div")
		text.ClassListAdd("comment-text")
		label := "\"" + e.snippet + "\""
		if e.message != "" {
			label += " -- " + e.message
		}
		text.SetTextContent(label)
		textFn := jsFuncOf(func() {
			ed.doc.Cursor, ed.doc.Anchor = e.lo, e.lo
			ed.doc.ExtraCursors = nil
			ed.element("spellgrammar-panel").ClassListAdd("hidden")
			ed.redraw()
		})
		text.AddEventListener("click", textFn)
		ed.spellGrammarListFuncs = append(ed.spellGrammarListFuncs, textFn)
		item.AppendChild(text)

		if e.hasFix {
			actions := ed.document.CreateElement("div")
			actions.ClassListAdd("comment-actions")
			fixBtn := ed.document.CreateElement("button")
			if e.suggestion == "" {
				fixBtn.SetTextContent("Fix: remove")
			} else {
				fixBtn.SetTextContent("Fix: " + e.suggestion)
			}
			fixBtn.SetAttribute("title", "Apply this suggested fix")
			fixFn := jsFuncOf(func() {
				ed.doc.ReplaceRange(e.lo, e.hi, e.suggestion)
				ed.grammarCacheText = "" // invalidate -- the text just changed
				ed.redraw()
				ed.save()
				ed.renderSpellGrammarPanel()
			})
			fixBtn.AddEventListener("click", fixFn)
			ed.spellGrammarListFuncs = append(ed.spellGrammarListFuncs, fixFn)
			actions.AppendChild(fixBtn)
			item.AppendChild(actions)
		}

		list.AppendChild(item)
	}
}
