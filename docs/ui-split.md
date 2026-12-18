# Splitting the `ui` struct by feature

Status: **proposed, awaiting approval**. No code moves until it is approved (PLAN.md, Phase 6, step 3).

`ui` (`cmd/opendocs/main.go:51`) is the state struct of package `main`: about 100 field lines, and in the graph 287 edges and a betweenness of 0.127 (`docs/plans/graph-findings.md`). This document lists, for each feature, what moves and which narrow dependency its type takes. It also records what the measurement says about the order and about the target of a degree below 150.

## How this was measured

A `go/ast` scan of `cmd/opendocs` (both build-tag variants of each file) listed every function that has a `*ui` receiver or a `ui` parameter, and for each one the `ui` fields it reads and the `ui` methods it calls. The scan matches names, not types, so a count can be off by a method whose name is reused. It is a design aid, not a proof. Each pull request MUST re-check its own moves with the compiler and with `graphify update .`.

185 functions touch `ui`. The six features below hold 68 of them (37%). The other 117 are spread over `extras.go` (16), `folder.go` (8), `searchall.go` (8), `complete.go` (7), `ghost.go` (7), `locks.go` (6), `spellpanel.go` (6) and about 30 more files.

## Cross-feature edges and the order

An edge here is a `ui` field the feature shares with the rest of `ui`, a `ui` method it calls that another feature owns, or a method of the feature that code outside it calls.

| Feature | Functions that move | Shared fields | Calls out | Called from outside | Edges |
| --- | --- | --- | --- | --- | --- |
| add-ons | 1 | 1 (`tab`) | 1 (`announce`) | 0 | 2 |
| images | 15 | 1 (`tab`) | 2 (`announce`, `claim`) | 1 (`insertBytes`) | 4 |
| speech | 1 | 3 (`docLang`, `tab`, `title`) | 2 (`a11yBlocks`, `announce`) | 1 (`readHost`) | 6 |
| encryption | 6 | 1 (`saver`) | 0 | 6 | 7 |
| forms | 22 | 5 (`enc`, `stateRef`, `tab`, `title`, `hold`) | 3 (`announce`, `claim`, `refreshBusy`) | 1 (`wireForms`) | 9 |
| preferences | 23 | 2 (`enc`, `tab`) | 1 (`announce`) | 8 | 11 |

The order of the pull requests is the order of the table: add-ons, images, speech, encryption, forms, preferences. Every feature uses `announce` and `tab`, so those two MUST come from the shell as functions, never as the whole `ui`.

## The pattern

Each feature gets a type in package `main` (the code is browser-bound and stays there) in its own file, built once in `main()` and held by `ui` in one field.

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

- A dependency is a function or a small interface, never `*ui`. A feature type MUST NOT import another feature type; two features that need each other go through a function the shell passes in.
- Methods keep their bodies. Only the receiver and the way a field is reached change (`u.imageMsg` becomes `i.msg`). A call into the feature becomes `u.images.Method(...)`.
- Fields that the feature owns move with it, so `ui` loses them.
- The build-tagged files (`forms_off.go`, `map_off.go`) MUST declare the same type and constructor, empty, so every tag set still compiles. `make vet` covers them.
- A pull request MUST NOT change behaviour, an exported name, a DOM id, a stored key or a test.

## Per feature

### 1. Add-ons

- Moves: `addonsPanel` (`addons.go`). The add-ons state is already the package variable `addonsState`, not a `ui` field, so there is nothing else to move.
- Dependency: `Announce func(string)`, `Tab func() string` and `SetTab func(string)`.
- This split removes about two edges. It proves the pattern on the smallest feature; `hint.go`'s `draftWithAddon` stays with images.

### 2. Images

