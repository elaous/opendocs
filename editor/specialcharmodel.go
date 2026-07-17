// specialcharmodel.go holds the special-character/symbol picker's
// pure data -- the curated character table and its search filter --
// with no js/wasm build tag, the same "pure logic gets a plain native
// unit test" split undomodel.go's own doc comment establishes for
// undo.go. specialchar.go (wasm-only) is the panel wiring on top:
// rendering the (possibly filtered) grid and inserting a clicked
// character at every live cursor.
package main

import "strings"

// specialChar is one entry in the picker's own curated table: Char is
// what actually gets inserted, Name is what filterSpecialChars matches
// search text against and what a hover title shows -- a picker of raw
// glyphs with no label would be nearly unusable for anything not
// already memorized by its Unicode name.
type specialChar struct {
	Char string
	Name string
}

// specialChars is the picker's fixed table: a deliberately curated
// set of the characters someone actually reaches for while writing
// (typographic punctuation, common symbols/currency/arrows/math, and
// the Greek alphabet), not an exhaustive Unicode browser -- the same
// "reasonable UI surface, not everything technically possible"
// tradeoff bulletlistmodel.go's own bulletListEditorLevels doc comment
// describes for the Bullet List Editor.
var specialChars = []specialChar{
	{"—", "Em Dash"},
	{"–", "En Dash"},
	{"…", "Ellipsis"},
	{" ", "Non-Breaking Space"},
	{"‑", "Non-Breaking Hyphen"},
	{"“", "Left Double Quote"},
	{"”", "Right Double Quote"},
	{"‘", "Left Single Quote"},
	{"’", "Right Single Quote"},
	{"«", "Left Guillemet"},
	{"»", "Right Guillemet"},
	{"¶", "Pilcrow"},
	{"§", "Section Sign"},
	{"†", "Dagger"},
	{"‡", "Double Dagger"},
	{"•", "Bullet"},
	{"°", "Degree Sign"},
	{"©", "Copyright"},
	{"®", "Registered Trademark"},
	{"™", "Trademark"},
	{"€", "Euro Sign"},
	{"£", "Pound Sign"},
	{"¥", "Yen Sign"},
	{"¢", "Cent Sign"},
	{"←", "Left Arrow"},
	{"→", "Right Arrow"},
	{"↑", "Up Arrow"},
	{"↓", "Down Arrow"},
	{"↔", "Left Right Arrow"},
	{"⇒", "Rightwards Double Arrow"},
	{"±", "Plus Minus Sign"},
	{"×", "Multiplication Sign"},
	{"÷", "Division Sign"},
	{"≠", "Not Equal To"},
	{"≈", "Almost Equal To"},
	{"≤", "Less Than Or Equal To"},
	{"≥", "Greater Than Or Equal To"},
	{"∞", "Infinity"},
	{"√", "Square Root"},
	{"∑", "N-Ary Summation"},
	{"∫", "Integral"},
	{"∂", "Partial Differential"},
	{"π", "Pi (Greek Small Letter)"},
	{"α", "Alpha (Greek Small Letter)"},
	{"β", "Beta (Greek Small Letter)"},
	{"γ", "Gamma (Greek Small Letter)"},
	{"δ", "Delta (Greek Small Letter)"},
	{"Δ", "Delta (Greek Capital Letter)"},
	{"λ", "Lambda (Greek Small Letter)"},
	{"μ", "Mu (Greek Small Letter)"},
	{"Σ", "Sigma (Greek Capital Letter)"},
	{"Ω", "Omega (Greek Capital Letter)"},
}

// filterSpecialChars narrows specialChars down to entries whose own
// Name contains query, case-insensitively -- the same search-as-you-
// type convention the font picker's own filtering already uses. An
// empty (or all-whitespace) query returns the full table, matching
// what the panel shows before anyone's typed anything.
func filterSpecialChars(query string) []specialChar {
	query = strings.TrimSpace(query)
	if query == "" {
		return specialChars
	}
	query = strings.ToLower(query)
	var out []specialChar
	for _, sc := range specialChars {
		if strings.Contains(strings.ToLower(sc.Name), query) {
			out = append(out, sc)
		}
	}
	return out
}
