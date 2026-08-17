//go:build js && wasm

// uistate.go keeps the toolbar/debug-state/view-mode chrome in
// sync with the document after every redraw: updateDebugState
// (#doc-state, the machine-readable dump e2e/testkit.ts reads),
// updateToolbarState (button active/disabled states), and
// refreshViewModeUI (Edit/View mode's own toolbar sweep). Split out
// of redraw.go (task: reduce redraw.go's own size, the same
// reasoning main.gox's own split gave) -- no behavior change, same
// package, just its own file.
package editor

import (
	"fmt"
	"math"
	"strings"

	"github.com/elaous/opendocs/editor/model"
)

// drawPages paints a white, bordered rectangle for every page at
// least partially visible in the current scroll position (see
// pagesSpanning) -- the visual boundary that makes "text continues
// onto the next page" a real, seeable thing rather than an invisible
// bookkeeping detail. Pages outside the current viewport aren't drawn
// at all, keeping this O(visible pages) rather than O(document pages).
// Column gutter dividers aren't drawn here: column count is a
// per-block property now (BlockMeta.ColumnCount), so a single page can
// mix regions of different column counts, and there's no one column
// grid to draw for the page as a whole -- see drawBlockDecorations,
// which draws each visible line's own gutter using that line's own
// effective column count.
// updateDebugState writes a small machine-readable summary of the
// document into #doc-state. There's no DOM text to read back from a
// canvas-rendered document, so this is the hook a real browser test
// (and a curious human) uses to check what actually got typed/
// selected/formatted/kinded, the same role FileUploader/ContextMenu's
// own #*-result spans play elsewhere in gojiberry.
func (ed *editor) updateDebugState() {
	lo, hi := ed.doc.Selection()
	bold, italic, underline, strikethrough, superscript, subscript := false, false, false, false, false, false
	hyphenatable := false
	charStyleName, selFontFamily, selColor, selHighlight, selHref := "", "", "", "", ""
	selFontSize := 0.0
	if ed.doc.HasSelection() {
		f := ed.doc.FmtAt(lo)
		bold, italic, underline, superscript = f.Bold, f.Italic, f.Underline, f.Superscript
		subscript = f.Subscript
		strikethrough = f.Strikethrough
		hyphenatable = f.Hyphenatable
		charStyleName = f.StyleName
		selFontSize, selFontFamily = f.FontSize, f.FontFamily
		selColor, selHighlight = f.Color, f.Highlight
		selHref = f.Href
	}
	cursorBlock := ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)]
	blockStyleName := cursorBlock.StyleName
	text := ed.doc.String()
	kinds := ""
	for i, b := range ed.doc.Blocks {
		if i > 0 {
			kinds += ","
		}
		kinds += b.Kind.String()
	}

	cursorsStr := ""
	for i, c := range ed.doc.Cursors() {
		if i > 0 {
			cursorsStr += ","
		}
		clo, chi := c.Anchor, c.Pos
		if clo > chi {
			clo, chi = chi, clo
		}
		cursorsStr += itoa(clo) + "-" + itoa(chi)
	}

	f := ed.frameAtCursor()
	spellRangesStr := ""
	for i, r := range ed.spellRanges() {
		if i > 0 {
			spellRangesStr += ","
		}
		spellRangesStr += itoa(r[0]) + "-" + itoa(r[1])
	}
	grammarRangesStr := ""
	for i, iss := range ed.grammarIssues() {
		if i > 0 {
			grammarRangesStr += ","
		}
		grammarRangesStr += itoa(iss.Range[0]) + "-" + itoa(iss.Range[1])
	}
	state :=
		"text=" + text +
			" cursor=" + itoa(ed.doc.Cursor) +
			" sel=" + itoa(lo) + "-" + itoa(hi) +
			" selBold=" + boolstr(bold) +
			" selItalic=" + boolstr(italic) +
			" selUnderline=" + boolstr(underline) +
			" selStrikethrough=" + boolstr(strikethrough) +
			" selSuperscript=" + boolstr(superscript) +
			" selSubscript=" + boolstr(subscript) +
			" selHyphenatable=" + boolstr(hyphenatable) +
			" selStyleName=" + charStyleName +
			" selFontSize=" + itoa(int(selFontSize)) +
			" selFontFamily=" + selFontFamily +
			" selColor=" + selColor +
			" selHighlight=" + selHighlight +
			" selHref=" + selHref +
			" blockStyleName=" + blockStyleName +
			" scrollY=" + itoa(int(ed.scrollY)) +
			" blocks=" + kinds +
			" cursors=" + cursorsStr +
			" pages=" + itoa(ed.lastLayout.Pages) +
			" hyphens=" + itoa(len(ed.lastLayout.Hyphens)) +
			" columns=" + itoa(model.EffectiveColumnCount(ed.doc.Blocks, ed.doc.LineOf(ed.doc.Cursor))) +
			" columnGap=" + formatNumber(model.EffectiveColumnGap(ed.doc.Blocks, ed.doc.LineOf(ed.doc.Cursor))) +
			" columnWidths=" + formatColumnWidths(model.EffectiveColumnWidths(ed.doc.Blocks, ed.doc.LineOf(ed.doc.Cursor))) +
			" cursorPage=" + itoa(ed.lastLayout.Chars[ed.doc.Cursor].Page) +
			" cursorCol=" + itoa(ed.lastLayout.Chars[ed.doc.Cursor].Column) +
			" designMode=" + boolstr(ed.designMode) +
			" pageless=" + boolstr(ed.doc.Pageless) +
			" showMargins=" + boolstr(ed.showMargins) +
			" pageSize=" + string(model.ParsePageSizeName(ed.doc.PageSize)) +
			" imageFloat=" + cursorBlock.ImageFloat.String() +
			" imageWrap=" + wrapModeName(cursorBlock.WrapContour) +
			// imageRotation/imageClip* (task #108): a test's own hook for
			// confirming StepImageRotation/SetImageClip stuck, the same
			// #doc-state-not-canvas-pixels convention imageFloat/imageWrap
			// already use.
			" imageRotation=" + itoa(cursorBlock.ImageRotation) +
			" imageClipTop=" + formatNumber(cursorBlock.ImageClipTop) +
			" imageClipRight=" + formatNumber(cursorBlock.ImageClipRight) +
			" imageClipBottom=" + formatNumber(cursorBlock.ImageClipBottom) +
			" imageClipLeft=" + formatNumber(cursorBlock.ImageClipLeft) +
			// imageCaption (task #158): a test's own hook for confirming
			// SetImageCaption/ClearImageCaption stuck, the same
			// #doc-state-not-canvas-pixels convention imageFloat/imageWrap/
			// imageRotation already use.
			" imageCaption=" + cursorBlock.ImageCaption +
			" cursorX=" + itoa(int(ed.lastLayout.Chars[ed.doc.Cursor].X)) +
			" cursorY=" + itoa(int(ed.lastLayout.Chars[ed.doc.Cursor].Y)) +
			" frameX=" + itoa(int(f.X)) +
			" frameY=" + itoa(int(f.Y)) +
			" frameW=" + itoa(int(f.W)) +
			" frameH=" + itoa(int(f.H)) +
			" zoom=" + formatNumber(ed.zoom) +
			// The cursor block's own *resolved* (override-or-style)
			// paragraph-format values -- styleForBlock already merges
			// BlockMeta.LineHeightMultiplier/IndentExtra on top of
			// whatever Style the block resolves to, so these reflect
			// whichever actually applies, matching styleFontFamily's own
			// resolved-not-raw convention below.
			" lineHeightMultiplier=" + formatNumber(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).LineHeightMultiplier) +
			" indentExtra=" + formatNumber(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).IndentExtra) +
			" indentRight=" + formatNumber(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).IndentRight) +
			" alignment=" + model.NormalizeAlignment(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).Alignment) +
			// bulletLevel is BlockMeta.Level directly (bulletlist.go),
			// not resolved through styleForBlock -- Level is a raw
			// per-block nesting depth, not a Style-cascaded property.
			" bulletLevel=" + itoa(ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].Level) +
			" spaceBefore=" + formatNumber(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).SpaceBefore) +
			" firstLineIndent=" + formatNumber(ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).FirstLineIndent) +
			// spellCheckEnabled/spellRanges (task #79): spellRanges is the
			// same [lo, hi) rune-index ranges redrawImpl's own squiggle
			// loop consumes, comma-separated ("0-5,10-15") -- the hook a
			// test uses to confirm which words got flagged without trying
			// to read squiggle pixels back off the canvas.
			" spellCheckEnabled=" + boolstr(ed.config.SpellCheckEnabled) +
			" spellRanges=" + spellRangesStr +
			// grammarCheckEnabled/grammarRanges (task #115): the same
			// comma-separated [lo, hi) hook spellCheckEnabled/spellRanges
			// give a test, just for grammarIssues' own flagged spans.
			" grammarCheckEnabled=" + boolstr(ed.config.GrammarCheckEnabled) +
			" grammarRanges=" + grammarRangesStr +
			// spellLanguage/spellLanguageLoading (task: language settings):
			// a test's own hook for confirming a language switch actually
			// took effect and for waiting out an in-progress download
			// without polling the DOM's own status span text.
			" spellLanguage=" + ed.config.SpellCheckLanguage +
			" spellLanguageLoading=" + boolstr(ed.spellLanguageLoading) +
			// backgroundMode/backgroundImages (task #82): a test's own
			// hook for confirming the mode picker and Add/Remove Image
			// actions actually reached the document, without trying to
			// read background pixels back off the canvas.
			" backgroundMode=" + ed.doc.BackgroundMode +
			" backgroundImages=" + itoa(len(ed.doc.BackgroundImages)) +
			// tags/blockTag (task #83): a test's own hook for confirming
			// the document manager's own Edit Tags… prompt and the
			// toolbar's own Tag button actually reached the document.
			// Comma-joined -- like styleFontFamily below, a tag itself
			// could in principle contain a space, but not a comma-typical
			// tag content (single words/short phrases) makes that an
			// acceptable, documented limit of this debug-state format
			// rather than a real one.
			" tags=" + strings.Join(ed.doc.Tags, ",") +
			" blockTag=" + ed.doc.BlockTagAt(ed.doc.LineOf(ed.doc.Cursor)) +
			// tableScheme (task #153): a test's own hook for confirming
			// the context menu's own Table Color items reached the
			// document -- "" both for an untouched table (the zero-value
			// TableSchemeDefault) and for a cursor that isn't on a table
			// cell at all (TableScheme is meaningless there, the same
			// "harmless to read unconditionally" footing every other
			// table-only BlockMeta field already takes).
			" tableScheme=" + ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableScheme +
			// tableColSpan/tableRowSpan/tableMergeOwner (cell merge/
			// split): a test's own hook for confirming the context
			// menu's own Merge Cells/Split Cell actions reached the
			// document -- span reported as EffectiveTableSpan (1 for
			// every ordinary, never-merged cell, the same "0 degrades to
			// a sane default" reasoning tableScheme's own doc comment
			// just above already takes for reading these fields
			// unconditionally, cursor-in-a-table-cell or not).
			" tableColSpan=" + itoa(model.EffectiveTableSpan(ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableColSpan)) +
			" tableRowSpan=" + itoa(model.EffectiveTableSpan(ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableRowSpan)) +
			" tableMergeOwner=" + ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableMergeOwner +
			// tableCellBackground/tableCellBorderColor (per-cell
			// background/border styling): a test's own hook for
			// confirming the context menu's own Cell Background/Cell
			// Border items reached the document -- "" (CellColorInherit)
			// both for a cell with no manual override and for a cursor
			// that isn't on a table cell at all, the same "harmless to
			// read unconditionally" footing tableScheme's own doc comment
			// above already takes.
			" tableCellBackground=" + ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableCellBackground +
			" tableCellBorderColor=" + ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)].TableCellBorderColor +
			// marginLeft/marginTop/marginRight/marginBottom (task #85): a
			// test's own hook for confirming the Margins panel actually
			// reached the document -- the *resolved* px value (marginLeft()
			// etc.), not the raw override, so a fresh document (no override
			// at all) still reports the real 96 (1in) it's laying out with.
			" marginLeft=" + formatNumber(ed.doc.EffectiveMarginLeft()) +
			" marginTop=" + formatNumber(ed.doc.EffectiveMarginTop()) +
			" marginRight=" + formatNumber(ed.doc.EffectiveMarginRight()) +
			" marginBottom=" + formatNumber(ed.doc.EffectiveMarginBottom()) +
			" peerCount=" + itoa(len(ed.peers)) +
			" peerNames=" + peerNamesJoined(ed.peers) +
			// formFieldType/formFieldValue/formFieldChecked (task #95/#96):
			// a test's own hook for confirming InsertFormField/
			// SetFormFieldValue/ToggleFormFieldChecked/CycleFormFieldOption
			// actually reached the document, without trying to read the
			// widget back off the canvas -- "" for a cursor that isn't on
			// a BlockFormField at all, the same "harmless to read
			// unconditionally" footing tableScheme's own doc comment
			// above takes. formFieldValue can itself contain a space (a
			// typed text value), so it isn't the *very* last field the
			// way styleFontFamily's own doc comment explains for itself,
			// but it's still anchored to the fixed, space-free
			// formFieldChecked= immediately after it (testkit.ts's own
			// field() special-cases it the same way selStyleName/
			// blockStyleName/imageCaption already are).
			" formFieldType=" + cursorBlock.FormFieldType.String() +
			" formFieldValue=" + cursorBlock.FormFieldValue +
			" formFieldChecked=" + boolstr(model.FormFieldChecked(cursorBlock)) +
			" formFillMode=" + boolstr(ed.formFillMode) +
			// signatures (task #98): a test's own hook for confirming
			// Sign Document/Remove actually reached the document, and
			// whether every current signature still verifies -- see
			// signaturesDebugSummary's own doc comment for its format.
			" signatures=" + ed.signaturesDebugSummary() +
			// The cursor block's own resolved *style-level* font family
			// (styleeditor.go's Style.FontFamily), distinct from
			// selFontFamily above (a *character*-level override) -- the
			// hook a test uses to confirm a style edited through the
			// style editor actually took effect, since applying a style
			// to a block doesn't touch any character's own FontFamily.
			// Deliberately last: unlike every field before it, a style
			// name/family can itself contain a space, which this
			// debug-state format has no escaping for.
			" styleFontFamily=" + ed.doc.StyleForBlock(ed.doc.LineOf(ed.doc.Cursor)).FontFamily
	ed.element("doc-state").SetTextContent(state)
	// ?debug=1 (debugLoggingEnabled) prints this same string to the
	// browser console -- only when it actually changed since the last
	// print, so a manual-testing session's own console history reads
	// as one line per meaningful state transition, not one per redraw
	// (this function already recomputes state on every redraw
	// regardless -- see this file's own doc comment above -- so the
	// change check costs one string comparison, no extra work).
	if ed.debugLogging && state != ed.lastDebugState {
		fmt.Println("[doc-state]", state)
		ed.lastDebugState = state
	}
}

