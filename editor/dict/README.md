`en_US.aff.gz`/`en_US.dic.gz`/`hyph-en-us.txt.gz` live in
`../model/dict/` instead of here, since a `go:embed` directive's own
pattern can't reach outside the directory tree rooted at the file that
declares it (no `..` allowed) -- `../model/spell.go` moved into
`editor/model` (task #147), so its embedded dictionary had to move
alongside it, and `../model/hyphenation.go` (task #97) followed the
same rule from the start.

`en_US.aff.gz`/`en_US.dic.gz` are a real Hunspell affix file and
affix-compressed word list (task #135's own follow-on: switching
English's own embedded dictionary from a flat word list to real
Hunspell data rather than a from-scratch "Language Hub" side project
-- see `docs/ROADMAP.md`/`docs/CHANGELOG.md` for the fuller
reasoning), gzip-compressed individually. Sourced from the
`hunspell-en-us` Debian package (`en_US.aff`/`en_US.dic`, unmodified),
whose own upstream is [SCOWL](http://wordlist.sourceforge.net/)
(Spell Checker Oriented Word Lists), maintained by Kevin Atkinson --
released under a permissive notice-preservation license: "Permission
to use, copy, modify, distribute and sell these word lists... is
hereby granted without fee, provided that the above copyright notice
appears in all copies and that both that copyright notice and this
permission notice appear in supporting documentation" (Copyright
2000-2011 by Kevin Atkinson; both preserved here, in this notice).
Loaded and expanded by `../model/spell.go`'s `loadSpellDictionary` via
`go:embed` plus `../model/hunspell.go`'s `ExpandHunspellDictionary` --
see that file's own doc comment for exactly what subset of the
Hunspell affix-file format is actually supported (single-level PFX/SFX
inflection; deliberately not compounding or cross-product PFX+SFX
combinations). Two real, measured wins from this switch: `en_US.aff.gz`
+ `en_US.dic.gz` together are ~303KB gzip-compressed, versus the
previous flat list's own ~1.1MB (a ~72% smaller embedded binary
contribution) -- the "smaller downloads" ROADMAP.md's own task #135
entry called out as a real benefit of affix-compressed data, not just
"broader coverage" -- and the word list itself is a standard,
professionally-maintained dictionary (the same one Firefox/LibreOffice
ship by default) rather than a general-purpose word-game list repurposed
for spell-checking. One honest tradeoff, not a strict improvement in
every respect: SCOWL's own `en_US` expands to 159,821 words here, fewer
than the previous list's 370,105 -- the previous list (dwyl/
english-words) included many rare/informal/archaic entries SCOWL's own
curation deliberately leaves out; every common word this repo's own
tests check against (including the full existing `spell_test.go` test
suite) is still present.

`hyph-en-us.txt.gz` is the gzip-compressed, plain-text form of
`hyph-en-us.tex`'s own TeX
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
(cc0/public domain), the Go port of the algorithm itself. All three
files are embedded in the wasm binary itself (~303KB for the Hunspell
pair combined, ~17KB for the hyphenation patterns), so spell-check and
hyphenation both work offline with no setup.

This directory (`editor/dict/`) holds only the three fetched-at-runtime
dictionaries below -- they're served as ordinary static files alongside
`index.html`/`main.wasm` from `editor/`'s own directory, which is why
they stay here rather than moving with `en_US.aff.gz`/`en_US.dic.gz`.

`es.txt.gz`/`fr.txt.gz`/`de.txt.gz` (Spanish/French/German) are the
same gzip-compressed, one-lowercase-word-per-line shape, sourced from
[lorenbrichter/Words](https://github.com/lorenbrichter/Words) (the
word list behind the word game Letterpress), which that repository
releases under [CC0 1.0 Universal](https://creativecommons.org/publicdomain/zero/1.0/)
(public domain) -- its own `Words/<ISO 639-1 code>.txt` files,
lowercased (the German list's own nouns are capitalized in the
source, per German orthography, but spellCheckRanges/completionFor
both compare lowercased) and deduplicated. Unlike English's own
Hunspell dictionary, these are *not* embedded in the wasm binary --
they're fetched over HTTP (same-origin, `dict/<code>.txt.gz`, served
as ordinary static files alongside `index.html`/`main.wasm`) the first
time a language is selected in Settings, and cached in IndexedDB from
then on (`../langpack.go`'s `ensureLanguageLoaded`) so a later reload
or re-selection never re-downloads it. Not yet migrated to Hunspell
data the way English was (task #135's own follow-on) -- real Hunspell
dictionaries exist for all three (Spanish/French under MPL-2.0, German
under GPL-2+, all confirmed installable via Debian's own
`hunspell-es`/`hunspell-fr`/`hunspell-de-de` packages) and would need
no further changes to `../model/hunspell.go` (it already supports the
`UTF-8`/`long` flag-encoding modes Spanish's and French's own affix
files respectively use, beyond the plain default mode English's own
uses), but wiring them into `langpack.go`'s single-fetch-per-language
pipeline and getting each language's own attribution right is real,
separate follow-on work left open rather than rushed here.
