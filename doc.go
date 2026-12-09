// Package abbreviation provides checks for the validity of abbreviated
// identifiers, following the conventions documented in the project
// README, plus a table of commonly used abbreviations and acronyms.
//
// The best-known entry point is Lookup, which finds the abbreviation
// for a long word:
//
//	abbr, ok := abbreviation.Lookup("configuration") // "config", true
//
// The remaining functions validate individual properties of a proposed
// abbreviation: its length (IsLongEnough, IsShortEnough), its letters
// (HasVowel, IsSubsequence), whether it is an acronym of a phrase
// (IsAcronym), whether it is a recognised acronym at all
// (IsKnownAcronym), and whether it collides with a keyword of a
// programming language (IsKeyword).
package abbreviation
