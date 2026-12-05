package main

import (
	"regexp"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "no-contrastive-reframing",
			Scope: checkkit.ScopeFiles,
			Files: match.Any(match.Exts(mdx.Exts...), comments.FilesPattern(), match.NoExt()),
		},
		Run: run,
	})
}

// run judges every in-scope markdown file, then each comment block the run
// judges, for the reframing and the tics in tics.go. Vendored and generated
// files are skipped.
func run(root string, _ []string) (checkkit.Result, error) {
	skip := thirdParty(root)
	res := walkfs.ScanFiles(root, mdx.Exts, skipping(skip, fileErrors))
	return comments.Judge(res, root, skipping(skip, blockErrors)), nil
}

// fileErrors returns the errors for one markdown file's prose and headings.
func fileErrors(rel, content string) []string {
	return append(blockErrors(rel, content), headingErrors(rel, content)...)
}

var (
	// leadRe matches a sentence that opens with a demonstrative copula — the
	// shape the pattern almost always takes. This is the precision lever: a
	// mid-paragraph technical negation rarely opens this way.
	leadRe = regexp.MustCompile(`(?i)^(it|that|this|they|these|those)(['’]s|['’]re| is| are| was| were| [a-z]+n['’]t)\b`)
	// negRe matches a negation anywhere in the sentence: "not" or any n't
	// contraction (matched generically so no word fragment is spelled out).
	negRe = regexp.MustCompile(`(?i)\b(not|[a-z]+n['’]t)\b`)
	// pivotRe matches the single-sentence contrast pivot after a comma,
	// semicolon or dash: "…, but Y", "…; it's Y", "… — it's Y".
	pivotRe = regexp.MustCompile(`(?i)(?:[,;]|\s[\x{2014}\x{2013}])\s*(but|rather|it['’]s|it is|that['’]s)\b`)
	// notJustRe matches "X isn't just Y, it's Z" under any subject. Its pivot
	// restates, so "not only X but also Y" passes.
	notJustRe = regexp.MustCompile(`(?i)\b(not|[a-z]+n['’]t) (just|merely|simply)\b.*(?:[,;]|\s[\x{2014}\x{2013}])\s*(it['’]s|it is|they['’]re|they are)\b`)
	// quotedRe and curlyRe drop quoted spans, which may cross a sentence
	// boundary, so an example in quotes is never scanned as prose.
	quotedRe = regexp.MustCompile(`"[^"]*"`)
	curlyRe  = regexp.MustCompile(`“[^”]*”`)
)

// blockErrors returns the reframing and tic errors for one markdown text's
// prose, such as a comment block, whose name already carries its line.
func blockErrors(rel, content string) []string {
	prose := stripQuoted(mdx.Prose(content))
	sentences := mdx.Sentences(prose)
	var errs []string
	for i := range sentences {
		if snippet := reframeAt(sentences, i); snippet != "" {
			errs = append(errs, msgFor(rel, snippet))
		}
	}
	return append(errs, ticErrors(rel, prose)...)
}

// reframeAt returns the offending snippet at sentence i — the single-sentence
// form, or the split form spanning i and i+1 — or "" when neither matches.
func reframeAt(sentences []string, i int) string {
	if isSingle(sentences[i]) {
		return sentences[i]
	}
	if i+1 < len(sentences) && isSplit(sentences[i], sentences[i+1]) {
		return sentences[i] + " " + sentences[i+1]
	}
	return ""
}

// isSingle reports one sentence that negates and pivots: a demonstrative
// opening with a contrast, or any subject that is "not just" one thing.
func isSingle(s string) bool {
	return leadRe.MatchString(s) && negRe.MatchString(s) && pivotRe.MatchString(s) || notJustRe.MatchString(s)
}

// isSplit reports the two-sentence form: a demonstrative negation followed by
// a demonstrative assertion — "It's not a workout. It's a lifestyle."
func isSplit(a, b string) bool {
	return leadRe.MatchString(a) && negRe.MatchString(a) &&
		leadRe.MatchString(b) && !negRe.MatchString(b)
}

// stripQuoted blanks straight- and curly-quoted spans so a quoted example is
// not read as prose.
func stripQuoted(s string) string {
	s = quotedRe.ReplaceAllString(s, " ")
	return curlyRe.ReplaceAllString(s, " ")
}

// msgFor builds the failure message, quoting a trimmed snippet.
func msgFor(rel, snippet string) string {
	return rel + `: rewrite as a direct statement, not the "not X, it's Y" pattern: "` + trimmed(snippet) + `"`
}

// trimmed cuts a snippet to 80 characters, marking the cut with an ellipsis.
func trimmed(snippet string) string {
	if r := []rune(snippet); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return snippet
}
