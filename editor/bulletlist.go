//go:build js && wasm

// bulletlist.go is the browser-side half of the Bullet List Editor
// panel (#bulletlist-panel): letting a user customize each nesting
// level's own bullet glyph (document.BulletSymbols,
// bulletlistmodel.go). Per-level indent is a fixed, unconfigurable
// bulletLevelIndentPx-per-level step -- not something this panel
// exposes, the same way a numbered list's own numbering scheme isn't
// user-configurable either.
package editor

import (
	"strconv"

	"github.com/elaous/OnDesign/editor/model"
)

// bulletListEditorLevels is how many of document.BulletSymbols' own
// levels the panel exposes fields for -- a document can still nest
// deeper than this (maxBulletLevel allows up to 8), those deeper
// levels just keep cycling builtinBulletSymbols with no per-document
// customization of their own, the same "reasonable UI surface,
// unbounded underlying capability" tradeoff the Style Editor doesn't
// even need to make (styles are never auto-generated past what a user
// explicitly created).
const bulletListEditorLevels = 4

func (ed *editor) wireBulletListEditor() {
	ed.on("toolbar-bulletlist", "click", ed.openBulletListEditor)
	ed.on("bulletlist-close", "click", func() {
		ed.element("bulletlist-panel").ClassListAdd("hidden")
	})
	ed.on("bulletlist-save", "click", ed.saveBulletListEditor)
	ed.on("toolbar-bullet-increase", "click", func() {
		ed.doc.IncreaseBulletLevel()
		ed.redraw()
		ed.save()
	})
	ed.on("toolbar-bullet-decrease", "click", func() {
		ed.doc.DecreaseBulletLevel()
		ed.redraw()
		ed.save()
	})
}

// openBulletListEditor loads every field fresh from
// bulletSymbolForLevel's own resolved value every time it opens (the
// same "never show a stale form" posture openSettingsPanel takes) --
// so an untouched level shows what it actually renders as (the
// built-in cycling default, or the app-wide DefaultBulletSymbol for
// level 0), not a blank field.
func (ed *editor) openBulletListEditor() {
	for level := 0; level < bulletListEditorLevels; level++ {
		ed.element("bulletlist-level-" + strconv.Itoa(level)).SetValue(model.BulletSymbolForLevel(ed.doc, ed.config, level))
	}
	ed.element("bulletlist-panel").ClassListRemove("hidden")
}

// saveBulletListEditor reads every level's field back into
// ed.doc.BulletSymbols, growing the slice as needed. A field left
// blank stores as "" rather than shortening the slice --
// bulletSymbolForLevel's own empty-entry check then falls through to
// the built-in default for that level exactly as if it had never been
// touched, so clearing level 2's own field back to blank doesn't
// shift level 3's own index.
func (ed *editor) saveBulletListEditor() {
	for len(ed.doc.BulletSymbols) < bulletListEditorLevels {
		ed.doc.BulletSymbols = append(ed.doc.BulletSymbols, "")
	}
	for level := 0; level < bulletListEditorLevels; level++ {
		ed.doc.BulletSymbols[level] = ed.element("bulletlist-level-" + strconv.Itoa(level)).GetValue()
	}
	ed.element("bulletlist-panel").ClassListAdd("hidden")
	ed.redraw()
	ed.save()
}
