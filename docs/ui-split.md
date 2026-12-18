# Splitting the `ui` struct by feature

Status: **proposed, awaiting approval**. No code moves until it is approved (PLAN.md, Phase 6, step 3). An Opus review of the first draft (PR #155) changed this version.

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
3. `graphify update .`, then read `ui`'s degree and betweenness from `graphify-out/GRAPH_REPORT.md` and record them, with the number before the split, in the pull request description. `graphify-out/` is tracked, so the update dirties it: run `git checkout -- graphify-out` before committing. Its output MUST NOT be committed.
4. A fresh subagent reviews the pull request, as in `PLAN.md`.

After the second split, the steps become a skill in `.claude/skills` with a script for the deterministic steps (the scan, the graph numbers), as `extract-package` does.

## Open questions for approval

1. **Target.** Keep the six as scoped and add `extras.go`, `searchall.go` and `folder.go` as a second set once the numbers confirm the estimate (recommended), or put them in the first set now?
2. **Graph numbers.** `CLAUDE.md` says a committed `graph.json` is expected to change on every build; this phase keeps graphify output local. Confirm that each pull request restores `graphify-out/`, and whether `PLAN.md` and `docs/plans/graph-findings.md` should be corrected to 252 and 0.124.
3. **Read aloud.** Leave `readHost` in the shell (recommended), or make read aloud a seventh feature?
4. **Fonts and themes.** `catalog`, `fontLog` and `themeLib` stay in `ui` for now. Move them later with the theme and font code, or with preferences?
5. **Add-ons first.** It removes about one edge. Keep it first as the proof of the pattern (recommended), or start with images?
6. **`hold`.** It stays in `ui` until `locks.go` is split, which is in no set yet.

## Addendum: the second set

The six features are split and `searchall.go` and `folder.go` are done; `ui` reads degree 169 and betweenness 0.082, against a target below 150. What is left is not a file but four groups of code that `extras.go`, `serverstore_js.go`, `away.go` and `a11ymirror.go` hold. This addendum is the design for them. It follows the pattern above; the exceptions are named.

### How the groups were found

Each function of the four files was scanned with `scan.go` for the `ui` fields and methods it touches. The "pairs" below are the (function, member) pairs of the group's functions, a rough measure of the edges a split can remove. The earlier splits removed between 0.3 and 1 edge per pair once the dependency closures in `main()` were counted back in, so the estimates are ranges. They MUST be replaced by the measured numbers in each pull request.

| Group | Type | Pairs | Estimated `ui` degree after |
|---|---|---|---|
| Check tab and gated export | `checkUI` | 8 | 169 to about 165 |
| Reading copy (accessibility mirror) | `a11yUI` | 12 | about 165 to 159 |
| Share link and server target | `shareUI` | 20 | about 159 to 147 |
| Collaboration notices | `collabUI` | 30 | about 147 to 130 |

The order is by cross-feature edges, fewest first. The split MUST stop when a measurement reads below 150 and the maintainer MUST then be asked whether to continue; the estimates say `shareUI` is the first point at which that can happen.

### 7. Check tab and gated export (`checkUI`)

- Fields: `check` (`checkState`). `floating` (the callback that lists floating objects) stays in `ui`: `main()` assigns it from the canvas root at `main.go:228`.
- Functions: `gatedExport`, `checkPanel`; `fixLabel`, `exportGate`, `operatorGateFloor` and `checkState` already take no `ui`.
- Dependencies: `Announce`, `SetTab`, `Title`, `Floating` (a getter), `Export func(format string, doc docfile.Document) (string, []byte, string, error)` for `u.transfer.Export`.
- `gatedExport` is the saver's export hook (`main.go:451`) and is called at `main.go:785`; both become `u.checkUI.gatedExport`. The accessibility and export tests (`e2e_a11y_test.go`, `e2e_a11y_rules_test.go`, `e2e_exporthtml_test.go`) MUST run by name.

### 8. Reading copy (`a11yUI`)

- Tests: `e2e_mirror_test.go` and `e2e_mirror_caret_test.go` MUST run by name.
- Fields: `a11yCache`, `a11ySig`, `mirrorAt`, `mirrorSig`, `mirrorWriting`, `mirrorWroteAt`. `main.go:370` resets `a11ySig` and `a11yCache` when a document opens; that becomes one method, `reset()`, called from the same place.
- Functions: `a11yBlocks`, `mirrorBlocks`, `mirrorSignature`, `watchMirrorSelection`, `followCaret`; `mirrorComments` and `a11yObjects` already take no `ui`.
- Dependencies: `Title` (a getter). `followCaret` reads the caret state held by the feature itself, so no other dependency is expected.
- `u.followCaret(flow, u.a11yCache)` in the draw callback (`main.go:1102`) becomes `u.a11yUI.followCaret(flow)`.

### 9. Share link and server target (`shareUI`)

- Fields: `shareToken`, `shareLink`. `main.go:370` resets `shareLink` and `main.go:1120` writes it into `#state` (`"share"`): both go through `u.shareUI.link`.
- Functions: `serverStore`, `useShareLink`, `stopShareLink`, `applyServerTarget`, `syncServerTarget` (`serverstore_js.go`; the last two stayed in `ui` when encryption was split, as `docs/ui-split.md` section 6 had put them in `encUI`: this supersedes that sentence), `sharePanel`, `openSharedSelection` (`extras.go`).
- Dependencies: `Saver`, `Enc` (a getter of `*enc.UI`, because feature types MUST NOT reference `encUI`), `People` (a getter: `u.people` is assigned late), `Message` (a setter of `u.message`), `Title`, `SetTab`.
- `people.Links.Use` and `Stop` (`main.go:470`) and `Dir().Host.Changed` (`main.go:429`) are assigned from `main()` to the new methods.
- The browser tests `e2e_share_test.go`, `e2e_links_test.go`, `e2e_openlink_test.go`, `e2e_serverstore_test.go` and `e2e_serverenc_test.go` MUST run by name, because `syncServerTarget` reads both stores.

### 10. Collaboration notices (`collabUI`)

- Fields: `collab`, `collabTimer`, `collabConflicts`, `collabMerged`, `collabRejected`, `mentionSaid`, `mentionsTold`, `commentsSeen`, and `away` (`awayState`, which only `noteAway` and `awayPanel` use).
- Functions: `noteCollab`, `sayWhere`, `noteComments`, `myHandle`, `noteMentions`, `sealComments`, `syncItem` (`extras.go`); `noteAway`, `awayPanel` (`away.go`); `commentSeen`, `authorOrSomeone` and `commentSignature` already stand alone. `myHandle` and `sealComments` have callers in `main_panels.go`, which go through `u.collabUI`.
- Dependencies: `Announce`, `Live` (a getter: `live` is set when the page opens on a shared document, and `main_live.go` reads it too, so it stays in `ui`), `People` (a getter), `State` (a getter of the document state, as `forms` does), `Current` (a getter of the current-document key, used by `noteAway`).
- `collabMerged` and `collabRejected` are counts the shell never reads. They move with the group.
- This is the largest group and the most coupled: `noteCollab` calls `noteAway`, `noteComments` and `noteMentions` and writes `mentionSaid`, which the next call of `noteMentions` reads. The methods keep their bodies and the order of their calls. The browser tests that cover comments, mentions, presence and the offline merge (`e2e_mentions_test.go`, `e2e_live_test.go`, `e2e_live_refused_test.go`, `e2e_people_test.go` and `e2e_peopleserver_test.go`) MUST run by name.

### What stays in `ui`

`announce` and `announcement`, `floating`, `live`, `people`, `message`, `title`, `tab`, `saver` and `stateRef` stay: they are the shell, or state the shell and several features share. `hold` stays until `locks.go` is split, as before.

### Open questions for approval

1. **Stopping rule.** Split in the order above and stop at the first measurement below 150 to ask, or do all four?
2. **Betweenness.** It rose from 0.067 to 0.082 with the search-all split. Degree remains the target; record both, as before. Is a rise in betweenness a reason to stop?
3. **`away` with collaboration.** Keep `away.go` in `collabUI` (recommended: only `noteCollab` calls it), or split it later?
4. **`syncServerTarget` and `encUI`.** `shareUI` takes `Enc` as a getter. Accept this, or move `syncServerTarget`'s `Render` call into the shell?
