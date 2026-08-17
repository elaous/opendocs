//go:build js && wasm

// canvascontextmenu.go is the browser-side half of the canvas/editor
// surface's own right-click context menu (task #112): a right-click
// (html.Element.OnContextMenu, the same gojiberry primitive task
// #126's own document manager context menu already established) hit-
// tests the click position the same way OnMouseDown does, then
// rebuilds #canvas-contextmenu (empty until populated, closed again by
// clicking its own backdrop -- the same rebuild-fresh-each-open shape
// openDocManagerMenu/closeDocManagerMenu already use, just with its
// own CSS scoped to this feature rather than reusing
// .docmanager-contextmenu's own classes directly) into either an
// image-only menu (Download Image/Float/Wrap/Rotate/Crop/Replace
// Image/Delete Image -- Float/Wrap are also the toolbar's own Float/
// Wrap pickers, exposed there once the cursor is on an image line;
// Rotate/Crop (task #108) and Download/Replace Image (task #119) are
// context-menu only, no toolbar control of their own) or a text menu
// (Bold/Italic/Underline/Copy/Cut/Paste/Paste as text/Select All/
// Define/Search/Link…/Clear/Translate, plus Open Link when the click
// landed on one). Every action here calls a function that already
// existed before this file, except deleteImageBlock (blocks.go),
// downloadCurrentImage/replaceImageFile (images.go), openLinkURL
// below, and clipboard.go's own Copy/Cut/Paste/Define/Search/Clear/
// Translate (task #133) -- this menu is a second entry point onto
// existing formatting/image logic,
// the same posture task #127's own File menu already took for
// document-lifecycle/export actions.
//
// Task #133 also gates this menu's own item set on ed.viewMode -- see
// each item's own `if !ed.viewMode` guard below, and viewMode's own
// doc comment (main.gox) for what Edit/View mode covers more broadly.
// Link-editing (Edit Link/Remove Link) is still deliberately left out
// -- see docs/ROADMAP.md's own entry for why.
package editor

import (
	"fmt"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
)

// wireCanvasContextMenu hooks up the canvas's own right-click.
func (ed *editor) wireCanvasContextMenu() {
	ed.canvasElem.OnContextMenu(func(x, y float64) {
		ed.openCanvasContextMenu(x, y)
	})
}

