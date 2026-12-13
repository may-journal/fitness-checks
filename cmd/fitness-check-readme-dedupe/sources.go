package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/owned"
	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// source is a README, or a file nearer the code than one, and its units.
type source struct {
	path  string
	text  string
	units []unit
}

// goSources lists the Go files that are no test and sit outside vendor and
// the test folders owned skips.
func goSources(roots, files []string) []string {
	var out []string
	for _, f := range files {
		if goSource(roots, f) {
			out = append(out, f)
		}
	}
	return out
}

// goSource reports whether f is a Go file outside tests, test folders and vendor.
// A folder is no test folder when readme-behavior owns a README there.
func goSource(roots []string, f string) bool {
	code := strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go")
	o, ok := owned.Of(roots, path.Join(path.Dir(f), "README.md"))
	return code && ok && o.Check == "readme-behavior" && !slices.Contains(strings.Split(path.Dir(f), "/"), "vendor")
}

// readSources reads a README or requirement doc for its prose and a Go file
// for its doc comments. A file that does not read or parse holds none.
func readSources(root string, files []string) []source {
	return par.Map(len(files), 0, func(i int) source {
		rel := files[i]
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return source{path: rel}
		}
		if strings.HasSuffix(rel, ".go") {
			return source{path: rel, units: docUnits(rel, raw)}
		}
		return source{path: rel, text: string(raw), units: markdownUnits(string(raw))}
	})
}

// docUnits reads the doc comments of a Go file, one unit per comment group.
func docUnits(rel string, raw []byte) []unit {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	var units []unit
	ast.Inspect(f, func(n ast.Node) bool {
		if g, ok := n.(*ast.CommentGroup); ok {
			units = append(units, groupUnit(fset, g))
		}
		return true
	})
	return units
}

// groupUnit is the words of one comment group, each on its own line.
func groupUnit(fset *token.FileSet, g *ast.CommentGroup) unit {
	var u unit
	for _, c := range g.List {
		line := fset.Position(c.Slash).Line
		text := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(c.Text, "/*"), "*/"), "//")
		if strings.HasPrefix(text, "go:") {
			continue
		}
		for i, l := range strings.Split(text, "\n") {
			u = append(u, words(strings.Trim(l, " \t*"), line+i)...)
		}
	}
	return u
}
