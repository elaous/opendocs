# OpenDocs

A work-in-progress canvas text editor for zine production, built with gojiberry.

OpenDocs is a canvas word processor, aimed at zine production, that runs entirely in the browser as WebAssembly. It
is built with [Gojiberry](https://github.com/elaous/gojiberry) and [Xangô](https://github.com/elaous/xango) and is
still a work in progress. The pages, the text and the editing are drawn on a canvas by gojiberry's `canvas` packages,
and the menus, side panels and dialogs around it are DOM components built from the same state. It registers the
editing features, document formats, accessibility checks, encrypted storage and other pieces gojiberry offers in one
program.

This repository holds that program as a standalone Go module. The editor code originates from
`examples/canvas-editor-showcase` in the gojiberry repository (commit
`0595828fe0848e16ec072a564b5a0d96d202df99`) and depends on the `github.com/elaous/gojiberry` module. An earlier
proof of concept that lived in this repository is kept on the branch
[`legacy/poc`](https://github.com/elaous/opendocs/tree/legacy/poc).

## What is in it

| Path | What it is |
| --- | --- |
| `cmd/opendocs/` | The editor page: `main.go` and `*.go` (`js/wasm` only; a native build is an empty stub so `go build ./...` works). |
| `internal/canvasdoc/` | The canvas tree: `state.go` (`State`), `furniture.go` (running headers and footers) and `app.xg`, written in the xango `.xg` syntax, from which `xgc` generates `app.xg.go`. It builds natively and for `js/wasm`. |
| `internal/policy/` | The rules for what a link or a stored setting may point the page at: `CheckDirURL` (key directory), `AllowedEndpoint` (query-string backends) and `EraseWordMatches`, in `policy.go` and `endpoint.go`. It builds natively and for `js/wasm`. |
| `internal/prefsdata/` | The display preferences as data: `Prefs`, `ParsePrefs`, `EncodePrefs`, `TextScale` and `PeerPalette` in `prefsdata.go`. It builds natively and for `js/wasm`. |
| `internal/keymap/` | The person's own key bindings as the text that is kept: `EncodeKeymap` and `DecodeKeymap` in `keymapkeep.go`. It builds natively and for `js/wasm`. |
| `internal/searchindex/` | The sealed search index kept between visits and replace across documents: `SealedVault`, `Cache`, `SearchKey` in `searchkeep.go`; `ApplyReplace`, `UndoReplace` and `ReplacedDoc` in `searchreplace.go`. It builds natively and for `js/wasm`. |
| `internal/speechstore/` | The Speech tab's recordings and corrections kept sealed on the device: `SealKey`, `KeepSpeech`, `LoadSpeech`, `WipeSpeech`, `KeepCorrections` and `LoadCorrections` in `speechkeep.go`. It builds natively and for `js/wasm`. |
| `internal/readingorder/` | Where floating notes, tables and pictures go in the screen-reader copy of the document: `PlacedBlock` and `OrderByPosition` in `readingorder.go`. It builds natively and for `js/wasm`. |
| `internal/pagecheck/` | Tests of the page's base href and of the security headers in `nginx.conf`. |
| `internal/uikit/` | The interface language and the small form elements the panels are built from: `T`, `Tn`, `Locale`, `SetLocale`, `Catalog` in `i18n.go`; `Button`, `Textarea`, `Para`, `LineInput`, `SelectOf`, `When` in `elements.go`. It builds natively and for `js/wasm`. |
| `internal/localstore/` | The browser's localStorage as `Get` and `Set` (`localstore_js.go`), and an in-memory stand-in for native builds and tests (`localstore_stub.go`). `IDBVault` and `DeviceSecret` (`vault_js.go`, `js/wasm` only) are the IndexedDB vault and per-device secret of the sealed stores. |
| `internal/people/` | The People tab and share links: `State` (`New`, `Panel`, `List`, `HandleOf`, `Has`) in `people.go` and `peopleremote.go`; `Links` in `links.go`. It builds natively and for `js/wasm`. |
| `internal/enc/` | The encrypted-store tab: its messages (`Explain`, `DirError`, `SeqNote`, `ShownError`, `ErrHandled`), the store scope (`Target`, `Slot`, `UseServerScope`, the key getters), the key-directory and owner-key code (`Dir`, `Host`, `NewDir`, `ServerToken`, `WebKey`) and the panel (`UI`, `PanelHost`, `New`, `NewOff`); `js/wasm` only except the messages and scope. |
| `internal/readaloud/` | Reading aloud and the Reader voices tab: `Host`, `ReadMenu`, `ReadBar`, `VoicesPanel`, the `Prefs`, `SetPrefs` and `Mark` hooks. The browser parts are `js/wasm` only. |
| `internal/jsbytes/` | Copies bytes between Go and `Uint8Array` (`js/wasm` only). |
| `internal/themes/` | The document theme (`State`) and the saved-themes library (`Library`, `Host`), kept on the device and, when a server is confirmed, on it too. Builds natively. |
| `internal/speech/` | The Speech tab: `UI`, `Host`, `New`, `Panel`, `Vocabulary`; the browser parts are `js/wasm` only. |
| `internal/addonjs/` | The page's add-on registry, `window.addons`: `Get`, `Has` (`js/wasm` only). |
| `internal/mapform/` | The experimental map form of the Pictures tab: `Form`, `Host`, `Section`, `AddressOK`, `Config` in `mapform.go` and `config_js.go`. It builds natively and for `js/wasm`; the page includes it only with the `exp_map` or `experimental` tag. |
| `internal/serverauth/` | The sign-in token a docstore server store sends with every request: `BearerTransport` in `serverauth.go`. It builds natively and for `js/wasm`. |
| `internal/filesworker/` | The request to the file worker (files.wasm, in a web worker): `CallFiles` in `filesworker_js.go`, and a native stub in `filesworker_stub.go` that answers with an error. |
| `internal/fidelity/` | The Import/Export tab's fidelity panel: what exporting as a format loses and what the last import left out, as `State` with `Props`, `NoteImport`, `Kept` and `Restore` in `fidelity.go`. It builds natively and for `js/wasm`. |
| `cmd/opendocs/files/`, `cmd/opendocs/files-worker.js` | The second WebAssembly program, run in a web worker: the Word, OpenDocument, PDF, RTF, EPUB and HTML readers and writers. |
| `e2e/` | The browser end-to-end tests (build tag `e2e`); see "End-to-end tests" below. |
| `encstore/` | The encrypted document store (keys, owners, recovery, transactions). |
| `dirclient/` | The client of a docstore server's verified e-mail key directory. |
| `cmd/opendocs/static/` | Language packs (Portuguese, Arabic, Hebrew, plain English) loaded on demand. |
| `cmd/opendocs/index.html`, `nginx.conf`, `Dockerfile` | The page and the way to serve it. |

## Status and limitations

OpenDocs is a work in progress. The first release is `v0.1.0`, tagged when its pull request merges.

- Zine production is not finished: the editor shows a two-page spread and exports saddle-stitch, perfect-bound and mini zine imposed PDFs with bleed, crop marks and an inner margin, and previews the imposed sides before export. See `docs/roadmap.md`.
- Every export format loses something; the Files tab's fidelity panel says what. See `docs/formats.md`.
- The page runs only in a browser with WebAssembly. A native build is an empty stub.
- External scripts, such as a hosted voice runtime, are blocked by the Content Security Policy unless an operator allows their host.

More: `docs/gojiberry-docs.md`, `docs/architecture.md`, `docs/features.md`, `docs/formats.md`, `docs/roadmap.md`, `docs/transparency.md`, `docs/about-site.md`, `docs/release-checklist.md` and `CHANGELOG.md`.

## Requirements

- Go 1.26 or later.
- A browser with WebAssembly to open the built page.
- `golangci-lint` v2 for `make lint` (optional).

`xgc` is run from the xango module and `wasmdist` from the gojiberry module, both as Go tools (`go tool xgc`,
`go tool wasmdist`), so nothing else needs installing.

## Build and run

```bash
make dist     # builds both wasm programs, the page, worker, service worker and language packs into dist/showcase (+ .gz)
make serve    # builds, then serves dist/showcase at http://localhost:8080 (PORT=9000 make serve to change it)
make docker   # builds an nginx image that serves the same directory
```

Open the served address in a browser. `?nosw` in the address leaves out the service worker.

## Content Security Policy

`nginx.conf` sends `script-src 'self' 'sha256-…' 'sha256-…' 'wasm-unsafe-eval'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'`
for the page (the two hashes are those of the page's one inline script and the recovery sheet's; `go test ./internal/pagecheck -update`
rewrites them after either changes, and the test fails on drift), and `sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; form-action 'none'; base-uri 'none'; frame-ancestors 'self'`
for `sandbox.html`, the Scripts tab frame (an operator MUST NOT send the page policy for it).
A script loaded from another origin (such as the Piper runtime named in `reader-voices.json`) or from a `blob:` URL, and a `blob:`
worker, are blocked by `script-src 'self'`; an operator who hosts such a script elsewhere MUST add its host to `script-src`.
The page policy has no `'unsafe-inline'`: an inline script or event-handler attribute you add to `index.html` is blocked. `docs/csp.md` has the design.
A hosted runtime that injects inline scripts is blocked too, unless an operator adds that script's hash to `script-src`.
`index.html` loads `boot.js` and the Scripts tab loads `sandbox.html`; an operator's own build MUST run `wasmdist -shell sandbox.html,boot.js`
so the service worker keeps both for offline use. Online the Scripts frame also carries the `sandbox` attribute; offline it relies on the
header alone, so a server that omits the `sandbox.html` policy leaves the Scripts tab inert rather than unsandboxed.

### Changing headers in the Docker image

The image reads these environment variables when the container starts, so no rebuild is needed. With none of them set
(or all empty), it serves the headers of `nginx.conf`.

| Variable | Takes | Default |
| --- | --- | --- |
| `OPENDOCS_SCRIPT_SRC` | Space-separated sources added to the page's `script-src`: `http(s)://` origins, `blob:`, or a `'sha256-…'` (or 384, 512) hash, `'self'` or `'unsafe-eval'`. | none |
| `OPENDOCS_FRAME_ANCESTORS` | `http(s)://` origins of other sites that may frame the app. The `sandbox.html` policy keeps `'self'` and adds the same list. | `'none'` |
| `OPENDOCS_REFERRER_POLICY` | The `Referrer-Policy` of every response. | `no-referrer` |

```bash
docker run -p 8080:80 -e OPENDOCS_SCRIPT_SRC="https://voices.example.com" opendocs
docker run -p 8080:80 -e OPENDOCS_FRAME_ANCESTORS="https://intranet.example.com" opendocs
```

- Quotes are part of a hash or keyword: `-e OPENDOCS_SCRIPT_SRC="'sha256-…'"`.
- Every source you add widens what the page will run or who may frame it. `OPENDOCS_FRAME_ANCESTORS` MUST NOT cover the
  app's own origin, by name or by wildcard: a script in the Scripts tab could then load the app in its frame.
- A value the image does not accept stops the container with an `OD-HDR` error.
- To write its config the image needs a writable `/etc/nginx/conf.d` (with `--read-only`, add
  `--tmpfs /etc/nginx/conf.d`). It does not overwrite a `default.conf` you mounted or changed.
- The service worker keeps headers with its cached files. After a change, `/index.html` and offline visits can keep the
  old headers until the next release; the start page and document addresses get the new ones when online.

## Test

```bash
make vet test    # go vet natively, for js/wasm and for every build-tag set below, then go test natively
make lint        # golangci-lint over the same build-tag sets
make generate    # regenerates internal/canvasdoc/app.xg.go from internal/canvasdoc/app.xg
```

`make vet` and `make lint` check these build-tag sets: for js/wasm, no tag, `experimental`, `exp_forms` and `exp_map`; for the
e2e files, `e2e` plus none of them, `experimental`, `exp_forms`, `exp_map` or `exp_textformats`. Together they compile every
file and every `_off.go` complement. A new tag, or a new file gated on a new combination of tags, MUST get a row in the `vet` and
`lint` targets of the Makefile, in `.github/workflows/pr.yml` and in `scripts/targeted-tests.sh`.

`go test ./...` runs the unit tests of every package that builds natively. The page itself is `js/wasm`
code, so the unit tests cover only its parts that also build natively; the rest is type-checked with
`GOOS=js GOARCH=wasm go vet ./...`.

`make cover` reports the statement coverage of the packages that build natively: 79.4% on 2026-12-20. `cmd/opendocs` (js/wasm only)
and the browser suite are not counted, so the number says nothing about the page's own code.

## End-to-end tests

The browser suite is 90 `e2e*_test.go` files and a `main_test.go` in the `e2e/` package (227 tests: 223 under `make e2e-test` and 4 experimental-only under `make e2e-test-experimental`; `TestFeatureShots` skips by design; they drive the page in headless
Chromium through gojiberry's public `e2etest` and `screenreader` packages, see gojiberry `docs/e2e-helpers.md`). It was
moved here from gojiberry's `examples/canvas-editor-showcase`. The files carry the `e2e` build tag, so `go test ./...`
and `make test` do not run them, and a pull request that changes Go, page, server or workflow files runs only the accessibility subset (the `Browser smoke` job; it passes without running when no such file changed): the full suite takes about 20 to 30 minutes (21 minutes measured). The
nightly workflow (`.github/workflows/e2e.yml`) runs it and opens or updates an issue when it fails, and can be started by hand with a choice of the whole suite,
the accessibility subset, the experimental features, or selected tests (`run=selected`, with the `tests` input a `go test -run`
regexp and the `experimental` input to add the experimental tag), for example to re-run one failed test.

```bash
make e2e-test               # the whole suite (-tags e2e), 75 minute limit
make e2e-test-experimental  # the tests of the experimental features (-tags experimental,e2e)
make a11y-test              # axe-core, keyboard, reading-copy and screen-reader tests only
GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -run TestAboutTab ./e2e   # one test
```

- The tests build and serve the page from `cmd/opendocs`: `e2e/main_test.go` changes the working directory to it, so a
  relative `GOJIBERRY_FEATURE_SHOTS` is resolved from `cmd/opendocs`. Use an absolute path to avoid that.
- `GOJIBERRY_REQUIRE_BROWSER=1` makes a missing Chromium fail a test instead of skipping it. The make targets set it;
  set it yourself when you run `go test` directly.
- Chromium is found from the `CHROMIUM` environment variable, then `PLAYWRIGHT_CHROMIUM`, then `/opt/pw-browsers/chromium`,
  then `chromium`, `chromium-browser`, `google-chrome`, `google-chrome-stable` or `chrome` on `PATH`.
- The make targets set `CHROMIUM` to `scripts/chromium.sh`, which finds the browser from `CHROMIUM_REAL` and then the same
  list, makes `api.openverse.org` and `redirector.gvt1.com` fail to resolve, and, with `E2E_BROWSER_LOGS=DIR`, writes each
  browser's log and network log there (the network log is cut off where the browser was killed).
- `make vet` and `make lint` also type-check the e2e files with `-tags e2e` and the experimental tag sets above, so they stay compilable.
- Flaky: in gojiberry's history `TestDraftDescriptionFromTheDescribeAddon` failed once in a full run. It passed in the
  full run made when the suite was moved here. Re-run a failure before treating it as a regression.

`scripts/targeted-tests.sh` runs only the tests affected by a diff; CI uses it for pull requests. `nightly.yml` runs
the unit tests and `e2e.yml` runs the browser suite.

## Relationship to gojiberry

OpenDocs pins gojiberry in `go.mod`; update the pin with `go get github.com/elaous/gojiberry@<version>` and
`go mod tidy`. Several comments in the source refer to files in gojiberry's `docs/` directory (for example
`docs/encryption-and-passkeys.md`); those files are in the gojiberry repository.
The About tab shows OpenDocs's licence and the credits "Made with the Gojiberry project, github.com/elaous/gojiberry"
and "Made with the Xangô project, github.com/elaous/xango" with links to gojiberry and xango, and links to this
repository's source, LICENSE, NOTICE and COMMERCIAL.md. The source comments
keep gojiberry's `docs/` references and branding on purpose, as the credit in [NOTICE](NOTICE).

## Licence

OpenDocs is free software under the [GNU Affero General Public License, version 3](LICENSE), the same licence as
[`gojiberry`](https://github.com/elaous/gojiberry). A [commercial licence](COMMERCIAL.md) is available for use the AGPL
does not fit. This is a summary, not legal advice.

- A changed version that is conveyed, or run as a network service, MUST offer its complete source to its users under the
  AGPL-3.0 (section 13 for network use).
- The [NOTICE](NOTICE) file and the licence notices MUST be kept. The credits "Made with the Gojiberry project,
  github.com/elaous/gojiberry" and "Made with the Xangô project, github.com/elaous/xango" MUST be kept wherever the work
  shows its own notices to its users (additional terms under AGPL-3.0 section 7(b), stated in NOTICE).
- Contributions are accepted on the terms in [CONTRIBUTING.md](CONTRIBUTING.md).
- Third-party material keeps its own licence: see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Community

[CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) and [SECURITY.md](SECURITY.md).