// updateToolbarState mirrors document.currentFormat/currentBlockFormat
// onto the toolbar controls, the same "selected text and current
// cursor(s) need to show the style" behavior Google Docs' own toolbar
// has: a toggle button (Bold/Italic/Underline/Strikethrough/
// Superscript/Link) shows pressed only when that property is
// uniformly on across the primary cursor's selection (or the
// character to its left, with none); a picker (Style/Size/Font/Line
// spacing) shows the uniform value, or resets to blank when the
// selection spans more than one differing value ("mixed" -- see
// uniform's own doc comment in document.go). Color/Highlight are the one
// exception: a native <input type="color"> always requires some
// value, so a mixed or unset color leaves the swatch showing whatever
// it last did rather than faking a blank. Called every redraw
// alongside updateDebugState, for the same reason that function is:
// cheap enough to just always recompute rather than track dirtiness.
func (ed *editor) updateToolbarState() {
	setActive := func(id string, on bool) {
		el := ed.element(id)
		if on {
			el.ClassListAdd("active")
		} else {
			el.ClassListRemove("active")
		}
	}

	f := ed.doc.CurrentFormat()
	setActive("toolbar-bold", f.Bold.OK && f.Bold.Value)
	setActive("toolbar-italic", f.Italic.OK && f.Italic.Value)
	setActive("toolbar-underline", f.Underline.OK && f.Underline.Value)
	setActive("toolbar-strikethrough", f.Strikethrough.OK && f.Strikethrough.Value)
	setActive("toolbar-superscript", f.Superscript.OK && f.Superscript.Value)
	setActive("toolbar-subscript", f.Subscript.OK && f.Subscript.Value)
	setActive("toolbar-link", f.StyleName.OK && f.StyleName.Value == "Link")

	// Task #215's own investigation: math.Round, not a bare int()
	// truncation -- int() rounds toward zero, so a resolved size with
	// any fractional part (a docx import's own real font sizes, e.g.
	// 10.5pt, or any future non-integer size) truncated down could
	// silently land on a value with no matching <option> in this
	// picker's fixed list (toolbar.gox: 0/12/14/18/24/32), which a
	// native <select> reacts to by clearing its own selection state
	// entirely rather than falling back to the nearest one -- looking
	// exactly like "the picker failed," even though the underlying
	// charFormat.FontSize itself was never touched.
	sizeSelect := ed.element("toolbar-fontsize")
	if f.FontSize.OK {
		sizeSelect.SetValue(itoa(int(math.Round(f.FontSize.Value))))
	} else {
		sizeSelect.SetValue("")
	}

	// SetAttribute("title", ...), not SetTextContent -- the button is
	// icon-only (toolbar.gox's own doc comment), and SetTextContent
	// would wipe out its icon span along with any prior label text.
	fontBtn := ed.element("toolbar-fontfamily-btn")
	if f.FontFamily.OK && f.FontFamily.Value != "" {
		fontBtn.SetAttribute("title", "Font family: "+f.FontFamily.Value)
	} else {
		fontBtn.SetAttribute("title", "Font family")
	}

	if f.Color.OK && f.Color.Value != "" {
		ed.element("toolbar-color").SetValue(f.Color.Value)
	}
	if f.Highlight.OK && f.Highlight.Value != "" {
		ed.element("toolbar-highlight").SetValue(f.Highlight.Value)
	}

	bf := ed.doc.CurrentBlockFormat()
	setActive("toolbar-align-left", bf.Alignment.OK && bf.Alignment.Value == model.AlignLeft)
	setActive("toolbar-align-center", bf.Alignment.OK && bf.Alignment.Value == model.AlignCenter)
	setActive("toolbar-align-right", bf.Alignment.OK && bf.Alignment.Value == model.AlignRight)
	setActive("toolbar-align-justify", bf.Alignment.OK && bf.Alignment.Value == model.AlignJustify)
	setActive("toolbar-bullet", bf.Kind.OK && bf.Kind.Value == model.BlockBulletItem)
	setActive("toolbar-numbered", bf.Kind.OK && bf.Kind.Value == model.BlockNumberedItem)
	styleSelect := ed.element("toolbar-style")
	if bf.StyleName.OK {
		styleSelect.SetValue(bf.StyleName.Value)
	} else {
		styleSelect.SetValue("")
	}
	lineHeightSelect := ed.element("toolbar-lineheight")
	if bf.LineHeightMultiplier.OK {
		lineHeightSelect.SetValue(formatNumber(bf.LineHeightMultiplier.Value))
	} else {
		lineHeightSelect.SetValue("")
	}
	spaceBeforeSelect := ed.element("toolbar-spacebefore")
	if bf.SpaceBefore.OK {
		spaceBeforeSelect.SetValue(formatNumber(bf.SpaceBefore.Value))
	} else {
		spaceBeforeSelect.SetValue("")
	}
	firstLineIndentSelect := ed.element("toolbar-firstlineindent")
	if bf.FirstLineIndent.OK {
		firstLineIndentSelect.SetValue(formatNumber(bf.FirstLineIndent.Value))
	} else {
		firstLineIndentSelect.SetValue("")
	}

	ed.element("toolbar-undo").AsButton().SetDisabled(ed.viewMode || ed.history == nil || len(ed.history.Stack) == 0)
	ed.element("toolbar-redo").AsButton().SetDisabled(ed.viewMode || ed.history == nil || len(ed.history.RedoStack) == 0)

	// Float/Wrap only ever act on the image block under the primary
	// cursor (SetImageFloat/SetImageWrapContour, both no-ops off one) --
	// mirror that here so the pickers themselves show it: disabled off
	// an image line (mutatingToolbarIDs' own viewMode-driven disable,
	// refreshViewModeUI, composes with this rather than replacing it,
	// same as toolbar-undo/-redo above), and synced to the selected
	// image's own current Float/WrapContour rather than whatever was
	// last picked for a different image or left over from before.
	li := model.LineContaining(ed.doc.LogicalLines(), ed.doc.Cursor)
	onImage := li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockImage
	floatSelect := ed.element("toolbar-float")
	wrapSelect := ed.element("toolbar-wrap")
	floatSelect.Set("disabled", ed.viewMode || !onImage)
	wrapSelect.Set("disabled", ed.viewMode || !onImage)
	if onImage {
		floatSelect.SetValue(ed.doc.Blocks[li].ImageFloat.String())
		wrapSelect.SetValue(wrapModeName(ed.doc.Blocks[li].WrapContour))
	}
}

