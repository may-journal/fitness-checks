// cspell:ignore fileprivate nonisolated

package main

import (
	"regexp"
	"slices"
	"strings"
)

// declarations match the line that opens a named function or method, and
// their last group holds its name. They cover Go, Swift, TypeScript,
// JavaScript and Kotlin.
var declarations = []*regexp.Regexp{
	regexp.MustCompile(`^\s*func\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)\s*[\[(]`),
	regexp.MustCompile(`^\s*(?:@\w+\s+)*(?:(?:public|private|internal|fileprivate|open|static|class|mutating|override|final|nonisolated)\s+)*func\s+([A-Za-z_]\w*)`),
	regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)`),
	regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s+)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*(?::[^=]*)?=>`),
	regexp.MustCompile(`^\s*(?:(?:public|private|protected|static|async|override|readonly)\s+)*([A-Za-z_$][\w$]*)\s*\([^)]*\)\s*(?::[^{=]*)?\{\s*$`),
	regexp.MustCompile(`^\s*(?:(?:public|private|internal|override|suspend|inline)\s+)*fun\s+(?:<[^>]*>\s*)?(?:\w+\.)?([A-Za-z_]\w*)\s*\(`),
}

// keywords open a block like a method does, but name no rule.
var keywords = []string{"if", "for", "while", "switch", "catch", "function", "return", "guard", "else", "do"}

// declared returns the rule name line opens, or "".
func declared(line string) string {
	for _, re := range declarations {
		if m := re.FindStringSubmatch(line); m != nil && !slices.Contains(keywords, m[1]) {
			return m[1]
		}
	}
	return ""
}

// rule is one named function in a rule file that the PR changes.
type rule struct {
	file, name string
	// line is where the rule opens in the PR's file.
	line int
}

// changedRules returns each rule of source that a changed line falls in. A
// rule runs from its declaration to the next one, so a changed line before
// the first declaration belongs to none.
func changedRules(file, source string, changed []int) []rule {
	var rules []rule
	opens := ruleLines(source)
	for _, at := range changed {
		r, ok := enclosing(opens, at)
		if ok && !slices.ContainsFunc(rules, func(x rule) bool { return x.name == r.name }) {
			r.file = file
			rules = append(rules, r)
		}
	}
	return rules
}

// ruleLines lists the rules source declares, in order, by their opening line.
func ruleLines(source string) []rule {
	var opens []rule
	for i, line := range strings.Split(source, "\n") {
		if name := declared(line); name != "" {
			opens = append(opens, rule{name: name, line: i + 1})
		}
	}
	return opens
}

// enclosing is the last rule that opens at or before line at.
func enclosing(opens []rule, at int) (rule, bool) {
	i, _ := slices.BinarySearchFunc(opens, at+1, func(r rule, line int) int { return r.line - line })
	if i == 0 {
		return rule{}, false
	}
	return opens[i-1], true
}

// testFile matches a unit test file: Go's _test.go, Swift's Tests, Kotlin
// and Java's Test, and a TypeScript or JavaScript test or spec.
var testFile = regexp.MustCompile(`_test\.go$|(^|/)(Tests?|__tests__)/|Tests?\.(swift|kt|java)$|\.(test|spec)\.[cm]?[jt]sx?$`)

// names reports whether text holds name as a whole word.
func names(text, name string) bool {
	return regexp.MustCompile(`(^|[^\w$])` + regexp.QuoteMeta(name) + `($|[^\w$])`).MatchString(text)
}
