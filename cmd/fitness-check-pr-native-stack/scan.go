package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// claim is one stacking phrase, where it sits, and the rest of its
// sentence, whose links name the PR it stacks on.
type claim struct {
	Phrase string
	Where  string
	Rest   string
}

// stackingRe finds the words that say a PR is stacked. A bare "stack" never
// matches, so "tech stack" and "stack trace" pass.
var stackingRe = regexp.MustCompile(`(?i)\b(?:stacked|stacking|stacks on(?:to)?|stack of PRs|part of a stack|in a stack)\b`)

// titleClaims finds the stacking phrases in a PR title.
func titleClaims(title string) []claim {
	return phrasesIn(prose(title), func(int) string { return "the title" })
}

// bodyClaims finds the stacking phrases in each paragraph of body that
// GitHub renders as prose, naming the line each starts on. A sentence that
// wraps onto the next line keeps its links.
func bodyClaims(body string) []claim {
	var claims []claim
	lines := strings.Split(prose(body), "\n")
	for first := 0; first < len(lines); first++ {
		if strings.TrimSpace(lines[first]) == "" {
			continue
		}
		last := paragraphEnd(lines, first)
		paragraph, at := lines[first:last+1], first
		claims = append(claims, phrasesIn(strings.Join(paragraph, " "), func(offset int) string {
			return fmt.Sprintf("line %d", at+1+lineOf(paragraph, offset))
		})...)
		first = last
	}
	return claims
}

// paragraphEnd is the last line of the paragraph starting at first. A
// blank line or a new block ends it.
func paragraphEnd(lines []string, first int) int {
	last := first
	for last+1 < len(lines) && strings.TrimSpace(lines[last+1]) != "" && !blockStartRe.MatchString(lines[last+1]) {
		last++
	}
	return last
}

// blockStartRe finds a list item, heading, quote or table row, which
// starts a block no sentence runs into.
var blockStartRe = regexp.MustCompile(`^\s*(?:[-*+]\s|\d+[.)]\s|#{1,6}\s|>|\|)`)

// lineOf is the index of the line of paragraph that offset falls on, once
// its lines are joined by spaces.
func lineOf(paragraph []string, offset int) int {
	for i, line := range paragraph {
		if offset <= len(line) {
			return i
		}
		offset -= len(line) + 1
	}
	return len(paragraph) - 1
}

// phrasesIn finds each stacking phrase in text outside URLs and link text,
// leaving out everyday uses, with where names its place.
func phrasesIn(text string, where func(offset int) string) []claim {
	masked := maskLinks(text)
	var claims []claim
	for _, m := range stackingRe.FindAllStringIndex(masked, -1) {
		if negated(masked[:m[0]]) || everyday(masked[m[0]:m[1]], masked[m[1]:]) {
			continue
		}
		claims = append(claims, claim{Phrase: text[m[0]:m[1]], Where: where(m[0]), Rest: text[m[1]:sentenceEnd(text, m[1])]})
	}
	return claims
}

// negated reports words before a phrase that deny it, as in "not stacked".
func negated(before string) bool {
	before = strings.ToLower(strings.TrimSpace(before))
	for _, no := range []string{"not", "n't", "no longer", "never"} {
		if strings.HasSuffix(before, no) {
			return true
		}
	}
	return false
}

// everyday reports a phrase whose next word gives it another meaning, as in
// "in a stack trace" or "stacking context".
func everyday(phrase, after string) bool {
	next := strings.ToLower(strings.TrimSpace(after))
	if strings.HasPrefix(next, "trace") {
		return true
	}
	return strings.EqualFold(phrase, "stacking") && (strings.HasPrefix(next, "context") || strings.HasPrefix(next, "order"))
}

// prose blanks what GitHub never renders as prose: fenced code, inline code
// and HTML comments. Every line break stays, so line numbers hold.
func prose(text string) string {
	lines := mdx.BlankFenced(strings.Split(blankComments(text), "\n"))
	for i, line := range lines {
		lines[i] = inlineCodeRe.ReplaceAllStringFunc(line, spaces)
	}
	return strings.Join(lines, "\n")
}

// inlineCodeRe finds an inline code span on one line.
var inlineCodeRe = regexp.MustCompile("`[^`]*`")

// linkTextRe finds a Markdown link's text, an autolink, or a bare URL.
var linkTextRe = regexp.MustCompile(`\[[^\]]*\]\([^)]*\)|<https?://[^>]*>|https?://\S+`)

// maskLinks blanks every link and URL in text, so offsets still point into
// text.
func maskLinks(text string) string {
	return linkTextRe.ReplaceAllStringFunc(text, spaces)
}

// spaces is s blanked to as many spaces.
func spaces(s string) string {
	return strings.Repeat(" ", len(s))
}

// commentRe finds an HTML comment, which GitHub never renders.
var commentRe = regexp.MustCompile(`(?s)<!--.*?-->`)

// blankComments blanks each HTML comment but keeps its line breaks.
func blankComments(text string) string {
	return commentRe.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) })
}

// sentenceEndRe finds where a sentence ends: a stop followed by a space.
var sentenceEndRe = regexp.MustCompile(`[.!?](\s|$)`)

// sentenceEnd is where the sentence holding offset from ends in text.
func sentenceEnd(text string, from int) int {
	if m := sentenceEndRe.FindStringIndex(text[from:]); m != nil {
		return from + m[1]
	}
	return len(text)
}