// mutatingToolbarIDs lists every toolbar control (outside Undo/Redo,
// handled above -- SetDisabled already composes viewMode with the
// separate history-empty check) whose own action mutates the document
// -- disabled outright while viewMode is true, since a disabled
// control can't dispatch click/change at all, covering every one of
// them without a second guard inside each handler (see viewMode's own
// doc comment). Deliberately left off: navigation/view-only controls
// (Pageless, View Margins, Shortcuts, Outline, the command History
// panel, Zoom, Settings, Find, the File menu button itself) -- none of
// them mutate this document's own content.
var mutatingToolbarIDs = []string{
	"toolbar-style", "toolbar-link", "toolbar-fontfamily-btn",
	"toolbar-fontsize", "toolbar-float", "toolbar-wrap",
	"toolbar-insert-image", "toolbar-insert-table", "toolbar-add-comment", "toolbar-tag", "toolbar-bold", "toolbar-italic",
	"toolbar-underline", "toolbar-strikethrough", "toolbar-color",
	"toolbar-color-clear", "toolbar-highlight", "toolbar-highlight-clear",
	"toolbar-superscript", "toolbar-subscript", "toolbar-clearformat", "toolbar-copyformat", "toolbar-titlecase", "toolbar-sentencecase",
	"toolbar-bullet", "toolbar-numbered", "toolbar-lineheight",
	"toolbar-indent-increase", "toolbar-indent-decrease",
	"toolbar-indentright-increase", "toolbar-indentright-decrease",
	"toolbar-align-left", "toolbar-align-center", "toolbar-align-right",
	"toolbar-align-justify", "toolbar-spacebefore", "toolbar-firstlineindent",
	"toolbar-columns-1", "toolbar-columns-2", "toolbar-columns-3", "toolbar-columns-4",
	"toolbar-columns-2-1", "toolbar-columns-1-2", "toolbar-columngap",
	"toolbar-design", "toolbar-explode", "toolbar-pagesize",
	"toolbar-bulletlist", "toolbar-bullet-increase", "toolbar-bullet-decrease",
	"toolbar-plugins", "toolbar-specialchar", "toolbar-styleeditor",
}

// refreshViewModeUI syncs the toolbar's own toggle button (icon, title,
// active state) and every control in mutatingToolbarIDs to match
// ed.viewMode -- called whenever viewMode itself changes (its toolbar
// handler above) plus once at startup (main), never from
// updateToolbarState's own per-redraw pass, since none of this tracks
// document state the way that function's own fields do.
func (ed *editor) refreshViewModeUI() {
	btn := ed.element("toolbar-viewmode")
	icon := ed.element("toolbar-viewmode-icon")
	if ed.viewMode {
		btn.ClassListAdd("active")
		btn.SetAttribute("title", "View mode -- read only (click to switch to Edit mode)")
		icon.SetTextContent("visibility")
	} else {
		btn.ClassListRemove("active")
		btn.SetAttribute("title", "Edit mode (click to switch to View/read-only mode)")
		icon.SetTextContent("edit")
	}
	for _, id := range mutatingToolbarIDs {
		el := ed.element(id)
		if ed.viewMode {
			el.SetAttribute("disabled", "disabled")
		} else {
			el.Call("removeAttribute", "disabled")
		}
	}
}
