// spellmodel.go holds the spell checker's pure logic -- dictionary
// loading, word tokenization, misspelled-range detection, suggestion
// generation, and Tab-autocomplete -- with no js/wasm build tag, the
// same "pure logic gets a plain native unit test" split
// layoutmodel.go's own doc comment establishes. spellcheck.go/
// langpack.go (wasm-only) are the thin rendering/context-menu/
// settings/network wiring on top; see dict/README.md for every
// dictionary's own provenance and license.
//
// English is embedded in the wasm binary itself (enDictGz below) and
// always available offline. Every other language in availableLanguages
// is fetched over HTTP and cached in IndexedDB the first time it's
// selected (langpack.go's ensureLanguageLoaded) rather than embedded,
// so picking a language you never use never costs the binary's own
// download size -- see availableLanguages' own doc comment.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"strings"
	"unicode"
)

//go:embed dict/en.txt.gz
var enDictGz []byte

// languagePack describes one downloadable spell-check dictionary.
// File is a path relative to editor/'s own served root (the same
// directory index.html/main.wasm are served from), fetched via a
// plain same-origin browser.Fetch -- no dedicated server needed, a
// language pack is just another static asset.
type languagePack struct {
	Code string
	Name string
	File string
}

// availableLanguages is the Settings panel's own "Spell check
// language" picker list (settingspanel.gox hardcodes the same codes
// as <option> values). Every non-English entry is sourced from
// lorenbrichter/Words (CC0 -- public domain; see dict/README.md), one
// plain lowercase, newline-separated, gzip-compressed word list per
// language -- the same shape dict/en.txt.gz's own embedded copy has,
// so parseWordList/gunzipToString handle either one identically.
var availableLanguages = []languagePack{
	{"en", "English", "dict/en.txt.gz"},
	{"es", "Spanish (Español)", "dict/es.txt.gz"},
	{"fr", "French (Français)", "dict/fr.txt.gz"},
	{"de", "German (Deutsch)", "dict/de.txt.gz"},
}

// languagePackByCode looks up availableLanguages by Code.
func languagePackByCode(code string) (languagePack, bool) {
	for _, p := range availableLanguages {
		if p.Code == code {
			return p, true
		}
	}
	return languagePack{}, false
}

// commonContractions are irregular contractions (mostly not/is/are/
// have/will/would verb contractions) that don't reduce to a valid base
// word by any single, reliable suffix-stripping rule -- unlike a
// regular possessive's own trailing 's (isKnownWord strips that
// generically), "isn't" minus "'t" isn't a word ("isn"), and "won't"
// doesn't even reduce to "will" by any textual rule. Merged into the
// dictionary at load time as their own lowercase entries instead.
var commonContractions = []string{
	"don't", "won't", "can't", "isn't", "aren't", "wasn't", "weren't",
	"hasn't", "haven't", "hadn't", "doesn't", "didn't", "wouldn't",
	"shouldn't", "couldn't", "mustn't", "mightn't", "needn't",
	"i'm", "you're", "he's", "she's", "it's", "we're", "they're",
	"i've", "you've", "we've", "they've",
	"i'll", "you'll", "he'll", "she'll", "it'll", "we'll", "they'll",
	"i'd", "you'd", "he'd", "she'd", "it'd", "we'd", "they'd",
	"let's", "that's", "who's", "what's", "here's", "there's",
	"y'all", "o'clock",
}

var spellDict map[string]struct{}

// loadSpellDictionary parses the embedded English word list (plus
// commonContractions) on first call -- decompressing ~370k words costs
// a few tens of milliseconds, not worth paying at package init for a
// document that never runs spell-check (View mode, or any native test
// unrelated to it) -- and caches the result for every later call.
func loadSpellDictionary() map[string]struct{} {
	if spellDict != nil {
		return spellDict
	}
	spellDict = parseWordList(enDictGz)
	for _, w := range commonContractions {
		spellDict[w] = struct{}{}
	}
	return spellDict
}

func parseWordList(gz []byte) map[string]struct{} {
	set := make(map[string]struct{}, 400000)
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return set
	}
	defer r.Close()
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		w := strings.TrimSpace(scanner.Text())
		if w != "" {
			set[w] = struct{}{}
		}
	}
	return set
}

// gunzipToString decompresses gz (a gzip-compressed word list, the
// wire format every download in availableLanguages arrives in) into
// its plain text -- langpack.go's own fetch path needs the text form,
// not just a parsed set, so it can cache it in IndexedDB for next
// time (IndexedDB stores plain JS values happily; raw gzip bytes
// don't round-trip through syscall/js the way a string does, the same
// reason gojiberry's browser.Response.Bytes() exists at all instead
// of just Text() -- see that method's own doc comment).
func gunzipToString(gz []byte) (string, error) {
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return "", err
	}
	defer r.Close()
	var b bytes.Buffer
	if _, err := b.ReadFrom(r); err != nil {
		return "", err
	}
	return b.String(), nil
}

