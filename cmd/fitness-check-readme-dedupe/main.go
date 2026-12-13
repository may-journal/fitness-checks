package main

// cspell:ignore bmatcuk Unvalidated

import (
	"errors"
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

func run(root string, args []string) (checkkit.Result, error) {
	opts, err := readOptions(root)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	files, err := walkfs.AllFiles(root)
	if err != nil {
		return checkkit.Fail(0, "cannot list the repo's files: "+err.Error()), nil
	}
	j := judge{root: root, opts: opts, fix: slices.Contains(args, fixFlag)}
	return j.all(walkfs.WithoutGenerated(root, files)), nil
}

// judge holds what every README of one run is judged with.
type judge struct {
	root string
	opts options
	fix  bool
	idx  index
}

// all judges each README among files that no skip matches and the run
// reaches.
func (j judge) all(files []string) checkkit.Result {
	roots := packages.Roots()
	nearer := append(goSources(roots, files), requirement.DocPaths(j.root, roots)...)
	sources := readSources(j.root, append(nearer, ownedReadmes(files)...))
	j.idx = newIndex(sources)
	var found []checkkit.Finding
	judged := 0
	for _, s := range sources {
		if isReadme(s.path) && !skipped(j.opts.Skip, s.path) && reached(s.path) {
			judged++
			found = append(found, j.readme(s)...)
		}
	}
	return checkkit.Found(judged, shapeLine, found...)
}

// readme judges one README by its shape, then by the copies its kept lines
// make. With --fix it first applies the cuts and judges what is left.
func (j judge) readme(s source) []checkkit.Finding {
	l := shape(s.path, s.text, j.opts)
	if j.fix && len(l.cuts) > 0 {
		s = j.rewrite(s, l.cuts)
		l = shape(s.path, s.text, j.opts)
	}
	found := l.found
	for _, f := range j.idx.copies(s) {
		if !l.exempt[f.Line] {
			found = append(found, f)
		}
	}
	return found
}

// rewrite applies cuts to the README s and reads it again.
func (j judge) rewrite(s source, cuts []cut) source {
	if err := applyCuts(j.root, s.path, s.text, cuts); err != nil {
		return s
	}
	return readSources(j.root, []string{s.path})[0]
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

// readOptions reads readmeDedupe, keeping the default sections when a repo
// names none. It fails on an entry with no reason or a glob that does not parse.
func readOptions(root string) (options, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return options{}, err
	}
	if c.ReadmeDedupe.Sections == nil {
		c.ReadmeDedupe.Sections = defaults.ReadmeDedupe.Sections
	}
	return c.ReadmeDedupe, errors.Join(badSkips(c.ReadmeDedupe.Skip), badSections(c.ReadmeDedupe.Sections))
}

// badSkips fails a skip whose glob does not parse or that gives no reason.
func badSkips(skips []skip) error {
	for _, s := range skips {
		if !doublestar.ValidatePattern(s.Path) {
			return fmt.Errorf("%s: readmeDedupe.skip holds `%s`, which is no valid glob. Next: fix it so it parses", config.FileName, s.Path)
		}
		if strings.TrimSpace(s.Reason) == "" {
			return fmt.Errorf("%s: readmeDedupe.skip holds `%s` with no reason. Next: say why it keeps its text in its reason", config.FileName, s.Path)
		}
	}
	return nil
}

// badSections fails a kept section that gives no reason.
func badSections(sections []section) error {
	for _, s := range sections {
		if strings.TrimSpace(s.Reason) == "" {
			return fmt.Errorf("%s: readmeDedupe.sections holds `%s` with no reason. Next: name the check that needs it in its reason", config.FileName, s.Heading)
		}
	}
	return nil
}

// skipped reports whether a skip with no heading matches readme.
func skipped(skips []skip, readme string) bool {
	return slices.ContainsFunc(skips, func(s skip) bool { return s.Heading == "" && matches(s.Path, readme) })
}

// matches reports whether glob, already validated, matches readme.
func matches(glob, readme string) bool { return doublestar.MatchUnvalidated(glob, readme) }
