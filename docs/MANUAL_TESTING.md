# Manual testing

Task #122. A human-walkable checklist for exercising OnDesign feature
by feature in a real browser, plus feature *combinations* worth
testing together -- distinct from [TESTING.md](TESTING.md), which
documents the automated `go test`/Playwright coverage. Automated tests
catch regressions in what they already assert; this document is for
the things that are genuinely easier (or only practical) to judge by
eye -- does a hover tooltip look right, does a drag feel responsive,
does exported PDF actually look like the document, is a real Ollama/
Piper/whisper response usable, and so on -- and for giving a release
candidate one linear pass before calling it done, the same role a
release checklist plays on any product.

Each section is a short numbered walkthrough with an expected result,
not a line-by-line enumeration of every task on the tracker -- several
related tasks share one walkthrough (e.g. Find & Replace's plain/
regex/scoped-to-selection modes are one section, not three). Check a
box, move to the next; if something doesn't match the expected
result, that's a bug, not a documentation gap.

Setup: `make run` from `editor/` (see the top-level README), or
`docker compose -f docker-compose.yml up --build` from this repo's
parent directory for the full stack including the optional backends
(translate/grammar-LLM/voice/sync/remote storage) -- several sections
below need one of those actually configured and reachable to test for
real, not just mocked.

## Text editing and formatting

- [ ] Type, select with mouse drag and Shift+arrows, cut/copy/paste
      (including pasting a URL over a selection -- it should become a
      link) and undo/redo a burst of typing as one coalesced step.
- [ ] Bold/Italic/Underline/Strikethrough/Superscript/Subscript via
      toolbar and their own keyboard shortcuts; Clear Formatting
      resets a selection to plain text.
- [ ] Title Case / Sentence case / UPPERCASE / lowercase transforms on
      a multi-word selection.
- [ ] Left/right/center/justify alignment; left indent and right
      indent (separately) increase/decrease.
- [ ] Bullet and numbered lists; Tab/Shift+Tab to change nesting
      level; the Bullet List panel's own per-level symbol/indent
      customization.
