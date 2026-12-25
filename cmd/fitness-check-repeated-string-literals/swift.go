package main

import (
	"regexp"
	"unicode/utf8"

	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

// catalogLabel ends the code before a literal that String(localized:) needs
// typed in place, since Xcode reads the catalog's key, words and note there.
var catalogLabel = regexp.MustCompile(`\b(localized|defaultValue|comment):\s*$`)

// scanSwiftLiterals lists Swift's string literals. It leaves out catalog
// arguments and a literal with a value inside, as it does a template literal.
func scanSwiftLiterals(content string) []literal {
	code, found := swift.Literals(content)
	var out []literal
	for _, lit := range found {
		if hasValue(lit) || utf8.RuneCountInString(lit.Text) < minLength || catalogLabel.MatchString(code[:lit.Start]) {
			continue
		}
		out = append(out, literal{line: lit.Line, value: lit.Text})
	}
	return out
}

// interpolation opens a value inside a literal, raw ones included.
var interpolation = regexp.MustCompile(`\\#*\(`)

// hasValue reports a literal that shows a value, such as "\(count) events".
func hasValue(lit swift.Literal) bool { return interpolation.MatchString(lit.Source) }