// parseWordListText builds a word set from text (already-decompressed
// word-list text, one lowercase word per line) -- gunzipToString's own
// output, or an IndexedDB cache hit returned directly with no gzip
// step needed at all.
func parseWordListText(text string) map[string]struct{} {
	set := make(map[string]struct{}, 400000)
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		w := strings.TrimSpace(scanner.Text())
		if w != "" {
			set[w] = struct{}{}
		}
	}
	return set
}

// languageDicts caches every *non-English* language's parsed
// dictionary, keyed by code -- English lives in spellDict/
// loadSpellDictionary instead (it's always available, so it doesn't
// need the "is this one loaded yet" question dictFor answers for
// everything else).
var languageDicts = map[string]map[string]struct{}{}

// dictFor returns lang's currently-loaded dictionary and whether it's
// available yet. English ("en", or "" for whatever hasn't been
// explicitly configured) is always available, seeded lazily from the
// embedded word list on first use. Any other language must be loaded
// first via loadLanguageDictText -- langpack.go's own
// ensureLanguageLoaded, since only wasm code can fetch/cache the
// bytes; until that's happened (never selected yet, still
// downloading, or the download failed), this returns ok=false rather
// than silently falling back to a different language's dictionary.
func dictFor(lang string) (dict map[string]struct{}, ok bool) {
	if lang == "" || lang == "en" {
		return loadSpellDictionary(), true
	}
	dict, ok = languageDicts[lang]
	return dict, ok
}

// loadLanguageDictText parses text (gunzipToString's own output, or a
// dictCacheGet hit) and caches it under lang, replacing whatever was
// cached before -- langpack.go's own "the download/cache-read
// finished" step.
func loadLanguageDictText(lang, text string) {
	languageDicts[lang] = parseWordListText(text)
}

// isSpellWordRune reports whether r can appear inside a spell-checked word
// -- letters only; digits/punctuation always end a word (see
// spellCheckRanges' own internal-apostrophe handling for the one
// exception).
func isSpellWordRune(r rune) bool {
	return unicode.IsLetter(r)
}

// isKnownWord reports whether lower (already lowercased) is a real
// word: in dict, in custom (task #133's own per-user "Add to
// Dictionary" additions), or a valid word plus a trailing possessive
// 's ("editor's", "dog's") -- the one contraction/possessive shape
// regular enough to handle generically rather than needing its own
// entry in commonContractions.
func isKnownWord(lower string, dict, custom map[string]struct{}) bool {
	if _, ok := dict[lower]; ok {
		return true
	}
	if _, ok := custom[lower]; ok {
		return true
	}
	if base, ok := strings.CutSuffix(lower, "'s"); ok && base != "" {
		if _, ok := dict[base]; ok {
			return true
		}
		if _, ok := custom[base]; ok {
			return true
		}
	}
	return false
}

// spellCheckRanges tokenizes text into words (runs of letters, with an
// internal apostrophe allowed so contractions/possessives tokenize as
// one word instead of splitting on it) and returns the [lo, hi) rune-
// index range of every one isKnownWord doesn't recognize -- case-
// insensitively, so "Hello"/"HELLO" look up "hello" same as "hello"
// itself. Numbers, punctuation-only runs, and whitespace are never a
// spelling target. Ranges are returned in ascending, non-overlapping
// order.
func spellCheckRanges(text string, dict, custom map[string]struct{}) [][2]int {
	var ranges [][2]int
	runes := []rune(text)
	n := len(runes)
	i := 0
	for i < n {
		if !isSpellWordRune(runes[i]) {
			i++
			continue
		}
		start := i
		for i < n && (isSpellWordRune(runes[i]) || (runes[i] == '\'' && i+1 < n && isSpellWordRune(runes[i+1]))) {
			i++
		}
		word := strings.ToLower(string(runes[start:i]))
		if !isKnownWord(word, dict, custom) {
			ranges = append(ranges, [2]int{start, i})
		}
	}
	return ranges
}

