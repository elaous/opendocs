# Privacy, tracking, and ads: current state

This document is this project's own disclosure under
[DISCLOSURE.md](../DISCLOSURE.md), the network & data disclosure
addendum binding on every license this software is used under (see
[LICENSE](../LICENSE)) -- kept current as an ordinary part of
development, not written once and left to go stale.

An honest accounting of whether this codebase actually holds up the
"safe, ad-free, private, no tracking" bar -- checked by reading the
code, not asserted. Short answer: close, with one real default-on gap
(fonts/icons loaded from Google's own CDN on every page load) and a
second thing worth naming even though it's user-initiated, not
automatic (a Google Search/Translate fallback). Everything else that
talks to a third party is genuinely opt-in, requiring a deployer to
configure it.

## What's true today

- **No analytics, telemetry, or tracking scripts anywhere.**
  `editor/index.html` has no `<script>` tag pointing at any
  analytics/tracking vendor (checked directly -- no `gtag`, no
  Google Analytics, no Mixpanel/Segment/Amplitude/Hotjar/Sentry, no
  `<script src="http...">` of any kind), and none of `editor/`'s own
  Go code makes an outbound call to one either.
- **No ads.** Nothing in this codebase renders, requests, or embeds
  third-party ad content of any kind.
- **Fully offline-capable by default.** With no `?fonts=`/`?sync=`
  query param and no backend URLs configured in the Settings panel,
  the editor runs entirely client-side against LocalStorage/IndexedDB
  -- no network call of any kind is required for ordinary editing,
  saving, or reloading.
- **Every real backend integration is opt-in, not default-on.**
  Translation (task #106, DeepL via `translateserver`), grammar
  checking's local-LLM backend (task #160, `grammarllm`, an
  Ollama-style server the deployer runs), Read Aloud/Dictation (task
  #116/#117, `voiceserver`), remote document storage (`RemoteAdapter`
  talking to `docstore`), sign-in (task #141/#170, OIDC/OAuth via
  `gojiberry/auth`), and the font/special-character server-catalog
  lookup (`fontserver`, behind `?fonts=`) all require a deployer to
  explicitly configure a base URL before any request to them is ever
  made. None of these talk to a fixed, hardcoded third-party endpoint
  the software ships pointed at by default -- a deployment that never
  configures any of them never contacts any of them.

## What isn't true yet

- **Two unconditional third-party requests on every single page
  load, regardless of configuration.** `editor/index.html` loads:
  - Google Fonts' CSS for the Lora family
    (`fonts.googleapis.com/css2?family=Lora...`), and
  - Google's Material Symbols icon font, the toolbar/menu icon set
    this app's entire UI chrome depends on
    (`fonts.googleapis.com/css2?family=Material+Symbols+Outlined...`),

  both via plain `<link rel="stylesheet">` tags (plus two
  `rel="preconnect"` hints to `fonts.googleapis.com`/
  `fonts.gstatic.com`), fetched the instant the page loads -- not
  behind any opt-in flag the way every backend integration above is.
  Google (or anyone positioned to observe that traffic) sees the
  requesting IP address and referrer on every load of this app, for
  every user, with no way to turn it off short of editing
  `index.html` directly. This is the one concrete place today's
  "private, no tracking" framing doesn't fully hold -- tracked as
  ROADMAP.md's own new "self-host fonts/icons" entry (task #173):
  bundling both as static assets served alongside `index.html`/
  `main.wasm` (the same self-hosting shape `gojiberry/fontserver`
  already proves out for the *optional* font catalog) removes this
  gap entirely, with no loss of functionality.
- **A Google Search/Translate fallback exists, but only fires on an
  explicit user click.** `clipboard.go`'s Define-word and
  Search-selection actions always open a new tab to
  `google.com/search`; Translate-selection does the same to
  `translate.google.com` specifically when no `TranslateBackendURL`
  is configured (task #106's own documented fallback). Worth naming
  precisely because it does contact Google by default -- but only as
  the direct result of the user clicking "Define"/"Search"/
  "Translate" themselves, the same way clicking a link anywhere on
  the web contacts whatever site it points to; it isn't a background
  or automatic request the way the fonts/icons above are.

## Net assessment

No ads, no analytics/telemetry anywhere in the codebase, and every
real backend feature is genuinely opt-in -- that part of the claim
holds up under inspection. "No tracking" specifically doesn't fully
hold *by default* today because of the fonts/icons gap above: a
completely stock deployment, configured with nothing, still leaks a
page-load ping to Google on every visit. That's a concrete, scoped,
two-`<link>`-tag fix (task #173, ROADMAP.md) -- not a deeper
architectural problem -- and closing it is what would let this
project's own marketing actually match its code without a caveat.
