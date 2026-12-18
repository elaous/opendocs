# Contributing to OpenDocs

Thanks for helping. Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). Contributions are
accepted on the terms in [Licence of contributions](#licence-of-contributions).

## Before you start

- Open an issue before a large change so the direction can be agreed first.
- Vulnerabilities MUST be reported privately, see [SECURITY.md](SECURITY.md).
- Problems in the `github.com/elaous/gojiberry` packages SHOULD be reported in the gojiberry repository, and problems in
  the `github.com/elaous/xango` packages (including `xgc`) in the xango repository.

## Development setup

OpenDocs needs Go 1.26 or later. The gojiberry and xango modules are fetched like any other dependency.

```bash
make vet test                                   # vet natively, for js/wasm and for each build-tag set, test natively
make lint                                       # same tag sets; needs golangci-lint v2.15.0, the version CI pins
make generate                                   # regenerate internal/canvasdoc/app.xg.go after editing app.xg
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

The browser end-to-end suite lives in the `e2e/` package and runs nightly, not on pull requests (see the "End-to-end
tests" section of [README.md](README.md)). A change to the page's behaviour SHOULD be checked by hand with `make serve`
and, when it touches something an `e2e/` test covers, by running that test with
`GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -run <name> ./e2e`. A change to the menus, dialogs, focus or keyboard
handling SHOULD also pass `make a11y-test`. A change to text the tests assert MUST update the test in the same pull
request. A new test MUST carry the `e2e` build tag. `make` runs the browser through `scripts/chromium.sh`; to do the same by hand, set `CHROMIUM=$PWD/scripts/chromium.sh`, and `E2E_BROWSER_LOGS=DIR` keeps each browser's logs. To re-run chosen tests in CI, start `e2e.yml` with `run=selected` and a `go test -run` regexp in `tests`.

## Continuous integration

Pull requests run the tests affected by the diff and the linter over every build-tag set the Makefile lists.
`nightly.yml` runs the unit tests and a build of the site; `e2e.yml` runs the browser end-to-end suite. A security
workflow runs govulncheck. CodeQL and gosec live in the separate Code scanning workflow, which runs only when started
manually while the repository is private; once the repository is public or has GitHub Code Security, its triggers SHOULD
be restored to `pull_request`, `push` and `schedule`. No workflow needs a secret.

## Licence of contributions

The project is under the GNU AGPL, version 3, and also offers a commercial licence ([COMMERCIAL.md](COMMERCIAL.md)). To be
able to do both, a contribution is accepted on these terms (a short contributor agreement; a lawyer should review the final
wording):

1. You wrote the contribution, or you have the right to give it, and nobody else's rights or employer's terms stand in the
   way.
2. You license it to everyone under the GNU AGPL, version 3, like the rest of the project.
3. You also grant the project's owner a perpetual, worldwide, non-exclusive, royalty-free licence to use, change and
   sublicense your contribution under other terms, including the commercial licence, and to relicense it under another free
   software licence if the project moves to one.
4. You keep the copyright in your contribution.

Sending a pull request says you agree. If you cannot agree, say so in the pull request and we will talk about it before
anything is merged.
