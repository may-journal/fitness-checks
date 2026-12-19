// cspell:ignore fileprivate nonisolated

package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The patterns that open a named function, whose last group holds the name.
var (
	goFunc     = regexp.MustCompile(`^\s*func\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)\s*[\[(]`)
	swiftFunc  = regexp.MustCompile(`^\s*(?:@\w+\s+)*(?:(?:public|private|internal|fileprivate|open|static|class|mutating|override|final|nonisolated)\s+)*func\s+([A-Za-z_]\w*)`)
	kotlinFun  = regexp.MustCompile(`^\s*(?:(?:public|private|internal|override|suspend|inline)\s+)*fun\s+(?:<[^>]*>\s*)?(?:\w+\.)?([A-Za-z_]\w*)\s*\(`)
	jsFunction = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)`)
	jsArrow    = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let)\s+([A-Za-z_$][\w$]*)\s*(?::[^=]*)?=\s*(?:async\s+)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*(?::[^=]*)?=>`)
	jsMethod   = regexp.MustCompile(`^\s*(?:(?:public|private|protected|static|async|override|readonly)\s+)*([A-Za-z_$][\w$]*)\s*(?:<[^>]*>)?\s*\([^)]*\)\s*(?::[^{=]*)?\{\s*$`)
)

// declarations maps a source extension to the patterns that open its rules.
var declarations = map[string][]*regexp.Regexp{
	".go":    {goFunc},
	".swift": {swiftFunc},
	".kt":    {kotlinFun},
	".ts":    {jsFunction, jsArrow, jsMethod},
}

// keywords open a block as a method does, but name no rule.
var keywords = []string{"if", "for", "while", "switch", "catch", "function", "return", "guard", "else", "do", "when", "with"}

// scriptExt matches the extensions of TypeScript, JavaScript and their kin.
var scriptExt = regexp.MustCompile(`^\.[cm]?[jt]sx?$`)

// patternsFor are the declaration patterns of file's language. JavaScript
// and its kin read as TypeScript.
func patternsFor(file string) []*regexp.Regexp {
	ext := filepath.Ext(file)
	if scriptExt.MatchString(ext) {
		ext = ".ts"
	}
	return declarations[ext]
}

// declared returns the rule name a line opens, or "".
func declared(patterns []*regexp.Regexp, line string) string {
	for _, re := range patterns {
		if m := re.FindStringSubmatch(line); m != nil && !slices.Contains(keywords, m[1]) {
			return m[1]
		}
	}
	return ""
}

// rule is one named function in a rule file, from the line that opens it to
// the line that closes it.
type rule struct {
	file, name string
	line, end  int
}

// spans lists the rules source declares, in the order they open.
func spans(file, source string) []rule {
	patterns := patternsFor(file)
	lines := strings.Split(source, "\n")
	var rules []rule
	for i, line := range lines {
		if name := declared(patterns, line); name != "" {
			rules = append(rules, rule{file: file, name: name, line: i + 1, end: closing(lines, i) + 1})
		}
	}
	return rules
}

// literal matches a string or a line comment, whose braces are no code.
var literal = regexp.MustCompile(`"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|//.*$`)

// closing is the index of the line that closes the body lines[i] opens. A
// declaration whose body opens on none of its first three lines, such as a
// one-line arrow, ends where it starts.
func closing(lines []string, i int) int {
	open := firstBrace(lines, i)
	if open < 0 {
		return i
	}
	depth := 0
	for j := open; j < len(lines); j++ {
		code := literal.ReplaceAllString(lines[j], "")
		depth += strings.Count(code, "{") - strings.Count(code, "}")
		if depth <= 0 {
			return j
		}
	}
	return len(lines) - 1
}

// firstBrace is the index of the first of lines[i] and the two after it that
// opens a brace, or -1.
func firstBrace(lines []string, i int) int {
	for j := i; j < min(i+3, len(lines)); j++ {
		if strings.Contains(literal.ReplaceAllString(lines[j], ""), "{") {
			return j
		}
	}
	return -1
}

// innermost is the last rule of rules that holds line at, the one nested
// deepest, or false when none does.
func innermost(rules []rule, at int) (rule, bool) {
	for i := len(rules) - 1; i >= 0; i-- {
		if rules[i].line <= at && at <= rules[i].end {
			return rules[i], true
		}
	}
	return rule{}, false
}

// changedRules returns each rule of the new source holding a changed line.
// A rule that only lost lines counts too, at its new place.
func changedRules(file, newSource, oldSource string, c *fileChange) []rule {
	now := spans(file, newSource)
	found := holding(now, c.added)
	for _, r := range holding(spans(file, oldSource), c.removed) {
		if i := slices.IndexFunc(now, func(x rule) bool { return x.name == r.name }); i >= 0 {
			found = append(found, now[i])
		}
	}
	slices.SortFunc(found, func(a, b rule) int { return a.line - b.line })
	return slices.CompactFunc(found, func(a, b rule) bool { return a.line == b.line })
}

// holding is the innermost rule that holds each of lines, where one does.
func holding(rules []rule, lines []int) []rule {
	var found []rule
	for _, at := range lines {
		if r, ok := innermost(rules, at); ok {
			found = append(found, r)
		}
	}
	return found
}

// testFile matches a unit test file: Go's _test.go, Swift's Tests, Kotlin
// and Java's Test, and a TypeScript or JavaScript test or spec.
var testFile = regexp.MustCompile(`_test\.go$|(^|/)(Tests?|__tests__)/|Tests?\.(swift|kt|java)$|\.(test|spec)\.[cm]?[jt]sx?$`)

// calls reports whether text calls name, as a test that covers it does.
func calls(text, name string) bool {
	return regexp.MustCompile(`(^|[^\w$])` + regexp.QuoteMeta(name) + `\s*[(<]`).MatchString(text)
}
