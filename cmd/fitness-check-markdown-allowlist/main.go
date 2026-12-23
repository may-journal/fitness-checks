package main

// cspell:ignore bmatcuk Unvalidated

import (
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/findings"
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
			found = append(found, findings.OnFile(f, "the file itself is out of place", findings.Problem{Rule: rule, Message: why, Fix: nextFix}))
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

// allowlist returns the defaults, then the globs markdownAllowlist.allow adds.
// It fails on every repeat of a default, or on a glob that does not parse.
func allowlist(root string) ([]string, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	added := c.MarkdownAllowlist.Allow
	if r := repeats(added); len(r) > 0 {
		return nil, r
	}
	for _, g := range added {
		if !doublestar.ValidatePattern(g) {
			return nil, &badGlob{g}
		}
	}
	return slices.Concat(defaults.MarkdownAllowlist.Allow, added), nil
}

// badGlob is an allowlist entry that is no valid glob.
type badGlob struct{ glob string }

func (b *badGlob) Error() string {
	return config.FileName + ": markdownAllowlist.allow holds `" + b.glob + "`, which is no valid glob. Next: fix its brackets or braces so it parses."
}

// repeated holds the allowlist entries that repeat a default glob string.
type repeated []string

// repeats returns the globs in added that are exactly a default.
func repeats(added []string) repeated {
	var r repeated
	for _, g := range added {
		if slices.Contains(defaults.MarkdownAllowlist.Allow, g) {
			r = append(r, g)
		}
	}
	return r
}

func (r repeated) Error() string {
	lines := make([]string, len(r))
	for i, g := range r {
		lines[i] = config.FileName + ": markdownAllowlist.allow repeats the default `" + g + "`. Next: delete `" + g + "` from markdownAllowlist.allow, because the defaults already allow it."
	}
	return strings.Join(lines, "\n")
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
