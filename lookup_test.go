package abbreviation_test

import (
	"testing"

	"github.com/douglasgreen/abbreviation"
)

func TestLookup(t *testing.T) {
	t.Parallel()
	tests := []struct {
		word string
		want string
		ok   bool
	}{
		// Stems match inflected forms.
		{"abbreviate", "abbrev", true},
		{"abbreviates", "abbrev", true},
		{"abbreviated", "abbrev", true},
		{"abbreviating", "abbrev", true},
		{"abbreviation", "abbrev", true},
		// Case and surrounding whitespace are ignored.
		{"Abbreviate", "abbrev", true},
		{"  abbreviation  ", "abbrev", true},
		// Entries added or corrected to match the README list.
		{"allocate", "alloc", true},
		{"allocation", "alloc", true},
		{"correlate", "corr", true},
		{"correlation", "corr", true},
		{"covariance", "covar", true},
		{"infinite", "inf", true},
		{"infinity", "inf", true},
		{"configure", "config", true},
		{"configuration", "config", true},
		{"implement", "impl", true},
		{"implementation", "impl", true},
		// The longest matching stem wins.
		{"multiply", "mul", true},
		{"multiplying", "mul", true},
		{"multiplies", "multi", true}, // Only the "multipl" stem matches.
		{"multiple", "multi", true},
		{"multiplier", "multi", true},
		{"deserialization", "deser", true},
		// Misses: a stem must be a prefix, not merely a substring.
		{"abbrevia", "", false},
		{"xabbreviate", "", false},
		{"xyz", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			t.Parallel()
			got, ok := abbreviation.Lookup(tt.word)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Lookup(%q) = %q, %v, want %q, %v", tt.word, got, ok, tt.want, tt.ok)
			}
		})
	}
}

// TestLookupDeterministic guards against results depending on Go map
// iteration order: "deserialization" contains both the stem
// "deserial" and the unrelated stem "serial".
func TestLookupDeterministic(t *testing.T) {
	t.Parallel()
	for range 100 {
		got, ok := abbreviation.Lookup("deserialization")
		if !ok || got != "deser" {
			t.Fatalf("Lookup(deserialization) = %q, %v; want deser, true", got, ok)
		}
	}
}

func TestAbbreviationsReturnsCopy(t *testing.T) {
	t.Parallel()
	table := abbreviation.Abbreviations()
	if len(table) == 0 {
		t.Fatal("Abbreviations() returned an empty table")
	}
	// Mutating the returned copy must not affect the package.
	delete(table, "abbreviat")
	table["abbreviat"] = "bogus"
	if got, ok := abbreviation.Lookup("abbreviate"); !ok || got != "abbrev" {
		t.Errorf("Lookup(abbreviate) after mutating Abbreviations() copy = %q, %v; want abbrev, true", got, ok)
	}
	if _, ok := abbreviation.Abbreviations()["abbreviat"]; !ok {
		t.Error("Abbreviations() copy mutation leaked into a later call")
	}
}

func BenchmarkLookup(b *testing.B) {
	for range b.N {
		_, _ = abbreviation.Lookup("configuration")
	}
}
