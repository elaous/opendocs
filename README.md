<img src="editor/assets/brand/wordmark.png" alt="OpenDocs" height="48">

[![CI](https://github.com/elaous/opendocs/actions/workflows/ci.yml/badge.svg)](https://github.com/elaous/opendocs/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/badge/coverage-81%25-yellowgreen)](docs/TESTING.md)

<sub>Coverage is a static, hand-updated number (`go test -cover ./...`
across the natively-testable packages: `model`, `storage`,
`telemetry`, `grammarllm`, `export`, `docximport`, `cmd/import`,
`cmd/genindex` — 81.4% combined, last checked 2026-07-25), not a live
badge — this repo is private, and the usual live-coverage services
(Codecov/Coveralls) need either a paid private-repo plan or a one-time
account/token setup this session can't do on its own. It also excludes
the `editor` package itself: nearly all of it is `//go:build js &&
wasm` browser wiring with no native statements to instrument, and is
instead exercised by the Playwright e2e suite (see
[docs/TESTING.md](docs/TESTING.md)), which Go's coverage tooling
doesn't fold into this number without extra `GOCOVERDIR`/`covdata`
WASM-instrumentation plumbing not set up here.</sub>

An "Open IDE for Publishing": a block-based editor (Notion/Google Docs
-style writing) with a design/layout layer on top (the "InDesign"
half), aimed at RPG rulebooks/adventures and technical documentation.
Built on [gojiberry](https://github.com/elaous/gojiberry)'s `gox`
(one component tree renders to SSR HTML, a WASM-mounted DOM, or a
native Gio window) and, for the editor specifically, its
canvas-rendered text engine (`domrt/html`'s `Context2D`, the way
Google Docs' own editor renders — not `contenteditable`, not a
`<textarea>`).

Further reading, split out of this file to keep it short:
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) (a file-by-file
walkthrough of `editor/`), [docs/TESTING.md](docs/TESTING.md) (what's
verified and how), [docs/MANUAL_TESTING.md](docs/MANUAL_TESTING.md)
(a human-walkable checklist for the things easier to judge by eye than
to assert on), [docs/ROADMAP.md](docs/ROADMAP.md) (known gaps, not
oversights), [docs/POSTMORTEMS.md](docs/POSTMORTEMS.md) (bugs that
were genuinely hard to pin down, and the lesson each one left),
[docs/FOFOCA.md](docs/FOFOCA.md) (informal running notes -- quirks and
near-misses that don't fit anywhere else), [docs/LIMITS.md](docs/LIMITS.md)
(what actually bounds document/page/table/image size today, checked
against the code), and [docs/PRIVACY.md](docs/PRIVACY.md) (an honest
check of this project's own "safe, ad-free, private, no tracking"
framing against what the
code actually does).

## Where things stand

The project has gone through two directions so far — captured
honestly below rather than pretending only the current one ever
existed:

1. **`legacy/`** — the original direction: a server-rendered RPG
   content viewer (Encore + Atlas + Postgres + Gin, gox pages over
   static seed content). Still builds and its tests still pass; kept
   as a working reference, not deleted. See `legacy/README.md`.
2. **`editor/`** (current) — the actual "Open IDE" bet: a canvas
   -rendered, WASM-driven block editor, ported from and generalizing
   gojiberry's `examples/canvas-editor-app`.

## `editor/`

A separate Go module (`go.mod` here `replace`s
`github.com/elaous/gojiberry` with `../gojiberry`) — assumes gojiberry
is checked out as a sibling directory of this repo, the same
convention `legacy/` uses and gojiberry's own README documents for
external consumers. The document model (a multi-cursor `GapBuffer`
of runes), layout engine (pages, columns, frames), canvas rendering,
and every editor feature built on top of them (styles, typography,
images, sync/collaboration, scripting, and the rest) are documented
file by file in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## `electron/`

A real, installable desktop app (task #175) -- the same `editor/`
bundle unmodified, packaged inside an Electron shell rather than
served to a browser tab. See [electron/README.md](electron/README.md).

## Running it

```
cd editor
go test .          # builds main.wasm, runs it through a real headless
                    # Chromium via Playwright (in parallel across
                    # several scripts), asserting on every block kind,
                    # shortcut, and regression -- see e2e/testkit.ts
```

Or in a browser:

```
cd editor
make wasm
python3 -m http.server 8080
# open http://localhost:8080/
```

To try live collaboration, run a `gojiberry/syncserver` relay
alongside it (`Strategy: crdt.MergeCharCRDT` — it must match what the
client uses, or edits merge incorrectly, see `syncserver.Config`'s doc
comment) and open the same page with the same `?sync=` value in two
tabs (or two separate browser profiles, so they don't share
`localStorage`):

```
GOJIBERRY_SYNC_ADDR=:8081 go run ./cmd/syncserver   # from gojiberry's root, once Config.Strategy is set there
# then, with editor/ served as above:
# http://localhost:8080/?sync=http://localhost:8081  in two separate browser profiles
```

For manual testing, `?debug=1` prints the same `#doc-state` summary
every e2e script already reads (cursor/selection, formatting, column
layout, block kinds, ...) to the browser console, one line per real
state change rather than one per redraw — `http://localhost:8080/?debug=1`.
Off by default; nothing extra runs or logs without the query param.

See [docs/TESTING.md](docs/TESTING.md) for what all of this actually
verifies and how the e2e suite is structured.

### Git hooks (lint before you push)

CI runs `make lint` on every push and PR, but catching a lint failure
locally saves the round trip. Opt in once per clone:

```
git config core.hooksPath .githooks
```

This points git at `.githooks/pre-push` (checked into this repo, since
`.git/hooks/` itself never is), which runs `make lint` before any
`git push` leaves your machine.

### Run with Docker

`docker-compose.yml` runs the whole app: the client plus all five
`gojiberry` backend services (docstore, fontserver, syncserver,
translateserver, voiceserver), each in its own container. Run from the
*parent* directory of both this repo and `gojiberry`, with both checked
out as siblings (the same layout `go.mod`'s own `replace` directive
already assumes):

```
docker compose -f opendocs/docker-compose.yml up --build
# client:         http://localhost:8888
# docstore:       http://localhost:8090
# fontserver:     http://localhost:8082
# syncserver:     http://localhost:8080
# translateserver: http://localhost:8083
# voiceserver:    http://localhost:8084
```

Open `http://localhost:8888`, then point it at whichever backends you
want from its own UI -- see `docker-compose.yml`'s own top comment for
exactly which Settings panel field or URL query param each one needs
(a container's own internal hostname is never reachable from a
browser running on the host, only `localhost:<published-port>`).

### Local LLM (Ollama), for grammar-check

`scripts/start-ollama.sh` sets up and runs a local
[Ollama](https://ollama.com) model service at `http://localhost:11434`
-- the local-LLM grammar-check backend
[docs/ROADMAP.md](docs/ROADMAP.md)'s own "Further spell/grammar work
sketched out" entry describes (task #160). It requires the `ollama`
CLI already installed (see [ollama.com/download](https://ollama.com/download)
-- this script doesn't attempt to install `ollama` itself); it starts
the `ollama serve` daemon if one isn't already running, downloads the
chosen model the first time it's needed (a no-op on every run after
that), and leaves the server running in the foreground:

```
./scripts/start-ollama.sh              # interactive checkbox-style model picker
OLLAMA_MODEL=mistral ./scripts/start-ollama.sh   # non-interactive, via env var
./scripts/start-ollama.sh --model gemma2         # non-interactive, via flag
./scripts/start-ollama.sh --check                # dry run, no side effects
./scripts/start-ollama.sh --help
```

### Voice (Read Aloud/Dictation), via Piper/whisper.cpp

Read Aloud (task #116) and Dictation (task #117) both talk to a
`gojiberry/voiceserver` deployment (`AppConfig.VoiceBackendURL`, the
Settings panel's own "Voice backend URL" field) rather than the
browser's own built-in `SpeechSynthesis`/`SpeechRecognition` APIs --
see [docs/ROADMAP.md](docs/ROADMAP.md)'s own updated entry for why.
`voiceserver` execs a local [Piper](https://github.com/OHF-Voice/piper1-gpl)
install for `/speak` and a local
[whisper.cpp](https://github.com/ggml-org/whisper.cpp)-compatible CLI
(plain `whisper.cpp`, or [go-whisper](https://github.com/mutablelogic/go-whisper),
which wraps it) for `/transcribe` -- install each yourself (there's no
setup script here the way `scripts/start-ollama.sh` gives Ollama,
since neither tool has that project's own one-command installer), then
point the server at both:

```
GOJIBERRY_VOICESERVER_PIPER_BINARY=/path/to/piper \
GOJIBERRY_VOICESERVER_PIPER_MODEL=/path/to/voice.onnx \
GOJIBERRY_VOICESERVER_WHISPER_BINARY=/path/to/whisper-cli \
GOJIBERRY_VOICESERVER_WHISPER_MODEL=/path/to/ggml-model.bin \
  go run ./cmd/voiceserver   # from gojiberry's own root
```

Either binary/model pair left unset still starts the server -- that
route just reports 503 until configured, the same posture
`translateserver` takes with no DeepL key set.

## Language support

Most of the editor is script/language-agnostic by construction: typing,
formatting, layout, export, comments, and so on don't inspect document
text at all. A handful of features do read the text itself, and those
are currently limited in scope:

- **Spell check and autocomplete** (task #79/#105) ship dictionaries
  for four languages: English, Spanish (Español), French (Français),
  and German (Deutsch) -- see `model.AvailableLanguages`
  (`editor/model/spell.go`). Automatic language detection (task #160,
  `model.DetectLanguage`) only ever guesses among these same four; a
  document in any other language is simply never offered a switch.
- **Hyphenation** (task #97) is English-only, full stop: it embeds one
  pattern file, US English TeX hyphenation patterns
  (`editor/model/hyphenation.go`'s `dict/hyph-en-us.txt.gz`). Hyphenate
  on a document in any other language and nothing useful happens --
  there's no pattern data to hyphenate against.
- **Grammar check's three offline pattern rules** (task #115,
  `editor/model/grammar.go`) assume Latin-script `.`/`!`/`?` sentence-
  ending punctuation and a letter-case distinction (missing-
  capitalization detection has nothing to detect in a script with no
  case at all -- Chinese, Japanese, Thai, Arabic, and so on -- so it
  silently never fires there, not incorrectly, just uselessly). The
  "repeated word"/"extra spaces" rules are more general but still lean
  on ASCII whitespace as a word separator, which doesn't hold for
  scripts like Chinese/Japanese that don't reliably space words at
  all. The optional local-LLM grammar backend (task #160,
  `editor/grammarllm`) has no such limitation -- its prompt never
  mentions English, and a capable model responds in whatever language
  the text itself is in.
- **Read Aloud** (task #116) speaks through whichever single Piper
  voice model `gojiberry/voiceserver` is configured with server-side
  -- there's no per-document or per-language voice selection, so one
  deployment effectively speaks one language (commonly English, since
  that's the easiest Piper voice to find). Dictation (task #117)
  is less restrictive: whisper.cpp's own standard multilingual models
  transcribe many languages out of the box, so this one is only as
  English-limited as whichever whisper model an operator chooses to
  configure (an `*.en`-suffixed model is the English-only variant;
  the plain multilingual ones aren't).

See [docs/ROADMAP.md](docs/ROADMAP.md)'s own "Language support:
closing the English-only gaps" entry for the plan to close these.

## Roadmap

See [docs/ROADMAP.md](docs/ROADMAP.md) for known gaps, prioritized,
including what's next and what's deliberately deferred.

## License

Free for noncommercial use under the [PolyForm Noncommercial License
1.0.0](LICENSE) -- personal projects, research, education, and use by
charitable/public-interest organizations, source available at no
charge. Commercial use (running this as part of a business or a paid
product) needs a separate [commercial license](COMMERCIAL-LICENSE.md).

Both licenses carry a binding [network & data disclosure
addendum](DISCLOSURE.md): any network endpoint the software (or a
bundled third-party dependency) talks to, plus any Web
Worker/Service Worker/cookie/hardware access, must be disclosed along
with its purpose, to the best of the discloser's ability to determine
it. See [docs/PRIVACY.md](docs/PRIVACY.md) for this project's own
current disclosure under that addendum.
