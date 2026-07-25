//go:build js && wasm

// filemenu.go is the browser-side half of the toolbar's File menu
// (task #127, ui/filemenu.gox): a small anchored dropdown --
// #file-menu, positioned under its own #toolbar-file-btn the same way
// #font-picker sits under #toolbar-fontfamily-btn (see fontpicker.go's
// own doc comment) -- rather than the heavier full-viewport modal
// every Settings-style panel uses, since a menu is transient and
// disposable the way those aren't. #file-menu-backdrop closes it on an
// outside click, the same pattern task #126's own
// #docmanager-contextmenu-backdrop already established for the
// document manager's per-card context menu. Export's own items open a
// nested submenu (#file-menu-export-submenu) rather than a second
// level of #file-menu-backdrop -- closing the whole menu (backdrop
// click, or picking any item) closes the submenu along with it, so it
// needs no independent close handling of its own.
//
// Every item here calls a function that already existed before this
// file: New/Open/Duplicate reuse the document manager's own
// newDocumentFromManager/openDocumentManager/duplicateDocument
// (documentmanager.go), and Export's own items reuse exportAs
// (export.go) -- this menu is a second entry point onto the same
// logic, not new document-lifecycle or export behavior. Language…,
// Account…, and Share… are the deliberate exceptions: Language… opens
// LanguagePanel (openLanguagePanel, config.go) rather than acting
// directly, since the spell checker's own language picker needed a
// real, discoverable entry point rather than staying two easy-to-miss
// rows inside the general Settings form; Account… (task #141) opens
// AccountPanel (openAccountPanel, identity.go) the same way, since
// signing in/out is its own concern, not a document action; Share…
// (task #86) opens SharePanel (openSharePanel, share.go) -- the most
// document-lifecycle-shaped of the three, but still a dedicated panel
// rather than an instant action, since generating a link needs a mode
// picker and somewhere to show/copy the result. Version History… (task
// #157) opens VersionPanel (openVersionPanel, versions.go) the same
// way -- saving/restoring a version needs its own list and a Save
// button, not something a single click can do on its own. Signatures…
// (task #98) opens SigningPanel (openSigningPanel, signing.go) the
// same way, for the same reason -- signing and checking existing
// signatures both need their own list/button, not a one-click action.
// New from Template… (task #94) opens TemplatesPanel
// (openTemplatesPanel, templates.go) the same way, for the same
// reason again -- picking among several built-in starting points is a
// browse-a-list action, not a single click, the same shape Open
// Documents… already has with the document manager. Insert Snippet…
// (task #102) opens SnippetsPanel (openSnippetsPanel, snippets.go)
// the same way again -- browsing a short built-in list of dictionary/
// bibliography/reference/quote entries and inserting the picked one
// at the cursor (model.InsertSnippet), the same list-then-pick shape
// as New from Template… just acting on the document already open
// instead of starting a fresh one.
// This was task #127's own concretely-scoped first slice of "A File
// menu": Import (parsing an external document back into Blocks) was
// left out as a still-unbuilt feature in its own right, not yet
// reachable from anywhere. Print (task #93, print.go) has since
// landed -- opening the document as a PDF in a new tab rather than
// `@media print`/`window.print()` canvas styling, see print.go's own
// doc comment for why. Import Word Document… (task #171) has too --
// docximport_wire.go's own importDocxFile, a real .docx parsed by
// editor/docximport into a brand new document, the same
// "menu item opens a dedicated flow" shape as the panel-opening items
// above rather than one-click, since it needs a file picker first.
package editor

// wireFileMenu hooks up the File button, the backdrop's outside-click
// close, and every item's own click.
func (ed *editor) wireFileMenu() {
	ed.on("toolbar-file-btn", "click", ed.toggleFileMenu)
	ed.on("file-menu-backdrop", "click", ed.closeFileMenu)

	ed.on("file-menu-new", "click", func() {
		ed.closeFileMenu()
		ed.newDocumentFromManager()
	})
	ed.on("file-menu-templates", "click", func() {
		ed.closeFileMenu()
		ed.openTemplatesPanel()
	})
	ed.on("file-menu-snippets", "click", func() {
		ed.closeFileMenu()
		ed.openSnippetsPanel()
	})
	ed.on("file-menu-open", "click", func() {
		ed.closeFileMenu()
		ed.openDocumentManager()
	})
	ed.on("file-menu-duplicate", "click", func() {
		ed.closeFileMenu()
		ed.duplicateDocument(ed.docID)
	})
	ed.on("file-menu-versions", "click", func() {
		ed.closeFileMenu()
		ed.openVersionPanel()
	})
	ed.on("file-menu-signing", "click", func() {
		ed.closeFileMenu()
		ed.openSigningPanel()
	})
	ed.on("file-menu-share", "click", func() {
		ed.closeFileMenu()
		ed.openSharePanel()
	})
	ed.on("file-menu-language", "click", func() {
		ed.closeFileMenu()
		ed.openLanguagePanel()
	})
	ed.on("file-menu-account", "click", func() {
		ed.closeFileMenu()
		ed.openAccountPanel()
	})

	ed.on("file-menu-export-btn", "click", ed.toggleFileExportSubmenu)
	for _, id := range fileMenuExportFormatIDs {
		format := id
		ed.on("file-menu-export-"+format, "click", func() {
			ed.closeFileMenu()
			ed.exportAs(format)
		})
	}
	// "brf" (task #180) isn't in fileMenuExportFormatIDs above: real
	// Braille transcription needs a network round trip, so it's wired
	// to its own exportBRF (export_braille.go) instead of exportAs's
	// synchronous switch.
	ed.on("file-menu-export-brf", "click", func() {
		ed.closeFileMenu()
		ed.exportBRF()
	})
}

// fileMenuExportFormatIDs mirrors ui/filemenu.gox's own
// fileMenuExportFormats value list, minus "brf" -- kept as a plain Go
// slice here (rather than reflecting over the rendered DOM) since
// wireFileMenu needs each format string standalone to pass to
// exportAs, not just the button id it's embedded in.
var fileMenuExportFormatIDs = []string{"md", "txt", "html", "rtf", "epub", "pdf", "docx"}

// toggleFileMenu shows or hides #file-menu and its own backdrop
// together -- always closing the Export submenu too, so reopening the
// File menu never shows it still expanded from a previous visit.
func (ed *editor) toggleFileMenu() {
	menu := ed.element("file-menu")
	if menu.ClassListContains("hidden") {
		menu.ClassListRemove("hidden")
		ed.element("file-menu-backdrop").ClassListRemove("hidden")
	} else {
		ed.closeFileMenu()
	}
}

// closeFileMenu hides #file-menu, its backdrop, and the Export
// submenu together.
func (ed *editor) closeFileMenu() {
	ed.element("file-menu").ClassListAdd("hidden")
	ed.element("file-menu-backdrop").ClassListAdd("hidden")
	ed.element("file-menu-export-submenu").ClassListAdd("hidden")
}

// toggleFileExportSubmenu shows or hides just #file-menu-export-submenu
// -- the backdrop stays owned by the parent File menu, since clicking
// outside either one should close both together via closeFileMenu.
func (ed *editor) toggleFileExportSubmenu() {
	submenu := ed.element("file-menu-export-submenu")
	if submenu.ClassListContains("hidden") {
		submenu.ClassListRemove("hidden")
	} else {
		submenu.ClassListAdd("hidden")
	}
}
