# Contributing to OpenDocs

Thanks for helping. Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). Contributions are
accepted under the [MIT licence](LICENSE), with no contributor agreement to sign.

## Before you start

- Open an issue before a large change so the direction can be agreed first.
- Vulnerabilities MUST be reported privately, see [SECURITY.md](SECURITY.md).
- Problems in the `github.com/elaous/gojiberry` packages SHOULD be reported in the gojiberry repository.

## Development setup

OpenDocs needs Go 1.26 or later. The gojiberry module is fetched like any other dependency.

```bash
make vet test                                   # vet natively and for js/wasm, test natively
make lint                                       # needs golangci-lint v2.15.0, the version CI pins
make generate                                   # regenerate app.xg.go after editing app.xg
scripts/targeted-tests.sh                       # test only the packages affected by your diff against origin/main
scripts/targeted-tests.sh --list encstore/anchor.go   # show what a change to a file would run
```

`scripts/targeted-tests.sh` runs everything when `go.mod`, `go.sum`, `Makefile`, `Dockerfile`, `.golangci.yml` or
anything under `.github/workflows/` changes, and nothing for documentation-only changes.

## Pull requests

- A pull request MUST pass `make vet test` and `make lint` locally, and `make generate` MUST leave no diff.
- A pull request SHOULD be small and focused on one change, and MUST describe what changed and how it was tested.
- Tests SHOULD accompany behaviour changes. Every message the page shows SHOULD go through `T(...)` so it can be translated.
- Commit subjects MUST be imperative ("Add X", not "Added X"). A body SHOULD be added only for a fact the diff
  cannot show.
- Code MUST explain itself through names and structure. A comment MAY be added only for behaviour a careful reader
  would not expect or for a constraint a refactor must keep, in about ten words or fewer. Comments MUST NOT narrate
  the change, the bug or an issue number; that belongs in the pull request description.
- Documentation and pull request descriptions SHOULD state obligations with the RFC 2119 keywords (MUST, SHOULD,
  MAY).

## Browser tests

There are no browser end-to-end tests in this repository yet. The suite currently lives in gojiberry
(`examples/canvas-editor-showcase`) because it imports gojiberry's `internal/` test packages. A change to the page's
behaviour SHOULD be checked by hand with `make serve`.

## Continuous integration

Pull requests run the tests affected by the diff and the linter. A nightly workflow runs the whole test suite and a
build of the site. A security workflow runs govulncheck. CodeQL and gosec live in the separate Code scanning workflow, which runs only when started manually while the repository is private; once the repository is public or has GitHub Code Security, its triggers SHOULD be restored to `pull_request`, `push` and `schedule`. No workflow needs a secret.
