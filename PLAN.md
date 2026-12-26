# Plan

This plan closes the gaps found in a read of the repository at commit 2465ae3 (committed 2026-11-18, read 2026-12-02): zine production features, documentation, test coverage, CI, code structure and deployment hardening. Each phase MUST be its own session. A phase MAY be several pull requests, each covering one numbered item or a closely related group.

## Status

Last updated 2026-12-26. Phases 1 and 2 are merged (#113, #114, #120). Phase 3 is complete (#121 to #136). Phase 4 is complete (#138 to #142). Phase 5 is complete (#143 to #148, and gojiberry #514; gojiberry v0.1.3 is pinned). Phase 6 is complete (#153 to #171). Phase 7 is complete (#175 to #191): `v0.1.0` was released on 2026-12-21 and the repository is public.

| Item | State |
| --- | --- |
| Phase 0 decisions | Answered 2026-12-13; none are open (see Phase 0). |
| Phase 1.1 browser smoke job on pull requests | Merged in #113 (`browser-smoke` job in `pr.yml`, runs `make a11y-test`). Green on its first run. |
| Phase 1.2 issue on nightly failure | Merged in #113 (last step of `e2e.yml`). Untested until a nightly run fails. |
| Phase 1.3 `TestDraftDescriptionFromTheDescribeAddon` | Investigated: 10 of 10 local runs passed, not reproducible. Left unchanged. |
| Phase 1.4 unit tests | Merged in #113: `internal/canvasdoc`, the `internal/filesworker` stub, and the `ApplyReplace` and `UndoReplace` gaps (package coverage 64% to 86%). |
| Phase 2.1, 2.3, 2.4 docs, README status section, changelog, roadmap | Merged in #114. |
| Phase 2.2 gojiberry doc references | Merged in #120: references stay, `docs/gojiberry-docs.md` links them. |
| Phase 3 | Boundary map in `docs/cmd-split.md` approved 2026-12-13. Extraction 1 (`internal/uikit`) is merged (#122); extraction 2 (`internal/localstore`) is merged (#123); extraction 3 (`internal/people`) is merged (#124); extraction 4 (`internal/mapform`) is merged (#125); extraction 5 (`internal/speech`, with `internal/addonjs`, and `idbVault` and `deviceSecret` moved into `internal/localstore`) is merged (#126); extraction 6 (`internal/themes`) is merged (#127); extraction 7 (`internal/readaloud`, with `internal/jsbytes`) is merged (#128); extraction 8 (`internal/enc`) is merged: stage 1, the error helpers (#129); the design in `docs/enc-host.md` is approved 2026-12-14 and its PR 1 (the scope globals) is merged (#132), PR 2 (the `Host` in place) is merged (#133); PR 3 (the stage 2 move) is merged (#134); PR 4 (the panel host in place) is merged (#135); PR 5 (the stage 3 move of the panel) is merged (#136); `encscope.go`, `encsheet.go` and `encwrap.go` (about 150 lines, browser-bound) stay in `cmd/opendocs`. Stage 2 reaches the page only through `enc.Dir.Host`; the panel reaches the page only through `PanelHost`, as `docs/enc-host.md` designs (five pull requests). The `extract-package` skill (`.claude/skills/extract-package`) holds the procedure. |
| Phase 4 | Complete. Layouts in order: saddle-stitch (#138), perfect-bound (#139) and the single-sheet mini zine (#140), all imposed PDF exports in `internal/zine`; bleed, crop marks and inner margin (#141); imposed preview in the Import/Export tab (#142). |
| Phase 5 | Complete. 5.1 (commented `script-src` example in every `nginx.conf` location) is merged in #143. 5.2 is merged: the design in `docs/csp.md` (#144), `internal/nginxconf` and the browser tests under the `nginx.conf` headers (#145), the Scripts sandbox as `sandbox.html` (#146, with gojiberry #514 for `wasmdist -shell`), hashes in place of `'unsafe-inline'` (#147), and the changelog, roadmap, README and `merge-pr` skill (#148). gojiberry v0.1.3 (the merged `-shell` commit) is tagged and pinned in `go.mod`. |
| Phase 6 | Complete. Step 2 is done in #154 (#117 closed 2026-12-18). Step 1 (this plan) is the first pull request; step 2 stabilises the nightly browser suite (issue #117): the cause is not yet known, so the first pull request keeps the browser logs of each nightly run and stops the suite reaching the real Openverse; step 3 is the design in `docs/ui-split.md`, approved 2026-12-18 (#155); step 4 splits `ui` one feature per pull request in the order add-ons, images, speech, forms, preferences, encryption, with step 5 recorded after each; add-ons (#156) is the first split (degree 254 before and after; `main` read 254 once `docs/ui-split.md`, which names `ui`, was merged, against 252 before it); images (#157) is the second split (degree 254 to 237); speech (#159) is the third (238 to 237); forms (#160) is the fourth (237 to 215); preferences (#161) is the fifth (215 to 191); encryption (#162) is the sixth (191 to 184); folder (#163) is the first of the second set (184 to 176); search all documents (#164) is the second (176 to 169); the addendum of `docs/ui-split.md` (#165) added 7 edges, so `main` read 176; the Check tab (#166) is the first of the last four (176 to 173); the reading copy (#167) is the second (173 to 168); the share link and server target (#168) are the third (168 to 162); the collaboration notices (#169) are the fourth and last (162 to 151), one edge above the target, so the stopping rule of the addendum applied and the maintainer chose the Language tab (`langUI`) for the last edge, designed in the second addendum of `docs/ui-split.md` (#170, approved 2026-12-18); the Language tab (#171) is that split (155 on `main`, which read 151 before the addendum named `ui` again, to 149, betweenness 0.080 to 0.068), so the target of a degree below 150 is reached and step 4 is complete; step 6 records the procedure as the `split-ui-feature` skill (done after the second split). Source: `docs/plans/graph-findings.md`. |
| Phase 7 | Complete. Decisions 7.0 are answered (see 7.0) in #176. Step 2 passed on 2026-12-20 on the maintainer-side machine: `make vet test`, `make e2e-test` (third run, 0 failures including the two lock tests of #172) and `make e2e-test-experimental`; two earlier full runs each had one timing-sensitive failure that did not reproduce (`TestAnInlineEquationStandsInItsSentence`, `TestMirrorMapsEmojiAndFootnoteMarks`), and Actions jobs started no steps at that time. Step 3 is recorded in #177 and its fixes (findings 1 to 6, 13, 14 and 15) are merged (#178 to #186). Step 4 added `make cover` (#187). Step 5 added the transparency manifest (#188, #189). Step 6 added the about page and its Pages workflow (#190). Step 7 (#191) refreshed the committed graph, added `docs/release-checklist.md` for the maintainer and turned Unreleased into `v0.1.0`, released on 2026-12-21; the repository is public. Each Phase 6 split ran only its own browser tests by name; the full nightly run passed on 2026-12-18 at #154, before the splits, and on 2026-12-22 at #191, after them. Some nightly runs since then have failed (#193). GitHub Actions jobs did not start for a time from about 2026-12-18 18:56 UTC (billing), so #168 to #174 merged on local checks without CI; jobs run again. #172 fixed a lock race and added two browser tests; #173 pinned `govulncheck` v1.11.0; #174 updated go-jose and `golang.org/x/image`. |

Each pull request MUST be reviewed by a fresh subagent and merged once clean, before the next phase starts. This file MAY be out of date once a later pull request merges.

## Context for a new session

- Repository: `elaous/opendocs` (Go, js/wasm editor built with gojiberry and xango). Read `README.md` first.
- A session MUST develop on the branch the environment names and MUST NOT push to another branch without permission. Pull requests MUST be created as drafts.
- Commit subjects MUST be imperative. Source comments MUST be technical, about ten words or fewer, and MUST NOT narrate the change.
- Model tiers: sessions SHOULD start on Sonnet. Haiku SHOULD be used for search, boilerplate and read-only subagents. Opus SHOULD be used for architecture, cross-module refactors and security-sensitive work (Phase 5). Subagents MUST NOT inherit Opus.
- After creating a pull request, a fresh subagent with no authoring context MUST review it. All findings MUST be fixed or answered, and the pull request MUST be merged once clean (`make vet test` passes, CI green, no conflict).
- Go files that test natively MUST carry `//go:build !(js && wasm)` when the other test files in their package do; without it `make vet` fails for js/wasm.
- `make lint` MAY fail locally with "Go language version (go1.25) ... lower than ... 1.26.0"; CI lint is then the check.
- Browser tests need Chromium (`/opt/pw-browsers/chromium` is found automatically): `make a11y-test` takes about 90 seconds, a single test runs in about 5 seconds, and the full suite takes about 21 minutes.
- Marking a pull request ready and merging it with `gh api` was denied once by the permission classifier and worked after the maintainer said to continue. A session that is denied MUST stop and ask the maintainer.
- A session MUST spend as few tokens as the task allows: read only the files and line ranges it needs, SHOULD prefer targeted searches over whole-file reads, MUST NOT poll for CI or reviews (subscribe to the pull request and end the turn instead), and SHOULD keep replies and subagent briefs short.
- The `internal/` packages build natively and for js/wasm unless noted; `cmd/opendocs` is js/wasm only.

## Findings behind this plan

Gaps found in a read of the repository at commit 2465ae3:

- Zine production: the only related feature is the "Two-page spread" view. There is no booklet imposition, signature ordering, bleed, crop marks or gutter control, and the PDF writer lives in the file worker (`cmd/opendocs/files/`).
- Documentation: there is no `docs/` directory; source comments cite gojiberry's `docs/` files (`docs/translating.md`, `docs/reader-voices.md`, `docs/addons.md`, `docs/scripting.md`, `docs/encryption-and-passkeys.md`, `docs/e2e-helpers.md`); the README has no status or limitations section; there is no roadmap or changelog.
- Code structure: `cmd/opendocs` is about 18,500 lines in one package.
- Deployment: the CSP in `nginx.conf` blocks external scripts unless an operator edits `script-src`, and `'unsafe-inline'` stays in the page policy until the inline scripts are hashed (`docs/csp.md`).

## Phase 0: Decide scope

- Decided: source-comment references to gojiberry's `docs/` files stay as they are (as the README and NOTICE record); they are not copied here.
- Decided: all three zine layouts MUST be supported, in this order: saddle-stitch, perfect-bound, single-sheet mini zine.
- Decided: imposition MUST be a PDF export option, not a separate view.

## Phase 1: Safety net

1. Done in #113. CI runs a small, fast subset of the browser suite on pull requests (smoke and accessibility tests) in addition to `scripts/targeted-tests.sh`; the full suite MUST stay in `e2e.yml`.
2. Done in #113. The nightly browser-suite workflow (`.github/workflows/e2e.yml`) opens an issue when it fails.
3. Investigated: `TestDraftDescriptionFromTheDescribeAddon` passed 10 of 10 local runs, so it is left unchanged. If it fails again and reproduces, it MUST be quarantined with a tracked issue.
4. Done in #113. Unit tests were added for `internal/canvasdoc` (`state.go`, `furniture.go`) and the native stub of `internal/filesworker`, and the missing paths of `internal/searchindex/searchreplace.go` were covered.

## Phase 2: Documentation

1. Done. A `docs/` directory holds this repository's own documents only, with a feature overview, a supported-formats and fidelity page, and an architecture page (wasm split, file worker, encrypted store).
2. Done. The gojiberry documents referenced from source comments stay in the gojiberry repository; `docs/gojiberry-docs.md` lists each one with a link and the files that cite it.
3. Done. The README has a "Status and limitations" section.
4. Done. `CHANGELOG.md` and `docs/roadmap.md` exist; the roadmap lists the Phase 4 work. Both MUST be kept current.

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
4. The Import/Export tab SHOULD preview the imposed result before export (the "Two-page spread" view belongs to the gojiberry canvas).
5. Each step MUST have e2e tests. A new build tag MUST get rows in the `Makefile`, `.github/workflows/pr.yml` and `scripts/targeted-tests.sh`.

## Phase 5: Deployment hardening

1. Done in #143. `nginx.conf` carries a commented example of adding a host to `script-src` for hosted voice runtimes.
2. Done in #144 to #147, after the design in `docs/csp.md` was approved. Replacing `'unsafe-inline'` with a nonce or hash was investigated. The Scripts tab sandbox is security-sensitive, so the change was reviewed with extra care; it keeps every function, offline included.

## Phase 6: Split the `ui` struct by feature

`ui` (`cmd/opendocs/main.go`) is the single state struct of package `main`: 252 graph edges and a betweenness of about 0.124 (measured 2026-12-18 with `graphify update .`), 187 functions that touch it. Every feature depends on the whole struct (`docs/plans/graph-findings.md`).

1. Done in this pull request. This phase is recorded in the plan.
2. The nightly browser suite (`e2e.yml`) MUST be stable before any split, because the split relies on it. Issue #117 records 3 failures in the last 6 runs, each a different test timing out. The shared cause MUST be found and fixed without skipping a test or loosening what it checks. #117 MUST be closed only after a passing nightly run.
3. A design in `docs/ui-split.md` MUST be written and approved before any split. It lists, per feature, the fields and methods that move and the narrow dependency the feature type takes. Opus MAY review the design; no other step uses it.
4. `ui` MUST be split one feature per pull request: encryption, speech, forms, images, add-ons, preferences, starting with the feature that has the fewest cross-feature edges. `ui` MUST keep only shell state (menu, tab, title, current document). A pull request MUST NOT change behaviour.
5. After each split, `graphify update .` MUST be run and `ui`'s degree and betweenness recorded in the pull request description. The target is a degree below 150. Graphify output MUST stay local and MUST NOT be committed.
6. After the second split, the procedure MUST become a skill in `.claude/skills` with a script for its deterministic steps, as `extract-package` does.

Out of scope: the open Dependabot pull requests, the two known gaps in `docs/csp.md`, and new features.

## Phase 7: Verify and release

Phases 3 to 6 changed the structure of `cmd/opendocs` and the full browser suite has not run since. Phase 7 checks the result, closes the gaps against the maintainer's global rules (a site, test coverage, a transparency manifest, a current committed graph) and makes the first release.

### 7.0 Decisions

Answered 2026-12-20 by the maintainer.

- Version of the first release: `v0.1.0`.
- Visibility: the repository becomes public with the release. The `open-source-readiness` skill MUST run before it, and its suggested settings MUST go to the maintainer as one list. The session MUST NOT change the repository's visibility; the maintainer does, after step 7 merges.
- `about/` is served by GitHub Pages, from a workflow. Pages needs GitHub Pro while the repository is private, so it MAY go live only once the repository is public. The maintainer gives the app address when step 6 starts.

### Steps

1. Done in this pull request. This phase is recorded in the plan.
2. The nightly workflow's full run (`make e2e-test` and `make e2e-test-experimental`; forms and maps moved in the splits) and the pull request workflow (`make vet test`, `make lint`, the security job) MUST pass on `main` at or after #174, in GitHub Actions once jobs start again, or on the maintainer's computer while they do not. A failure MUST be fixed without skipping a test or loosening what it checks, one pull request per cause. The two lock tests from #172 MUST be among the passing tests.
3. A whole-repository review MUST be run on Sonnet by a fresh subagent with no authoring context; a security-sensitive finding MUST get a second look on Opus. It looks for integration problems between the feature types of Phase 6 and the packages of Phase 3: duplicated state, a feature type reaching another through `ui`, dead code left by the splits. Findings MUST be recorded in `docs/plans/review-YYYY-MM-DD.md`, named for the review's date; each fix MUST be its own pull request and MUST NOT change behaviour unless the finding is a bug.
4. A `make cover` target and a script MUST report total statement coverage of the native packages; `README.md` MUST state the number and the date, and that `cmd/opendocs` (js/wasm only) is not counted. A coverage gate in CI MAY be added only with a threshold the maintainer sets.
5. A transparency manifest MUST be added at the path and in the format `elaous/transparency` defines; the session MUST read that repository first (it may need adding to the session). It lists every outbound host the page can reach, found from the code of OpenDocs and of gojiberry at the pinned version, not from this list: the default hosts (Openverse and Wikimedia Commons through `cmd/opendocs/imagesearch.go`; Nominatim and the OpenStreetMap tiles through `internal/mapform`, in `experimental` builds only), and, as a category each, the endpoints an operator configures (map, image repositories, push, telemetry, hosted voices, speech contributions, the encryption directory, live collaboration, extra `script-src` hosts).
6. A one-page site MUST be added in `about/` (plain HTML and CSS, no build step): what OpenDocs does, its status, a link to the app and to the repository, and the credits that `NOTICE` requires. An axe check of `about/index.html` MUST be added to `make a11y-test` and pass. The app link MUST be the address the maintainer gives when the step starts (the code names `app.opendocs.io`). Serving it is part of the step, through a GitHub Pages workflow; the step MAY be marked done before the site is live, because Pages goes live only once the repository is public, after step 7. A setting only the maintainer can change MUST be handed to them as exact steps.
7. Done in #191. The release pull request MUST bring `PLAN.md`, `docs/roadmap.md` and `README.md` up to date, turn `CHANGELOG.md`'s Unreleased heading into the version heading, run `graphify label` and `/graphify --update` (items 7 and 10 of `docs/plans/graph-findings.md`), and refresh the committed `graphify-out/` (last committed in #116, 2026-12-07) without its cache or dated backups; this replaces Phase 6 step 5's rule that graph output stays local. The `open-source-readiness` skill MUST run as part of this step, before the maintainer changes visibility; if the session cannot run it, the step MUST hand the maintainer an equivalent checklist. After it merges, `v0.1.0` MUST be tagged on `main` and a GitHub release made from the changelog section; the session MUST then hand the maintainer the visibility change and the Pages settings as exact steps. Step 7 MUST NOT start before step 2 passes and step 3's findings are handled.

CI: while GitHub Actions starts no jobs, a Phase 7 pull request MAY merge on local checks (`make vet test`, `make lint`, and the browser tests it touches), with a comment on the pull request naming the checks that did not start. This replaces "CI green" in "For every pull request" for Phase 7 only.

Out of scope: new features, the open Dependabot pull requests (handled separately), the two known gaps in `docs/csp.md`, and changing the repository's visibility, which only the maintainer does, after step 7 merges.

## Order and dependencies

Phase 0, then Phase 1. Phases 2 and 3 MAY then run in parallel, followed by Phase 4. Phase 5 MAY run any time after Phase 1. Phase 6 follows Phase 3 and MUST NOT run in parallel with another change to `cmd/opendocs`. Phase 7 follows Phase 6; its step 2 comes first, steps 3 to 6 MAY run in any order after it, and step 7 is last.

## For every pull request

Each pull request MUST be reviewed by a fresh subagent with no authoring context, all review feedback MUST be addressed, and the pull request MUST pass `make vet test` locally with CI green before it is merged.
