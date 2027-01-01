package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/check"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

var (
	// declares matches a function, a property or an initializer, up to its name.
	declares = regexp.MustCompile(`\b(?:func\s+(\w+)|(?:var|let)\s+(\w+)|(init)\b[?!]?)`)
	// declaration matches a keyword that starts another declaration. One after a dot is a use, as in `.init`.
	declaration = regexp.MustCompile(`(?:^|[^.\w])(?:func|var|let|init|case|struct|class|enum|actor|extension|protocol)\b`)
	// typeName matches the name of a type or of the type an extension is on.
	typeName = regexp.MustCompile(`\b(?:struct|class|enum|actor|extension)\s+(?:\w+\.)*(\w+)`)
	// asks matches the call by which a test names a moment.
	asks = regexp.MustCompile(`\bmoment\s*\(`)
	// caseGiven matches an enum case as a call's first argument, capturing its name.
	caseGiven = regexp.MustCompile(`^(?:[A-Z]\w*(?:\.[A-Z]\w*)*)?\.(\w+)(?:\.rawValue)?\s*[,)]`)
	// textGiven matches plain text as a call's first argument, capturing it.
	textGiven = regexp.MustCompile(`^"([^"\\\n]*)"\s*[,)]`)
	// enumCases matches the cases that one line of an enum declares.
	enumCases = regexp.MustCompile(`\bcase\s+(` + oneCase + `(?:\s*,\s*` + oneCase + `)*)`)
	// caseValue matches one of those cases, capturing its name and its text.
	caseValue = regexp.MustCompile(`(\w+)(?:\s*=\s*"([^"\n]*)")?`)
	word      = regexp.MustCompile(`\w+`)
)

// testNames reads the requirement that a Swift test is named for.
const testNames = lang.TestPrefix("test")

// oneCase is the pattern of an enum case, with its text when it has one.
const oneCase = `\w+(?:\s*=\s*"[^"\n]*")?`

// block is a function, or a property with a body.
type block struct {
	file, name string
	// text is its body, and view that body with its strings blanked.
	text, view string
}

// code is what the repo's Swift files say of moments.
type code struct {
	blocks []block
	// cases holds the texts that each name of an enum case can stand for.
	cases map[string][]string
	// helpers names each function and property that a test can name a moment through.
	helpers map[string]bool
}

// names are the moments that tests name.
type names struct {
	said map[string]bool
	// open is whether they can name others, such as through a helper.
	open bool
}

// readCode reads every Swift file.
func readCode(ctx *check.Context) (code, error) {
	c := code{cases: map[string][]string{}, helpers: map[string]bool{}}
	for _, file := range ctx.Files(swift.Ext) {
		data, err := comments.CodeFile(ctx.Root, file)
		if err != nil {
			return c, err
		}
		text := string(data)
		view, _ := swift.Literals(text)
		c.blocks = append(c.blocks, blocksIn(file, text, view)...)
		c.addCases(text)
	}
	for c.findHelpers() {
	}
	return c, nil
}

// blocksIn lists the functions and properties of one file. One inside another
// is part of that one's body.
func blocksIn(file, text, view string) []block {
	var out []block
	end := 0
	for _, m := range declares.FindAllStringSubmatchIndex(view, -1) {
		if m[0] < end {
			continue
		}
		if from, to := bodyOf(view, m); from < to {
			end = to
			out = append(out, block{file, nameAt(view, m), text[from:to], view[from:to]})
		}
	}
	return out
}

// bodyOf is where the body of the declaration at m starts and ends, or two of
// the same offset when it has none. That of a property is all it is set to.
func bodyOf(view string, m []int) (from, to int) {
	if isProperty := m[4] >= 0; isProperty {
		return m[1], stretch(view, m[1], "}")
	}
	open := stretch(view, m[1], "{}")
	if open == len(view) || view[open] != '{' {
		return open, open
	}
	return open, closing(view, open, '}')
}

// nameAt is the name that the declaration at m has. An initializer has the
// name of the type before it.
func nameAt(view string, m []int) string {
	for i := 2; i < 6; i += 2 {
		if m[i] >= 0 {
			return view[m[i]:m[i+1]]
		}
	}
	types := typeName.FindAllStringSubmatch(view[:m[0]], -1)
	if len(types) == 0 {
		return ""
	}
	return types[len(types)-1][1]
}

// shuts maps each bracket to the one that closes it.
var shuts = map[byte]byte{'(': ')', '[': ']', '{': '}'}

// stretch passes whole pairs of brackets from an offset on. It ends at the
// next declaration, or at a bracket in stops, whose } ends the type around it.
func stretch(view string, from int, stops string) int {
	for {
		next := strings.IndexAny(view[from:], "([{}")
		if next < 0 {
			return len(view)
		}
		at := from + next
		if found := declaration.FindStringIndex(view[from:at]); found != nil {
			return from + found[0]
		}
		if strings.IndexByte(stops, view[at]) >= 0 {
			return at
		}
		from = closing(view, at, shuts[view[at]])
	}
}

// closing is the offset past the bracket shut that closes the one at open.
func closing(view string, open int, shut byte) int {
	depth := 0
	for at := open; at < len(view); at++ {
		switch view[at] {
		case view[open]:
			depth++
		case shut:
			depth--
		}
		if depth == 0 {
			return at + 1
		}
	}
	return len(view)
}

// addCases adds the enum cases that text declares. A case without a text of
// its own stands for its name.
func (c code) addCases(text string) {
	for _, line := range enumCases.FindAllStringSubmatch(text, -1) {
		for _, one := range caseValue.FindAllStringSubmatch(line[1], -1) {
			c.cases[one[1]] = append(c.cases[one[1]], cmp.Or(one[2], one[1]))
		}
	}
}

// findHelpers marks each block that names a moment, or uses one that does, and
// reports whether there was another. A test helps no other test.
func (c code) findHelpers() bool {
	found := false
	for _, b := range c.blocks {
		if !c.helpers[b.name] && testNames.ID(b.name) == "" && c.shoots(b) {
			c.helpers[b.name], found = true, true
		}
	}
	return found
}

// shoots reports whether b names a moment, by itself or through a helper.
func (c code) shoots(b block) bool { return asks.MatchString(b.view) || c.usesHelper(b) }

// usesHelper reports whether b uses a helper. A call to `moment` itself is
// read for the name it gives.
func (c code) usesHelper(b block) bool {
	return slices.ContainsFunc(word.FindAllString(b.view, -1), func(w string) bool { return w != "moment" && c.helpers[w] })
}

// names reads the moments that tests name between them.
func (c code) names(tests []lang.Test) names {
	n := names{said: map[string]bool{}}
	for _, b := range c.blocks {
		if slices.ContainsFunc(tests, func(t lang.Test) bool { return t.File == b.file && t.Name == b.name }) {
			c.read(b, &n)
		}
	}
	return n
}

// read adds to n the moments that b names.
func (c code) read(b block, n *names) {
	n.open = n.open || c.usesHelper(b)
	for _, m := range asks.FindAllStringIndex(b.view, -1) {
		said := c.given(strings.TrimLeft(b.text[m[1]:], " \t\r\n"))
		for _, one := range said {
			n.said[one] = true
		}
		n.open = n.open || said == nil
	}
}

// given is what a call's first argument can say, or nil when only running the
// test can tell.
func (c code) given(argument string) []string {
	if m := textGiven.FindStringSubmatch(argument); m != nil {
		return m[1:]
	}
	if m := caseGiven.FindStringSubmatch(argument); m != nil {
		return c.cases[m[1]]
	}
	return nil
}
