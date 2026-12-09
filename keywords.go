package abbreviation

import "strings"

// Language identifies a programming language for IsKeyword.
type Language string

// Languages with keyword tables.
const (
	// Go is the Go programming language.
	Go Language = "go"
	// PHP is the PHP scripting language (8.x keyword list).
	PHP Language = "php"
)

// keywordSets maps each language to its set of keywords.
//
// The Go list is exactly the 25 keywords from the Go specification;
// predeclared identifiers such as "error" and "string" are not
// keywords and are deliberately excluded. The PHP list covers the
// reserved words of PHP 8.x.
var keywordSets = map[Language]map[string]struct{}{
	Go:  newStringSet(strings.Fields(goKeywords)),
	PHP: newStringSet(strings.Fields(phpKeywords)),
}

const goKeywords = `
break case chan const continue default defer else fallthrough for func go
goto if import interface map package range return select struct switch type
var
`

const phpKeywords = `
__halt_compiler abstract and array as break callable case catch class clone
const continue declare default die do echo else elseif empty enddeclare
endfor endforeach endif endswitch endwhile enum eval exit extends final
finally fn for foreach function global goto if implements include
include_once instanceof insteadof interface isset list match namespace new
or print private protected public readonly require require_once return
static switch throw trait try unset use var while xor
`

// IsKeyword reports whether word is a keyword of lang. The word and
// language are matched case-insensitively: IsKeyword(Go, "GOTO") is
// true. It returns false for languages without a keyword table.
func IsKeyword(lang Language, word string) bool {
	set, ok := keywordSets[Language(strings.ToLower(string(lang)))]
	if !ok {
		return false
	}
	_, ok = set[strings.ToLower(word)]
	return ok
}
