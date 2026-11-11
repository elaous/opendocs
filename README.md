# OpenDocs

A work-in-progress canvas text editor for zine production, built with gojiberry.

OpenDocs is a canvas word processor, aimed at zine production, that runs entirely in the browser as WebAssembly. It
is built with [Gojiberry / Xangô](https://github.com/elaous/gojiberry) and is still a work in progress. The pages, the
text and the editing are drawn on a canvas by gojiberry's `canvas` packages, and the menus, side panels and dialogs
around it are DOM components built from the same state. It registers the editing features, document formats,
accessibility checks, encrypted storage and other pieces gojiberry offers in one program.

This repository holds that program as a standalone Go module. The editor code originates from
`examples/canvas-editor-showcase` in the gojiberry repository (commit
`0595828fe0848e16ec072a564b5a0d96d202df99`) and depends on the `github.com/elaous/gojiberry` module. An earlier
proof of concept that lived in this repository is kept on the branch
[`legacy/poc`](https://github.com/elaous/opendocs/tree/legacy/poc).

## What is in it

| Path | What it is |
| --- | --- |
| `main.go`, `*.go` | The editor page (`js/wasm` only; a native build is an empty stub so `go build ./...` works). |
| `app.xg`, `app.xg.go` | The canvas tree, written in the xango `.xg` syntax; `app.xg.go` is generated from it by `xgc`. |
| `files/`, `files-worker.js` | The second WebAssembly program, run in a web worker: the Word, OpenDocument, PDF, RTF, EPUB and HTML readers and writers. |
| `encstore/` | The encrypted document store (keys, owners, recovery, transactions). |
| `dirclient/` | The client of a docstore server's verified e-mail key directory. |
| `static/` | Language packs (Portuguese, Arabic, Hebrew, plain English) loaded on demand. |
| `index.html`, `nginx.conf`, `Dockerfile` | The page and the way to serve it. |

## Requirements

- Go 1.26 or later.
- A browser with WebAssembly to open the built page.
- `golangci-lint` v2 for `make lint` (optional).

`xgc` and `wasmdist` are run from the gojiberry module as Go tools (`go tool xgc`, `go tool wasmdist`), so nothing
else needs installing.

## Build and run

```bash
make dist     # builds both wasm programs, the page, worker, service worker and language packs into dist/showcase (+ .gz)
make serve    # builds, then serves dist/showcase at http://localhost:8080 (PORT=9000 make serve to change it)
make docker   # builds an nginx image that serves the same directory
```

Open the served address in a browser. `?nosw` in the address leaves out the service worker.

## Test

```bash
make vet test    # go vet natively and for js/wasm (also with -tags experimental), then go test natively
make lint        # golangci-lint natively and for js/wasm (also with the experimental tag)
make generate    # regenerates app.xg.go from app.xg
```

`go test ./...` runs the unit tests of the root package, `dirclient` and `encstore`. The page itself is `js/wasm`
code, so the unit tests cover only its parts that also build natively; the rest is type-checked with
`GOOS=js GOARCH=wasm go vet ./...`.

There are no browser end-to-end tests in this repository yet. The suite currently lives in gojiberry
(`examples/canvas-editor-showcase`) because it imports gojiberry's `internal/` test packages. A change to the page's
behaviour SHOULD be checked by hand with `make serve`. See [CONTRIBUTING.md](CONTRIBUTING.md).

`scripts/targeted-tests.sh` runs only the tests affected by a diff; CI uses it for pull requests, and a nightly
workflow runs everything.

## Relationship to gojiberry

OpenDocs pins gojiberry in `go.mod`; update the pin with `go get github.com/elaous/gojiberry@<commit>` and
`go mod tidy`. Several comments in the source refer to files in gojiberry's `docs/` directory (for example
`docs/encryption-and-passkeys.md`); those files are in the gojiberry repository.
The About tab shows OpenDocs's own MIT licence and links to this repository's source, LICENSE and NOTICE. It also
carries the credit "Made with the Gojiberry project, github.com/elaous/gojiberry" with a link to gojiberry. The source
comments keep gojiberry's `docs/` references and branding on purpose, as the credit in [NOTICE](NOTICE).

## Licence

The OpenDocs source is released under the [MIT licence](LICENSE), copyright Samir Aouar. It builds on the
[`gojiberry`](https://github.com/elaous/gojiberry) module, which is licensed under the GNU AGPL-3.0. This is a
summary, not legal advice.

- A built or served app that includes gojiberry (every build of OpenDocs does) is a combined work. It MUST be
  conveyed under the AGPL-3.0, including its Corresponding Source.
- Running a modified version as a network service MUST offer that source to its users (AGPL-3.0 section 13).
- Gojiberry's NOTICE file and the licence notices MUST be kept. The credit "Made with the Gojiberry project,
  github.com/elaous/gojiberry" MUST be honoured wherever the work shows its own notices to its users (gojiberry's
  NOTICE, additional terms under AGPL-3.0 section 7(b)). OpenDocs's own [NOTICE](NOTICE) carries the attribution.
- Third-party material keeps its own licence: see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Community

[CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) and [SECURITY.md](SECURITY.md).
