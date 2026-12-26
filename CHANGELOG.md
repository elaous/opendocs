# Changelog

Notable changes to OpenDocs, newest first.

## Unreleased

- Let the Docker image change its security headers at container start with `OPENDOCS_SCRIPT_SRC`, `OPENDOCS_FRAME_ANCESTORS` and `OPENDOCS_REFERRER_POLICY`; with none set the headers are unchanged.
- Fix: a screen reader's move in the reading copy is no longer lost when it comes within 150 ms of the page placing the selection there.
- Fix: the selection in the reading copy goes to the caret's place in the text, not to the start of its block, and stays there when the block is redrawn.

## v0.1.0 - 2026-12-20

- Refresh the committed knowledge graph in `graphify-out/` (2,966 nodes, plain-language community names); its cache and dated backups stay ignored.
- Add `docs/release-checklist.md`: what the maintainer MUST check and set before making the repository public.
- Add a one-page about site in `about/`, with an accessibility check and a GitHub Pages workflow (`docs/about-site.md`).
- Publish a transparency manifest at `/.well-known/transparency.manifest` listing the hosts and local resources of the page (`docs/transparency.md`).
- Add `make cover`, which reports statement coverage of the packages that build natively.
- Compare a 128-bit key list fingerprint, not a 48-bit code, when moving a key list to another device.
- Keep the Forms tab's lock key in memory, and say so, when the browser cannot store it; Lock clears the key backup and restore fields. The key is no longer copied to local storage as text in that case.
- Start the page with a harmless render function so a callback that runs before the first draw cannot fail.
- Clear what was typed in the Pictures tab (clip, picture search, diagram and equation forms, description drafts), the Forms tab field, the ghost text and the suggestion list when the store locks, and drop picture searches, drawings and descriptions that finish after it.
- Add Phase 7 to `PLAN.md`: verify the splits in a browser, close the gaps in coverage, transparency and the `about/` page, and make the first release.
- Update go-jose to v4.1.6 and golang.org/x/image to v0.45.0, which fix known vulnerabilities in code that OpenDocs does not call.
- Fix: a translation or grammar check still running when a document is locked no longer shows its result after the lock.
- Move the Language tab (translation and grammar check) off the `ui` struct onto `langUI`, the last split of Phase 6: `ui` reads degree 149, below the target of 150.
- Add the Language tab addendum to `docs/ui-split.md`: the design of the last split of the `ui` struct.
- Move the collaboration, comment, mention and offline notices off the `ui` struct onto `collabUI`, the fourth of the last four splits of Phase 6.
- Move the share link and the server save target off the `ui` struct onto `shareUI`, the third of the last four splits of Phase 6.
- Move the reading copy (the accessibility mirror) off the `ui` struct onto `a11yUI`, the second of the last four splits of Phase 6.
- Move the Check tab and the gated export off the `ui` struct onto `checkUI`, the first of the last four splits of Phase 6.
- Add the addendum to `docs/ui-split.md`: the design of the last four splits of the `ui` struct.
- Move "Search all documents" off the `ui` struct onto `searchAllUI`, the second split of the second set of Phase 6.
- Move the folder on this computer off the `ui` struct onto `folderUI`, the first split of the second set of Phase 6.
- Move the encrypted store off the `ui` struct onto `encUI`, the sixth and last split of Phase 6 for the first set of features.
- Move the Preferences tab, typing announcements, shared themes and stored fonts off the `ui` struct onto `prefsUI`, the fifth split of Phase 6; `check.sh` now compares string literals against `main`.
- Move the Forms tab off the `ui` struct onto `formsUI`, the fourth split of Phase 6.
- Move the Speech tab off the `ui` struct onto `speechUI`, the third split of Phase 6.
- Add the `split-ui-feature` skill: the procedure for each split of the `ui` struct, with a scan, a graph measurement and a pre-pull-request check.
- Move the Pictures tab off the `ui` struct onto `imagesUI`, the second split of Phase 6.
- Move the Add-ons tab off the `ui` struct onto `addonsUI`, the first split of Phase 6.
- Add `docs/ui-split.md`, the proposed design for splitting the `ui` struct by feature.
- Run the browser suite through `scripts/chromium.sh`: the real Openverse and Chromium update hosts no longer resolve, and the nightly uploads each browser's log and network log as `e2e-browser-logs`.
- Add Phase 6 to `PLAN.md`, the split of the `ui` struct by feature.
- Pin gojiberry at `v0.1.3`, the release that adds `wasmdist -shell`.
- Add the `merge-pr` skill: the draft, review and merge procedure, with a script that checks a pull request is ready to merge.
- Remove `'unsafe-inline'` from the page's Content Security Policy: it lists the SHA-256 of the page's inline script and of the recovery sheet's print script, the boot script is `static/boot.js`, and `go test ./internal/pagecheck -update` rewrites the hashes.
- Serve the Scripts tab sandbox as `sandbox.html` with its own policy (`sandbox allow-scripts`, `frame-ancestors 'self'`); the frame keeps its `sandbox` attribute online and relies on the header alone when the browser is offline, so the tab works offline.
- Run the browser tests under the headers of `nginx.conf` (`internal/nginxconf`), and keep `sandbox.html` and `boot.js` in the service worker through `wasmdist -shell`.
- Add a commented `script-src` example for a hosted voice runtime to every `nginx.conf` location.
- Add a scaled preview of the imposed PDF sides to the Import/Export tab.
- Add bleed, crop marks and an inner margin as print options of the imposed PDF formats.
- Add the single-sheet mini zine as an imposed PDF export option: eight pages on one landscape sheet, one sheet for every eight pages.
- Add the `add-zine-layout` skill for the zine layouts.
- Add the perfect-bound book as an imposed PDF export option, with signatures of four sheets.
- Add the saddle-stitch booklet as an imposed PDF export option (`internal/zine`), with page-count padding, sheet ordering and a fidelity note.
- Move the encrypted-store panel into `internal/enc` (`enc` PR 5, no behavior change).
- Turn the encrypted-store panel methods into `encUI` methods that reach the page through `PanelHost` (`enc` PR 4, no behavior change).
- Move the key-directory and owner-key code into `internal/enc` (`enc` PR 3, no behavior change).
- Give the key-directory and owner code a `Host` of page callbacks instead of the panel type (`enc` PR 2, no behavior change).
- Move the encrypted store's scope (target, slot and storage keys) into `internal/enc` behind getters, with native tests (`enc` PR 1).
- Move the encrypted-store error messages into `internal/enc`, with native tests (stage 1 of the `enc` extraction).
- Move reading aloud and the Reader voices tab into `internal/readaloud`, with native tests for its text helpers.
- Move the document theme and the saved-themes library into `internal/themes`, with native tests.
- Move the Speech tab into `internal/speech`, the add-on registry reader into `internal/addonjs`, and the IndexedDB vault and device secret into `internal/localstore`.
- Move the map form of the Pictures tab into `internal/mapform`, with native tests.
- Move the People tab and share links into `internal/people`, with native tests.
- Move the localStorage helpers into `internal/localstore`, with an in-memory native stub and tests.
- Move the interface language and form elements into `internal/uikit`, with native tests.
- Add the `extract-package` skill for the `cmd/opendocs` split.
- Add `PLAN.md`, a phased plan for the known gaps.
- Run the accessibility subset of the browser suite on pull requests.
- Open or update an issue when the nightly browser suite fails.
- Add unit tests for `internal/canvasdoc`, the `internal/filesworker` stub and the replace-across-documents paths.
- Add `docs/cmd-split.md`, the proposed boundary map for splitting `cmd/opendocs`.
- Add `docs/` (architecture, features, formats and fidelity, roadmap, gojiberry document links).
- Fix base href injection, add a Content Security Policy, and restrict image repositories.
