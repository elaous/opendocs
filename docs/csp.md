# Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2)

Status: approved by the maintainer (see Decisions). Implemented in gojiberry #514 and opendocs #145 to #147.gojiberry is pinned at `v0.1.3`.

## Verdict

`'unsafe-inline'` can be removed from the page's policy with no loss of function, on two conditions that the browser
test in PR 1 MUST confirm before PR 3 lands: the Scripts sandbox moves from a `srcdoc` frame to a served file with its own
policy, and the Scripts tab keeps working offline (decision 1). If either fails and has no fix, 5.2 MUST be dropped
as PLAN.md allows, and only PR 1 (the browser test of the current policy) is kept.

## What runs inline today

| Source | Where | Inline? | Fate |
| --- | --- | --- | --- |
| `<base href>` writer | `cmd/opendocs/index.html:10-13` | yes, fixed text | hash; it MUST stay inline, since `src="base.js"` would resolve against `/d/{doc}` before the base exists |
| Boot script (crash codes, `Go`, wasm, service worker) | `cmd/opendocs/static/boot.js`, loaded with `src` (was `index.html:31-63`) | no | none; it is `'self'` |
| Recovery sheet print script | `encstore/sheet.go:82`, opened as a `blob:` window by `cmd/opendocs/encsheet.go:32-34` | yes, fixed text | hash: a `blob:` document inherits its creator's policy, so the Print button and auto-print break without it |
| Scripts sandbox bridge and the person's script | `cmd/opendocs/scripts.go:69-86`, set as `srcdoc` at `:139` (at `3a3a29f`) | yes, the second varies per run | moves to `sandbox.html` (below) |
| Piper runtime loader | `internal/readaloud/readpiper_js.go:91-103` | no: `src` plus `onload`/`onerror` set as properties | unchanged |
| Files worker | `internal/filesworker/filesworker_js.go:44` (`files-worker.js`) | no | unchanged; a worker takes the policy of its own response |

No Go code sets an `on*` attribute as a string, uses `javascript:` URLs, or calls `eval`/`Function`; the gojiberry
modules the app imports inject no script (`devreload` is server-side and not imported). `docstore/encrypt/floor_js.go:20`
builds a `Function` for a storage helper; the policy has no `'unsafe-eval'` today either, so PR 1's browser test MUST show it
works under the served policy.

## 1. The Scripts sandbox

Before PR 2 (`cmd/opendocs/scripts.go` at `3a3a29f`): the frame has `sandbox="allow-scripts"` without `allow-same-origin` (`:135`), so its
origin is opaque. Its page carries a `<meta>` policy `default-src 'none'; script-src 'unsafe-inline'` (`:72`), deletes
`fetch`, `XMLHttpRequest`, `WebSocket`, `Worker`, storage and `navigator` (`:77`), and exposes a frozen `editor` object
whose methods are `postMessage` requests to the parent (`:74-82`). The parent answers through `script.Session`
(`:114-130`). The person's script has no DOM of the page, no network and no storage; it can navigate its own frame
(`:157`). A `srcdoc` document inherits the page's policy and both policies apply, so its inline scripts need
`'unsafe-inline'` in the page's policy.

Options considered:

- Nonce per response (nginx `sub_filter` with `$request_id`, passed into `srcdoc`): rejected. The service worker caches
  `index.html` with its headers, so a cached nonce repeats; `make serve` and other hosts would need the same rewriting.
- `blob:` or `data:` frame: rejected. Local-scheme documents inherit the creator's policy, like `srcdoc`.
- Worker: rejected. A worker from a `blob:` needs `blob:` in `script-src`, and running the source needs `'unsafe-eval'`.
- Served file (chosen): an iframe whose `src` is an `http(s)` URL takes the policy of its own response, not the page's.

Design:

- `cmd/opendocs/static/sandbox.html` MUST hold the bridge of `sandboxPage` as a static inline script and keep the
  `<meta>` policy. `make dist` already copies `static/*` (`Makefile:66`).
- `runScript` MUST set `src="sandbox.html"` (resolved against `<base>`) instead of `srcdoc`, set `sandbox="allow-scripts"` on the frame when `navigator.onLine` is true (see "Offline and navigation"),
  and send the source in a first message after the frame posts `{op:"ready"}`. The bridge MUST accept the source once,
  only from `parent`, and run it by appending a `<script>` element whose text is the current wrapper (`:84-85`).
