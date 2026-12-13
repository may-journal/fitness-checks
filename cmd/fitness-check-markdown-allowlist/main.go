package main

// cspell:ignore bmatcuk Unvalidated

import (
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

// The rule each finding names, why it holds, and the next step.
const (
	rule    = "markdown-outside-allowlist"
	why     = "a Markdown or text file outside the allowlist; the repo's text holds one copy of the architecture and the requirements, and every rule is a check"
	nextFix = "move each rule into a fitness check and each note into an issue or pull request comment, then delete the file. " +
		"Architecture goes in docs/architecture and requirements in docs/requirements. " +
		"A file code reads stays only when its glob is added to markdownAllowlist.allow in .fitnessrc.json"
)

// run places each text file in scope. It reads only the files git tracks,
// and leaves out those .gitattributes marks linguist-generated.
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
			found = append(found, checkkit.Finding{File: f, Rule: rule, Message: why, Fix: nextFix})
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

// allowlist reads markdownAllowlist.allow, failing on a glob that does not
// parse so a typo never allows nothing in silence.
func allowlist(root string) ([]string, error) {
	c := defaults
	c.MarkdownAllowlist.Allow = slices.Clone(defaults.MarkdownAllowlist.Allow)
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	for _, g := range c.MarkdownAllowlist.Allow {
		if !doublestar.ValidatePattern(g) {
			return nil, &badGlob{g}
		}
	}
	return c.MarkdownAllowlist.Allow, nil
}

// badGlob is an allowlist entry that is no valid glob.
type badGlob struct{ glob string }

func (b *badGlob) Error() string {
	return config.FileName + ": markdownAllowlist.allow holds `" + b.glob + "`, which is no valid glob. Next: fix its brackets or braces so it parses."
}

// placer says whether a text file sits where the repo allows one.
type placer struct {
	allow    []string
	roots    []string
	embedded map[string]bool
}

// allowed reports whether code embeds f, a check owns it, a requirement
// folder holds it, or a glob matches it. Globs use doublestar syntax and
// match in any case, from the repo or package root.
func (p placer) allowed(f string) bool {
	if _, ok := owned.Of(p.roots, f); ok || p.embedded[f] || requirement.InDocs(p.roots, f) {
		return true
	}
	lower := strings.ToLower(f)
	inPackage := strings.ToLower(packages.Rel(packages.Of(p.roots, f), f))
	return slices.ContainsFunc(p.allow, func(g string) bool {
		g = strings.ToLower(g)
		return doublestar.MatchUnvalidated(g, lower) || doublestar.MatchUnvalidated(g, inPackage)
	})
}
