package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/bodycheck"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// limits are the hard caps for one run.
type limits struct {
	sentenceWords      int
	paragraphSentences int
	sectionParagraphs  int
	listItemWords      int
	listItems          int
	words              int
	commentWordsPerTok int
	bodyComments       int
	maxSteps           int
}

// descriptionName labels the pseudo-file in body-mode errors, where the
// document is an Issue or PR description rather than a file on disk.
const descriptionName = "(description)"

var htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:    "prose-budget",
			Scope:   checkkit.ScopeFiles,
			Blob:    true,
			Exclude: match.Any(textfile.Exclude(), fixtureDir),
		},
		Run: run,
	})
}

func run(root string, args []string) (checkkit.Result, error) {
	lim := settings(root)
	if res, handled, err := bodycheck.RunDoc(root, args, func(_, content string) []string {
		return check(descriptionName, content, lim)
	}); handled || err != nil {
		return res, err
	}
	return walkFiles(root, lim), nil
}

// walkFiles applies the budget to every in-scope text file under root, then
// to each comment block the run judges with commentErrors.
func walkFiles(root string, lim limits) checkkit.Result {
	res := textfile.ScanCopy(root, func(f textfile.File) ([]string, bool) {
		return fileErrors(f, lim)
	})
	return comments.JudgeEach(res, root, func(b comments.Block, name, markdown string) []string {
		return commentErrors(b, name, markdown, lim)
	})
}

// settings resolves the limits: defaults with every positive config value
// overlaid.
func settings(root string) limits {
	lim := defaultLimits()
	var c fileConfig
	if config.Read(root, &c) == nil {
		applyLimits(&lim, c)
	}
	lim.maxSteps = requirement.MaxSteps(root)
	return lim
}

// defaultLimits are the limits a repo gets when it sets none.
func defaultLimits() limits {
	lim := limits{maxSteps: requirement.DefaultMaxSteps}
	applyLimits(&lim, defaults)
	return lim
}

// applyLimits overlays every positive proseBudget and prose.comments value of c onto lim.
func applyLimits(lim *limits, c fileConfig) {
	b, p := c.ProseBudget, c.Prose.Comments
	over(&lim.sentenceWords, b.MaxSentenceWords)
	over(&lim.paragraphSentences, b.MaxParagraphSentences)
	over(&lim.sectionParagraphs, b.MaxSectionParagraphs)
	over(&lim.listItemWords, b.MaxListItemWords)
	over(&lim.listItems, b.MaxListItems)
	over(&lim.words, b.MaxWords)
	over(&lim.commentWordsPerTok, p.MaxWordsPerToken)
	over(&lim.bodyComments, p.MinBodyComments)
}

func over(dst *int, v int) {
	if v > 0 {
		*dst = v
	}
}

// check returns every limit violation in one file, in a stable order:
// section, then paragraph, then list violations.
func check(rel, content string, lim limits) []string {
	return judge(rel, parse(content), lim)
}

// judge returns every limit violation in the blocks of one file: section, then paragraph, then list violations.
func judge(rel string, blocks []block, lim limits) []string {
	errs := sectionErrors(rel, blocks, lim)
	errs = append(errs, paragraphErrors(rel, blocks, lim)...)
	errs = append(errs, listErrors(rel, blocks, lim)...)
	return errs
}

// sectionErrors reports each section over the word budget or the
// paragraph limit, in document order.
func sectionErrors(rel string, blocks []block, lim limits) []string {
	var errs []string
	for _, s := range countSections(blocks) {
		if s.words > lim.words {
			errs = append(errs, fmt.Sprintf(
				"%s: section %q has %d prose words (max %d)", at(rel, s.line), s.name, s.words, lim.words))
		}
		if s.paras > lim.sectionParagraphs {
			errs = append(errs, fmt.Sprintf(
				"%s: section %q has %d paragraphs (max %d)", at(rel, s.line), s.name, s.paras, lim.sectionParagraphs))
		}
	}
	return errs
}

// section is one heading-delimited section's tally: prose words across its
// paragraphs and lists, and its paragraph count. Prose before the first
// heading forms a section named "".
type section struct {
	name  string
	line  int
	words int
	paras int
}

// countSections tallies words and paragraphs per section, in document order.
func countSections(blocks []block) []section {
	var secs []section
	idx := map[int]int{}
	for _, bl := range blocks {
		i, ok := idx[bl.section]
		if !ok {
			i = len(secs)
			idx[bl.section] = i
			secs = append(secs, section{name: bl.sectionName, line: bl.sectionLine})
		}
		secs[i].words += bl.words()
		if !bl.isList {
			secs[i].paras++
		}
	}
	return secs
}

// paragraphErrors reports sentence-count and sentence-length violations.
func paragraphErrors(rel string, blocks []block, lim limits) []string {
	var errs []string
	for _, bl := range blocks {
		if bl.isList {
			continue
		}
		errs = append(errs, paragraphError(rel, bl, lim)...)
	}
	return errs
}

