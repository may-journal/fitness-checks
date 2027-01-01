// Command docs-are-text fails when docs holds anything but Markdown, or when a
// page names a file of the repo that is gone.
//
// A picture or prototype in docs outlives the screen it shows, and git keeps
// the old ones.
package main

import (
	_ "embed"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/check"
)

//go:embed main.go
var configSource []byte

// fileConfig is the check's settings in .fitnessrc.json.
type fileConfig struct {
	DocsAreText struct {
		// Folders are the top folders that hold the repo's docs.
		Folders []string `json:"folders"`
	} `json:"docsAreText"`
}

// defaults is the settings of a repo that names none.
func defaults() fileConfig {
	var c fileConfig
	c.DocsAreText.Folders = []string{"docs"}
	return c
}

// Rule is the check.
var Rule = check.Check{Run: run}

func main() {
	program.Configured(docSource, config.Keys(defaults(), configSource), Rule.Shared())
}

var (
	// named is a path in backticks. One with a star or a bracket stands for many.
	named = regexp.MustCompile("`([\\w.-]+/[^`\\s*<{]*)`")
	// atLine is the line number after a path, and release a tag such as go/v1.2.3.
	atLine  = regexp.MustCompile(`(?::\d+(?:-\d+)?|#L\d+(?:-L\d+)?)$`)
	release = regexp.MustCompile(`/v\d+(?:\.\d+)+$`)
)

// repo is what a page's names are judged against.
type repo struct {
	ctx *check.Context
	// held is each file and folder, and roots the top folders among them.
	held, roots map[string]bool
}

// run reads every page in docs and the root README. A commit that deletes a
// file changes none of the pages that name it.
func run(ctx *check.Context) (check.Result, error) {
	settings := defaults()
	if _, err := ctx.Settings(&settings); err != nil {
		return check.Result{}, err
	}
	var found []check.Finding
	pages, r := pagesOf(ctx.Files(), settings.DocsAreText.Folders), repoOf(ctx)
	for _, file := range pages {
		if path.Ext(file) != ".md" {
			found = append(found, check.Finding{File: file, Rule: "docs-are-text", Message: "docs holds only Markdown", Fix: "delete it, since git keeps the old one"})
			continue
		}
		text, err := ctx.Read(file)
		if err != nil {
			return check.Result{}, err
		}
		found = append(found, r.gone(file, text)...)
	}
	return check.Found(len(pages), found...), nil
}

// pagesOf is the files in the docs folders, and the root README.
func pagesOf(tracked, folders []string) []string {
	var pages []string
	for _, file := range tracked {
		root, _, nested := strings.Cut(file, "/")
		if file == "README.md" || nested && slices.Contains(folders, root) {
			pages = append(pages, file)
		}
	}
	return pages
}

// repoOf reads the repo's tracked files. Each also counts without its
// extension, since a page may name Tests/ShopTests for its Swift file.
func repoOf(ctx *check.Context) repo {
	r := repo{ctx: ctx, held: map[string]bool{}, roots: map[string]bool{}}
	for _, file := range ctx.Files() {
		r.held[file], r.held[strings.TrimSuffix(file, path.Ext(file))] = true, true
		for folder := path.Dir(file); folder != "."; folder = path.Dir(folder) {
			r.held[folder] = true
		}
		if root, _, nested := strings.Cut(file, "/"); nested {
			r.roots[root] = true
		}
	}
	return r
}

// gone names each path in a page's text that no longer exists.
func (r repo) gone(file, text string) []check.Finding {
	var found []check.Finding
	for i, line := range strings.Split(text, "\n") {
		for _, m := range named.FindAllStringSubmatch(line, -1) {
			if r.isGone(m[1]) {
				found = append(found, check.Finding{File: file, Line: i + 1, Rule: "docs-are-text", Message: "names " + m[1] + ", which is gone", Fix: "name where it is now, or drop it"})
			}
		}
	}
	return found
}

// isGone reports whether a name is a path the repo lacks. A path counts when
// it starts at one of the repo's top folders.
func (r repo) isGone(name string) bool {
	root, _, _ := strings.Cut(name, "/")
	if !r.roots[root] || release.MatchString(name) {
		return false
	}
	file := path.Clean(atLine.ReplaceAllString(name, ""))
	return !r.held[file] && !r.ctx.Exists(file) && !r.ignored(file)
}

// ignored reports whether git ignores a path, as it does build output that a
// fresh clone lacks. The slash lets a rule for folders match.
func (r repo) ignored(file string) bool {
	code, err := git.Exits(r.ctx.Root, "check-ignore", "-q", "--", file+"/")
	return err == nil && code == 0
}
