# Splitting the `ui` struct by feature

Status of the first design: **approved 2026-12-18** (#155; PLAN.md, Phase 6, step 3); each addendum below states its own status. An Opus review of the first draft (PR #155) changed this version.

`ui` (`cmd/opendocs/main.go:58`) is the state struct of package `main`, about 100 field lines. Measured on 2026-12-18 with `graphify update .` on `main`: **degree 252, betweenness about 0.124** (sampled). The 287 and 0.127 in `docs/plans/graph-findings.md` come from an older graph that still held files since moved out of the package. This document lists, for each feature, what moves and which narrow dependency its type takes.

## How this was measured

- The graph: `graphify update .` rebuilds `graphify-out/` (tracked in git; see "Per pull request"). The 252 edges include a few from documents that name `ui`, so each pull request records the number as the report gives it and MUST NOT compare it with a number from another build of the graph.
- The functions: a `go/ast` scan of `cmd/opendocs` (both build-tag variants of each file) listed every function with a `*ui` receiver or a `ui` parameter, and the `ui` fields and methods it uses. It matches names, not types. Each pull request MUST re-check its own moves with the compiler.

187 functions touch `ui`. The six features hold 68 of them.

## The edges of `ui`, by file

| Feature | Edges of `ui` in its files | Functions that move |
| --- | --- | --- |
| add-ons | 1 | 1 |
| speech | 2 (with `readhost.go`, which stays) | 1 |
| encryption | 5 | 5 |
| images | 18 | 15 |
| preferences | 24 | 23 |
| forms | 26 | 22 |
| **the six** | **76 of 252** | 68 |

Each split also adds one field to `ui` (the feature type), so the six splits remove about 76 edges and add 6: **`ui` ends near 182, not below 150.** The files with the next most edges are `extras.go` (18), `searchall.go` (9), `folder.go` (9), `complete.go` (8), `ghost.go` (8), `spellpanel.go` (7) and `locks.go` (6). Moving `extras.go`, `searchall.go` and `folder.go` as well (36 edges) would bring it to about 146.

`ui` would still hold collaboration, comments, spelling, the print layout and more after the six splits, which is more than the shell state of PLAN.md ("menu, tab, title, current document").

## Cross-feature edges and the order

An edge here is a `ui` field the feature shares with the rest of `ui`, a method of another feature it calls, or a method of its own that code outside it calls. Counted by the scan, then corrected by the review:

| Feature | Shared fields | Calls out | Called from outside | Other readers of its fields |
| --- | --- | --- | --- | --- |
| add-ons | 0 (`tab` is only assigned) | `announce` | 0 | none |
| images | `tab` | `announce`, `claim` | `insertBytes` (`diagram.go:180`, the map form) | none |
| speech | `docLang`, `title` | none | `speech` read in `complete.go:96` | none |
| forms | `enc`, `stateRef`, `title`, `hold` | `announce`, `claim`, `refreshBusy` | `wireForms`, `formsMenuItem`, `formsTab`, `formsPanel` | `hold` in `locks.go` |
| preferences | `enc`, `themeLib` (20 uses) | `announce` | 8 (`afterSync`, `configTick`, `fontSections`, `isStoredFont`, `noteTyping`, `pushPrefs`, `shareNodes`, `shareTheme`), `prefsMenu` | `typingMsg`, `typingN`, `catalog`, `fontLog` in the shell |
| encryption | `saver` | none | `encPanel`, `encPeopleOrNone`, `keyListNodes`, `keyListImportNodes`, `watchEncConfig`, and more below | `enc` in `main.go` (17), `main_live.go`, `searchall.go`, `serverstore_js.go`, `configsync.go`, `formlock.go` |

The order of the pull requests: **add-ons, images, speech, forms, preferences, encryption.** Encryption comes last because six other files read `enc`.

## The pattern

Each feature gets a type in package `main`, in `cmd/opendocs/<feature>_ui.go`, held by `ui` in one pointer field named like the type (`imagesUI *imagesUI`, `formsUI *formsUI`). A field named `forms` would clash with the one `formsHolder` promotes onto `ui`.

```go
type imagesUI struct {
	deps imagesDeps
	// the feature's own fields move here
}

type imagesDeps struct {
	Announce func(string)
	// only what this feature calls
}
```

Construction rules (the first draft left these out):

1. Each feature type MUST be built right after `u := &ui{...}` (`main.go:179`), and the field MUST be a pointer with pointer receivers, so a method value bound early (`u.speech.Key = u.speechKeyFor`, the `themeLib.Host` functions, `KeyList`) does not capture a copy.
2. Every dependency MUST be a closure that reads `u` when it is called, never a value copied when the type is built. Many values are assigned late: `renderUI` (declared `main.go:213`, assigned at `:498`), `u.enc` (`:373`), `u.clearEditor` (`:337`), `u.saver` (`:406`), `u.stateRef` (`:1152`). `enc.PanelHost.Session` already does this for `saver`. A state dependency MUST be a getter, because `stateRef` is nil until `main.go:1152`.
3. A feature type MUST NOT reference another feature type; the shell passes a function. Package `main` has no import boundary, so the rule is checked in review.
4. Methods keep their bodies. Only the receiver and the way a field is reached change.
5. A pull request MUST NOT change behaviour, an exported name, a DOM id, a stored key, the `#state` JSON keys (`main.go:1098-1103` and the e2e tests read `encryption`, `fontLog` and `usage`), or a test.
6. The order of calls MUST stay: `configTick` first in `renderUI` (`main.go:499`), and `wireForms`, `wireTables`, `refreshBusy` in `renderCanvas` (`main.go:276-278`).
7. The build-tagged variants (`forms_off.go`, `forms_submit_off.go`, `map_off.go`) MUST provide every name the shell calls (for forms, all four of `wireForms`, `formsMenuItem`, `formsTab` and `formsPanel`), and the deps types MUST live in the tagged file that reads them, so the `unused` linter passes in every tag set. `make lint` covers all tag sets (`Makefile:31-40`); CI lint is the check where the local Go version is too old.

## Per feature

### 1. Add-ons

- Moves: `addonsPanel`. The state is already the package variable `addonsState`.
- Dependency: `Announce`, `SetTab`. This is the proof of the pattern and removes about one edge.

### 2. Images

- Fields: `imageLegend`, `imageMsg`, `imgFind`, `media`, `imageFocus`, `imageFocusAt`, `imageDraft`, `imageDraftBy`, and `mapHolder`. `map_off.go:17` assigns `u.mapHolder = mapHolder{}`; that line MUST be rewritten with the move.
- Functions: `insertImage`, `insertBytes`, `placeImage`, `imagesPanel`, `hintControls`, `imageSearchSection`, `searchImages`, `insertFound`, `insertMedia`, `insertMediaWithoutText`, `mediaSections`, `draftWithAddon`, `draftFor`, `mapSection`.
- Dependency: `Announce`, `Claim`, `SetTab`. `diagram.go` calls `u.imagesUI.InsertBytes`.

### 3. Speech

- Speech here means the Speech tab: the `speech *speech.UI` field (built `main.go:463`, `Key` set at `:464`), the panel's `speech.Host` (`main.go:686`) and `speechKeyFor` (`speechkey.go`), which only serves speech. `complete.go:96` reads `u.speech`, and its nil check MUST stay.
- `readHost` is not part of it: it serves read aloud (`readaloud.ReadMenu`, `VoicesPanel`, `ReadBar`) and already returns the narrow `readaloud.Host`. It stays in the shell for now.
- Dependency: `Enc` (a getter, for `speechKeyFor`), `DocLang`, `Title`.

### 4. Forms

- Fields: the forms holder (`forms`, `cell`). `hold` (the object this person is changing) stays in `ui`: `locks.go` reads it too.
- Functions: all of `forms.go`, `forms_submit.go` and `formlock.go`, except `formsTab`, which is `tabButton(u, ...)` and stays in the shell. `release` (`forms.go:592`) moves with forms and gets `Hold` and `RefreshBusy` dependencies; moving it to `locks.go` would leave it unused in the default build.
- Dependency: `Announce`, `Claim`, `Hold`, `RefreshBusy`, `State` (a getter), `Enc` (a getter), `SetTab`, `Title`.
- The `exp_forms` and `exp_forms_submit` tag sets MUST keep compiling (rule 7). `forms_submit_off.go` already holds `var _ = formsState{}.submitTo` for the same reason.

### 5. Preferences

- Fields: `prefsQuery`, `cfgx`, `typing`, `typingTimer`. `typingMsg` and `typingN` are read by the shell (`main.go:930`) and stay. `u.cfgx.afterFont` is set from `main.go:496`.
- Functions: `prefsettings.go`, `typing.go` and `configsync.go` (23).
- Dependency: `Announce`, `Enc`, `SetTab`, and `ThemeLib func() *themes.Library`, because `configsync.go` uses `themeLib` 20 times and it stays in `ui` until the theme code moves.
- `catalog` and `fontLog` are font-library state that the shell's font picker and `#state` also read (`main.go:188,223,867,884,1103`). They stay in `ui` (see the open questions).

### 6. Encryption

- Fields: `enc`. `clearEditor` stays in `ui`: its body closes the document (it clears `title`, `find`, `spell`, `lang`, `drafts` and the caches, `main.go:337-349`), and it is assigned before `enc` exists. It is passed in as `ClearEditor`, as `enc.PanelHost` already does.
- Functions: `keyListNodes`, `keyListImportNodes`, `encPanel`, `watchEncConfig`, `encPeopleOrNone`, and four the first draft missed: `publishEncState` (`main_live.go`), `searchKeyFor` (`searchall.go`), `applyServerTarget` and `syncServerTarget` (`serverstore_js.go`). `locationNodes(u.enc)` (`main.go:386`) stays, with its caller. `encscope.go`, `encsheet.go` and `encwrap.go` stay browser-bound: they are the glue to `internal/enc` and have no native build.
- Dependency: `Saver` (a getter), `ClearEditor`, `Announce`. The other readers of `enc` (`main.go`, `main_live.go`, `searchall.go`, `serverstore_js.go`, `configsync.go`, `formlock.go`) go through `u.encUI`.

## Per pull request

1. Create the feature file and type; move the fields and the functions; change the call sites.
2. `make vet test`, `make lint` (CI lint if the local Go version is too old), and the browser tests that cover the feature, through `scripts/targeted-tests.sh`.
3. `graphify update .`, then read `ui`'s degree and betweenness from `graphify-out/GRAPH_REPORT.md` and record them, with the number before the split, in the pull request description. `graphify-out/` is tracked, so the update dirties it: a split pull request MUST restore it with `git checkout -- graphify-out` before committing; only a release pull request refreshes it.
4. A fresh subagent reviews the pull request, as in `PLAN.md`.

After the second split, the steps become a skill in `.claude/skills` with a script for the deterministic steps (the scan, the graph numbers), as `extract-package` does.

## Open questions for approval

1. **Target.** Keep the six as scoped and add `extras.go`, `searchall.go` and `folder.go` as a second set once the numbers confirm the estimate (recommended), or put them in the first set now?
2. **Graph numbers.** `CLAUDE.md` says a committed `graph.json` is expected to change on every build; split pull requests keep graphify output local and the release pull request commits it (`PLAN.md` Phase 7 step 7). Confirm that each split pull request restores `graphify-out/`, and whether `PLAN.md` and `docs/plans/graph-findings.md` should be corrected to 252 and 0.124.
3. **Read aloud.** Leave `readHost` in the shell (recommended), or make read aloud a seventh feature?
4. **Fonts and themes.** `catalog`, `fontLog` and `themeLib` stay in `ui` for now. Move them later with the theme and font code, or with preferences?
5. **Add-ons first.** It removes about one edge. Keep it first as the proof of the pattern (recommended), or start with images?
6. **`hold`.** It stays in `ui` until `locks.go` is split, which is in no set yet.

## Addendum: the second set

Status: **approved 2026-12-18** (stopping rule: once a split measures below 150, the maintainer is asked before each further split; betweenness is recorded and a rise alone is not a reason to stop; `away.go` stays with `collabUI`; `shareUI` takes the single `Enc` getter). An Opus review of the first draft (PR #165) changed this version.

The six features are split, and `searchall.go` and `folder.go` are done; `ui` reads degree 169 and betweenness 0.082, against a target below 150. What is left is not a file but four groups of code in `extras.go`, `serverstore_js.go`, `away.go` and `a11ymirror.go`. This addendum follows the pattern above. Its exceptions are named. Line numbers are those of `main` on 2026-12-18; the earlier line numbers in this document are stale and a pull request MUST NOT rely on them. None of the four files has a build-tagged variant, so rule 7 does not apply, and each new `*_ui.go` file MUST start with `//go:build js && wasm`.

### How the groups were found

Each function of the four files was scanned with `.claude/skills/split-ui-feature/scripts/scan.go`. "Pairs" are the (function, `ui` member) pairs of the group's functions, a rough measure of the edges a split can remove; "outside call sites" are the places outside the group that call into it (the cross-feature edges). The earlier splits removed between 0.3 and 1 edge per pair once the dependency closures in `main()` were counted back in, so the estimates are ranges. Each pull request MUST record the measured numbers.

| Group | Type | Pairs | Outside call sites | `ui` degree after it, at 0.3 / 0.6 edges per pair |
|---|---|---|---|---|
| Check tab and gated export | `checkUI` | 8 | 3 | about 167 / 164 |
| Reading copy (accessibility mirror) | `a11yUI` | 12 | 8 | about 163 / 157 |
| Share link and server target | `shareUI` | 20 | 8 | about 157 / 145 |
| Collaboration notices | `collabUI` | 30 | 9 | about 148 / about 127 |

The order is by outside call sites, fewest first. At the low rate the four splits together reach about 148, so the target is met only after `collabUI`, if at all; at the high rate `shareUI` already reads below 150. The splits MUST run in this order, and the maintainer MUST be asked after each whether to continue once a measurement reads below 150. If it still reads 150 or more after `collabUI`, the work stops there and the remaining options (for example `hold` with `locks.go`, or `readHost`) go to the maintainer as a new design.

### 7. Check tab and gated export (`checkUI`)

- Fields: `check` (a `checkState` value) and `floating` (the callback that lists floating objects; only `checkPanel` reads it, so it moves). `main()` assigns it at `main.go:228` as `u.checkUI.floating = ...`. `checkPanel` keeps its `!= nil` check.
- Functions: `gatedExport`, `checkPanel`. `fixLabel`, `exportGate` and `operatorGateFloor` take no `ui`; `checkState` is a type that moves into the file with the field.
- Dependencies: `Announce`, `SetTab`, `Title`, `Export func(format string, doc docfile.Document) (string, []byte, string, error)` for `u.transfer.Export`. `transfer` stays in `ui`: `console.go`, `scripts_doc.go` and `main.go` read it.
- `gatedExport` is the saver's export hook (`main.go:451`) and is called at `main.go:785`; both become `u.checkUI.gatedExport`. The tests in `e2e_a11y_test.go`, `e2e_a11y_rules_test.go` and `e2e_exporthtml_test.go` MUST run, selected by their `Test` names.

### 8. Reading copy (`a11yUI`)

- Fields: `a11yCache`, `a11ySig`, `mirrorAt`, `mirrorSig`, `mirrorWriting`, `mirrorWroteAt`.
- Functions: `a11yBlocks`, `mirrorBlocks`, `mirrorSignature`, `watchMirrorSelection`, `followCaret`. `mirrorComments` and `a11yObjects` take no `ui`.
- Outside callers, which MUST go through `u.a11yUI`: `main.go:948` (`mirrorBlocks`), `main.go:1196` (`watchMirrorSelection`), `readhost.go:22` (`a11yBlocks`; `readHost` stays in the shell, section 3), `a11ymirror.go:193` and `:196` (inside the group), and the block at `main.go:1095-1102`, which reads and writes `mirrorSig`, `mirrorAt` and `a11yCache`.
- Exception to rule 4: the block at `main.go:1095-1102` moves into one method of `a11yUI`, `afterDraw(flow *canvas.TextFlow) (changed bool)`, with the same statements in the same order; the shell calls `renderUI()` when it returns true. `followCaret` loses its `blocks` argument and reads `a11yCache` itself. These are the only signature changes in the group.
- `main.go:370` is inside `clearEditor`, which runs when locking closes the document; it resets `a11ySig` and `a11yCache` (and `shareLink`, section 9) in one assignment. It becomes `u.a11yUI.reset()` and `u.shareUI.link = ""`, called in the same place; one statement split in two does not change the behaviour.
- Dependencies: `Title` (a getter). The tests in `e2e_mirror_test.go`, `e2e_mirror_caret_test.go`, `e2e_readervoices_test.go` and `e2e_readmarks_test.go` MUST run, selected by their `Test` names (read aloud calls `a11yBlocks`).

### 9. Share link and server target (`shareUI`)

- Fields: `shareToken`, `shareLink`. `main.go:370` resets `shareLink` and `main.go:1120` writes it into `#state` (`"share"`); both go through `u.shareUI.link`.
- Functions: `serverStore`, `useShareLink`, `stopShareLink`, `applyServerTarget`, `syncServerTarget` (`serverstore_js.go`), `sharePanel`, `openSharedSelection` (`extras.go`). Section 6 placed `applyServerTarget` and `syncServerTarget` in `encUI`; they stayed in `ui` when encryption was split, and this section supersedes that sentence.
- Outside callers, which MUST go through `u.shareUI`: `main.go:438` (`Dir().Host.Changed = u.syncServerTarget`), `:439` (`applyServerTarget`), `:470` (`people.Links.Use` and `Stop`), `:475` (`serverStore`, inside `u.people.Remote`), `:754` (`sharePanel`), `:1222` (`openSharedSelection`).
- Dependencies: `Saver` (a getter: `u.saver` is assigned at `main.go:428`), `Enc` (a getter of `*enc.UI`: `serverStore` reads `Dir()` and `syncServerTarget` calls `Render()`; feature types MUST NOT reference `encUI`), `People` (a getter: `u.people` is assigned at `:468`), `Message` (a setter of `u.message`), `Title`, `SetTab`.
- The tests in `e2e_share_test.go`, `e2e_links_test.go`, `e2e_openlink_test.go`, `e2e_serverstore_test.go`, `e2e_serverenc_test.go` and `e2e_peopleserver_test.go` MUST run, selected by their `Test` names.

### 10. Collaboration notices (`collabUI`)

- Fields: `collab`, `collabTimer`, `collabConflicts`, `collabMerged`, `collabRejected`, `mentionSaid`, `mentionsTold`, `commentsSeen`, and `away` (`awayState`; only `noteAway` and `awayPanel` use it). `commentSig` (`main.go:93`, `:1089-1090`) exists only to trigger `noteCollab`; it moves with the group, and the block at `main.go:1089-1092` becomes a method, `collabUI.commentsChanged(set *canvas.CommentSet) bool`, which records the signature and reports a change; the shell keeps the `noteCollab` and `renderUI` calls after it, in the same order.
- Functions: `noteCollab`, `sayWhere`, `noteComments`, `myHandle`, `noteMentions`, `sealComments`, `syncItem` (`extras.go`); `noteAway`, `awayPanel` (`away.go`). `commentSeen` is a type that moves with `commentsSeen`; `authorOrSomeone` and `commentSignature` take no `ui`.
- Outside callers, which MUST go through `u.collabUI`: `main_panels.go:267` and `pushnotify.go:249` (`myHandle`), `main_panels.go` (`sealComments`), `main_live.go:81` and `main.go:1091` (`noteCollab`), `main_live.go:149` (`sayWhere`), `main_live.go:155` (`awayPanel`), `main.go:933` (`syncItem`).
- Dependencies: `Announce`; `Live` (a getter: `live` is set when the page opens on a shared document and `main_live.go` reads it, so it stays in `ui`); `People` (a getter); `State` (a getter of the document state, as `forms` does); `Current func() func() docfile.Document`, a getter that returns the function itself, because `noteAway` checks `u.current != nil` (`away.go:35` and `:44`) before it calls it. `current` stays in `ui`: `public.go:134` and `main.go:417` use it.
- `noteCollab` calls `noteAway`, `noteComments` and `noteMentions`, and `mentionSaid` is written in `noteMentions` and consumed, then cleared, in `noteCollab`. The methods keep their bodies and the order of their calls. `collabMerged` and `collabRejected` are not read by the shell.
- The tests in `e2e_mentions_test.go`, `e2e_live_test.go`, `e2e_live_refused_test.go`, `e2e_people_test.go`, `e2e_peopleserver_test.go`, `e2e_queue_test.go` (`TestWhatOthersChangedWhileOffline` is the only test of the away panel) and `e2e_push_test.go` (it goes through `myHandle`) MUST run, selected by their `Test` names.

### What stays in `ui`

`announce` and `announcement`, `live`, `people`, `message`, `title`, `tab`, `saver`, `stateRef`, `current` and `transfer` stay: they are the shell, or state the shell and several features share. `hold` stays until `locks.go` is split, as before.

### Open questions for approval

1. **Stopping rule.** Split in the order above, asking the maintainer after each split once a measurement reads below 150, or run all four regardless (recommended: ask, because the target may be met after `shareUI`)?
2. **Betweenness.** It rose from 0.067 to 0.082 with the search-all split. Degree is the target; both are recorded. Is a rise in betweenness a reason to stop?
3. **`away` with collaboration.** Keep `away.go` in `collabUI` (recommended: only `noteCollab` calls `noteAway`, and only the shell's `livePresence` calls `awayPanel`), or split it later?
4. **`shareUI` and the encrypted store.** Accept `Enc func() *enc.UI` (recommended), or narrower dependencies, `Dir func() *enc.Dir` and `RenderEnc func()`, which add one dependency and name exactly what the group uses?

## Addendum: the Language tab

Status: **proposed, awaiting approval**. No code moves until the maintainer approves this addendum; the sections above stay approved. It follows the pattern above and the second-set addendum; the exceptions are named. Line numbers are those of `main` on 2026-12-18 after #169.

The four splits of the second set are done and `ui` reads degree 151 and betweenness 0.076, one edge above the target of 150. The stopping rule of the second-set addendum applied; the maintainer chose the Language tab for the last edge from three options (the Language tab, the `hold` locks, stopping at 151).

### 11. Language tab (`langUI`)

- Field: `lang` (`langState`, in `langpanel.go`) moves. `langUI` holds `deps` and the `langState` value as one field (`lang langState`), so bodies that take `l := &u.lang` stay valid as `l := &lu.lang`. `ui` holds `langUI *langUI`.
- `docLang` stays in `ui`. Its other readers and writers are `openDoc` (`main.go:338`, writes), `currentDoc` (`main.go:388`), the mirror `Lang` (`main.go:960`), `documentLanguageMenu` (`extras.go`, reads and writes), `readHost` (`readhost.go:20`), `langAt` (`ghost.go:102`), `writinghelp.go:101` and `scripts_doc.go:225,235`. `languageMenu` and `selectionLanguageMenu` do not touch it.
- Functions: `setupLanguage`, `langPanel`, `issueText`, `markGrammar` (`langpanel.go`), `translator` (`translatelocal.go`) and `grammarChecker` (`llmlocal.go`). `langPanel` was a free function taking `u`; it becomes a method. `localTranslator`, `llmGrammar`, `translateAddon`, `llmAddon`, `pairModel` and the other add-on code take no `ui` and stay where they are.
- Dependencies: `Announce`, `DocLang` (a getter) and `SetDocLang` (a setter). `langPanel` reads `docLang` for `UseDetectedDone` and writes it when the person accepts the detected language (`langpanel.go:76-80`).
- Outside callers, which MUST go through `u.langUI`: `main.go:698` (`langPanel`), `main.go:1148` (`setupLanguage`), `main.go:1124` and `main.go:377-378`.
- `main.go:1124` is the `#state` `"language"` key. Its sub-keys MUST NOT change: `translate` (`translator() != nil`), `grammar` (`grammarChecker() != nil`), `issues` (`len(lang.issues)`), `translated`, `error` (from the field `err`) and `busy`.
- `main.go:377-378` is inside `clearEditor` (run when locking closes the document) and clears eight `lang` fields in two assignments. It becomes one call, `u.langUI.reset()`, which clears the same eight fields (`translated`, `transText`, `issues`, `text`, `selFrom`, `selTo`, `checked`, `err`) and leaves `translator`, `grammar`, `target` and `busy` alone, as before. This is the one place the statements are regrouped.
- The Language tab's backends are set once at start by `setupLanguage` from the page's query parameters (`translate`, `grammar`, `model`); `translator` and `grammarChecker` read the `lang` fields each time and fall back to the add-ons, so an add-on that arrives after the page is still found. The methods keep their bodies.
- Build tags: `langpanel.go`, `translatelocal.go` and `llmlocal.go` are `js && wasm` and none has a variant. No file outside these three and `main.go` reads `lang`.
- Exception to the file rule: the type goes in `langpanel.go`, not in a new `lang_ui.go`, as for `checkUI`, `a11yUI`, `collabUI`, `shareUI` and `folderUI`.
- Browser tests that MUST run, selected by name: `TestLanguageTab` (`e2e_lang_test.go`), `TestDetectedLanguageCanBecomeTheDocumentLanguage` (`e2e_ime_test.go:44`), `TestLockClearsTranslationsIssuesAndReplyDrafts` (`e2e_encrypt_attacks_test.go:232`, the only test of the `clearEditor` reset), `TestTranslateTheSelectionWithTheTranslateAddon` and `TestLanguageTabWithTheLlmAddon` (`e2e_addons_test.go:113,138`), `TestExportedHTMLPassesAxe` (`e2e_exporthtml_test.go:12`) and `TestNoAccessibilityViolationsAxe` (`e2e_axe_test.go:15`). Tests of the interface locale are not tests of this tab and are not required.

### Estimate

The group has 12 (function, member) pairs: `langPanel` 7 and `setupLanguage`, `issueText`, `markGrammar`, `translator` and `grammarChecker` 1 each. The earlier splits removed 0.30 to 0.42 edges per pair, so `ui` is expected to read about 146 or 147 (about 144 at 0.6). The pull request MUST record the measured degree and betweenness. A reading below 150 completes step 4 of Phase 6. If it still reads 150 or more, the work stops and the maintainer MUST be asked.

### Known gap (not part of the split)

A translation or grammar check still running when the lock happens writes `translated` or `issues` back after `clearEditor`; `busy` is not cleared and the goroutine is not cancelled. The split keeps this behaviour and the maintainer MAY want a separate fix.

### Open questions for approval

1. **`docLang`.** Keep it in `ui` behind a getter and a setter (recommended). The alternative, `AcceptDetected func(code, name string)`, still needs `DocLang` for `UseDetectedDone` and moves the announcement, `CanEdit` and `renderUI` out of the method body, which is an exception to the rule that methods keep their bodies.
2. **`translator` and `grammarChecker`.** Move them with the type (recommended). They read `lang.translator` and `lang.grammar`, so as free functions they would need those passed in or would stay as an outside reader of `lang`, which keeps an edge on `ui`'s state; the move costs nothing in the body.
