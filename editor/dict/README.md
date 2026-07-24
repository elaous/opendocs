`en.txt.gz`/`hyph-en-us.txt.gz` live in `../model/dict/` instead of
here, since a `go:embed` directive's own pattern can't reach outside
the directory tree rooted at the file that declares it (no `..`
allowed) -- `../model/spell.go` moved into `editor/model` (task #147),
so its embedded dictionary had to move alongside it, and
`../model/hyphenation.go` (task #97) followed the same rule from the
start. `en.txt.gz` is a gzip-compressed, one-word-per-line English
word list -- 370,105 words, fetched from
[dwyl/english-words](https://github.com/dwyl/english-words)'s
`words_alpha.txt` (alphabetic words only, no numerals/hyphens/apostrophes),
which that repository releases under the
[Unlicense](https://unlicense.org/) (public domain). Loaded by
`../model/spell.go`'s `loadSpellDictionary` via `go:embed` -- see that
file's own doc comment for how it's used. `hyph-en-us.txt.gz` is the
gzip-compressed, plain-text form of `hyph-en-us.tex`'s own TeX
hyphenation patterns (Liang's algorithm -- the same one TeX itself has
used since the 1980s), from
[hyphenation/tex-hyphen](https://github.com/hyphenation/tex-hyphen)
(`hyph-utf8/tex/generic/hyph-utf8/patterns/txt/hyph-en-us.pat.txt`),
authored by Gerard D.C. Kuiken (Copyright (C) 1990, 2004, 2005) and
released under a free-redistribution license: "Copying and
distribution of this file, with or without modification, are
permitted in any medium without royalty provided the copyright notice
and this notice are preserved" (both preserved here, in this notice).
Loaded by `../model/hyphenation.go`'s `loadHyphenationPatterns` via
[speedata/hyphenation](https://github.com/speedata/hyphenation)
(cc0/public domain), the Go port of the algorithm itself. Both are
embedded in the wasm binary itself (~1.1MB and ~17KB compressed,
respectively), so spell-check and hyphenation both work offline with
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
