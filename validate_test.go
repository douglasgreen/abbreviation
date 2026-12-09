package abbreviation_test

import (
	"testing"

	"github.com/douglasgreen/abbreviation"
)

func TestHasVowel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want bool
	}{
		{"cat", true},
		{"egg", true},
		{"go", true},
		{"i", true},
		{"why", true}, // 'y' counts as a vowel.
		{"CAT", true}, // Case-insensitive.
		{"XYZ", true}, // 'Y' counts as a vowel.
		{"BCDFG", false},
		{"bcdfghjklmnpqrstvwxz", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.HasVowel(tt.in); got != tt.want {
				t.Errorf("HasVowel(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsSubsequence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		short, long string
		want        bool
	}{
		{"a", "abc", true},
		{"ace", "abcde", true},
		{"abcde", "abcde", true},
		{"aba", "abacaba", true},
		{"abcdef", "abcde", false},
		{"abdce", "abcde", false}, // Out of order.
		{"abcdez", "abcde", false},
		{"aa", "abc", false}, // A rune of long may be used only once.
		{"aa", "aab", true},
		{"A", "abc", false}, // Exact match: case matters.
		{"", "abc", true},   // Empty short is a vacuous subsequence.
		{"", "", true},
		{"éé", "ééé", true}, // Multibyte runes.
		{"ééé", "éé", false},
		{"éz", "éé", false}, // Must not panic on multibyte input.
	}
	for _, tt := range tests {
		t.Run(tt.short+"/"+tt.long, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsSubsequence(tt.short, tt.long); got != tt.want {
				t.Errorf("IsSubsequence(%q, %q) = %v, want %v", tt.short, tt.long, got, tt.want)
			}
		})
	}
}

func TestIsAcronym(t *testing.T) {
	t.Parallel()
	tests := []struct {
		short, long string
		want        bool
	}{
		{"tla", "three letter acronym", true},
		{"TLA", "three letter acronym", true}, // Case-insensitive.
		{"tla", "Three Letter Acronym", true},
		{"tla", "three  letter  acronym", true}, // Extra spaces.
		{"tla", " three letter acronym ", true}, // Leading/trailing space.
		{"tla", "three\tletter\nacronym", true}, // Any whitespace separates words.
		{"é", "éclair", true},                   // Multibyte first rune.
		{"tlal", "three letter acronym", false},
		{"tl", "three letter acronym", false}, // Not every word used.
		{"tla", "three acronym letters", false},
		{"tla", "", false},
		{"", "three letter acronym", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.short+"/"+tt.long, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsAcronym(tt.short, tt.long); got != tt.want {
				t.Errorf("IsAcronym(%q, %q) = %v, want %v", tt.short, tt.long, got, tt.want)
			}
		})
	}
}

func TestIsKnownAcronym(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want bool
	}{
		{"HTTP", true},
		{"http", true}, // Case-insensitive.
		{"Http", true},
		{"API", true},
		{"IP", true},
		{"ZZZZ", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsKnownAcronym(tt.in); got != tt.want {
				t.Errorf("IsKnownAcronym(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsLongEnough(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want bool
	}{
		{"do", false},
		{"dog", true},
		{"", false},
		{"éé", false}, // Two runes, even though four bytes.
		{"ééé", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsLongEnough(tt.in); got != tt.want {
				t.Errorf("IsLongEnough(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsShortEnough(t *testing.T) {
	t.Parallel()
	tests := []struct {
		short, long string
		want        bool
	}{
		{"cat", "catty", false},
		{"cat", "cation", true}, // Exactly half is short enough.
		{"ab", "abcd", true},
		{"ab", "abc", false},
		{"éé", "éééé", true}, // Measured in runes, not bytes.
		{"éé", "ééé", false},
	}
	for _, tt := range tests {
		t.Run(tt.short+"/"+tt.long, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsShortEnough(tt.short, tt.long); got != tt.want {
				t.Errorf("IsShortEnough(%q, %q) = %v, want %v", tt.short, tt.long, got, tt.want)
			}
		})
	}
}

func TestIsKeyword(t *testing.T) {
	t.Parallel()
	tests := []struct {
		lang abbreviation.Language
		word string
		want bool
	}{
		{abbreviation.Go, "goto", true},
		{abbreviation.PHP, "goto", true},
		{abbreviation.Go, "GOTO", true},             // Case-insensitive word.
		{abbreviation.Language("GO"), "goto", true}, // Case-insensitive language.
		{abbreviation.PHP, "match", true},           // PHP 8 keyword.
		{abbreviation.PHP, "readonly", true},
		{abbreviation.PHP, "fn", true},
		{abbreviation.PHP, "enum", true},
		{abbreviation.Go, "error", false},  // Predeclared identifier, not a keyword.
		{abbreviation.Go, "string", false}, // Predeclared identifier, not a keyword.
		{abbreviation.Go, "", false},
		{abbreviation.Language("java"), "goto", false}, // No table for java.
		{abbreviation.Language(""), "goto", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.lang)+"/"+tt.word, func(t *testing.T) {
			t.Parallel()
			if got := abbreviation.IsKeyword(tt.lang, tt.word); got != tt.want {
				t.Errorf("IsKeyword(%q, %q) = %v, want %v", tt.lang, tt.word, got, tt.want)
			}
		})
	}
}
