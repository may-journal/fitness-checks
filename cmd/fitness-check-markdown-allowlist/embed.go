package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
)

// embedDirective opens a Go line that names files the program embeds.
const embedDirective = "//go:embed "

// embedPattern is one //go:embed pattern and the folder of the Go file that
// holds it, which the pattern is relative to.
type embedPattern struct {
	dir, glob string
}

// embedded lists the files among files that a Go file's //go:embed names,
// since code reads them as data. A Go file that cannot be read embeds none.
func embedded(root string, files []string) map[string]bool {
	patterns := goEmbeds(root, files)
	out := map[string]bool{}
	for _, f := range files {
		out[f] = slices.ContainsFunc(patterns, func(p embedPattern) bool { return p.embeds(f) })
	}
	return out
}

// goEmbeds reads the //go:embed patterns of every Go file among files.
func goEmbeds(root string, files []string) []embedPattern {
	var patterns []embedPattern
	for _, f := range files {
		if strings.HasSuffix(f, golang.Ext) {
			patterns = append(patterns, embedsOf(root, f)...)
		}
	}
	return patterns
}

// embedsOf reads goFile's //go:embed patterns from its comments, so a
// directive quoted inside a string literal names nothing. A Go file under
// testdata, or one that cannot be read or parsed, embeds nothing.
func embedsOf(root, goFile string) []embedPattern {
	if slices.Contains(strings.Split(goFile, "/"), "testdata") {
		return nil
	}
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(goFile)))
	if err != nil || !bytes.Contains(src, []byte(embedDirective)) {
		return nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), goFile, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	return commentEmbeds(parsed.Comments, path.Dir(goFile))
}

// commentEmbeds reads the patterns of each //go:embed among comments, each
// relative to dir.
func commentEmbeds(comments []*ast.CommentGroup, dir string) []embedPattern {
	var out []embedPattern
	for _, group := range comments {
		for _, c := range group.List {
			if rest, ok := strings.CutPrefix(c.Text, embedDirective); ok {
				out = append(out, patternsIn(dir, rest)...)
			}
		}
	}
	return out
}

// patternsIn splits one directive's patterns as the go command does, where a
// quoted pattern may hold spaces, and drops the `all:` prefix.
func patternsIn(dir, directive string) []embedPattern {
	var out []embedPattern
	for rest := strings.TrimSpace(directive); rest != ""; rest = strings.TrimSpace(rest) {
		var field string
		field, rest = nextField(rest)
		out = append(out, embedPattern{dir, strings.TrimPrefix(field, "all:")})
	}
	return out
}

// nextField cuts the first pattern off s: a Go quoted string, or the run of
// text up to the next space.
func nextField(s string) (field, rest string) {
	if quoted, err := strconv.QuotedPrefix(s); err == nil {
		unquoted, _ := strconv.Unquote(quoted)
		return unquoted, s[len(quoted):]
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i], s[i:]
	}
	return s, ""
}

// embeds reports whether the pattern names f, or a folder that holds it, as
// go:embed matches a pattern with path.Match.
func (p embedPattern) embeds(f string) bool {
	rel := f
	if p.dir != "." {
		var ok bool
		if rel, ok = strings.CutPrefix(f, p.dir+"/"); !ok {
			return false
		}
	}
	for at := rel; at != "."; at = path.Dir(at) {
		if ok, _ := path.Match(p.glob, at); ok {
			return true
		}
	}
	return false
}