// paragraphError reports one paragraph's violations: too many sentences, or a
// sentence over the word limit.
func paragraphError(rel string, bl block, lim limits) []string {
	sentences := mdx.Sentences(textfile.MaskInline(bl.text))
	var errs []string
	if len(sentences) > lim.paragraphSentences {
		errs = append(errs, fmt.Sprintf("%s: a paragraph has %d sentences (max %d): %q",
			at(rel, bl.line), len(sentences), lim.paragraphSentences, snippet(bl.text)))
	}
	word := 0
	for _, s := range sentences {
		if n := mdx.WordCount(s); n > lim.sentenceWords {
			errs = append(errs, fmt.Sprintf("%s: a sentence has %d words (max %d): %q",
				at(rel, bl.wordLine(word)), n, lim.sentenceWords, snippet(s)))
		}
		word += mdx.WordCount(s)
	}
	return errs
}

// wordLine is the line that holds word n of a paragraph, or its first line when its lines are not kept.
func (b block) wordLine(n int) int {
	for i, part := range b.parts {
		n -= mdx.WordCount(textfile.MaskInline(part))
		if n < 0 {
			return b.lines[i]
		}
	}
	return b.line
}

// listErrors reports item-count and item-length violations.
func listErrors(rel string, blocks []block, lim limits) []string {
	var errs []string
	for _, bl := range blocks {
		if !bl.isList {
			continue
		}
		errs = append(errs, listError(rel, bl, lim)...)
	}
	return errs
}

// listError reports one list's violations: too many items, or an item over
// the word limit.
func listError(rel string, bl block, lim limits) []string {
	var errs []string
	errs = append(errs, nestingErrors(rel, bl, lim.listItems, lim.maxSteps)...)
	for i, it := range bl.items {
		if n := mdx.WordCount(textfile.MaskInline(it)); n > lim.listItemWords {
			errs = append(errs, fmt.Sprintf("%s: a list item has %d words (max %d): %q",
				at(rel, bl.itemLine(i)), n, lim.listItemWords, snippet(it)))
		}
	}
	return errs
}

// at names a place in a file: the path alone when line is 0, and path:line otherwise.
func at(rel string, line int) string {
	if line == 0 {
		return rel
	}
	return fmt.Sprintf("%s:%d", rel, line)
}

// itemLine is the line item i of b starts on, or 0 when b's file numbers no blocks.
func (b block) itemLine(i int) int {
	if i < len(b.lines) {
		return b.lines[i]
	}
	return 0
}

// snippet collapses whitespace and truncates to a readable preview.
func snippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	const max = 60
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}

// nestingErrors caps each list level at half the level above, rounded down, so 8 top items allow 4 children each.
// It reports each level once, at the first item past its cap.
func nestingErrors(rel string, bl block, top, maxSteps int) []string {
	var errs []string
	counts, flagged := map[int]int{}, map[int]bool{}
	steps := chainsSteps(rel, bl)
	for _, i := range counted(bl, steps) {
		d := bl.depths[i]
		resetDeeper(counts, d)
		resetDeeper(flagged, d)
		counts[d]++
		limit := levelLimit(steps && bl.ordered[i], d, top, maxSteps)
		if counts[d] > limit && !flagged[d] {
			flagged[d] = true
			errs = append(errs, fmt.Sprintf("%s: a list has more than %d items at level %d: %q", at(rel, bl.itemLine(i)), limit, d+1, snippet(bl.items[i])))
		}
	}
	return errs
}

// counted is the index of each item of bl that counts toward a limit. Under
// a requirement doc's Requirements heading, a Removed line counts toward none.
func counted(bl block, steps bool) []int {
	var out []int
	for i, d := range bl.depths {
		if !steps || !removedLine(d, bl.items[i]) {
			out = append(out, i)
		}
	}
	return out
}

// removedLine reports whether an item at depth d is a deleted acceptance's
// Removed line, which counts toward no limit.
func removedLine(d int, text string) bool {
	return d == 0 && requirement.IsRemoved(strings.TrimSpace(text))
}

// chainsSteps reports whether bl sits under a requirement doc's Requirements
// heading, where numbered steps chain.
func chainsSteps(rel string, bl block) bool {
	return bl.sectionName == "Requirements" && requirement.InDocs(packages.Roots(), rel)
}

// levelLimit is the cap at depth d, half the level above. In a requirement
// doc a numbered step may chain maxSteps; a numbered THEN holds half the list.
func levelLimit(step bool, d, top, maxSteps int) int {
	switch {
	case step && d == 2:
		return max(top>>d, maxSteps)
	case step && d == 3:
		return top >> 1
	}
	return top >> d
}

// resetDeeper resets the sibling counts of every level deeper than d, since an
// item at level d starts a new group of children.
func resetDeeper[V any](counts map[int]V, d int) {
	for k := range counts {
		if k > d {
			delete(counts, k)
		}
	}
}
