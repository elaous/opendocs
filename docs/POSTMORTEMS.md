# Postmortems

A running log of bugs that were genuinely hard to pin down -- not
every fix, just the ones where the root cause was surprising, took
real back-and-forth to isolate, or is likely to bite again in a
different shape if the underlying lesson gets forgotten. See
[ROADMAP.md](ROADMAP.md) for open work and [CHANGELOG.md](CHANGELOG.md)
for shipped-feature writeups -- this file is neither: it's about *why
a bug was hard*, kept short enough that skimming it before debugging
something that smells similar is actually worth the two minutes.

Newest first. Each entry: what it looked like, what it actually was,
and the one-line lesson.

## `verify_spellcheck.ts`'s phantom "0 fetches" failure

**Looked like:** the Playwright e2e script's own network-mock
assertion ("expected exactly one network fetch for the Spanish pack,
got 0") failing intermittently in CI, and then -- after mocking the
dictionary download to remove the real ~1.4MB network fetch as a
flakiness source -- failing *every single time* instead, even though
the preceding assertions (`spellLanguage=es`, `spellLanguageLoading=
false`) had just passed, implying the language had finished loading.

**Actually was:** a genuine race, not a mocking bug. `config.
SpellCheckLanguage` (`langpack.go`'s `saveLanguagePanel`) updates
synchronously, on the main JS/WASM thread, the moment Save is clicked
-- well before `ensureLanguageLoaded`'s own `go func(){...}()`
goroutine is even scheduled to run. `spellLanguageLoading`'s zero
value is already `false`. So polling `#doc-state` for `spellLanguage=
es && spellLanguageLoading=false` can trivially satisfy itself the
instant Save's synchronous half returns, before the goroutine -- and
therefore the actual network fetch -- has done anything at all. A real
network round-trip usually (not always) took long enough for the
goroutine to get a scheduling turn before the test's own poll fired,
masking the race; a mocked, near-instant `route.fulfill` almost never
did, which is why the failure went from "occasional" to "always" the
moment the real fetch was removed -- the mock didn't introduce the
bug, it just stopped hiding it.

The chromedp twin test (`spellcheck_cdp_test.go`'s
`waitForLanguageDownloadCDP`) had already hit and fixed this exact
race, and says so in its own doc comment -- the fix (wait for the
network request to actually land *before* trusting the `#doc-state`
poll) had just never been ported back to the Playwright script that
inspired it.

**Lesson:** a UI-state string a synchronous handler can write to
directly is not proof an async operation gated behind it has even
started, let alone finished -- gate on the async operation's own
observable side effect (here: the network request landing) first, then
trust the UI-state poll. And when two test suites cover the same
scenario from different frameworks, a race fixed in one hasn't been
fixed everywhere -- check the other one too, or leave a comment that
says explicitly it hasn't been.

## e2e/cdp suite flakiness that looked like a regression

**Looked like:** CI's browser-driven test suites (Playwright `e2e/
*.ts` and the chromedp `cdp` Go tests) failing intermittently, a
different handful of unrelated scripts each run, with timeouts and
"element not visible" errors that had no consistent single culprit --
the kind of failure pattern that invites bisecting recent commits
looking for what broke it.

**Actually was:** not a regression at all -- real Chromium-process
contention. Every `e2e/*.ts` script and every top-level chromedp test
function launches its own real (if headless) Chromium instance, and
CI was running dozens of them concurrently against a runner with a
small, fixed core count. Real browser processes contend for CPU the
same way any other heavyweight process does; past a certain
concurrency, actions that are normally instant start missing
Playwright's/chromedp's own fixed per-action timeouts, and which
scripts lose that race is inherently non-deterministic run to run --
exactly the "different handful each time" signature that made it look
like flaky product code rather than test-infrastructure contention.

**Lesson:** intermittent failures with no single consistent culprit,
across otherwise-unrelated tests, are worth checking against resource
contention (CPU, memory, concurrent heavyweight processes) before
assuming a product regression -- the fix here was purely at the CI
level (splitting the suites across a parallel job matrix, so real
concurrency comes from isolated runners instead of one process's
fixed core count) and touched zero application code. Bisecting commits
for a contention-driven flake wastes time looking for a bug that
was never there.

**Update -- the 8-shard split wasn't the end of it.** Two of the 8
shards started hanging outright: 8+ minutes stuck on a chromedp
`WaitVisible` call before `go test`'s own 10-minute binary timeout
killed the whole shard, on a *different* test each time
(`TestTemplatesEndToEndCDP` once, `TestDevAuthBypassEndToEndCDP`
another time) -- the same "no single consistent culprit" signature as
before, one level down. Also easy to miss entirely: this only ever
showed up on the `pull_request`-triggered CI run for this branch, a
*separate* run from the `push`-triggered one for the same commit (both
fire on every push to a branch with an open PR) -- and the
`pull_request` one is the one that actually gates the PR. Checking
only the run whose title matched the commit message (the `push` one)
looked like a clean, permanently-green CI the whole time it wasn't.
Confirmed not a deterministic bug the same way as the original entry:
every implicated test passed cleanly alone, and the exact failing
shard's full multi-test batch also passed cleanly (~100s total) run
locally, on a machine with more headroom than a free-tier
`ubuntu-latest` runner. Widened 8 shards to 16 (~3 cdp tests per shard,
down from ~6-8) -- see `.github/workflows/ci.yml`'s own matrix
comment. Same underlying lesson, reapplied: when a parallel split
still isn't enough, split further rather than debugging a "hang" that
turns out to be pressure, not a stuck test -- and check *every*
triggered CI run for a branch, not just the one whose name happens to
match what you're looking for.

## A JSX conversion silently ate a space between a tag and its text

**Looked like:** converting `settingspanel.gox` from explicit
`gox.El(...)` calls to JSX-style tags, `genindex`'s regenerated
`index.html` came out *almost* byte-identical to the pre-conversion
output -- except a handful of labels rendered as
`Grammar LLM backend URL<input ...>` instead of
`Grammar LLM backend URL <input ...>`, and
`<input ...>Strip image metadata...` instead of
`<input ...> Strip image metadata...`. Cosmetic-looking, easy to wave
off as "the diff tool being fussy about whitespace."

**Actually was:** gox's JSX whitespace handling works the same way
real JSX's does -- a text run's leading/trailing space gets trimmed
when it sits right at a line break inside a multi-line tag, even when
that space was directly adjacent (same source line) to a neighboring
tag. Every affected label had a `title` attribute too long to fit on
one line, so its opening tag, content, and closing tag ended up on
three separate source lines -- purely a formatting choice, with no
intended change in meaning -- and that alone was enough to drop the
space. The unaffected labels in the same file were the ones written
entirely on one line.

**Lesson:** when converting `gox.El(...)`/`gox.Text(...)` calls (which
preserve every character of a string literal verbatim) to JSX tags,
diff the *rendered output* (here: `genindex`'s regenerated
`index.html`), not just confirm the code builds -- a build error would
never have caught this, since the transpiled Go is entirely valid, just
subtly wrong. And: keep text that needs a literal space next to a tag
on the same source line as that tag; reach for `{" "}` (an explicit Go
string expression, never subject to the trim rule) if the line
genuinely needs to break there.

## An apostrophe in JSX text swallowed a real tag

**Looked like:** converting `sharepanel.gox` to JSX, `go build ./...`
passed cleanly (the generated Go was entirely valid), but `genindex`'s
regenerated `index.html` came out corrupted: `#people-owner-only`'s
paragraph rendered as `...manage sharing.&lt;/p&gt;\n\t\t\t&lt;p
id=&#34;people-error&#34;...&gt;Couldn't...` -- the literal source text
of the *next* tag, HTML-escaped, sitting inside the *previous*
paragraph's own text.

**Actually was:** a real bug in gojiberry's own transpiler
(`internal/transpile/transpile.go`'s `parseChildren`, which scans
literal JSX child text -- not Go source). It called
`skipStringLiteral` -- a helper meant for skipping over real Go
string/rune literals while scanning actual Go expressions (correct in
`transpileChunk`, `findMatchingBrace`, and attribute-value parsing) --
on plain prose text too. The apostrophe in "document's" was treated as
opening a rune literal, so the scanner blindly skipped every character
-- including the real `</p>` and `<p id="people-error"...>` tags in
between -- up to the next `'`, which happened to be the one in
"Couldn't" two paragraphs later. Both paragraphs and the tag boundary
between them were merged into a single `gox.Text(...)` call. The
immediately preceding paragraph, which has no apostrophe in its own
text (only a `→` arrow character), rendered fine -- which is what made
this take a while to localize to "apostrophes specifically," not
"any non-ASCII character."

**Lesson:** same lesson as the whitespace-trimming entry above --
diff the *rendered output*, not just confirm the code builds, when
converting hand-written `gox.El`/`gox.Text` calls (which are just Go
string literals, so `'`/`"` inside them are inert) to JSX text (which
is scanned character-by-character by a parser that, it turned out, was
reusing Go-string-literal-skipping logic somewhere it didn't belong).
Fixed at the source in `gojiberry` (`parseChildren` no longer calls
`skipStringLiteral`) rather than worked around in `sharepanel.gox`,
since any prose apostrophe followed by another quote character
anywhere later in the same tag's children could have hit this, not
just this one file.

---

_Adding an entry: keep it to the four parts above (looked like /
actually was / lesson, plus enough concrete detail -- file names,
error text -- that someone hitting something similar can pattern-match
against it). If a comment in the code already explains the fix in
full, don't duplicate that explanation here -- link to the file/commit
and keep this entry to the summary._
