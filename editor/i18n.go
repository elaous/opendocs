//go:build js && wasm

// i18n.go applies model.UITranslations (or English, its own fallback)
// to the already-built DOM at runtime -- editor/ui/*.gox's own
// component tree is rendered once, host-side, at build time (see
// cmd/genindex's own doc comment), never re-invoked once the wasm
// binary is running, so switching the UI language can't re-render
// anything the way a live templating system would: instead, this
// walks a fixed table of {element, English text} pairs and mutates
// each one directly, the exact same runtime-DOM-mutation idiom every
// other dynamic piece of this app's own chrome already uses (a
// toolbar button's title changing with selection state, a panel's
// text updating after a fetch, and so on).
//
// Scope: see model/i18n.go's own doc comment for exactly which
// strings this covers (toolbar + File menu in full, the Settings
// panel's own heading/Save button) and which don't (every other panel,
// every Alert/Confirm dialog).
package editor

import "github.com/elaous/opendocs/editor/model"

// uiTextTarget is one element whose title/text/placeholder this file
// keeps in sync with the active UI language -- English (the value
// ui/*.gox already ships) is restated here rather than left implicit,
// so applyUILanguage can always set it explicitly on every call
// (switching back to English has to actively restore it, not just
// "leave whatever's already there," since a previous call may have
// left a translated string in its place).
type uiTextTarget struct {
	ElementID string
	Attr      string // "title", "text", or "placeholder"
	English   string
}

// uiOptionTarget is one <select>'s own <option value="...">, keyed by
// that value (a plain element id lookup doesn't reach into option
// text) -- same English-restated-explicitly reasoning as uiTextTarget.
type uiOptionTarget struct {
	SelectID string
	Value    string
	English  string
}

