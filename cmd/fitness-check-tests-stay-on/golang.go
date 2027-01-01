package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
)

var (
	// goNote is a test in a comment.
	goNote = regexp.MustCompile(`(?m)^[ \t/*]*func (?:Test|Fuzz|Benchmark)\w*\(`)
	// goIgnored keeps a whole file out of every build.
	goIgnored = regexp.MustCompile(`(?m)^//go:build[ \t]+ignore\b`)
	// goSkips are the methods that leave out a test.
	goSkips = []string{"Skip", "Skipf", "SkipNow"}
	// goTests are the testing types that hold them.
	goTests = []string{"T", "B", "F", "TB"}
)

// golang finds what keeps a Go test from failing. A helper outside the test
// files may skip a test too.
func golang(file, text string) []off {
	var found []off
	if strings.HasSuffix(file, "_test.go") {
		_, notes := split(text, comments.Lexer{})
		found = append(matches(goIgnored, notes, "left out of every build"), matches(goNote, notes, commentedOut)...)
	}
	if strings.Contains(text, ".Skip") {
		found = append(found, goSkipped(text)...)
	}
	return found
}

// goSkipped finds each skip with no condition or no reason. Code that does not
// parse has none, since the build fails it.
func goSkipped(text string) []off {
	tree, err := parser.ParseFile(token.NewFileSet(), "", text, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	held := testValues(tree)
	var found []off
	ast.PreorderStack(tree, nil, func(n ast.Node, stack []ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && skips(call, held) && !(reasoned(call) && conditional(stack, call.Pos())) {
			found = append(found, off{int(call.Pos() - tree.FileStart), switchedOff})
		}
		return true
	})
	return found
}

// testValues names the values in a file that hold a testing type, such as t.
func testValues(tree *ast.File) map[string]bool {
	pkg, held := testingName(tree), map[string]bool{}
	ast.Inspect(tree, func(n ast.Node) bool {
		names, kind := declared(n)
		if test, ok := testType(kind, pkg); ok {
			// A struct may hold the type under the type's own name.
			held[test] = true
			for _, name := range names {
				held[name.Name] = true
			}
		}
		return true
	})
	return held
}

// testingName is what a file calls the testing package.
func testingName(tree *ast.File) string {
	for _, spec := range tree.Imports {
		if spec.Path.Value == `"testing"` && spec.Name != nil {
			return spec.Name.Name
		}
	}
	return "testing"
}

// declared is the names and the type of a parameter, a field or a variable.
func declared(n ast.Node) ([]*ast.Ident, ast.Expr) {
	switch d := n.(type) {
	case *ast.Field:
		return d.Names, d.Type
	case *ast.ValueSpec:
		return d.Names, d.Type
	}
	return nil, nil
}

// testType is the name of a testing type such as *testing.T.
func testType(kind ast.Expr, pkg string) (string, bool) {
	if star, ok := kind.(*ast.StarExpr); ok {
		kind = star.X
	}
	sel, ok := kind.(*ast.SelectorExpr)
	if !ok || lastName(sel.X) != pkg {
		return "", false
	}
	return sel.Sel.Name, slices.Contains(goTests, sel.Sel.Name)
}

// skips reports a call such as t.Skip on one of the held values.
func skips(call *ast.CallExpr, held map[string]bool) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && slices.Contains(goSkips, sel.Sel.Name) && held[lastName(sel.X)]
}

// lastName is t in both t and m.t.
func lastName(x ast.Expr) string {
	switch v := x.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return v.Sel.Name
	}
	return ""
}

// reasoned reports a skip that says why.
func reasoned(call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return false
	}
	text, ok := call.Args[0].(*ast.BasicLit)
	if !ok {
		return true
	}
	said, err := strconv.Unquote(text.Value)
	return err != nil || strings.TrimSpace(said) != ""
}

// conditional reports a condition that can change, between a skip at pos and
// the function around it.
func conditional(stack []ast.Node, pos token.Pos) bool {
	for _, n := range slices.Backward(stack) {
		if body := bodyOf(n); body != nil {
			return returnsBefore(body, pos)
		}
		if condition(n) {
			return true
		}
	}
	return false
}

// bodyOf is a function's body, or nil for any other node.
func bodyOf(n ast.Node) *ast.BlockStmt {
	switch f := n.(type) {
	case *ast.FuncDecl:
		return f.Body
	case *ast.FuncLit:
		return f.Body
	}
	return nil
}

// condition reports a case, or an if whose condition can change.
func condition(n ast.Node) bool {
	switch around := n.(type) {
	case *ast.IfStmt:
		return changes(around.Cond)
	case *ast.CaseClause, *ast.CommClause:
		return true
	}
	return false
}

// returnsBefore reports a return before pos. It must sit in a condition, or
// the code at pos would never run.
func returnsBefore(body *ast.BlockStmt, pos token.Pos) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		_, ok := n.(*ast.ReturnStmt)
		found = found || ok && n.Pos() < pos
		return !found
	})
	return found
}

// changes reports an expression that names more than true or false.
func changes(x ast.Expr) bool {
	found := false
	ast.Inspect(x, func(n ast.Node) bool {
		name, ok := n.(*ast.Ident)
		found = found || ok && name.Name != "true" && name.Name != "false"
		return !found
	})
	return found
}
