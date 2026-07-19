`en.txt.gz` is a gzip-compressed, one-word-per-line English word list --
370,105 words, fetched from
[dwyl/english-words](https://github.com/dwyl/english-words)'s
`words_alpha.txt` (alphabetic words only, no numerals/hyphens/apostrophes),
which that repository releases under the
[Unlicense](https://unlicense.org/) (public domain). Loaded by
`../spellmodel.go`'s `loadSpellDictionary` via `go:embed` -- see that
file's own doc comment for how it's used.
