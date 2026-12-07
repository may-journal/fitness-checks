package main

import (
	"bufio"
	"bytes"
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

// embedsOf reads goFile's //go:embed patterns.
func embedsOf(root, goFile string) []embedPattern {
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(goFile)))
	if err != nil || !bytes.Contains(src, []byte(embedDirective)) {
		return nil
	}
	var out []embedPattern
	lines := bufio.NewScanner(bytes.NewReader(src))
	for lines.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(lines.Text()), embedDirective); ok {
			out = append(out, patternsIn(path.Dir(goFile), rest)...)
		}
	}
	return out
}

// patternsIn splits one directive's patterns, unquoting quoted ones and
// dropping the `all:` prefix.
func patternsIn(dir, directive string) []embedPattern {
	var out []embedPattern
	for _, field := range strings.Fields(directive) {
		if unquoted, err := strconv.Unquote(field); err == nil {
			field = unquoted
		}
		out = append(out, embedPattern{dir, strings.TrimPrefix(field, "all:")})
	}
	return out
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
