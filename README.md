# OpenDocs

OpenDocs is the canvas editor showcase of [Gojiberry / Xangô](https://github.com/elaous/gojiberry): a word
processor that runs entirely in the browser as WebAssembly. The pages, the text and the editing are drawn on a
canvas by gojiberry's `canvas` packages, and the menus, side panels and dialogs around it are DOM components built
from the same state. It registers the editing features, document formats, accessibility checks, encrypted storage
and other pieces gojiberry offers in one program, to show how they fit together.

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
| `files/`, `files-worker.js` | The second WebAssembly program: the Word, OpenDocument, PDF, RTF, EPUB and HTML readers and writers, run in a web worker. |
| `encstore/` | The encrypted document store (keys, owners, recovery, transactions). |
| `dirclient/` | The client of a docstore server's verified e-mail key directory. |
| `static/` | Language packs loaded on demand. |
| `index.html`, `nginx.conf`, `Dockerfile` | The page and the way to serve it. |

## Requirements

- Go 1.26 or later.
- A browser with WebAssembly to open the built page.
- `golangci-lint` v2 for `make lint` (optional).

`xgc` and `wasmdist` are run from the gojiberry module as Go tools (`go tool xgc`, `go tool wasmdist`), so nothing
else needs installing.

## Build and run

```bash
make dist     # builds main.wasm, files.wasm, index.html and the language packs into dist/showcase, with .gz copies
make serve    # builds, then serves dist/showcase at http://localhost:8080 (PORT=9000 make serve to change it)
make docker   # builds an nginx image that serves the same directory
```

Open the served address in a browser. `?nosw` in the address leaves out the service worker.

## Test

```bash
make vet test    # go vet and go test, natively and for js/wasm
make lint        # golangci-lint, natively and for js/wasm
make generate    # regenerates app.xg.go from app.xg
```

`go test ./...` runs the unit tests of the root package, `dirclient` and `encstore`. The page itself is `js/wasm`
code, so the unit tests cover only its parts that also build natively; the rest is type-checked with
`GOOS=js GOARCH=wasm go vet ./...`.

The showcase's browser end-to-end suite is not part of this repository yet: those tests use gojiberry's `internal/`
packages, which another module cannot import. See [CONTRIBUTING.md](CONTRIBUTING.md).

`scripts/targeted-tests.sh` runs only the tests affected by a diff; CI uses it for pull requests, and a nightly
workflow runs everything.

## Relationship to gojiberry

OpenDocs pins gojiberry in `go.mod`; update the pin with `go get github.com/elaous/gojiberry@<commit>` and
`go mod tidy`. Several comments in the source refer to files in gojiberry's `docs/` directory (for example
`docs/encryption-and-passkeys.md`); those files are in the gojiberry repository. The About tab links to
gojiberry's licence texts. Source comments, `index.html` and the About tab still refer to gojiberry's `docs/`
files and branding on purpose, as the credit required by NOTICE 7(b). The end-to-end suite stays in gojiberry
because it imports gojiberry's internal test packages, `internal/e2etest` and `internal/screenreader`.

## Licence

OpenDocs is free software under the GNU Affero General Public License, version 3 ([LICENSE](LICENSE)), with the
additional terms of [NOTICE](NOTICE) (you MUST keep the notices and the credit). Gojiberry offers a commercial licence for use
the AGPL does not fit; see its
[COMMERCIAL.md](https://github.com/elaous/gojiberry/blob/main/COMMERCIAL.md). Third-party libraries keep their own
licences.

## Community

[CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) and [SECURITY.md](SECURITY.md).
