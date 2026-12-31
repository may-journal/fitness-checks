package main

// cspell:ignore xtest xdescribe xcontext fdescribe fcontext

import (
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node/javascript"
)

var (
	// scriptTests declare a test or a group of them, and scriptContexts hold a running one.
	scriptTests    = []string{"it", "test", "describe", "suite", "context"}
	scriptContexts = []string{"t", "ctx", "context", "this"}
	// scriptOff are the words after a dot, or in a test's options, that keep a test from failing.
	scriptOff = []string{"skip", "only", "todo", "fails", "failing", "fixme", "skipIf", "runIf"}
	// scriptShort are whole names that do the same, as Jest and Jasmine have.
	scriptShort = []string{"xit", "xtest", "xdescribe", "xcontext", "fit", "fdescribe", "fcontext"}
	// scriptTables take arguments of their own before the test's.
	scriptTables = []string{"each", "for"}
	// scriptNote is a test in a comment.
	scriptNote = regexp.MustCompile("(?m)^[ \t/*]*(?:[xf]?it|x?test|[xf]?describe)(?:\\.\\w+)*\\(\\s*[\"'`]")
)

// tokens is a script's code, without its comments.
type tokens []javascript.Token

// script finds what keeps a JavaScript or TypeScript test from failing. Only
// test files are read, since fit and skip are common names elsewhere.
func script(file, text string) []off {
	if !node.ScriptTest(file) {
		return nil
	}
	ts := tokens(lexer(file)(text))
	var found []off
	for i := range ts {
		if at, ok := ts.offAt(i); ok {
			found = append(found, off{ts[at].Pos, switchedOff})
		}
	}
	_, notes := split(text, comments.Lexer{Templates: true})
	return append(found, matches(scriptNote, notes, commentedOut)...)
}

// lexer is the reader for a file, where one with tags needs its own.
func lexer(file string) func(string) []javascript.Token {
	if strings.HasSuffix(file, "x") {
		return javascript.LexJSX
	}
	return javascript.Lex
}

// offAt finds the word that switches off the test starting at token i.
func (ts tokens) offAt(i int) (int, bool) {
	if ts.at(i).Kind != javascript.Ident || ts.is(i-1, ".") {
		return 0, false
	}
	for _, find := range []func(int) (int, bool){ts.shortOff, ts.contextOff, ts.testOff} {
		if at, ok := find(i); ok {
			return at, true
		}
	}
	return 0, false
}

// shortOff finds a whole name such as xit.
func (ts tokens) shortOff(i int) (int, bool) {
	return i, slices.Contains(scriptShort, ts.at(i).Text) && ts.titled(i)
}

// contextOff finds a call such as t.skip() in a running test.
func (ts tokens) contextOff(i int) (int, bool) {
	return i + 2, slices.Contains(scriptContexts, ts.at(i).Text) && ts.is(i+1, ".") &&
		slices.Contains([]string{"skip", "todo"}, ts.at(i+2).Text) && ts.is(i+3, "(")
}

// titled reports a call at token i whose first argument is a title, which a
// function of the repo's own named fit lacks.
func (ts tokens) titled(i int) bool {
	if ts.is(i+1, ".") {
		return slices.Contains(scriptTables, ts.at(i+2).Text)
	}
	return ts.is(i+1, "(") && ts.at(i+2).Kind == javascript.String && !ts.owns(ts.at(i).Text)
}

// owns reports a name the file declares, or imports from a file of the repo.
func (ts tokens) owns(name string) bool {
	for i := range ts {
		if ts.declares(i, name) || ts.imports(i, name) {
			return true
		}
	}
	return false
}

// declares reports a declaration of name at token i.
func (ts tokens) declares(i int, name string) bool {
	return ts.is(i, name) && slices.Contains([]string{"function", "const", "let", "var"}, ts.at(i-1).Text)
}

// imports reports an import of name from a file of the repo, whose from is at token end.
func (ts tokens) imports(end int, name string) bool {
	if !ts.is(end, "from") || !strings.HasPrefix(ts.at(end+1).Text, ".") {
		return false
	}
	named := func(text string) func(javascript.Token) bool {
		return func(t javascript.Token) bool { return t.Text == text }
	}
	before := slices.Clone(ts[:end])
	slices.Reverse(before)
	start := slices.IndexFunc(before, named("import"))
	return start >= 0 && slices.ContainsFunc(before[:start], named(name))
}

// testOff finds a word such as skip after a test's name, or in its options.
func (ts tokens) testOff(i int) (int, bool) {
	if !slices.Contains(scriptTests, ts.at(i).Text) {
		return 0, false
	}
	for i++; ts.is(i, "."); i += 2 {
		word := ts.at(i + 1).Text
		if slices.Contains(scriptOff, word) {
			return i + 1, true
		}
		if slices.Contains(scriptTables, word) {
			return ts.optionOff(ts.closing(i+2) + 1)
		}
	}
	return ts.optionOff(i)
}

// optionOff finds an option such as skip: true in the call that token open
// opens. A callback's own objects sit deeper, so they never count.
func (ts tokens) optionOff(open int) (int, bool) {
	if !ts.is(open, "(") {
		return 0, false
	}
	for i := open + 1; i < ts.closing(open); i = ts.closing(i) + 1 {
		if at, ok := ts.keyOff(i); ok {
			return at, true
		}
	}
	return 0, false
}

// argument reports an object at token i that is a whole argument.
func (ts tokens) argument(i int) bool {
	return ts.is(i, "{") && (ts.is(i-1, ",") || ts.is(i-1, "("))
}

// keyOff finds a key that keeps a test from failing, in an argument at token open.
func (ts tokens) keyOff(open int) (int, bool) {
	if !ts.argument(open) {
		return 0, false
	}

	for i := open + 1; i < ts.closing(open); i = ts.closing(i) + 1 {
		if ts.offKey(i) {
			return i, true
		}
	}
	return 0, false
}

// at is token i, or an empty one outside the file.
func (ts tokens) at(i int) javascript.Token {
	if i < 0 || i >= len(ts) {
		return javascript.Token{}
	}
	return ts[i]
}

// is reports the punctuation or name at token i.
func (ts tokens) is(i int, text string) bool {
	t := ts.at(i)
	return t.Kind != javascript.String && t.Text == text
}

// closing is the token that closes the bracket at token i, or i for any other.
func (ts tokens) closing(i int) int {
	depth := 0
	for j := i; j < len(ts); j++ {
		if depth += ts.depth(j); depth <= 0 {
			return j
		}
	}
	return len(ts)
}

// depth is how a token changes the depth of brackets.
func (ts tokens) depth(i int) int {
	t := ts[i]
	switch {
	case t.Kind != javascript.Punct:
		return 0
	case strings.Contains("([{", t.Text):
		return 1
	case strings.Contains(")]}", t.Text):
		return -1
	}
	return 0
}

// offKey reports a key at token i such as skip, unless it is set to false.
func (ts tokens) offKey(i int) bool {
	return slices.Contains(scriptOff, ts.at(i).Text) && ts.is(i+1, ":") && !ts.is(i+2, "false")
}
