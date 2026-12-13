package main

// cspell:ignore bmatcuk Unvalidated

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/owned"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// name is the check's name.
const name = "readme-dedupe"

func main() {
	program.Configured(docSource, config.Keys(fileConfig{}, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:  name,
			Scope: checkkit.ScopeFiles,
			Files: match.Any(match.Base(config.FileName), match.Exts(".md", golang.Ext)),
		},
		Run: run,
	})
}

// The rule each finding names and the next step.
const (
	rule    = "readme-restates-nearer-doc"
	nextFix = "delete the copy and link to "
)

func run(root string, _ []string) (checkkit.Result, error) {
	skips, err := readSkips(root)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	files, err := walkfs.AllFiles(root)
	if err != nil {
		return checkkit.Fail(0, "cannot list the repo's files: "+err.Error()), nil
	}
	return judgeAll(root, walkfs.WithoutGenerated(root, files), skips), nil
}

// judgeAll judges each README among files that no skip matches and the run
// reaches.
func judgeAll(root string, files []string, skips []skip) checkkit.Result {
	nearer := append(goSources(files), requirement.DocPaths(root, packages.Roots())...)
	sources := readSources(root, append(nearer, ownedReadmes(files)...))
	idx := newIndex(sources)
	var found []checkkit.Finding
	judged := 0
	for _, s := range sources {
		if isReadme(s.path) && !skipped(skips, s.path) && reached(s.path) {
			judged++
			found = append(found, idx.copies(s)...)
		}
	}
	return checkkit.Found(judged, line, found...)
}

// line renders a finding as the README line, the nearer source and the next
// step.
func line(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s. Next: %s.", f.File, f.Line, f.Message, f.Fix)
}

// isReadme reports whether rel is a README.
func isReadme(rel string) bool { return path.Base(rel) == "README.md" }

// ownedReadmes lists the READMEs readme-behavior owns, shallowest first, so
// a root README's findings come before a package's.
func ownedReadmes(files []string) []string {
	roots := packages.Roots()
	var out []string
	for _, f := range files {
		if o, ok := owned.Of(roots, f); ok && o.Check == "readme-behavior" && isReadme(f) {
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return strings.Count(a, "/") - strings.Count(b, "/") })
	return out
}

// reached reports whether a scoped run changed readme, the config, or a Go
// or Markdown file under its folder.
func reached(readme string) bool {
	changed := checkkit.ChangedFiles()
	if changed == nil {
		return true
	}
	dir := path.Dir(readme)
	return slices.ContainsFunc(changed, func(f string) bool {
		return f == readme || f == config.FileName || (strings.HasSuffix(f, ".md") || strings.HasSuffix(f, golang.Ext)) && under(dir, f)
	})
}

// under reports whether file sits in dir or a folder below it.
func under(dir, file string) bool {
	return dir == "." || strings.HasPrefix(file, dir+"/")
}

// readSkips reads readmeDedupe.skip, failing on an entry with no reason or
// a glob that does not parse.
func readSkips(root string) ([]skip, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	for _, s := range c.ReadmeDedupe.Skip {
		if !doublestar.ValidatePattern(s.Path) {
			return nil, fmt.Errorf("%s: readmeDedupe.skip holds `%s`, which is no valid glob. Next: fix it so it parses", config.FileName, s.Path)
		}
		if strings.TrimSpace(s.Reason) == "" {
			return nil, fmt.Errorf("%s: readmeDedupe.skip holds `%s` with no reason. Next: say why it keeps its copies in its reason", config.FileName, s.Path)
		}
	}
	return c.ReadmeDedupe.Skip, nil
}

// skipped reports whether a skip entry matches readme.
func skipped(skips []skip, readme string) bool {
	return slices.ContainsFunc(skips, func(s skip) bool { return doublestar.MatchUnvalidated(s.Path, readme) })
}