// uiTextTargets covers editor/ui/toolbar.gox and editor/ui/filemenu.gox
// in full, plus editor/ui/settingspanel.gox's own heading/Save button
// -- see model/i18n.go's own doc comment for why the rest of that
// panel isn't included. Not covered, for lack of an addressable id in
// today's markup (a real, small, explicitly-tracked gap -- see
// docs/ROADMAP.md's own i18n/l10n entry): the bare "Text color"/
// "Highlight color" <label> tooltips (toolbar.gox), and the "Columns:"
// plain-text label ahead of the column-count buttons.
var uiTextTargets = []uiTextTarget{
	// --- toolbar.gox: Toolbar() ---
	{"toolbar-undo", "title", "Undo (Ctrl/Cmd+Z)"},
	{"toolbar-redo", "title", "Redo (Ctrl/Cmd+Shift+Z or Ctrl/Cmd+Y)"},
	{"toolbar-style", "title", "Paragraph style"},
	{"toolbar-styleeditor", "title", "Edit or create named styles"},
	{"toolbar-fontsize", "title", "Font size"},
	{"toolbar-fontfamily-btn", "title", "Font family"},
	{"font-picker-search", "placeholder", "Search fonts..."},
	{"toolbar-bold", "title", "Bold (Ctrl/Cmd+B)"},
	{"toolbar-italic", "title", "Italic (Ctrl/Cmd+I)"},
	{"toolbar-underline", "title", "Underline (Ctrl/Cmd+U)"},
	{"toolbar-strikethrough", "title", "Strikethrough"},
	{"toolbar-superscript", "title", "Superscript (Ctrl/Cmd+.)"},
	{"toolbar-subscript", "title", "Subscript (Ctrl/Cmd+,)"},
	{"toolbar-clearformat", "title", `Clear Formatting (Ctrl/Cmd+\)`},
	{"toolbar-copyformat", "title", "Copy Formatting (Ctrl/Cmd+Alt+C): click a selection to copy its formatting, then drag-select new text to apply it"},
	{"toolbar-link", "title", "Insert or edit a link"},
	{"toolbar-color-clear", "title", "Clear text color"},
	{"toolbar-highlight-clear", "title", "Clear highlight"},
	{"toolbar-titlecase", "title", "Title Case"},
	{"toolbar-sentencecase", "title", "Sentence case"},
	{"toolbar-bullet", "title", "Bullet list"},
	{"toolbar-numbered", "title", "Numbered list"},
	{"toolbar-lineheight", "title", "Line spacing"},
	{"toolbar-indent-decrease", "title", "Decrease left indent"},
	{"toolbar-indent-increase", "title", "Increase left indent"},
	{"toolbar-indentright-decrease", "title", "Decrease right indent"},
	{"toolbar-indentright-increase", "title", "Increase right indent"},
	{"toolbar-align-left", "title", "Align left"},
	{"toolbar-align-center", "title", "Align center"},
	{"toolbar-align-right", "title", "Align right"},
	{"toolbar-align-justify", "title", "Justify"},
	{"toolbar-spacebefore", "title", "Space before paragraph"},
	{"toolbar-firstlineindent", "title", "First-line indent (how far the paragraph's first line differs from the rest -- negative is a hanging indent)"},
	{"toolbar-columns-1", "title", "1 column"},
	{"toolbar-columns-2", "title", "2 columns"},
	{"toolbar-columns-3", "title", "3 columns"},
	{"toolbar-columns-4", "title", "4 columns"},
	{"toolbar-columns-2-1", "title", "2 columns, wide then narrow (2:1 width ratio)"},
	{"toolbar-columns-1-2", "title", "2 columns, narrow then wide (1:2 width ratio)"},
	{"toolbar-columngap", "title", "Space between columns"},
	{"toolbar-design", "title", "Design mode -- move and resize frames directly"},
	{"toolbar-explode", "title", "Explode the selected frame into 4 (Design mode only)"},
	{"toolbar-pageless", "title", "Continuous scroll instead of paginated view"},
	{"toolbar-view-margins", "title", "Show a light guide line at each page's margin boundary"},
	{"toolbar-shortcuts", "title", "Keyboard shortcut reference"},
	{"toolbar-outline", "title", "Document outline -- jump to a heading"},
	{"toolbar-spellgrammar", "title", "Spelling & Grammar -- every flagged issue in this document"},
	{"toolbar-history", "title", "Command history -- what changed and when"},
	{"toolbar-add-comment", "title", "Add a comment on the selected text"},
	{"toolbar-comments", "title", "Comments -- view, resolve, or delete"},
	{"toolbar-tag", "title", "Tag this paragraph"},
	{"toolbar-bullet-decrease", "title", "Decrease bullet nesting level (Shift+Tab)"},
	{"toolbar-bullet-increase", "title", "Increase bullet nesting level (Tab)"},
	{"toolbar-bulletlist", "title", "Bullet list levels -- customize each nesting level's own symbol"},
	{"toolbar-specialchar", "title", "Insert a special character or symbol"},
	{"toolbar-pagesize", "title", "Page size"},
	{"toolbar-zoom", "title", "Zoom"},
	{"toolbar-insert-image", "title", "Insert image"},
	{"toolbar-insert-table", "title", "Insert table"},
	{"toolbar-insert-formfield", "title", "Insert a form field"},
	{"toolbar-insert-formula", "title", `Insert formula (or type "$$ " at the start of a line)`},
	{"toolbar-form-fill-mode", "title", "Form fill mode -- click a form field to fill it in instead of editing the document"},
	{"toolbar-background", "title", "Background images -- fixed or random per page"},
	{"toolbar-pageelements", "title", "Page numbers, header & footer"},
	{"toolbar-margins", "title", "Page margins"},
	{"toolbar-float", "title", "Image float (with the cursor on an image)"},
	{"toolbar-wrap", "title", "Text wrap shape for a floating image"},
	{"toolbar-viewmode", "title", "Edit mode (click to switch to View/read-only mode)"},
	{"toolbar-readaloud", "title", "Read the document (or selection) aloud -- needs a configured Voice backend"},
	{"toolbar-dictate", "title", "Dictate -- speech to text (needs a configured Voice backend)"},
	{"toolbar-find", "title", "Find & Replace (Ctrl+F)"},
	{"toolbar-settings", "title", "Theme, autosave interval, default page size"},
	{"toolbar-plugins", "title", "Load a sandboxed JS plugin -- runs in an isolated Worker with no DOM/window access, only the exposed OnDesign.* API"},
	{"save-status", "title", "Autosaves to this browser's local storage a short pause after your last edit"},
	{"save-status", "text", "Saved"},
	{"wc-count", "title", "Word/character/page count -- switches to the active selection's own counts whenever there is one"},

	// --- filemenu.gox: FileMenu() ---
	{"toolbar-file-btn", "title", "File menu"},
	{"file-menu-new", "title", "Start a new blank document"},
	{"file-menu-new-label", "text", "New Document"},
	{"file-menu-templates", "title", "Start a new document from a built-in template"},
	{"file-menu-templates-label", "text", "New from Template…"},
	{"file-menu-snippets", "title", "Insert a built-in snippet (dictionary, bibliography, reference, or quote entry) at the cursor"},
	{"file-menu-snippets-label", "text", "Insert Snippet…"},
	{"file-menu-import-docx", "title", "Start a new document from a .docx file (Word 365, or a Google Doc downloaded as Word)"},
	{"file-menu-import-docx-label", "text", "Import Word Document…"},
	{"file-menu-open", "title", "Browse, open, or duplicate saved documents"},
	{"file-menu-open-label", "text", "Open Documents…"},
	{"file-menu-versions", "title", "Save and restore versions of this document"},
	{"file-menu-versions-label", "text", "Version History…"},
	{"file-menu-signing", "title", "Sign this document, or check existing signatures"},
	{"file-menu-signing-label", "text", "Signatures…"},
	{"file-menu-toc", "title", "Insert a table of contents generated from this document's own headings"},
	{"file-menu-toc-label", "text", "Insert Table of Contents"},
	{"file-menu-index", "title", "Insert a back-of-book index from every term marked so far (canvas context menu's own Mark for Index…)"},
	{"file-menu-index-label", "text", "Insert Index"},
	{"file-menu-print", "title", "Open this document as a PDF in a new tab, ready to print"},
	{"file-menu-print-label", "text", "Print…"},
	{"file-menu-duplicate", "title", "Duplicate the current document"},
	{"file-menu-duplicate-label", "text", "Duplicate"},
	{"file-menu-share", "title", "Share this document by link"},
	{"file-menu-share-label", "text", "Share…"},
	{"file-menu-language", "title", "Spell check language and downloadable dictionaries"},
	{"file-menu-language-label", "text", "Language…"},
	{"file-menu-account", "title", "Sign in, or manage your signed-in account"},
	{"file-menu-account-label", "text", "Account…"},
	{"file-menu-export-btn", "title", "Export the current document"},
	{"file-menu-export-btn-label", "text", "Export ▸"},
	{"file-menu-export-md", "title", "Export as Markdown (.md)"},
	{"file-menu-export-md-label", "text", "Markdown (.md)"},
	{"file-menu-export-txt", "title", "Export as Text (.txt)"},
	{"file-menu-export-txt-label", "text", "Text (.txt)"},
	{"file-menu-export-html", "title", "Export as HTML (.html)"},
	{"file-menu-export-html-label", "text", "HTML (.html)"},
	{"file-menu-export-rtf", "title", "Export as RTF (.rtf)"},
	{"file-menu-export-rtf-label", "text", "RTF (.rtf)"},
	{"file-menu-export-epub", "title", "Export as EPUB (.epub)"},
	{"file-menu-export-epub-label", "text", "EPUB (.epub)"},
	{"file-menu-export-pdf", "title", "Export as PDF (.pdf)"},
	{"file-menu-export-pdf-label", "text", "PDF (.pdf)"},
	{"file-menu-export-docx", "title", "Export as Word (.docx)"},
	{"file-menu-export-docx-label", "text", "Word (.docx)"},
	{"file-menu-export-brf", "title", "Export as Braille (.brf)"},
	{"file-menu-export-brf-label", "text", "Braille (.brf)"},

	// --- settingspanel.gox: SettingsPanel() (heading + Save only) ---
	{"settings-heading", "text", "Settings"},
	{"settings-save", "text", "Save"},
}