// openCanvasContextMenu positions the cursor at (x, y) -- viewport
// coordinates, the same as OnMouseDown/OnMouseMove report -- the same
// way a plain click would, *unless* the click landed inside the
// current selection (right-clicking inside an existing selection to
// act on it, without losing it, is standard mouse-driven-editor
// behavior), then renders the context menu itself at that same screen
// position.
func (ed *editor) openCanvasContextMenu(x, y float64) {
	lx, ly := ed.canvasLocal(x, y)
	docY := ly + ed.scrollY
	p := ed.doc.PageAt(docY)
	idx := model.HitTest(ed.lastLayout, p, lx, docY)

	lo, hi := ed.doc.Selection()
	if idx < lo || idx > hi {
		ed.doc.ResetCursorTo(idx)
		ed.redraw()
	}

	// Released only here, at the top of a fresh open -- not in
	// closeCanvasContextMenu, which every item's own handler below
	// calls as its *first* statement while still executing as part of
	// that item's own click dispatch. Releasing there would release
	// the very func that's still running: harmless for that call, but
	// a real double-click can still synchronously dispatch a second
	// time on the same, by-then-detached-but-still-listening button
	// before Go's event loop gets a turn, which would then be calling
	// an already-Released func -- see editor/docmanager's own
	// menuFuncs doc comment for the concrete test
	// (verify_guard.ts) that caught this exact shape of bug there.
	releaseJSFuncs(ed.canvasContextMenuFuncs)
	ed.canvasContextMenuFuncs = nil

	root := ed.element("canvas-contextmenu")
	root.SetInnerHTML("")

	backdrop := ed.document.CreateElement("div")
	backdrop.ClassListAdd("canvas-contextmenu-backdrop")
	backdropFn := jsFuncOf(ed.closeCanvasContextMenu)
	backdrop.AddEventListener("click", backdropFn)
	ed.canvasContextMenuFuncs = append(ed.canvasContextMenuFuncs, backdropFn)
	root.AppendChild(backdrop)

	menu := ed.document.CreateElement("div")
	menu.ClassListAdd("canvas-contextmenu")
	menu.SetAttribute("style", fmt.Sprintf("left: %.0fpx; top: %.0fpx;", x, y))

	// item builds one menu button (newFlatButton, button.go: a Material
	// Symbols icon plus label, index.html's own .flat-btn class) that
	// closes this menu before running action -- the same icon+tooltip
	// treatment the toolbar and File menu carry.
	item := func(iconName, label, title string, action func()) {
		btn, fn := ed.newFlatButton(iconName, label, title, func() {
			ed.closeCanvasContextMenu()
			action()
		})
		ed.canvasContextMenuFuncs = append(ed.canvasContextMenuFuncs, fn)
		menu.AppendChild(btn)
	}

	lines := ed.doc.LogicalLines()
	li := model.LineContaining(lines, idx)
	onImage := li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockImage
	onTable := li >= 0 && li < len(ed.doc.Blocks) && ed.doc.Blocks[li].Kind == model.BlockTableCell

	if onImage {
		// Download Image (task #119) is the one non-mutating image
		// action -- it only ever reads the block, so unlike everything
		// else in this submenu it's offered in View mode too, the same
		// "read-only actions stay available" split the outer text menu
		// takes with Copy/Select All/Define/Search/Link…/Clear below.
		item("download", "Download Image", "Save this image to disk, to edit it in another app", ed.downloadCurrentImage)
		// Every remaining image action mutates (float/wrap/rotate/crop/
		// replace/delete) -- task #133's own View mode leaves the rest of
		// this submenu empty rather than listing actions that would just
		// be disabled the moment they're clicked; the backdrop this menu
		// already has still closes it.
		if !ed.viewMode {
			item("crop_free", "Float: None", "Let the image flow in line with the surrounding text", func() { ed.doc.SetImageFloat(model.FloatNone); ed.redraw(); ed.save() })
			item("align_horizontal_left", "Float: Left", "Float the image against the left margin", func() { ed.doc.SetImageFloat(model.FloatLeft); ed.redraw(); ed.save() })
			item("align_horizontal_center", "Float: Center", "Float the image centered, text wrapping both sides", func() { ed.doc.SetImageFloat(model.FloatCenter); ed.redraw(); ed.save() })
			item("align_horizontal_right", "Float: Right", "Float the image against the right margin", func() { ed.doc.SetImageFloat(model.FloatRight); ed.redraw(); ed.save() })
			item("wrap_text", "Wrap: Box", "Text wraps around the image's rectangular bounds", func() { ed.doc.SetImageWrapContour(false); ed.redraw(); ed.save() })
			item("gesture", "Wrap: Contour", "Text follows the image's own transparent-alpha shape", func() { ed.doc.SetImageWrapContour(true); ed.redraw(); ed.save() })
			item("rotate_90_degrees_cw", "Rotate 90°", "Rotate the image a further 90° clockwise", func() { ed.doc.StepImageRotation(); ed.redraw(); ed.save() })
			meta := ed.doc.Blocks[li]
			cropStep := func(top, right, bottom, left float64) func() {
				return func() {
					ed.doc.SetImageClip(meta.ImageClipTop+top, meta.ImageClipRight+right, meta.ImageClipBottom+bottom, meta.ImageClipLeft+left)
					ed.redraw()
					ed.save()
				}
			}
			item("crop", "Crop Top +", "Crop further in from the top edge", cropStep(model.ImageClipStep, 0, 0, 0))
			item("crop", "Crop Top -", "Crop less from the top edge", cropStep(-model.ImageClipStep, 0, 0, 0))
			item("crop", "Crop Right +", "Crop further in from the right edge", cropStep(0, model.ImageClipStep, 0, 0))
			item("crop", "Crop Right -", "Crop less from the right edge", cropStep(0, -model.ImageClipStep, 0, 0))
			item("crop", "Crop Bottom +", "Crop further in from the bottom edge", cropStep(0, 0, model.ImageClipStep, 0))
			item("crop", "Crop Bottom -", "Crop less from the bottom edge", cropStep(0, 0, -model.ImageClipStep, 0))
			item("crop", "Crop Left +", "Crop further in from the left edge", cropStep(0, 0, 0, model.ImageClipStep))
			item("crop", "Crop Left -", "Crop less from the left edge", cropStep(0, 0, 0, -model.ImageClipStep))
			if meta.ImageClipTop != 0 || meta.ImageClipRight != 0 || meta.ImageClipBottom != 0 || meta.ImageClipLeft != 0 {
				item("crop_free", "Reset Crop", "Remove all crop from this image", func() { ed.doc.SetImageClip(0, 0, 0, 0); ed.redraw(); ed.save() })
			}
			item("upload_file", "Replace Image…", "Pick a file to replace this image with, keeping its float/wrap/crop/rotation", func() { ed.element("image-replace-file-input").Click() })
			item("text_fields", "Edit Caption…", "Add or change this image's own caption/legend text", func() { ed.openImageCaptionPrompt(meta.ImageCaption) })
			if meta.ImageCaption != "" {
				item("text_fields", "Clear Caption", "Remove this image's own caption", func() { ed.doc.ClearImageCaption(); ed.redraw(); ed.save() })
			}
			item("delete", "Delete Image", "Remove this image from the document", func() { ed.doc.DeleteImageBlock(); ed.redraw(); ed.save() })
		}
	} else if onTable {
		// Every table action mutates (row/column insert or delete, or the
		// whole table) -- same View-mode-hides-the-whole-submenu posture
		// as onImage's own block above.
		if !ed.viewMode {
			item("table_rows", "Insert Row Above", "Insert a blank row above this one", func() { ed.doc.InsertTableRow(true); ed.redraw(); ed.save() })
			item("table_rows", "Insert Row Below", "Insert a blank row below this one", func() { ed.doc.InsertTableRow(false); ed.redraw(); ed.save() })
			item("view_column", "Insert Column Left", "Insert a blank column to the left", func() { ed.doc.InsertTableColumn(true); ed.redraw(); ed.save() })
			item("view_column", "Insert Column Right", "Insert a blank column to the right", func() { ed.doc.InsertTableColumn(false); ed.redraw(); ed.save() })
			item("delete", "Delete Row", "Remove this row from the table", func() { ed.doc.DeleteTableRow(); ed.redraw(); ed.save() })
			item("delete", "Delete Column", "Remove this column from the table", func() { ed.doc.DeleteTableColumn(); ed.redraw(); ed.save() })
			item("delete_forever", "Delete Table", "Remove the whole table from the document", func() { ed.doc.DeleteTableBlock(); ed.redraw(); ed.save() })
			// Merge Cells only appears once a real (more-than-one-
			// cell) drag range is settled for *this* table
			// (tableDragRange, tablecelldrag.go) -- a plain click with
			// no drag has nothing to merge. Split Cell only appears on
			// a cell that's actually part of a merge already (its own
			// owner, or one it covers) -- mirrors the same guard
			// SplitTableCell itself uses, so the item's own visibility
			// never promises an action that would silently no-op.
			if tableStart, _, _, ok := ed.doc.TableBoundsAt(li); ok {
				if row0, col0, row1, col1, ok := ed.tableDragRange(tableStart); ok {
					item("call_merge", "Merge Cells", "Merge the selected range of cells into one", func() {
						ed.doc.MergeTableCells(row0, col0, row1, col1)
						ed.tableCellDrag = nil
						ed.redraw()
						ed.save()
					})
				}
				meta := ed.doc.Blocks[li]
				if meta.TableMergeOwner != "" || model.EffectiveTableSpan(meta.TableColSpan) > 1 || model.EffectiveTableSpan(meta.TableRowSpan) > 1 {
					item("call_split", "Split Cell", "Undo this cell's own merge, restoring independent cells", func() { ed.doc.SplitTableCell(); ed.redraw(); ed.save() })
				}
			}
			// Task #153's own color scheme presets: one item per
			// model.TableSchemeOptions entry (the "small fixed set of
			// built-in schemes" that task's own doc comment describes),
			// applied to the whole table at once.
			for _, opt := range model.TableSchemeOptions {
				opt := opt
				item("palette", "Table Color: "+opt.Label, "Apply the "+opt.Label+" color scheme to this whole table", func() {
					ed.doc.SetTableScheme(opt.Scheme)
					ed.redraw()
					ed.save()
				})
			}
			// Per-cell background/border override: one item per
			// model.CellColorOptions entry, scoped to just this one cell
			// (SetTableCellBackground/BorderColor) -- a layer above the
			// whole-table scheme above, the same "direct formatting wins
			// over a Style" precedence TableCellOverride's own doc
			// comment describes. "None" (the first entry) is offered even
			// when a scheme is active, since it's the only way to opt a
			// single cell out of that scheme without changing it for
			// every other cell too.
			for _, opt := range model.CellColorOptions {
				opt := opt
				item("format_color_fill", "Cell Background: "+opt.Label, "Set this cell's own background to "+opt.Label, func() {
					ed.doc.SetTableCellBackground(opt.Key)
					ed.redraw()
					ed.save()
				})
			}
			for _, opt := range model.CellColorOptions {
				opt := opt
				item("border_color", "Cell Border: "+opt.Label, "Set this cell's own border color to "+opt.Label, func() {
					ed.doc.SetTableCellBorderColor(opt.Key)
					ed.redraw()
					ed.save()
				})
			}
		}
	} else {
		// Task #133's own Edit/View-gated menu: Copy/Select All/Define/
		// Search/Link…/Clear are available in both modes (none of them
		// mutate anything view mode should block -- Link… itself only
		// ever *reads* the selection to prefill the dialog; committing it
		// is still possible in View mode, matching the "Insert Link ...
		// e and v" pairing docs/ROADMAP.md's own entry gives this same
		// action). Everything else here (Bold/Italic/Underline, Cut/
		// Paste/Paste as text, Translate) mutates the document or (for
		// Translate) is scoped Edit-only in the spec this task came from,
		// so each is wrapped in its own !ed.viewMode check instead.
		if href, ok := ed.doc.LinkAt(idx); ok {
			item("open_in_new", "Open Link", "Open "+href+" in a new tab", func() { openLinkURL(href) })
		}
		// Task #79's own spelling-suggestion items: shown only when the
		// click landed on a word spellRanges flagged. Applying a
		// suggestion mutates the document, so (like Bold/Cut/Paste
		// below) it's Edit-mode only; Add to Dictionary only ever
		// touches ed.config, not document content, so -- the same
		// reasoning Define/Search's own view-mode availability rests
		// on -- it's offered in both modes.
		if lo, hi, ok := ed.spellRangeAt(idx); ok {
			word := ed.doc.TextRange(lo, hi)
			if !ed.viewMode {
				if dict, ok := ed.activeSpellDict(); ok {
					for _, suggestion := range model.SpellSuggestions(word, dict, ed.customSpellWords(), 5) {
						suggestion := suggestion
						item("spellcheck", suggestion, "Replace \""+word+"\" with \""+suggestion+"\"", func() {
							ed.doc.ReplaceRange(lo, hi, suggestion)
							ed.redraw()
							ed.save()
						})
					}
				}
			}
			item("playlist_add_check", "Add to Dictionary", "Stop flagging \""+word+"\" as misspelled", func() { ed.addToDictionary(word) })
		}
		// Task #115's own grammar-fix item: shown only when the click
		// landed on a span grammarIssues flagged, one "Fix" button
		// (unlike spelling's several candidate suggestions, a grammar
		// rule always knows exactly what it wants to replace the span
		// with -- GrammarIssue's own doc comment, grammar.go). Mutates
		// the document, so Edit-mode only, same as the spelling
		// suggestions just above.
		if iss, ok := ed.grammarIssueAt(idx); ok && !ed.viewMode {
			item("spellcheck", "Fix: "+iss.Message, "Replace with "+describeGrammarFix(iss), func() { ed.applyGrammarFix(iss) })
		}
		// Task #80's own review-comment items: Add Comment needs a real
		// selection to anchor to (openCommentPanel's own no-op-without-
		// one guard), so it's only offered when there is one, the same
		// selection-gating Bold/Italic/Underline get just below. Resolve/
		// Reopen/Delete Comment are offered only when the click actually
		// landed on already-commented text (commentAt) -- all four mutate
		// the document (Add/Delete for real, Resolve/Reopen by flipping
		// Comment.Resolved), so each is Edit-mode only, same as Bold/Cut/
		// Paste below.
		if !ed.viewMode {
			if ed.doc.HasSelection() {
				item("add_comment", "Add Comment", "Add a comment on the selected text", ed.openCommentPanel)
			}
			if id, ok := ed.doc.CommentAt(idx); ok {
				i := ed.doc.CommentIndex(id)
				resolved := i >= 0 && ed.doc.Comments[i].Resolved
				current := ""
				if i >= 0 {
					current = ed.doc.Comments[i].Text
				}
				label, title := "Resolve Comment", "Mark this comment resolved"
				if resolved {
					label, title = "Reopen Comment", "Reopen this resolved comment"
				}
				item("edit", "Edit Comment", "Edit this comment's own text", func() {
					ed.editComment(id, current)
				})
				item("check_circle", label, title, func() {
					ed.doc.SetCommentResolved(id, !resolved)
					ed.redraw()
					ed.save()
				})
				item("delete", "Delete Comment", "Remove this comment entirely", func() {
					ed.doc.DeleteComment(id)
					ed.redraw()
					ed.save()
				})
			}
			// Task #83's own "Clear Tag": offered only when the block the
			// click actually landed on (li, not the current selection --
			// see clearBlockTag's own doc comment for why it's a distinct
			// function from SetBlockTag) carries a tag to clear. Setting
			// one is the toolbar's own Tag button (tag.go's
			// openBlockTagPrompt) instead -- a Prompt dialog, not a menu
			// item, since it needs free-text input this menu has no widget
			// for.
			if tag := ed.doc.BlockTagAt(li); tag != "" {
				item("sell", "Clear Tag", "Remove this paragraph's own \""+tag+"\" tag", func() {
					ed.doc.ClearBlockTag(li)
					ed.redraw()
					ed.save()
				})
			}
		}
		if !ed.viewMode {
			item("format_bold", "Bold", "Bold (Ctrl/Cmd+B)", func() { ed.doc.ToggleSelectionFormatAllCursors(model.FormatBold); ed.redraw(); ed.save() })
			item("format_italic", "Italic", "Italic (Ctrl/Cmd+I)", func() { ed.doc.ToggleSelectionFormatAllCursors(model.FormatItalic); ed.redraw(); ed.save() })
			item("format_underlined", "Underline", "Underline (Ctrl/Cmd+U)", func() { ed.doc.ToggleSelectionFormatAllCursors(model.FormatUnderline); ed.redraw(); ed.save() })
			item("format_clear", "Clear Formatting", "Clear Formatting (Ctrl/Cmd+\\)", func() { ed.doc.ClearSelectionFormatAllCursors(); ed.redraw(); ed.save() })
			item("format_paint", "Copy Formatting", "Copy this selection's formatting, then drag-select new text to apply it", ed.armCopyFormat)
			// Task #97's own redesign: on-request and scoped to whatever
			// text is currently selected (CharFormat.Hyphenatable, see its
			// own doc comment), not a single always-on document-wide
			// toggle -- so, like Bold/Italic above, this only makes sense
			// with a real selection to mark.
			if ed.doc.HasSelection() {
				item("remove", "Hyphenate", "Allow a long word in this selection to break onto two lines with a hyphen, if it doesn't otherwise fit", func() {
					ed.doc.ToggleSelectionFormatAllCursors(model.FormatHyphenatable)
					ed.redraw()
					ed.save()
				})
			}
		}
		item("content_copy", "Copy", "Copy the selection to the clipboard", ed.copySelection)
		item("code", "Copy as Markdown", "Copy the selection to the clipboard as Markdown, preserving formatting and block structure", ed.copySelectionAsMarkdown)
		if !ed.viewMode {
			item("content_cut", "Cut", "Cut the selection to the clipboard", ed.cutSelection)
			item("content_paste", "Paste", "Paste from the clipboard", ed.pasteClipboard)
			item("text_fields", "Paste as text", "Paste from the clipboard without formatting", ed.pasteAsText)
		}
		item("select_all", "Select All", "Select the entire document (Ctrl/Cmd+A)", func() { ed.doc.SelectAll(); ed.redraw(); ed.save() })
		// Task #155's own item: only cursor/selection state changes, no
		// document content, so (like Select All above) it's offered in
		// both modes -- but only when there's a real selection to convert,
		// the same gating Add Comment above takes.
		if ed.doc.HasSelection() {
			item("keyboard_double_arrow_right", "Add Cursors to Line Ends", "Add a cursor at the end of each line this selection spans (Shift+Alt+I)", func() { ed.doc.AddCursorsToLineEnds(); ed.redraw() })
			// Task #156's own item: same cursor/selection-only, both-modes
			// footing as Add Cursors to Line Ends just above.
			item("select_all", "Select All Occurrences", "Select every occurrence of this selection's own text (Ctrl/Cmd+Alt+L)", func() { ed.doc.SelectAllOccurrences(); ed.redraw() })
		}
		item("menu_book", "Define", "Look up the selected word's definition", ed.defineSelection)
		item("search", "Search", "Web search for the selected text", ed.searchSelection)
		// openLinkPanel already works either way (prefills the label
		// from the selection when there is one, starts blank when
		// there isn't -- its own doc comment) -- only the label/title
		// here change with HasSelection(), the same Resolve/Reopen
		// state-dependent-label shape this file's own comment items
		// above already use, so this reads as "Add Link" alongside Add
		// Comment when there's text to attach it to.
		linkLabel, linkTitle := "Insert Link", "Insert a new link"
		if ed.doc.HasSelection() {
			linkLabel, linkTitle = "Add Link", "Add a link on the selected text"
		}
		item("link", linkLabel, linkTitle, ed.openLinkPanel)
		// Add Anchor (anchor.go, task: link/anchor preview): the only
		// way to create an in-document link *target* -- needs a real
		// selection to anchor to (AddAnchor's own no-op-without-one
		// guard, the same shape Add Comment just above takes), and
		// mutates the document, so Edit-mode only.
		if !ed.viewMode && ed.doc.HasSelection() {
			// Reuses bookmark_add's own glyph (already in the vendored
			// Material Symbols subset, fonts.css's own doc comment) --
			// "Mark for Index…" above already reuses it for an
			// unrelated action too, the same "delete" icon several
			// distinct Delete-ish items in this file already share
			// (Delete Image/Row/Column/Comment/Clear) rather than
			// needing a new, unsubsetted glyph fetched and vendored
			// just for this one item.
			item("bookmark_add", "Add Anchor", "Mark the selected text as a link target other links in this document can point to", func() {
				ed.doc.AddAnchor()
				ed.redraw()
				ed.save()
			})
		}
		item("delete", "Clear", "Delete the selection", ed.clearSelection)
		if !ed.viewMode {
			item("translate", "Translate", "Open Google Translate for the selected text", ed.translateSelection)
			// Task #87's own back-of-book index: needs a real selection
			// to anchor to, so it's gated the same Edit-mode-and-has-a-
			// selection way Add Comment is just above.
			if ed.doc.HasSelection() {
				item("bookmark_add", "Mark for Index…", "Add this selection to the document's own back-of-book index", ed.markSelectionForIndex)
			}
		}
	}

	root.AppendChild(menu)

	// Clamp the menu fully inside the viewport: task #158 added two
	// more items to the image submenu, which was already tall enough
	// to push a menu opened near the canvas's own bottom edge past the
	// window's bottom with no way to reach the last item(s) at all --
	// a real, general positioning gap this menu never guarded against
	// before, not specific to that one submenu. Measured only after
	// appending, since the menu's own height/width depend on how many
	// items it actually ended up with.
	rect := menu.BoundingRect()
	win := browser.Window()
	left, top := x, y
	if overflowX := rect.Right - float64(win.InnerWidth()); overflowX > 0 {
		left -= overflowX
	}
	if overflowY := rect.Bottom - float64(win.InnerHeight()); overflowY > 0 {
		top -= overflowY
	}
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	if left != x || top != y {
		menu.SetAttribute("style", fmt.Sprintf("left: %.0fpx; top: %.0fpx;", left, top))
	}
}

// closeCanvasContextMenu hides the menu.
func (ed *editor) closeCanvasContextMenu() {
	ed.element("canvas-contextmenu").SetInnerHTML("")
}

// openLinkURL opens href in a new tab -- the context menu's own Open
// Link action, the first way to actually follow a link anywhere in
// this app (the hover preview only ever shows the href as text).
// window.open has no gojiberry wrapper (a browser-only API, like the
// Blob calls export.go/plugin.go already reach js.Global() for
// directly), hence the raw syscall/js call rather than a domrt/html
// method.
func openLinkURL(href string) {
	js.Global().Call("open", href, "_blank", "noopener")
}
