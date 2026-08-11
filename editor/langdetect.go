//go:build js && wasm

// langdetect.go is the browser-side half of task #160's automatic
// language detection: model.DetectLanguage is pure logic with no
// js/wasm dependency (its own doc comment explains the stopword-
// frequency approach and why it's scoped to just this app's own four
// supported spell-check languages); this file is only the "ask the
// user before actually switching anything" prompt on top.
package editor

import (
	"github.com/elaous/opendocs/editor/model"
)

// checkLanguageMismatch runs model.DetectLanguage against the
// document's own current text and, if it confidently disagrees with
// the active spell-check language, offers to switch via a real
// Confirm dialog -- called once right after the initial document
// loads (main.gox's own main()) and again after switching to a
// different one (the document manager panel's own OpenDocument/
// NewDocument, editor/docmanager), the same "on
// load, not per-keystroke" scope docs/ROADMAP.md's own entry
// describes; deliberately not wired into the ongoing-typing save()
// debounce, since re-prompting mid-edit on every pause would be more
// disruptive than helpful for what's meant to be a one-time
// onboarding nudge, not a running correction.
func (ed *editor) checkLanguageMismatch() {
	detected, ok := model.DetectLanguage(ed.doc.String())
	if !ok || detected == ed.config.SpellCheckLanguage {
		return
	}
	pack, ok := model.LanguagePackByCode(detected)
	if !ok {
		return
	}
	ed.confirmAction("Switch spell-check language", "This document looks like it's written in "+pack.Name+". Switch the spell-check language to match?", "Switch", false, func() {
		ed.config.SpellCheckLanguage = detected
		ed.spellLanguageError = ""
		ed.ensureLanguageLoaded(detected)
		ed.saveConfig()
		ed.refreshSpellLanguageStatus()
		ed.redraw()
	})
}
