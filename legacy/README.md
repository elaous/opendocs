# OpenDocs

A narrative-first, "layout-as-code" publishing engine for RPG
rulebooks and adventures: change a stat once, every page rendering it
updates. Built on [gojiberry](https://github.com/elaous/gojiberry)'s
`gox` (JSX-for-Go, one component tree that renders to SSR HTML today
and, unchanged, to a WASM-mounted live editor, an Electron shell, or a
native Gio window later) and its `components` library, fronted by
[Gin](https://github.com/gin-gonic/gin) for local dev, with
[Encore](https://encore.dev) handlers for a real deployment and
[Atlas](https://atlasgo.io) managing the Postgres schema -- the same
architecture as gojiberry's own `examples/canvas-app`, applied to RPG
content instead of a text canvas.

It's a separate Go module (`go.mod` here `replace`s
`github.com/elaous/gojiberry` with `../gojiberry`) so it consumes
gojiberry the way a real downstream project would. **This assumes
gojiberry is checked out as a sibling directory of this repo** (both
`go build`, via the replace directive, and `make generate`/the
`@stylesheets` annotations below, via relative paths, depend on it) --
the same layout this repo was actually developed and verified against.

## What's here

- **`opendocs/schema.go`** -- the content model: `StatBlock` (a name,
  ordered `StatLine`s for the summary line, ordered `StatSection`s for
  labeled prose like `SA`/`SD`/`SW` or a spell list by level),
  `RollTable`, `ReadAloud` (boxed narration), `Section` (heading +
  prose), `Encounter` (a trap/puzzle/hazard/watch/obstacle, with an
  optional embedded `StatBlock`), and `Loot`. Deliberately
  system-agnostic: nothing here hard-codes AD&D 2e's `AC`/`THAC0` or
  5e's `AC`/`DC` -- a stat block is "ordered labeled stats + ordered
  labeled prose," and *which* labels appear is content, not schema.
  `Block` is a tagged union over all of the above (a `Kind` string plus
  one populated pointer field) so a `Chapter`'s ordered content can mix
  every block type and round-trip through JSON directly.
- **`opendocs/components.gox`** -- one gox component per block kind
  (`StatBlockView`, `RollTableView`, `ReadAloudView`, `SectionView`,
  `EncounterView`, `LootView`) plus `BlockView`, which dispatches on
  `Kind`. `StatBlockView` renders through
  `gojiberry/components.Accordion` (name as header, stats/notes as the
  panel) and `LootView`/`EncounterView` use `components.Chip` --
  proving real reuse of the shared component library, not just the
  `gox` runtime. None of them import `domrt`, so the identical
  component will drive a WASM-mounted live editor later with no
  changes, the same principle every component in `gojiberry/components`
  itself follows.
- **`opendocs/static/style.css`** -- OpenDocs's own parchment/book
  presentational layer, on top of `gojiberry/components`' shared
  `--gj-*` tokens.
- **`opendocs/pages.gox`** -- `HomePage` (chapter list) and
  `ChapterPage` (renders one chapter's blocks in order), both
  `@stylesheets`-annotated to pull in gojiberry's `base.css`/
  `accordion.css`/`chip.css` plus OpenDocs's own `static/style.css`
  automatically.
- **`opendocs/store.go`** -- plain `database/sql` business logic
  (create/get/list a chapter). A chapter's entire content (title +
  ordered blocks) is one JSONB column -- `schema.go` is the single
  source of truth for shape, so there's no separate SQL column per
  field to keep in sync as the content model grows.
- **`opendocs/seed/seed_chapter.json`** + **`opendocs/seed.go`** -- a
  real adventure draft ("Elven Dreams"), transcribed verbatim into this
  schema, `go:embed`ded and inserted the first time the `chapters`
  table is empty (`Store.SeedIfEmpty`). Exercises every block kind: 15
  stat blocks (from a friendly Blink Dog to a lich's undead spider
  swarm), 2 roll tables, a read-aloud throne-room scene, 6 encounters
  (a Danger, a Hazard, a Watch, a Puzzle, a Trap, an Obstacle), 2 loot
  callouts, and several prose sections.
- **`schema.pg.hcl`** / **`atlas.hcl`** -- the desired-state schema (one
  `chapters` table) [Atlas](https://atlasgo.io) diffs against to
  generate migrations, in the `golang-migrate` directory format
  `encore.dev/storage/sqldb.DatabaseConfig.Migrations` expects.
- **`migrations/`** -- the one migration so far
  (`1_create_chapters.up/down.sql`), hand-written since Atlas isn't
  installed in the sandbox this was built in (see "What's not verified"
  below) -- run `atlas migrate hash` once Atlas is available to
  retrofit the `atlas.sum` checksum file over it, then use `make
  db-diff name=...` for every migration after this one.
- **`docker-compose.yml`** -- Postgres 16 for local dev (host port
  5434, chosen to avoid colliding with gojiberry's own `canvas-app`
  example on 5433 or a natively-installed Postgres on 5432).
- **`opendocs/api.go`** -- the same `Store` wired into
  `//encore:api`-annotated raw handlers, for a real Encore deployment.
- **`cmd/devserver`** -- the same `Store`/pages served over a real Gin
  engine (secure-headers/CORS/rate-limit middleware, matching
  gojiberry's `examples/gin-ssr-demo`), for local dev and as a
  non-Encore deployment option. `api.go`'s Encore handlers and
  `cmd/devserver`'s Gin routes are one-for-one -- the routing layer is
  the only thing that differs.

## Running it

With Docker and [Atlas](https://atlasgo.io/docs#installation)
installed:

```
make run
```

That's `generate` (goxc, run from `../gojiberry`) + `db-up` (Postgres
via Docker Compose) + `db-migrate` (Atlas applies `migrations/`) + the
Gin dev server itself. Then open `http://localhost:8099/` -- the home
page seeds itself with the Elven Dreams chapter on first load.

Without Docker/Atlas (this sandbox's actual path, since neither was
available in it -- see below), against a natively-installed Postgres:

```
cd ../gojiberry && go run ./cmd/goxc ../OpenDocs && cd ../OpenDocs

createuser opendocs --pwprompt
createdb -O opendocs opendocs
psql -h 127.0.0.1 -U opendocs -d opendocs -f migrations/1_create_chapters.up.sql

DATABASE_URL="postgres://opendocs:opendocs@127.0.0.1:5432/opendocs?sslmode=disable" go run ./cmd/devserver
```

## What's actually verified, and how

- **`go build ./...`** -- the whole module, including `opendocs/api.go`,
  compiles against the real, published `encore.dev` module.
- **`go generate`/`goxc`** genuinely transpiles `components.gox`/
  `pages.gox` into gofmt-clean `.gox.go`, including a real cross-repo
  `@stylesheets` resource import of `gojiberry/components/*.css`.
- **A real, natively-installed Postgres 16** (this sandbox had no
  Docker daemon, so `docker-compose.yml` itself is unverified -- see
  below): `TestDevserverEndToEnd`
  (`cmd/devserver/main_test.go`) runs the real seed -> list -> view
  flow via `httptest.NewServer` against it, asserting the rendered
  chapter page contains real markup for every block kind (a stat
  block's name, a read-aloud box's title, a roll table's title, an
  encounter's name, a loot item), and that a missing chapter 404s.
- The dev server was also run directly (`go run ./cmd/devserver`) and
  hit with real `curl` requests against the seeded chapter, confirming
  by hand that `StatBlockView` renders through a genuine
  `gj-accordion-item` (gojiberry's `components.Accordion`), `LootView`
  through genuine `gj-chip` spans (`components.Chip`), and the roll
  table/read-aloud/section markup all render as designed -- not just
  that the test assertions pass.

## What's *not* verified

- **Docker** -- this sandbox has no Docker daemon, so
  `docker-compose.yml` and `make db-up` have never actually run here;
  the native-Postgres path above is what's genuinely tested.
- **Atlas** -- not installed in this sandbox, so `atlas.hcl`/
  `schema.pg.hcl` were never diffed or applied by the real `atlas`
  binary; `migrations/1_create_chapters.up.sql` was applied by hand
  with `psql` instead, and matches `schema.pg.hcl` by inspection, not
  by `atlas migrate diff` confirming zero drift. Run `atlas migrate
  hash` once Atlas is available, the same retrofit `canvas-app`'s own
  README describes.
- **Encore** -- the Encore CLI installer was blocked by this sandbox's
  network policy the same way gojiberry's own `canvas-app` README
  documents; `opendocs/api.go`'s `//encore:api` handlers compile
  against the real `encore.dev` module but have never run under
  `encore run`.

## Where this goes next

- A WASM-mounted authoring client (`domrt.Mount`/`Update`, following
  `examples/canvas-app`'s autosave client) so a chapter's blocks are
  editable in the browser instead of only seeded from JSON -- this is
  the natural next step toward the "GUI is a wrapper around the
  engine" pitch.
- `StatBlockView`'s `Accordion` currently renders every item open with
  no `OnToggle` (there's no client-side JS yet to handle the click) --
  wiring that up is a small, natural first WASM feature once the
  authoring client above exists.
- A print/PDF renderer alongside the HTML one, from the same `Chapter`/
  `Block` tree -- the "Print-Ready PDF *and* Interactive HTML from the
  same codebase" half of the original pitch, not yet built.
- Electron and Gio (mobile/desktop) targets: gojiberry's own
  `examples/gio-counter-demo` already proves the same
  props-in/`gox.Node`-out component shape drives a native Gio window,
  so `opendocs/components.gox`'s components need no changes to reach
  either target -- only a new renderer entry point, the same relationship
  `domrt` and `goxgio` already have to `gox.Node` today.
