// panels.go mounts every editor/ui panel not already covered in
// render.go (OutlinePanel/SpecialCharPanel/LanguagePanel/Toolbar,
// chosen individually because each one exercised a genuinely new tag
// or interaction goxgio hadn't proven yet) -- the rest of this sweep
// exists to prove breadth instead: every remaining exported panel
// constructor in editor/ui renders through goxgio too, not just the
// four hand-picked ones. Confirmed before writing this file that every
// tag these panels add beyond render.go's own coverage (table/tr/td/th,
// textarea, code, h1/h2) falls to goxgio's safe default handling
// (Layout's own "unrecognized tag: still lay out children" case) --
// none of them can crash, though table/tr/td/th render as a plain
// vertical stack rather than a real grid, and textarea/code have no
// dedicated widget of their own either.
//
// Every function here is a NodeFunc: it returns the real ui.*
// constructor's own output unmodified, mirroring render.go's own
// OutlinePanelNode/SpecialCharPanelNode/etc -- but skips render.go's
// own paired RenderX helper (r.Layout(gtx, th, XNode())), since with
// 27 of them the wrapper adds nothing render_test.go's own table
// doesn't already give a caller. None of them are wired for
// interactivity (see render.go's own doc comments for why: none of
// these controls has real application logic behind it on native
// either), and none are mounted in cmd/native/main.go -- this file
// exists purely to prove render_test.go's own
// TestAllRemainingPanelsRenderThroughGoxgio claim, that goxgio's tag
// coverage holds against the full breadth of editor/ui, not just a
// hand-picked few.
//
// ui.Body() itself (shell.gox) -- the master aggregate that composes
// every panel plus the toolbar, the canvas, and the WASM bootstrap
// <script> -- is deliberately not included: it isn't one more panel to
// verify, it's effectively main.gox's own "everything" node, and
// mounting it would just re-render everything above in one giant tree
// without proving anything these individual functions don't already.
package native

import (
	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
)

func AccountPanelNode() gox.Node { return ui.AccountPanel() }

func BackgroundPanelNode() gox.Node { return ui.BackgroundPanel() }

func BulletListPanelNode() gox.Node { return ui.BulletListPanel() }

func CommentPanelNode() gox.Node { return ui.CommentPanel() }

func CommentsPanelNode() gox.Node { return ui.CommentsPanel() }

func CommentPreviewNode() gox.Node { return ui.CommentPreview() }

func SpellGrammarPreviewNode() gox.Node { return ui.SpellGrammarPreview() }

func DocManagerPanelNode() gox.Node { return ui.DocManagerPanel() }

func FileMenuNode() gox.Node { return ui.FileMenu() }

func FindPanelNode() gox.Node { return ui.FindPanel() }

func FormFieldPanelNode() gox.Node { return ui.FormFieldPanel() }

func HistoryPanelNode() gox.Node { return ui.HistoryPanel() }

func LinkPanelNode() gox.Node { return ui.LinkPanel() }

func LinkPreviewNode() gox.Node { return ui.LinkPreview() }

func MarginsPanelNode() gox.Node { return ui.MarginsPanel() }

func PageElementsPanelNode() gox.Node { return ui.PageElementsPanel() }

// PluginsPanelNode's own real form uses "textarea" and "code" (its own
// plugin-source editor and example snippet), neither of which has a
// dedicated goxgio widget -- both fall to the same safe
// unrecognized-tag default every other new tag in this file does.
func PluginsPanelNode() gox.Node { return ui.PluginsPanel() }

func SettingsPanelNode() gox.Node { return ui.SettingsPanel() }

func SharePanelNode() gox.Node { return ui.SharePanel() }

// ShortcutsPanelNode's own real form uses a genuine <table>/<tr>/<td>/
// <th> structure (its own command/binding reference table) -- goxgio
// has no grid widget, so this renders as a plain vertical stack of
// rows/cells rather than a real grid, but still renders (and any
// interactive cell inside it, like a rebind button, still gets its own
// real Clickable).
func ShortcutsPanelNode() gox.Node { return ui.ShortcutsPanel() }

func SignInGateNode() gox.Node { return ui.SignInGate() }

func SigningPanelNode() gox.Node { return ui.SigningPanel() }

func SnippetsPanelNode() gox.Node { return ui.SnippetsPanel() }

func SpellGrammarPanelNode() gox.Node { return ui.SpellGrammarPanel() }

func StyleEditorPanelNode() gox.Node { return ui.StyleEditorPanel() }

// TablePanelNode's own real form is OnDesign's table-insert dialog
// (row/column count pickers), not a rendered table grid itself -- see
// ShortcutsPanelNode's own doc comment for goxgio's actual <table>
// handling, exercised there instead.
func TablePanelNode() gox.Node { return ui.TablePanel() }

func TemplatesPanelNode() gox.Node { return ui.TemplatesPanel() }

func VersionPanelNode() gox.Node { return ui.VersionPanel() }

// remainingPanels pairs every NodeFunc above with a human-readable
// name, purely for render_test.go's own
// TestAllRemainingPanelsRenderThroughGoxgio to iterate -- one table
// rather than one named Render* wrapper and one near-identical test
// function per panel, which would mean 27 pairs of two-line functions
// and 27 near-identical test bodies for content this file's own doc
// comment already explains once, in general, for all of them.
var remainingPanels = []struct {
	Name string
	Node func() gox.Node
}{
	{"AccountPanel", AccountPanelNode},
	{"BackgroundPanel", BackgroundPanelNode},
	{"BulletListPanel", BulletListPanelNode},
	{"CommentPanel", CommentPanelNode},
	{"CommentsPanel", CommentsPanelNode},
	{"CommentPreview", CommentPreviewNode},
	{"SpellGrammarPreview", SpellGrammarPreviewNode},
	{"DocManagerPanel", DocManagerPanelNode},
	{"FileMenu", FileMenuNode},
	{"FindPanel", FindPanelNode},
	{"FormFieldPanel", FormFieldPanelNode},
	{"HistoryPanel", HistoryPanelNode},
	{"LinkPanel", LinkPanelNode},
	{"LinkPreview", LinkPreviewNode},
	{"MarginsPanel", MarginsPanelNode},
	{"PageElementsPanel", PageElementsPanelNode},
	{"PluginsPanel", PluginsPanelNode},
	{"SettingsPanel", SettingsPanelNode},
	{"SharePanel", SharePanelNode},
	{"ShortcutsPanel", ShortcutsPanelNode},
	{"SignInGate", SignInGateNode},
	{"SigningPanel", SigningPanelNode},
	{"SnippetsPanel", SnippetsPanelNode},
	{"SpellGrammarPanel", SpellGrammarPanelNode},
	{"StyleEditorPanel", StyleEditorPanelNode},
	{"TablePanel", TablePanelNode},
	{"TemplatesPanel", TemplatesPanelNode},
	{"VersionPanel", VersionPanelNode},
}