// spellSuggestions returns up to max candidate corrections for word
// (assumed already confirmed misspelled), preferring edits one
// character away (a single deletion/insertion/substitution/adjacent-
// transposition -- covers the large majority of real typos) and only
// falling back to two-away edits if nothing at distance one is a real
// word. This is the classic Peter Norvig spelling-corrector shape:
// generating and checking candidate edits against a hash set is far
// cheaper than scoring every word in a 370k-word dictionary by edit
// distance from scratch. Suggestions are returned sorted, for
// deterministic output (there's no frequency data behind this
// dictionary to rank "most likely correct" by), capped at max.
func spellSuggestions(word string, dict, custom map[string]struct{}, max int) []string {
	lower := strings.ToLower(word)
	found := map[string]struct{}{}
	for _, cand := range editDistance1(lower) {
		if isKnownWord(cand, dict, custom) {
			found[cand] = struct{}{}
		}
	}
	if len(found) == 0 {
		for _, e1 := range editDistance1(lower) {
			for _, cand := range editDistance1(e1) {
				if isKnownWord(cand, dict, custom) {
					found[cand] = struct{}{}
				}
			}
		}
	}
	out := make([]string, 0, len(found))
	for w := range found {
		out = append(out, w)
	}
	sortStrings(out)
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// editDistance1 generates every string reachable from word by one
// deletion, adjacent transposition, single-character substitution, or
// single-character insertion -- Norvig's own "known edits" set,
// including candidates that aren't real words (spellSuggestions
// filters those out against the dictionary itself).
func editDistance1(word string) []string {
	letters := "abcdefghijklmnopqrstuvwxyz'"
	runes := []rune(word)
	n := len(runes)
	var out []string

	splice := func(i, j int) string { // runes[:i] + runes[j:]
		var b strings.Builder
		b.WriteString(string(runes[:i]))
		b.WriteString(string(runes[j:]))
		return b.String()
	}

	for i := 0; i < n; i++ { // deletions
		out = append(out, splice(i, i+1))
	}
	for i := 0; i < n-1; i++ { // transpositions
		swapped := append([]rune{}, runes...)
		swapped[i], swapped[i+1] = swapped[i+1], swapped[i]
		out = append(out, string(swapped))
	}
	for i := 0; i < n; i++ { // substitutions
		for _, l := range letters {
			if l == runes[i] {
				continue
			}
			replaced := append([]rune{}, runes...)
			replaced[i] = l
			out = append(out, string(replaced))
		}
	}
	for i := 0; i <= n; i++ { // insertions
		for _, l := range letters {
			out = append(out, string(runes[:i])+string(l)+string(runes[i:]))
		}
	}
	return out
}

// replaceSpellWord replaces buf[lo:hi) with replacement's own runes,
// inheriting formatting from the character immediately before lo (the
// same "formatted like the character immediately before each
// insertion point" rule insert() itself follows) and collapsing the
// primary cursor to just after the inserted text -- the context
// menu's own "apply a spelling suggestion" action, spellSuggestions'
// counterpart in document space. Discards every other live cursor,
// the same posture insertLink already takes, since a spelling fix is
// chosen once through a single menu click, not a per-cursor operation.
func (d *document) replaceSpellWord(lo, hi int, replacement string) {
	if hi > lo {
		d.deleteRange(lo, hi)
	}
	format := charFormat{}
	if lo > 0 {
		format = d.fmtAt(lo - 1)
	}
	runes := []rune(replacement)
	items := make([]char, len(runes))
	for i, r := range runes {
		items[i] = char{Rune: r, Fmt: format}
	}
	d.buf.InsertAt(lo, items...)
	d.Cursor, d.Anchor = lo+len(runes), lo+len(runes)
	d.ExtraCursors = nil
}

// sortStrings is a tiny insertion sort -- editDistance1's own output
// (and so spellSuggestions' capped result) is small enough (well under
// a hundred candidates even at two edits away) that pulling in "sort"
// for this one call site isn't worth it.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

// autocompleteMinPrefix is how many letters Tab-autocomplete requires
// before it offers a completion -- short enough to be useful ("wor" ->
// "world"), long enough that it doesn't fire on every other keystroke
// against an enormous, mostly-irrelevant candidate set ("a" alone
// matches thousands of words).
const autocompleteMinPrefix = 3

// wordBeforeCursor returns the run of letters (with the same internal-
// apostrophe rule spellCheckRanges' own tokenizer uses, so
// "wouldn'" mid-contraction still reads as one word) immediately
// before pos in text, and its own start index -- Tab-autocomplete's
// "what is being typed right now" lookup. ok is false if pos is out
// of range or the character immediately before it isn't itself part
// of a word (nothing to complete: the cursor is at the start of the
// document, right after whitespace/punctuation, or right after a
// completed word with a space already typed).
func wordBeforeCursor(text []rune, pos int) (start int, word string, ok bool) {
	if pos <= 0 || pos > len(text) || !isSpellWordRune(text[pos-1]) {
		return 0, "", false
	}
	i := pos
	for i > 0 {
		r := text[i-1]
		if isSpellWordRune(r) || (r == '\'' && i > 1 && isSpellWordRune(text[i-2])) {
			i--
			continue
		}
		break
	}
	return i, string(text[i:pos]), true
}

// completionFor returns the alphabetically-first word in dict/custom
// that starts with prefix (case-insensitively) and is strictly longer
// than it -- Tab-autocomplete's "what should this complete to" lookup.
// Alphabetical, not frequency-ranked, for the same reason
// spellSuggestions' own doc comment gives: this dictionary carries no
// frequency data to rank candidates by. ok is false with no such word.
func completionFor(prefix string, dict, custom map[string]struct{}) (word string, ok bool) {
	lower := strings.ToLower(prefix)
	best := ""
	consider := func(w string) {
		if len(w) > len(lower) && strings.HasPrefix(w, lower) && (best == "" || w < best) {
			best = w
		}
	}
	for w := range dict {
		consider(w)
	}
	for w := range custom {
		consider(w)
	}
	if best == "" {
		return "", false
	}
	return best, true
}
