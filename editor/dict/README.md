`en.txt.gz` lives in `../model/dict/` instead of here, since a
`go:embed` directive's own pattern can't reach outside the directory
tree rooted at the file that declares it (no `..` allowed) --
`../model/spellmodel.go` moved into `editor/model` (task #147), so its
embedded dictionary had to move alongside it. It's a gzip-compressed,
one-word-per-line English word list -- 370,105 words, fetched from
[dwyl/english-words](https://github.com/dwyl/english-words)'s
`words_alpha.txt` (alphabetic words only, no numerals/hyphens/apostrophes),
which that repository releases under the
[Unlicense](https://unlicense.org/) (public domain). Loaded by
`../model/spellmodel.go`'s `loadSpellDictionary` via `go:embed` -- see that
file's own doc comment for how it's used. This is the only dictionary
embedded in the wasm binary itself, so spell-check works offline with
no setup.

This directory (`editor/dict/`) holds only the three fetched-at-runtime
dictionaries below -- they're served as ordinary static files alongside
`index.html`/`main.wasm` from `editor/`'s own directory, which is why
they stay here rather than moving with `en.txt.gz`.

`es.txt.gz`/`fr.txt.gz`/`de.txt.gz` (Spanish/French/German) are the
same gzip-compressed, one-lowercase-word-per-line shape, sourced from
[lorenbrichter/Words](https://github.com/lorenbrichter/Words) (the
word list behind the word game Letterpress), which that repository
releases under [CC0 1.0 Universal](https://creativecommons.org/publicdomain/zero/1.0/)
(public domain) -- its own `Words/<ISO 639-1 code>.txt` files,
lowercased (the German list's own nouns are capitalized in the
source, per German orthography, but spellCheckRanges/completionFor
both compare lowercased) and deduplicated. Unlike `en.txt.gz`, these
are *not* embedded in the wasm binary -- they're fetched over HTTP
(same-origin, `dict/<code>.txt.gz`, served as ordinary static files
alongside `index.html`/`main.wasm`) the first time a language is
selected in Settings, and cached in IndexedDB from then on
(`../langpack.go`'s `ensureLanguageLoaded`) so a later reload or
re-selection never re-downloads it.
