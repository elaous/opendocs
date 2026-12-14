# Splitting cmd/opendocs: boundary map

Status: approved by the maintainer on 2026-12-13. Follow it with the `extract-package` skill (`.claude/skills/extract-package`).

`cmd/opendocs` is about 18,500 lines in one `js/wasm` package. Earlier extractions (#98 to #106) moved pure logic into `internal/`; this map covers what remains. The coupling figures come from grep counts over every file in the package.

## The blocker: shared helpers live in feature files

Every UI cluster calls these, so none can move before they do:

- `T`, `Tn` and the globals `catalog` and `locale` (`extras.go`); about 57 files use them, and `setLocale` changes `locale` at runtime.
- `btn`, `para`, `textarea` (`encpanel.go`), `lineInput` (`elements.go`), `selectOf` and `when` (`links.go`); about 35 files use them.
- `lsGet` and `lsSet` (`encdir.go`, needs `syscall/js`); 16 files use them.
- the `choice` and `setting` types (`prefsettings.go`), `curPrefs` (a variable) and `setPrefs` (`prefs.go`), `pageBase`, `pageDoc` and `pageEndpoint` (`extras.go`), `addon` (`addons.go`).

xango, components and i18n already build natively, so most of this MAY build natively.

## Packages

| Package | Files | Lines | Native | Coupling to `main.go` |
| --- | --- | --- | --- | --- |
| `internal/uikit` | helpers lifted from extras, encpanel, elements, links | ~150 | yes | Low: `T`, `Tn`, `locale` (needs getter and setter), `btn`, `para`, `textarea`, `lineInput`, `selectOf`, `when` |
| `internal/localstore` | `lsGet`, `lsSet` | ~40 | js, with an in-memory native stub | Low |
| `internal/people` | people, peopleremote, links | 536 | yes | Low: no `u.` references; `pageBase` passed in |
| `internal/speech` | speech, speechextra, searchvault_js, whisperlocal | ~920 | partly; js files keep stubs | Low: `speechUI`, `speechHost`, `newSpeech`; one `u.enc` reference |
| `internal/readaloud` | readaloud, readpiper, readhosted, voicesources, voicespanel | ~1,515 | partly | Medium: global `reader`, referenced in `readaloud.go` and `voicesources.go` |
| `internal/mapform` | map, map_off | 230 | logic yes | Low: `mapHolder` is embedded in `ui` |
| `internal/themes` | theme, themelib | 287 | yes | Medium: `u.theme`, `u.themeLib`, `u.config`, `u.syncThemes` |
| `internal/enc` | enc* | 3,288 | messages and scope only | High; solved with `Dir.Host` and `PanelHost` (`docs/enc-host.md`) |

## Order

1. `internal/uikit`: move `T`, `Tn`, `catalog` and `locale` (with a setter) and the element helpers. `main` keeps one-line aliases so no call site changes. Add native tests of the node attributes. Pure code motion.
2. `internal/localstore`: `Get` and `Set` with a js file and a native map stub; aliases stay in `main`.
3. `internal/people`: `peopleState` and `linksUI`, with `rerender`, `confirm` and `pageBase` passed in as today.
4. `mapform`, then `speech` (move `idbVault` and `deviceSecret` to `localstore` first), then `themes`, then `readaloud` (with `reader` passed in rather than global), then `enc` in stages: native helpers first, then the directory and owner files, the panel last.

Each step MUST be its own pull request, MUST NOT change behavior, and MUST keep `make vet test` and the browser smoke job green.

## Risks

- **uikit:** `locale` changes at runtime, so a copied value would freeze the interface language. Every read MUST go through `uikit.T`.
- **localstore:** the `recover()`-swallowing behavior MUST be kept exactly.
- **people:** `links.go` also holds general helpers (`selectOf`, `when`, `takeFragment`); they MUST move to `uikit` first or stay in `main`.
- **mapform:** `make vet` runs `exp_map` without `experimental`; a tagged file that imports the package MUST compile in all four vet runs.
- **speech:** only the PCM helper builds natively; the other files are `js/wasm` only and need no stubs, since nothing native calls them.
- **readaloud:** the global `reader` and the init order of `var reader = newReader()`, which wires the `readRender` and `Mark` callbacks.
- **themes:** two-way ties with `configsync` (`themeSlug`, `u.syncThemes`).
- **enc:** `u.saver` and the target-swap and lock lifecycle; `formlock` under `exp_forms` imports the signer code.

## Not extracted

- The `ui` struct and the render loop (`main.go`, `main_panels.go`, `main_live.go`, `extras.go` apart from the helpers above).
- Browser-only wiring: `a11ymirror.go`, `pushnotify.go`, `addons.go`, the js parts of `access.go`, `langload.go`, `sample_wasm.go`.
- `serverstore_js.go` and `configsync.go`, which are tightly coupled to `ui`; at most their pure parsing MAY move. Only `queue.go` (`localQueue`) MAY join `localstore`.
- `forms*` and `formlock`, until the enc signer is out, if at all; the build-tag matrix costs more than it gains.
- `findpanel.go` and `searchall.go`: they are `ui` methods, and the pure part is already in `internal/searchindex`.
- Files under about 100 lines (`about`, `console`, `away`, `typing`, `review`).

No Go file carries the `exp_textformats` tag, so it does not limit any of these splits.
