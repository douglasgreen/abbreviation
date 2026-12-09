package abbreviation

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MinAbbreviationLength is the minimum length, in runes, of an
// abbreviation.
const MinAbbreviationLength = 3

// HasVowel reports whether s contains a vowel. The check is
// case-insensitive, and 'y' counts as a vowel ("why", "try").
func HasVowel(s string) bool {
	for _, r := range s {
		switch unicode.ToLower(r) {
		case 'a', 'e', 'i', 'o', 'u', 'y':
			return true
		}
	}
	return false
}

// IsSubsequence reports whether every rune of short appears in long, in
// the same order, though not necessarily consecutively. Each rune of
// long is used at most once, so IsSubsequence("aa", "abc") is false.
// The comparison is exact: "A" is not a subsequence of "abc".
// An empty short is a subsequence of any long, including an empty one.
func IsSubsequence(short, long string) bool {
	longRunes := []rune(long)
	i := 0
	for _, r := range short {
		for i < len(longRunes) && longRunes[i] != r {
			i++
		}
		if i == len(longRunes) {
			return false
		}
		i++ // Consume the matched rune: it cannot be reused.
	}
	return true
}

// IsAcronym reports whether short is an acronym of long: short's runes
// are, in order, the first rune of each whitespace-separated word in
// long, and every word is used. The comparison is case-insensitive, so
// "TLA" is an acronym of "three letter acronym". An empty short is an
// acronym of nothing.
func IsAcronym(short, long string) bool {
	words := strings.Fields(long)
	shortRunes := []rune(short)
	if len(shortRunes) == 0 || len(shortRunes) != len(words) {
		return false
	}
	for i, word := range words {
		first, _ := utf8.DecodeRuneInString(word)
		if unicode.ToLower(first) != unicode.ToLower(shortRunes[i]) {
			return false
		}
	}
	return true
}

// IsKnownAcronym reports whether s is a recognised IT acronym, such as
// "HTTP" or "API". The check is case-insensitive.
func IsKnownAcronym(s string) bool {
	_, ok := knownAcronyms[strings.ToUpper(s)]
	return ok
}

// IsLongEnough reports whether short is at least MinAbbreviationLength
// runes long.
func IsLongEnough(short string) bool {
	return utf8.RuneCountInString(short) >= MinAbbreviationLength
}

// IsShortEnough reports whether short is at most half the length of
// long, measured in runes. It is a pure length relation: callers that
// also require a non-empty abbreviation should use IsLongEnough too.
func IsShortEnough(short, long string) bool {
	return 2*utf8.RuneCountInString(short) <= utf8.RuneCountInString(long)
}
