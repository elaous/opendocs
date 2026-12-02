# Plan

This plan closes the gaps found in a read of the repository at commit 2465ae3 (2026-12-02): zine production features, documentation, test coverage, CI, code structure and deployment hardening. Each phase MUST be its own session. A phase MAY be several pull requests, each covering one numbered item or a closely related group.

## Phase 0: Decide scope

- The maintainer MUST decide whether source-comment references to gojiberry's `docs/` files stay as they are (the current choice, recorded in the README and NOTICE) or are copied here.
- The maintainer MUST decide which zine layouts to support (saddle-stitch, perfect-bound, single-sheet mini zine) and whether imposition is a PDF export option or a separate view before Phase 4 starts.

## Phase 1: Safety net

1. CI SHOULD run a small, fast subset of the browser suite on pull requests (smoke and accessibility tests) in addition to `scripts/targeted-tests.sh`. The full suite MUST stay in `e2e.yml`.
2. The nightly browser-suite workflow (`.github/workflows/e2e.yml`) SHOULD open an issue when it fails.
3. `TestDraftDescriptionFromTheDescribeAddon` SHOULD be investigated for flakiness. If it reproduces and cannot be fixed, it MUST be quarantined with a tracked issue.
4. Unit tests MUST be added for `internal/canvasdoc` (`state.go`, `furniture.go`) and the native stub of `internal/filesworker`. Coverage of `internal/searchindex/searchreplace.go` SHOULD be checked, and any missing paths added.

## Phase 2: Documentation

1. A `docs/` directory MUST be added, for this repository's own documents only, with a feature overview, a supported-formats and fidelity page, and an architecture page (wasm split, file worker, encrypted store).
2. If Phase 0 chooses to copy the gojiberry documents referenced from source comments (`docs/translating.md`, `docs/reader-voices.md`, `docs/addons.md`, `docs/scripting.md` and others), they MUST go in a separate subdirectory of `docs/`, and the comments MUST be updated to match.
3. The README MUST gain a "Status and limitations" section.
4. A `CHANGELOG.md` and a roadmap MUST be added. The roadmap MUST list the Phase 4 work.

## Phase 3: Split `cmd/opendocs`

1. A boundary map for `cmd/opendocs` (about 18,500 lines in one package) MUST be proposed and agreed before any extraction.
2. Extractions MUST be small pull requests in the pattern of #98 to #106, MUST NOT change behavior, and MUST keep `make vet test` and the e2e subset green.
3. Each extracted package SHOULD build natively where it can, so that it gains unit tests.
4. This phase MAY run in parallel with Phase 2. It MUST NOT run in parallel with Phase 4, which touches the same files.

## Phase 4: Zine production features

Steps are ordered; each builds on the last.

1. Page-count padding and signature page ordering MUST live in its own `internal/` package with table tests that run natively.
2. Imposed PDF export MUST be an option in the Import/Export tab, backed by the file worker's PDF writer. The fidelity panel MUST state what imposition changes.
3. Bleed, crop marks and an inner-margin (gutter) setting MUST be supported for folded print.
4. The "Two-page spread" view SHOULD preview the imposed result before export.
5. Each step MUST have e2e tests. A new build tag MUST get rows in the `Makefile`, `.github/workflows/pr.yml` and `scripts/targeted-tests.sh`.

## Phase 5: Deployment hardening

1. `nginx.conf` SHOULD carry a commented example of adding a host to `script-src` for hosted voice runtimes. The README already documents the requirement.
2. Replacing `'unsafe-inline'` with a nonce or hash SHOULD be investigated. The Scripts tab sandbox is security-sensitive, so the change MUST be reviewed with extra care and MUST be dropped if it cannot be done without loss of function.

## Order and dependencies

Phase 0, then Phase 1. Phases 2 and 3 MAY then run in parallel, followed by Phase 4. Phase 5 MAY run any time after Phase 1.

## For every pull request

Each pull request MUST be reviewed by a fresh subagent with no authoring context, all review feedback MUST be addressed, and the pull request MUST pass `make vet test` locally with CI green before it is merged.
