package abbreviation

import (
	"maps"
	"slices"
	"strings"
)

// abbrevStems holds the keys of abbreviations sorted longest-first, so
// that Lookup finds the longest matching stem deterministically.
var abbrevStems []string

func init() {
	abbrevStems = make([]string, 0, len(abbreviations))
	for stem := range abbreviations {
		abbrevStems = append(abbrevStems, stem)
	}
	slices.SortFunc(abbrevStems, func(a, b string) int {
		if c := len(b) - len(a); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
}

// Lookup returns the abbreviation for word, if one is known.
//
// Matching is by word stem: the known stems in the table are matched
// as prefixes of word, case-insensitively and ignoring surrounding
// whitespace — so "abbreviate", "abbreviated", "abbreviating" and
// "abbreviation" all return "abbrev". When several stems are prefixes
// of word, the longest wins, so Lookup("multiply") returns "mul"
// (stem "multiply") rather than "multi" (stem "multipl", which serves
// "multiple"). The result is therefore deterministic.
//
// Lookup returns ("", false) if no stem is a prefix of word.
func Lookup(word string) (abbr string, ok bool) {
	word = strings.ToLower(strings.TrimSpace(word))
	for _, stem := range abbrevStems {
		if strings.HasPrefix(word, stem) {
			return abbreviations[stem], true
		}
	}
	return "", false
}

// Abbreviations returns the full stem-to-abbreviation table used by
// Lookup. A fresh copy is returned each call, so callers may freely
// modify the result without affecting the package or other callers.
func Abbreviations() map[string]string {
	return maps.Clone(abbreviations)
}
