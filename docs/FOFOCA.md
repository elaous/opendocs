# Fofoca

_Fofoca (Portuguese slang): gossip, the hallway chatter -- the stuff
that's true and worth knowing but doesn't belong in a formal doc._

This is that, for opendocs. [ROADMAP.md](ROADMAP.md) is committed
future work, [CHANGELOG.md](CHANGELOG.md) is committed past work,
[POSTMORTEMS.md](POSTMORTEMS.md) is a formal writeup once a hard bug
is actually understood -- this file is none of those. It's for the
in-between: a quirk you tripped over, a thing that's true today but
might not be tomorrow, a half-formed idea nobody's committed to, a
"heads up, this is weirder than it looks" note. Low ceremony. Doesn't
need to be complete, doesn't need to stay accurate forever -- prune
anything that's gone stale or graduated into a real doc.

_(This file's own existence is a best-effort interpretation of a
request to "create a fofoca" -- if that's not what was meant, say so
and it's easy to redirect.)_

Newest first.

- **`main.gox`/`main.gox.go` are two files, not one.** `main.gox` is
  hand-written (JSX-style `gox.El(...)` markup via the `gox`
  preprocessor); `main.gox.go` is its generated output and carries a
  `// Code generated ... DO NOT EDIT.` header -- which means
  golangci-lint silently skips it by default. Any logic that ends up
  living inside that generated file (rather than in a plain
  hand-written `.go` file alongside it) is invisible to the linter.
  Found out the hard way moving `syncTick`/`syncPresence` into a real
  file for the `main.gox` split surfaced two genuinely pre-existing
  lint issues that had been sitting there the whole time.

- **The e2e/cdp suites are Chromium-count-bound, not code-bound.**
  If CI flakes and the failing scripts are a different handful each
  run with no obvious shared cause, check job concurrency before
  bisecting commits -- see POSTMORTEMS.md's own entry on this. The
  matrix-sharded CI setup exists specifically to give each shard's
  Chromium instances more room; if that job ever needs *more*
  shards rather than fewer, that's confirmation the same pressure is
  building again, not a sign the split was wrong.

- **`spellLanguageLoading`'s zero value is `false`.** Any test (or
  future feature) that polls `#doc-state` for "is this async load
  done" needs to gate on something that can only transition for a
  real reason first (a network request landing, an explicit "started"
  flag flipping) -- otherwise the poll can trivially pass before the
  async work has even begun. See POSTMORTEMS.md's
  `verify_spellcheck.ts` entry; `spellcheck_cdp_test.go`'s
  `waitForLanguageDownloadCDP` is the reference pattern.

- **Two e2e suites cover the same ground on purpose, and they can
  drift.** The Playwright `e2e/*.ts` scripts and the chromedp
  `*_cdp_test.go` files are deliberately parallel ports of the same
  scenarios (`cdptestkit_test.go`'s own doc comment explains why both
  exist). That means a race or edge case fixed in one hasn't
  necessarily been fixed in the other -- worth a quick check of the
  sibling file whenever a fix lands in just one of them.

- **This file, ROADMAP.md, and POSTMORTEMS.md overlap in spirit,
  not in bar.** If something in here turns out to matter for real
  (a decision gets made, a bug gets fully understood), move it up
  and delete it from here -- don't let the same fact live in two
  places once it's settled.