- The bridge MUST refuse to run unless `self.origin === "null"` and `parent !== self`. This keeps a top-level or
  unsandboxed load inert on any server, including `make serve`, which sends no policy.
- `nginx.conf` MUST gain `location ~ (^|/)sandbox\.html$`, which no earlier regex location (`\.wasm$`, `\.(js|css|gz)$`) may match, sending
  `sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; form-action 'none'; base-uri 'none'`,
  plus the same `nosniff`, `Referrer-Policy` and `Cache-Control` headers. `frame-ancestors 'self'` MUST be added if the
  browser test shows it holds for an opaque-origin frame (decision 3). Without it a cross-site page can frame `sandbox.html`
  and hand it source; that is harmless, since the frame has no capabilities.
- The parent MUST keep its `ev.source == frame.contentWindow` check, MUST post the source only in reply to `ready` from that
  frame (target origin `"*"`, as an opaque origin needs), and the bridge MUST ignore a second handoff.
- The timeout, the request limit, the permission checkboxes and the `editor` API MUST stay as they are.

Every current function is kept: the same API, permissions, isolation and limits. The one change a script can see is that
its frame's URL is `sandbox.html`, not `about:srcdoc`.

### Offline and navigation

- `wasmdist -shell sandbox.html` (gojiberry #514) MUST keep `sandbox.html` in the service worker's shell; `make dist` and `make serve` MUST pass it.
- Online, the frame MUST carry `sandbox="allow-scripts"` as well as the header, so a script that navigates its frame lands in
  an opaque origin, as today (measured: `location.href` and `<meta http-equiv="refresh">` both arrive with `origin` `null`).
- When `navigator.onLine` is false at run time, the frame MUST be created without the attribute, and the header alone makes
  its origin opaque. If the frame is created online and sends no `ready` within 2 seconds while the browser now reports
  offline, it MUST be replaced by a frame without the attribute. A slow connection MUST NOT select this mode.
- Header-only mode MUST fail closed: if a server omits the header, the origin is not `"null"`, the bridge returns before
  `ready`, and no source is delivered.
- Residual risk: with no attribute, a script that navigates its frame to another origin gets a page with that origin and no
  sandbox limits (measured: `location.href`, `assign`, `open(_, "_self")`, a meta refresh and a link all arrive; the app's own
  pages do not, because their policy has `frame-ancestors 'none'`). The image's
  `OPENDOCS_FRAME_ANCESTORS` adds other sites only, so it refuses `'self'` and `*`; an operator MUST NOT list the app's own
  origin in it. Offline there is no network to reach, so the gap is
  reachable only when the browser reports offline but the network works. A foreign document in that frame has full
  capabilities, including trying to navigate the app's top window, which only the browser's user-activation rules block.
- Gap: when the browser reports online but the network is down (a captive portal, a dropped VPN), the frame keeps the
  attribute, the service worker does not serve it, and the Scripts tab times out. A slow connection MUST NOT select header-only
  mode, so this stays. In-page guards (the Navigation API, a mutation
  observer for meta refresh) were tried and did not hold reliably, and MUST NOT be relied on.

## 2. Keeping hashes in sync

- Hashes MUST live only in `nginx.conf`; the build MUST NOT rewrite `index.html` or `nginx.conf`.
- Every location except the sandbox's MUST send one page policy:
  `script-src 'self' 'sha256-…' 'sha256-…' 'wasm-unsafe-eval'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'`,
  with the hashes of the base script and the recovery-sheet script in that order; the boot script moves to `boot.js` (decision 4).
- A small parser, `internal/nginxconf`, MUST return the headers of each location; the unit test and the e2e server use it.
- `internal/pagecheck` MUST compute SHA-256 over the exact text of every `<script>` without `src` in `index.html` and of
  the script in `encstore.RecoverySheet`'s output, and fail unless every page location's `script-src` equals the expected
  string, no page location contains `'unsafe-inline'`, and the sandbox location carries the sandbox policy. The failure
  MUST print the expected line. `go test ./internal/pagecheck -update` SHOULD rewrite the three lines in `nginx.conf`.
- The test MUST also fail when `index.html` gains an inline event-handler attribute or a second inline script.
- README's CSP section MUST describe the policy in words and point to `nginx.conf`; it MUST NOT copy hashes.
- `sandboxPage`'s `<meta>` policy moves into `sandbox.html`; no other file holds a policy.

## 3. Hosted voices and workers

`loadScript` adds `<script src=…>` with handlers set as properties, so it needs no inline permission. Operators MUST
still add the runtime's host to `script-src` in each page location, as the 5.1 comments show; the sandbox location needs
nothing. What changes for them: a runtime that injects an inline script or starts a `blob:` worker was blocked for
`blob:` already and will now also be blocked for inline code. The operator MUST then add that script's hash or `blob:`.
README MUST say so. In the Docker image the
operator MAY add the host or hash with `OPENDOCS_SCRIPT_SRC` instead of editing `nginx.conf`
(`docker/40-opendocs-headers.sh`); unset, the image MUST serve the headers of `nginx.conf`. The e2e voice test (`e2e/e2e_readervoices_test.go`) MUST run under the real policy.

## 4. Browser test

- `e2e/e2e_csp_test.go` MUST wrap `e2etest.Site` with `site.Handle("/", …)` so that each response carries the headers
  `internal/nginxconf` reads for the location nginx would pick. The policy under test is then `nginx.conf` itself.
- It MUST assert: the editor loads; the Scripts tab runs a script that calls `editor.commands()`, `editor.run` and,
  when allowed, `editor.text()`, and a denied permission still fails; `fetch` inside the sandbox fails; an inline
  `<script>` and an `onerror` attribute inserted into the page do not run; `sandbox.html` opened at top level runs nothing;
  the recovery sheet's script runs; no `securitypolicyviolation` occurs besides the deliberate ones.
- It MUST check that the Scripts tab works after an offline reload under the service worker.
- A test MAY run `nginx -t -c` on `nginx.conf` when `nginx` is installed, and skip otherwise.

## 5. Pull requests

0. gojiberry (`elaous/gojiberry`): `wasmdist` MUST be able to add files to the service-worker shell (decision 1). It MUST land and be
   picked up by this module before PR 2.
1. `internal/nginxconf`, the e2e handler, and `e2e_csp_test.go` against the current policy (`'unsafe-inline'` kept).
   Test: the assertions above that hold today. No user-visible change.
2. `sandbox.html`, the `src` frame with the origin guard and source handoff, and the nginx sandbox location. The page
   policy keeps `'unsafe-inline'`. Tests: existing `e2e_scripts_test.go` under the served headers, top-level refusal,
   offline run, unit test of the guard and wrapper.
3. `boot.js` replaces the boot script in `index.html` (and joins the service-worker shell); hashes replace `'unsafe-inline'` in the page locations. Tests: pagecheck hash sync with `-update`, the e2e
   inline-blocked and recovery-sheet assertions, the voice test under the policy. README CSP section.
4. CHANGELOG, roadmap and PLAN.md status.

Each PR MUST pass `make vet test` and CI and MUST get a fresh-subagent review; PR 2 and PR 3 are security-sensitive and
the review MUST cover the sandbox's isolation.

## Risks and rollback

- Offline: measured in Chromium, a frame with the `sandbox` attribute is not served by the service worker, so it cannot load
  `sandbox.html` offline; a frame without the attribute is, and the cached `sandbox` header still makes its origin opaque.
  The hybrid in "Offline and navigation" handles this.
- A whitespace edit to an inline script changes its hash; the pagecheck test catches it before merge.
- An operator who copies the page policy to every path, including `sandbox.html`, breaks the Scripts tab; README MUST
  give both policies.
- Rollback: reverting PR 3 restores `'unsafe-inline'`; PR 2 works under either policy and MAY stay.

## Decisions

Approved by the maintainer.

1. The Scripts tab MUST keep working offline: the gojiberry service-worker shell is extended first (PR 0).
2. `'unsafe-inline'` MUST NOT stay as a fallback after the hashes.
3. The sandbox policy MUST carry `frame-ancestors 'self'` if the browser test confirms it holds for the opaque-origin frame.
4. The boot script moves to `boot.js`, leaving two hashes.
