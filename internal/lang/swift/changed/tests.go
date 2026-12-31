package changed

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

var (
	// testFunc matches a requirement test such as test0102_1, capturing its
	// name, its doc, its acceptance and its parameters.
	testFunc = regexp.MustCompile(`\bfunc\s+(test([0-9]{4})_([0-9]+))\s*\(((?:[^()]|\((?:[^()]|\([^()]*\))*\))*)\)`)
	// alias matches another name for a type.
	alias = regexp.MustCompile(`\btypealias\s+(\w+)\s*=\s*([\w.]+)`)
	// bracketed matches a pair of brackets with none inside.
	bracketed = regexp.MustCompile(`\([^()<>\[\]]*\)|<[^()<>\[\]]*>|\[[^()<>\[\]]*\]`)
)

// test is one requirement test in a Swift file.
type test struct {
	file, acceptance string
	// name is what xcodebuild's -only-testing takes after the target.
	name string
}

// testsIn lists the requirement tests that f's command can run. The views map
// each test file to its code, with comments and strings blanked.
func testsIn(f requirement.TestFolders, views map[string]string) []test {
	var files []string
	aliases := map[string]string{}
	for file, code := range views {
		if inFolders(f, file) {
			files = append(files, file)
			maps.Copy(aliases, aliasesOn(f.Platform, code))
		}
	}
	var out []test
	for _, file := range files {
		out = append(out, fileTests(f.Platform, file, views[file], aliases)...)
	}
	return out
}

// aliasesOn maps each type alias that code has on platform to its type.
func aliasesOn(platform, code string) map[string]string {
	aliases := map[string]string{}
	for _, m := range alias.FindAllStringSubmatchIndex(code, -1) {
		if builds(code, m[0], on(platform)) {
			aliases[code[m[2]:m[3]]] = code[m[4]:m[5]]
		}
	}
	return aliases
}

// fileTests lists the tests that code, the view of file, has on platform.
func fileTests(platform, file, code string, aliases map[string]string) []test {
	declared := declarations(code)
	var out []test
	for _, m := range testFunc.FindAllStringSubmatchIndex(code, -1) {
		if !builds(code, m[0], on(platform)) {
			continue
		}
		part := func(i int) string { return code[m[2*i]:m[2*i+1]] }
		suite := around(declared, m[0])
		name := suite.path(aliases) + part(1)
		if !suite.isXCTest(code) {
			name += "(" + labels(part(4)) + ")"
		}
		out = append(out, test{file: file, acceptance: part(2) + "." + part(3), name: name})
	}
	return out
}

// path names the suites from the outermost to d, each with a slash after it.
func (d *declaration) path(aliases map[string]string) string {
	if d == nil {
		return ""
	}
	first, rest, nested := strings.Cut(d.name, ".")
	if whole, ok := aliases[first]; ok {
		first = whole
	}
	if nested {
		first += "." + rest
	}
	return d.outer.path(aliases) + strings.ReplaceAll(first, ".", "/") + "/"
}

// isXCTest reports whether d is an XCTest class, whose tests xcodebuild names
// without parentheses.
func (d *declaration) isXCTest(code string) bool {
	return d != nil && strings.Contains(code[d.start:d.open], "XCTestCase")
}

// labels lists the argument labels of params, each with its colon, such as
// `_:in:`.
func labels(params string) string {
	params = strings.ReplaceAll(params, "->", "")
	for bracketed.MatchString(params) {
		params = bracketed.ReplaceAllString(params, "")
	}
	var out strings.Builder
	for param := range strings.SplitSeq(params, ",") {
		if words := strings.FieldsFunc(param, func(r rune) bool { return strings.ContainsRune(" \t\r\n:", r) }); len(words) > 0 {
			out.WriteString(words[0] + ":")
		}
	}
	return out.String()
}

// inFolders reports whether file is in one of f's folders.
func inFolders(f requirement.TestFolders, file string) bool {
	return slices.ContainsFunc(f.Folders, func(folder string) bool {
		return strings.HasPrefix(file, strings.TrimSuffix(folder, "/")+"/")
	})
}