- Fields: `imageLegend`, `imageMsg`, `imgFind`, `media`, `imageFocus`, `imageFocusAt`, `imageDraft`, `imageDraftBy`, and `mapHolder`.
- Functions: `insertImage`, `insertBytes`, `placeImage`, `imagesPanel`, `hintControls`, `imageSearchSection`, `searchImages`, `insertFound`, `insertMedia`, `insertMediaWithoutText`, `mediaSections`, `draftWithAddon`, `draftFor`, `mapSection`.
- Dependency: `Announce`, `Claim` (the lock on an object), `Tab` and `SetTab`. `insertBytes` is called from outside (the map form's host), so that caller takes `u.images.InsertBytes`.

### 3. Speech

- The feature is already in `internal/speech` and `internal/readaloud`. What is left in `cmd/opendocs` is the `speech *speech.UI` field, `readHost` (an adapter that already returns the narrow `readaloud.Host`) and one use in `complete.go`.
- Proposal: move `readHost` and the field into a `speechUI` with `Announce`, `DocLang`, `SetTab` and `Blocks`. This is a small change; see the open questions.

### 4. Encryption

- Fields: `enc`, `clearEditor`. Functions: `keyListNodes`, `keyListImportNodes`, `encPanel`, `watchEncConfig`, `encPeopleOrNone`, `speechKeyFor`. The package `internal/enc` and the `Host` and `PanelHost` of `docs/enc-host.md` already hold the rest, and `encscope.go`, `encsheet.go` and `encwrap.go` stay browser-bound.
- Dependency: `Saver func() *saver.Session`, the one shared field.
- Six functions are called from outside, so more call sites change here than in any other split. `formKeyPanel` in the forms feature reads `enc`; it MUST go through the encryption type's method, not the field.

### 5. Forms

- Fields: the forms holder (`forms`, `cell`) and `hold` (the object this person is changing, shared with `locks.go`; see the open questions).
- Functions: all of `forms.go`, `forms_submit.go`, and `formlock.go` (22).
- Dependency: `Announce`, `Claim`, `Release`, `RefreshBusy`, `State func() *canvasdoc.State`, `Enc func() *enc.UI` (the encryption type's accessor), `Tab`, `Title`.
- The `exp_forms` tag MUST keep compiling; `forms_off.go` is the empty variant.

### 6. Preferences

- Fields: `prefsQuery`, `cfgx`, `typing`, `typingMsg`, `typingN`, `typingTimer`, plus the font state that `configsync.go` owns (`catalog`, `fontLog`). `themeLib` stays; see the open questions.
- Functions: `prefsettings.go`, `typing.go` and `configsync.go` (23). Eight are called from outside (`afterSync`, `configTick`, `fontSections`, `isStoredFont`, `noteTyping`, `pushPrefs`, `shareNodes`, `shareTheme`).
- Dependency: `Announce`, `Enc`, `Tab`.
- This is the widest split and goes last.

## What the split reaches

After the six splits, `ui` keeps about 117 of its 185 functions and about three quarters of its fields. The degree falls roughly in proportion, from 287 to about 180. **The target of a degree below 150 is probably not reachable with these six features alone**, and `ui` still holds collaboration, comments, search, spelling, the folder, the print layout and more. That is not the shell state of PLAN.md ("menu, tab, title, current document").

Each pull request MUST record the measured degree and betweenness, as planned. If the measurement after the third split confirms the estimate, the next features SHOULD be added to the plan as a second set, in this order of size: `extras.go` (16 functions), the folder (8), search across documents (8), completion (7), the ghost text (7), locks (6) and spelling (6).

## Per pull request

1. Create the feature file and type; move the fields and the functions; change the call sites.
2. `make vet test`, and `go vet` for the tag sets (`make vet` covers them); CI lint; the browser tests that cover the feature, through `scripts/targeted-tests.sh`.
3. `graphify update .`. Its output stays local and MUST NOT be committed. Record `ui`'s degree and betweenness in the description, with the number before the split.
4. A fresh subagent reviews the pull request, as in `PLAN.md`.

After the second split, the steps are written as a skill in `.claude/skills` with a script for the deterministic steps (the scan above, the graph numbers), as `extract-package` does.

## Open questions for approval

1. **Target.** Keep the six features as scoped and report the degree honestly, adding a second set later (recommended)? Or extend the first set now?
2. **Speech.** It is almost entirely done, so SHOULD it be a pull request of its own, or be folded into encryption's? Recommendation: keep it, as the smallest.
3. **Add-ons.** The state is a package variable and it removes about two edges. Keep it first as the proof of the pattern (recommended), or skip it and start with images?
4. **Shared fields.** `hold` is read by `forms.go` and `locks.go`, and `themeLib` by `configsync.go`, `main.go` and `theme.go`. Recommendation: leave `hold` in `ui` until locks is split, and leave `themeLib` in `ui` until the theme code is split. `catalog` and `fontLog` are used only by `configsync.go` and `main.go`, so they move with preferences.
5. **Names.** Feature types as `imagesUI`, `formsUI`, `prefsUI` and so on, in `cmd/opendocs/<feature>_ui.go`, or in the existing feature files?
