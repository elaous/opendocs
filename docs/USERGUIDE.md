# User Guide

A tour of OnDesign for people using the app, not developing it — see
[ARCHITECTURE.md](ARCHITECTURE.md) instead for a file-by-file
walkthrough of how it's built. Screenshots below are real, captured
against a running build (`editor/e2e/screenshots.ts` — a one-off
capture pass, not a test; see that file's own doc comment to
regenerate them after a UI change).

This is a v1 cut through a large surface: the major feature areas
below, each with at least one real screenshot, rather than one
screenshot per every single toolbar button. [ROADMAP.md](ROADMAP.md)
and [CHANGELOG.md](CHANGELOG.md) between them cover everything in
more depth, including the features not pictured here.

## Getting started

OnDesign is a canvas-rendered, block-based document editor —
Notion/Google Docs-style writing, with a design/layout layer on top.
Click into the page to place the cursor, then type. There's no
`contenteditable` or `<textarea>` anywhere: everything you see below
the toolbar is drawn directly to a `<canvas>`, the same way Google
Docs' own editor works, which is what makes precise page layout
(margins, columns, frames, exact pagination) possible at all.

![The editor on a fresh document, with its own toolbar and a short getting-started paragraph.](images/userguide/01-overview.png)

Markdown-style shortcuts work at the start of a line, the same
convention Notion and Google Docs use: `# `, `## `, `### ` for
headings, `- ` or `* ` for a bullet list, `1. ` for a numbered list,
`> ` for a quote, and `` ``` `` for a code block.

## Writing & formatting

Select text and use the toolbar, or the usual keyboard shortcuts —
Ctrl/Cmd+B/I/U for Bold/Italic/Underline, Ctrl/Cmd+. for Superscript,
Ctrl/Cmd+Shift+U/L to upper/lowercase a selection, and more (Help >
Keyboard Shortcuts has the full table, see below).

![A sentence with a bold selection, the Bold toolbar button active.](images/userguide/02-text-formatting.png)

Paragraph-level formatting (alignment, indent, space before, first
-line indent) lives in the same toolbar row; column layout is its
own picker further along it (1/2/3/4 even columns, or the asymmetric
2+1/1+2 splits) — see [Page layout & design](#page-layout--design)
below.

## The File menu

New documents, templates, snippets, import/export, sharing, version
history, and more all live under the File menu (the document-icon
button at the toolbar's own far left).

![The File menu open: New Document, New from Template, Insert Snippet, Import, Open Documents, Version History, Signatures, Table of Contents, Index, Print, Duplicate, Share, Language, Account, and an Export submenu.](images/userguide/03-file-menu.png)

Export supports seven formats plus real Braille transcription (task
#180, routed through a configured `brailleserver` backend rather
than a plain synchronous export — see
[CHANGELOG.md](CHANGELOG.md) for why):

![The Export submenu: Markdown, Text, HTML, RTF, EPUB, PDF, Word, and Braille (.brf).](images/userguide/04-file-menu-export-submenu.png)

### Starting from a template

**New from Template…** opens a short list of built-in starting
points (Meeting Notes, Resume, Business Letter, Project Report) —
picking one starts a brand new document pre-filled with that
template's own heading/bullet structure.

![The New from Template panel listing four built-in templates.](images/userguide/05-templates-panel.png)

### Inserting a snippet

**Insert Snippet…** is the same idea for content instead of a whole
document: a short list of built-in, reusable blocks — dictionary
entries, APA/MLA bibliography citations, a numbered reference, a
block quote — inserted at wherever your cursor already is, grouped
by category.

![The Insert Snippet panel, five built-ins grouped under Dictionary/Bibliography/Reference/Quote category headings.](images/userguide/06-snippets-panel.png)

## Structural content

### Tables

The toolbar's table button opens a rows/columns prompt; Tab moves
forward through cells (wrapping row to row, and appending a new row
from the last cell), Shift+Tab moves backward, and Enter inside a
cell is a soft line break rather than leaving the table.

![A 2×3 table filled in with sample RPG character data.](images/userguide/07-table.png)

### Formulas

Formulas need no dialog at all — the toolbar button (or typing
`$$ ` at the start of a line) just turns the current line into its
own visually distinct block; the formula's own text is typed
straight into it.

![A formula block reading "E = mc^2" under an ordinary paragraph.](images/userguide/08-formula.png)

Images, forms fields, links, and horizontal-rule-style structural
content all work similarly — see ARCHITECTURE.md's own
`feature-panels.md` for the full list.

## Styles

Named paragraph and character styles (Title, Subtitle, Heading 1–6,
and any custom ones) apply from the Style dropdown in the toolbar:

![The Chapter One heading, selected, with the toolbar's Style dropdown set to Heading 1.](images/userguide/09-named-style-applied.png)

The Style Editor (the pencil-and-paper icon next to the Style
dropdown) is where those styles themselves get authored or edited —
bold/italic/underline, font, size and line-height multipliers, and
spacing, with Save/Delete per style:

![The Style Editor: a list of existing styles on the left, an edit form (bold/italic/underline, font, size, spacing) on the right.](images/userguide/10-style-editor.png)

## Page layout & design

The column-layout picker in the toolbar switches the current block
onto 1, 2, 3, or 4 even columns, or an asymmetric 2+1/1+2 split —
here, a document mid-way through a 2+1 layout:

![A document set to a 2+1 asymmetric column layout, showing the wider left column and narrower right column.](images/userguide/11-columns.png)

Page size (Letter/A4/Custom), margins, pageless view, zoom, and a
Design-mode toggle for frame-based multi-column layouts (drag/resize
handles on real frame boxes, not just automatic reflow) are all
further along the same toolbar row.

## Collaboration & review

Select some text and use the comment-bubble toolbar button to attach
a comment to it; the Comments panel lists every comment on the
document, filterable by All/To Me/Open/Resolved:

![The Comments panel showing one open comment on "This paragraph has a comment attached to it," with the commented text itself highlighted behind the panel.](images/userguide/12-comments-panel.png)

Track changes, revision history (File menu > Version History…),
live collaborator presence, and digital signatures (File menu >
Signatures…) round out the collaboration surface — see
ARCHITECTURE.md's own `collaboration.md` for the full list.

## Document management

File menu > Open Documents… lists every saved document as its own
card — search, sort, tag-filter, duplicate, and a right-click context
menu for more actions:

![The Documents panel: a search box, sort/tag-filter dropdowns, a New Document button, and one saved document card ("Untitled", 771 B).](images/userguide/13-document-manager.png)

File menu > Share… generates a link-based share, with an Owner/
Editor/Viewer permission picker — but only once a remote storage
backend is actually configured (Settings > Storage backend); with
the default local-only storage, it explains that plainly instead of
pretending to share something that can't leave the browser:

![The Share panel in its unavailable state: "Switch to a Remote server in Settings to share this document by link."](images/userguide/14-share-panel.png)

## Finding things

Ctrl/Cmd+F opens Find & Replace: search-as-you-type highlighting,
Next/Previous (wrapping), Replace/Replace All, and Match Case/Whole
Word/Regex/Find-in-Selection toggle buttons.

![The Find & Replace panel searching for "fox," with match count and navigation controls.](images/userguide/15-find-replace.png)

## Spelling & grammar

The spell/grammar toolbar button opens a panel of flagged issues,
filterable by All/Spelling/Grammar (shown here with a clean
document, so its own real empty state: "No spelling or grammar
issues found" — the same "don't just show a blank panel" posture the
font picker's own empty state takes); real issues get an inline
squiggle underline drawn directly under the flagged text on the
canvas itself, in addition to their own panel entry.

![The Spell/Grammar panel: filter tabs (All/Spelling/Grammar) above its own empty state, "No spelling or grammar issues found."](images/userguide/16-spellgrammar-panel.png)

Grammar checking (and, optionally, translation and read-aloud/
dictation) route through a configured external backend URL — see
Settings below — with nothing sent anywhere until one is actually
set.

## Outline / navigator

Every heading in the document shows up in the Outline panel, nested
by level, click-to-jump:

![The Outline panel listing "Introduction" (Heading 1) with "Background" nested under it (Heading 2).](images/userguide/17-outline-panel.png)

Table of Contents and back-of-book Index (File menu > Insert Table
of Contents / Insert Index) generate real content from the
document's own headings and marked terms, rather than a live
navigation-only view like the Outline panel.

## Accessibility

Screen-reader support (a parallel, always-current plain-text DOM
region alongside the canvas), configurable key bindings, a
Braille-display-friendly navigable text surface (task #179), and
real Braille embossing export (task #180, the `.brf` export shown
above) are all covered in more depth in ARCHITECTURE.md's own
`feature-panels.md` and CHANGELOG.md's own task write-ups.

The toolbar's keyboard-icon button opens a reference table of every
bound shortcut — task #125's own configurable key bindings, not just
a static list: each row has its own Change button to rebind it, plus
a Reset to Defaults, and a further "Other Shortcuts (not rebindable)"
section below it for shortcuts with no single binding to remap (word
-jump, Alt+Click multi-cursor, the Markdown-shortcut conventions like
`# `/`- `/`> `, and the like).

![The Keyboard Shortcuts panel: a rebindable table of commands and their key bindings, each with a Change button.](images/userguide/19-shortcuts-panel.png)

## Configuration

The Settings panel (the gear icon) covers autosave interval, default
page size and bullet symbol, the storage backend, and every optional
external-backend URL this app can use — translation, grammar
checking, voice, telemetry, and Braille transcription — each empty
and inert by default, opt-in only once a URL is actually configured.
Nothing here phones home unless you point it somewhere yourself; see
[PRIVACY.md](PRIVACY.md) for the fuller accounting.

![The Settings panel: autosave interval, default page size/bullet, storage backend, and backend URL fields for translate/grammar/voice/telemetry/Braille.](images/userguide/18-settings-panel.png)

## Where to go next

- [ARCHITECTURE.md](ARCHITECTURE.md) — how this is actually built,
  file by file, for anyone extending it.
- [ROADMAP.md](ROADMAP.md) — what's still open, and why.
- [CHANGELOG.md](CHANGELOG.md) — the full write-up behind every
  feature mentioned above, including the tradeoffs and bugs found
  along the way.
- [MANUAL_TESTING.md](MANUAL_TESTING.md) — a human-walkable checklist
  covering everything easier to judge by eye than to assert on in a
  test.
