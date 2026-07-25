// langdetect.go implements automatic language detection (task #160)
// scoped to exactly the four languages this app's own spell checker
// supports (spell.go's AvailableLanguages), not a general-purpose
// classifier: a stopword-frequency heuristic over each language's own
// handful of highest-frequency short function words (articles,
// pronouns, prepositions -- the words that differ most between
// languages and appear most densely in ordinary prose, unlike content
// words, which vary by topic) is enough to tell "en" from "es"/"fr"/
// "de" confidently, without pulling in a general n-gram model library
// (lingua-go, this task's own original ROADMAP sketch) sized for
// dozens of languages this app doesn't otherwise support at all.
package model

import "strings"

// langStopwords is each supported language's own detection word list.
// Deliberately just the highest-frequency function words, not a full
// stopword list a search engine would use -- enough to separate these
// four languages from each other, no more.
var langStopwords = map[string]map[string]bool{
	"en": wordSet("the", "and", "is", "of", "to", "a", "in", "that", "it", "for", "with", "as", "was", "on", "are", "this", "be", "have", "not"),
	"es": wordSet("el", "la", "de", "que", "y", "en", "los", "se", "del", "las", "un", "por", "con", "no", "una", "su", "para", "es", "al"),
	"fr": wordSet("le", "de", "la", "et", "les", "des", "en", "un", "une", "du", "que", "est", "pour", "dans", "qui", "pas", "sur", "au", "ce"),
	"de": wordSet("der", "die", "und", "das", "ist", "den", "von", "zu", "mit", "sich", "des", "auf", "für", "nicht", "eine", "ein", "im", "dem", "als"),
}

func wordSet(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// minSampleWords is the fewest whitespace-delimited tokens
// DetectLanguage requires before it will venture a guess -- a
// document's first few words (a title, say) don't carry enough
// stopword density for langStopwords' own lists to separate from
// noise.
const minSampleWords = 12

// minStopwordMatches is the fewest stopword hits the winning language
// must have -- below this, even a "highest score" is too thin a
// signal to act on (e.g. a document that's mostly proper nouns/
// numbers with only one or two incidental matches).
const minStopwordMatches = 3

// DetectLanguage guesses which of AvailableLanguages' own codes text
// is written in, by counting how many of its whitespace-delimited
// tokens land in each language's own langStopwords set and picking
// the highest count. ok is false when text is too short
// (minSampleWords), the winning count doesn't clear
// minStopwordMatches, or two-or-more languages tie for the win -- the
// same "don't guess without real signal" posture SpellSuggestions'
// own doc comment already takes rather than always returning
// something.
func DetectLanguage(text string) (code string, ok bool) {
	fields := strings.Fields(text)
	if len(fields) < minSampleWords {
		return "", false
	}
	scores := make(map[string]int, len(langStopwords))
	for _, f := range fields {
		w := strings.ToLower(strings.Trim(f, ".,!?;:\"'()[]{}—-"))
		if w == "" {
			continue
		}
		for lang, set := range langStopwords {
			if set[w] {
				scores[lang]++
			}
		}
	}
	best, bestScore, tie := "", 0, false
	for lang, score := range scores {
		switch {
		case score > bestScore:
			best, bestScore, tie = lang, score, false
		case score == bestScore && score > 0:
			tie = true
		}
	}
	if tie || bestScore < minStopwordMatches {
		return "", false
	}
	return best, true
}
