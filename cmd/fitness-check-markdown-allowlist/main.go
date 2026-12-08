package main

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/owned"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// textExts are the endings of the files this check places: Markdown, MDX
// and plain text.
var textExts = append(append([]string{}, mdx.WithMDX...), ".txt")

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "markdown-allowlist",
			Scope: checkkit.ScopeFiles,
			Files: match.Any(match.Fold(match.Exts(textExts...)), match.Exts(golang.Ext), match.Base(rulesFiles...)),
		},
		Run: run,
	})
}

// rule names what each finding enforces.
const rule = "markdown-not-owned"

func run(root string, _ []string) (checkkit.Result, error) {
	files, err := walkfs.AllFiles(root)
	if err != nil {
		return checkkit.Fail(0, "cannot list the repo's files: "+err.Error()), nil
	}
	allow, err := allowlist(root)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	texts := inScope(walkfs.WithoutGenerated(root, textFiles(files)))
	placed := placer{allow: allow, roots: packages.Roots(), embedded: embedded(root, files, texts)}
	var found []checkkit.Finding
	for _, f := range texts {
		if !placed.allowed(f) {
			found = append(found, stray(f))
		}
	}
	return checkkit.Found(len(texts), line, found...), nil
}

// line renders a finding as its path, why it fails and the next step.
func line(f checkkit.Finding) string {
	return f.File + ": " + f.Message + ". Next: " + f.Fix + "."
}

// textFiles keeps the Markdown, MDX and text files among files, whatever the
// case of their ending.
func textFiles(files []string) []string {
	var out []string
	for _, f := range files {
		if slices.Contains(textExts, strings.ToLower(path.Ext(f))) {
			out = append(out, f)
		}
	}
	return out
}

// stray is the finding for f, a file no check owns: why the rule holds
// and which page should hold its facts.
func stray(f string) checkkit.Finding {
	home := owned.Home(f)
	return checkkit.Finding{
		File: f,
		Rule: rule,
		Message: "no check owns this Markdown or text file; the repo's text holds one copy of the architecture and the requirements, " +
			"each in a file a check judges, and every rule is a check",
		Fix: "move its facts into " + home.Page + ", which " + home.Check + " judges, move any rule into a fitness check, then delete the file. " +
			"A file code reads stays only when its exact path is added to markdownAllowlist.allow in .fitnessrc.json",
	}
}

// allowlist reads markdownAllowlist.allow, failing on an entry that is a
// glob, since only an exact path may stay.
func allowlist(root string) ([]string, error) {
	c := defaults
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	for _, p := range c.MarkdownAllowlist.Allow {
		if strings.ContainsAny(p, "*?[{") {
			return nil, &globEntry{p}
		}
	}
	return c.MarkdownAllowlist.Allow, nil
}

// globEntry is an allowlist entry that names a pattern, not one file.
type globEntry struct{ entry string }

func (g *globEntry) Error() string {
	return config.FileName + ": markdownAllowlist.allow holds `" + g.entry + "`, a glob; a glob lets any file into a folder. " +
		"Next: list each file's exact repo path, or move its facts into a page a check owns."
}

// placer says whether a text file may stay.
type placer struct {
	allow    []string
	roots    []string
	embedded map[string]bool
}

// allowed reports whether code embeds f, a check owns it, or the repo lists
// its exact path.
func (p placer) allowed(f string) bool {
	if _, ok := owned.Of(p.roots, f); ok {
		return true
	}
	return p.embedded[f] || slices.Contains(p.allow, f)
}