- [ ] Markdown shortcuts: `# `/`## `/`### ` for headings, `- `/`* `
      for bullets, `1. ` for a numbered list, `> ` for a quote,
      ` ``` ` for a code block, `[label](url)` for a link,
      `| a | b |` for a table, `x^2^`/`x_2_` for superscript/subscript.
- [ ] Multi-cursor: convert a selection to cursors at end of
      line/paragraph, Select All Occurrences, add the next occurrence
      one at a time -- type once, confirm every cursor receives it.
- [ ] Copy Formatting (Format Painter): click a formatted selection,
      then drag-select unformatted text and confirm the formatting
      applies.

## Layout and pages

- [ ] Letter/A4/Custom page size; Pageless (continuous scroll) toggle.
- [ ] 1/2/3/4/2+1/1+2 column layouts and column gap; a column break
      mid-paragraph.
- [ ] Zoom: Fit Width, Fit Height, 100%, 50%.
- [ ] Named styles (Normal/Title/Subtitle/Heading 1-6) apply and
      resolve visually; the Style Editor creates a new custom style
      and it appears in the picker.
- [ ] Font family/size pickers, including searching the font picker
      and picking a non-default family.
- [ ] Design mode: drag/resize a frame, drag a corner vertex, and
      Explode a frame into 4; confirm Design mode is unavailable in
      Pageless view.
- [ ] Page margins editor changes take visual effect; View Margins
      toggle shows/hides the guide line.
- [ ] Page numbers, header, and footer via the Page Elements panel.
- [ ] Hyphenation: select a long word that doesn't fit its row via the
      canvas context menu's Hyphenate action, confirm a soft hyphen
      break appears only where needed.

## Images

- [ ] Insert via toolbar file picker, paste from clipboard, and
      drag-drop onto the canvas.
- [ ] Float left/right/center; box wrap vs. contour wrap around a
      transparent-background image.
- [ ] Crop and rotate from the canvas context menu.
- [ ] Caption/legend field; Strip image metadata setting actually
      removes EXIF/GPS data (verify by inspecting the inserted data
      URL or a re-exported file).
- [ ] "Edit with external editor" round-trip (opens the OS's default
      image editor, re-imports on save).

## Tables

- [ ] Insert a table, add/remove rows and columns, resize a column by
      dragging its border.
- [ ] Table color scheme presets.
- [ ] A table cell wraps text correctly at its own column width.

## Find, replace, and navigation

- [ ] Plain find (case-insensitive by default), Next/Prev with wraparound,
      Match Case, Whole Word.
- [ ] Regex mode: Whole Word disables itself while Regex is on; an
      invalid pattern shows a compile error, not a crash.
- [ ] Find in Selection scopes matches to the current selection only.
- [ ] Replace (one match) and Replace All.
- [ ] Document Outline panel lists headings and jumps to one on click.
- [ ] Table of Contents and Index generation (File menu) produce
      correctly leader-dotted, page-numbered output.

## Spelling, grammar, and language

- [ ] Misspelled-word red squiggle; right-click suggestions apply and
      Add to Dictionary persists a custom word.
- [ ] Switch spell-check language (Language panel) among English/
      Spanish/French/German; confirm the dictionary actually reloads
      (misspellings from the old language stop being flagged).
- [ ] Grammar check's blue squiggle for a repeated word, extra spaces,
      and a missing capital after `.`/`!`/`?`; each has a working
      inline "Fix" in the context menu.
- [ ] Automatic language detection: save a document written in a
      non-English supported language, switch to a new blank document,
      then reopen it via the Document Manager -- confirm the
      language-mismatch prompt appears and accepting it switches
      `Spell check language`.
- [ ] With a real local Ollama server configured (`GrammarBackendURL`,
      `scripts/start-ollama.sh`): type a context-dependent grammar
      mistake the offline rules can't catch (e.g. subject-verb
      disagreement) and confirm it gets flagged after the debounce.
- [ ] Dedicated Spelling & Grammar panel: filter tabs (All/Spelling/
      Grammar), click-to-jump, and inline Fix from the panel itself.
- [ ] Hover tooltip over a flagged word/span shows the suggestion;
      Tab with the cursor on a flagged word applies it.
- [ ] Translate a selection with a real backend configured
      (`TranslateBackendURL`) -- confirm it's replaced in place, not
      just opened in a new tab (that's the no-backend fallback).

## Voice

- [ ] With a real Piper-backed `voiceserver` configured
      (`VoiceBackendURL`): Read Aloud speaks the current selection, or
      the whole document with nothing selected; clicking again mid-
      playback stops it cleanly.
- [ ] With no Voice backend configured: clicking Read Aloud or Dictate
      explains why instead of silently doing nothing.
- [ ] With a real whisper.cpp-backed `voiceserver` configured: Dictate,
      speak a sentence, click Dictate again, and confirm the
      transcribed text lands at the cursor.

## Collaboration and review

- [ ] Add a comment on a selection, resolve it, reopen it, delete it;
      the Comments panel's filter tabs (To Me/All/Resolved/Open).
- [ ] @mention a collaborator by email in a comment and confirm the
      notification path fires (check the configured email backend, or
      its logs in a dev setup).
- [ ] Hover a commented span for the preview tooltip; click it to open
      the full comment.
- [ ] Live sync: open the same `?sync=` URL in two browser profiles,
      edit in both, confirm both converge to the same text with no
      lost keystrokes.
- [ ] Collaborator presence: with two sessions open against the same
      sync session, confirm each sees the other's live cursor and
      name.
- [ ] Share a document with Owner/Editor/Viewer permission levels from
      a second account and confirm each permission level's own
      allowed actions.

## Document lifecycle and storage

- [ ] Document Manager: list, open, duplicate, delete, and context-
      menu actions; long-press to multiselect on a touch-emulated
      viewport.
- [ ] New from Template: each of the four built-in templates (Meeting
      Notes, Resume, Business Letter, Project Report) starts a real
      structured document, not a blank one.
- [ ] Save Version Now with a label, view version history, Restore an
      older version, Delete a version.
- [ ] Switch Storage backend (Settings) among LocalStorage/IndexedDB/
      Remote and confirm a save under one backend is actually readable
      after switching to it (not just present under the old one).
- [ ] **Save-error fallback (task #161):** with Remote configured
      against an unreachable/wrong URL, type something and confirm
      `#save-status` shows "Not saved -- using local backup" (not
      "Saved"), then fix the URL and confirm it recovers to "Saved" on
      its own within a few seconds, with no further typing needed.