// uiOptionTargets covers every <option> whose own label is real,
// translatable text -- a value/label pair that's just a number, a
// percentage, or otherwise identical in every language (font sizes,
// line-height multipliers, zoom percentages, "A4") is left out
// entirely, matching model/i18n.go's own catalog (which never carries
// an entry for one of these either).
var uiOptionTargets = []uiOptionTarget{
	{"toolbar-style", "Normal", "Normal"},
	{"toolbar-style", "Title", "Title"},
	{"toolbar-style", "Subtitle", "Subtitle"},
	{"toolbar-style", "Heading 1", "Heading 1"},
	{"toolbar-style", "Heading 2", "Heading 2"},
	{"toolbar-style", "Heading 3", "Heading 3"},
	{"toolbar-style", "Heading 4", "Heading 4"},
	{"toolbar-style", "Heading 5", "Heading 5"},
	{"toolbar-style", "Heading 6", "Heading 6"},
	{"toolbar-fontsize", "0", "Size"},
	{"toolbar-lineheight", "0", "Line spacing"},
	{"toolbar-spacebefore", "0", "Space before"},
	{"toolbar-firstlineindent", "0", "First-line indent"},
	{"toolbar-firstlineindent", "-24", "Hanging -24"},
	{"toolbar-columngap", "24", "Column gap"},
	{"toolbar-pagesize", "letter", "Letter"},
	{"toolbar-pagesize", "custom", "Custom…"},
	{"toolbar-zoom", "fit-width", "Fit Width"},
	{"toolbar-zoom", "fit-height", "Fit Height"},
	{"toolbar-float", "none", "Float"},
	{"toolbar-float", "left", "Left"},
	{"toolbar-float", "right", "Right"},
	{"toolbar-float", "center", "Center"},
	{"toolbar-wrap", "box", "Wrap: Box"},
	{"toolbar-wrap", "contour", "Wrap: Contour"},
}

// applyUILanguage sets every uiTextTargets/uiOptionTargets entry to
// locale's own translation, or back to English if locale has none (see
// model.Tr's own doc comment) -- called once at boot (config.go's own
// applyConfig) and again whenever the Settings panel's UI-language
// picker changes, so it has to be fully idempotent and safe to call
// repeatedly with a different locale each time.
func (ed *editor) applyUILanguage(locale string) {
	for _, t := range uiTextTargets {
		el := ed.element(t.ElementID)
		if el == nil {
			continue
		}
		text := t.English
		if tr, ok := model.Tr(locale, t.English); ok {
			text = tr
		}
		switch t.Attr {
		case "title":
			el.SetAttribute("title", text)
			el.SetAttribute("aria-label", text)
		case "text":
			el.SetTextContent(text)
		case "placeholder":
			el.SetAttribute("placeholder", text)
		}
	}
	for _, t := range uiOptionTargets {
		sel := ed.element(t.SelectID)
		if sel == nil {
			continue
		}
		opt := sel.QuerySelector(`option[value="` + t.Value + `"]`)
		if opt == nil {
			continue
		}
		text := t.English
		if tr, ok := model.Tr(locale, t.English); ok {
			text = tr
		}
		opt.SetTextContent(text)
	}
}