- [ ] Command History panel shows a description + timestamp per action
      and stays accurate after several undos/redos.

## Export, print, and forms

- [ ] Export to PDF, Markdown, TXT, RTF, DOCX, HTML, and EPUB; open
      each in its own real reader/viewer (not just re-import into
      OnDesign) and confirm formatting, images, and tables survive.
- [ ] Print… opens a correctly paginated PDF in a new tab, matching
      the document's real page geometry (not whatever's on screen).
- [ ] Insert each form field type (text/number/checkbox/select/number
      range); Form Fill mode lets you fill them in without editing the
      surrounding document; values persist.
- [ ] Digital signature: sign a document and confirm the signature
      panel reflects it; tampering with signed content invalidates it.
- [ ] Insert a formula (or type `$$ ` at the start of a line) and
      confirm it renders.

## Accessibility, keyboard, and settings

- [ ] Screen reader smoke test (VoiceOver/NVDA): move the cursor and
      confirm the announcement in `#a11y-live` matches what's
      actually at the cursor.
- [ ] Tab through the toolbar and confirm every icon-only button has
      an audible, correct accessible name.
- [ ] Keyboard Shortcuts reference panel lists the real, current
      bindings.
- [ ] Configurable key bindings: rebind a shortcut and confirm the new
      one works and the old one no longer does.
- [ ] Dark theme toggle, autosave interval change, default page size
      change -- each takes effect immediately and survives a reload.
- [ ] Right-click context menu's own Edit-mode vs. View-mode item set
      (toggle View mode and confirm mutating items disappear/disable).

## Plugins and scripting

- [ ] Load a real plugin file via the Plugins panel; confirm it can
      call `OnDesign.insertText`/`findReplace` and that the Worker
      genuinely has no `window`/`document` access (sandboxed).
- [ ] Unload a plugin and confirm its registered commands disappear
      from the panel.

## Feature combinations worth testing together

Individually-passing features can still misbehave in combination.
These are the pairings most likely to actually interact:

- [ ] **Multi-column + floated image with contour wrap + a page
      break** landing mid-image -- confirm the wrap shape and column
      flow both stay correct across the break.
- [ ] **Spell/grammar squiggles + track-changes-style comments on the
      same span** -- both should render (two distinct squiggle colors
      plus a comment highlight) without one hiding the other.
- [ ] **Templates + Dictation** -- start from a template, then dictate
      additional content into it; confirm the template's own styles
      apply to the newly-inserted text too, not just plain paragraphs.
- [ ] **Tables + named styles + DOCX export** -- style a table's own
      cell text with a named style, export to DOCX, and open in a real
      word processor to confirm the style survived the round trip.
- [ ] **Live sync + comments** -- add a comment in one synced tab and
      confirm it appears in the other without a manual reload.
- [ ] **Storage backend switch mid-session while a save is in
      flight** -- start typing, immediately switch Settings -> Storage
      backend before the debounce fires, and confirm the pending save
      lands under the newly-selected backend, not the old one (or, at
      minimum, doesn't silently disappear).
- [ ] **Language detection + a document already using a configured
      LLM grammar backend** -- switching language mid-session should
      re-check grammar against the new language's own text, not leave
      stale issues from the old one on screen.
- [ ] **Form Fill mode + View mode** -- confirm Form Fill mode's own
      field-click behavior still works correctly while View mode's
      general "no editing" gate is also active.
- [ ] **Print + custom margins + page numbers** -- confirm the printed
      PDF's own margins and page numbers match what the on-screen
      Margins/Page Elements panels show, not the page-size defaults.
- [ ] **Undo across a multi-step operation** (e.g. Insert Table then
      immediately type into a cell) -- confirm Undo unwinds in the
      same coalesced-group shape a fast-typing burst does, not one
      keystroke/table-cell edit at a time.
