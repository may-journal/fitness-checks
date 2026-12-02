package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// Rule IDs of the writing tics beside the "not X, it's Y" reframing.
const (
	ruleFragment = "postpositive-fragment"
	ruleNegation = "negation-run"
	ruleQuestion = "self-answered-question"
	ruleReveal   = "here-reveal"
	ruleStock    = "stock-phrase"
)

// sentence is one prose sentence and the punctuation that ends it.
type sentence struct {
	text, end string
}

// ticRule is one tic: its ID, what it names, the fix, and its finder over the
// sentences, which returns the offending snippets.
type ticRule struct {
	id, why, fix string
	find         func(ss []sentence) []string
}

// ticRules are the tic rules in the order a file's errors list them.
var ticRules = []ticRule{
	{ruleFragment, "a verbless noun phrase trails a comma and a modifier", "write a full sentence with a verb", fragments},
	{ruleNegation, `a "No X. No Y. Just Z." run`, "say what it does", negationRuns},
	{ruleQuestion, "a short question answers itself", "state the answer", selfAnswered},
	{ruleReveal, `a "Here's the thing" reveal`, "state the point", reveals},
	{ruleStock, "a stock phrase", "use the plain word or delete it", stockPhrases},
}

// ticErrors reports each tic in a file's prose and, for the fragment rule,
// its headings.
func ticErrors(rel, prose string, headings []mdx.Heading) []string {
	ss := splitSentences(prose)
	var errs []string
	for _, rule := range ticRules {
		for _, s := range rule.find(ss) {
			errs = append(errs, ticMsg(rel, rule, s))
		}
	}
	for _, h := range headings {
		if isFragment(strings.TrimRight(h.Text, ".!")) {
			errs = append(errs, ticMsg(fmt.Sprintf("%s:%d", rel, h.Line), ticRules[0], h.Text))
		}
	}
	return errs
}

// ticMsg builds one tic's failure message, quoting a trimmed snippet.
func ticMsg(rel string, rule ticRule, snippet string) string {
	if len(snippet) > 80 {
		snippet = snippet[:80] + "…"
	}
	return fmt.Sprintf("%s: %s: %s; %s: %q", rel, rule.id, rule.why, rule.fix, snippet)
}

// sentenceRe matches one sentence and the run of terminal marks that ends it.
var sentenceRe = regexp.MustCompile(`(\S[^.!?]*?)([.!?]+)(?:\s+|$)`)

// splitSentences splits prose into sentences, keeping each one's ending.
func splitSentences(prose string) []sentence {
	var ss []sentence
	for _, m := range sentenceRe.FindAllStringSubmatch(prose, -1) {
		ss = append(ss, sentence{strings.TrimSpace(m[1]), m[2]})
	}
	return ss
}

// windows returns what match finds in each run of n sentences in a row.
func windows(ss []sentence, n int, match func(w []sentence) []string) []string {
	var found []string
	for i := 0; i+n <= len(ss); i++ {
		found = append(found, match(ss[i:i+n])...)
	}
	return found
}

// when returns snippet alone when ok holds, or nothing.
func when(ok bool, snippet string) []string {
	if ok {
		return []string{snippet}
	}
	return nil
}

var (
	// fragmentRe matches a determiner with one or two words, a comma and a
	// tail with no other comma. A list, date or greeting rarely opens so.
	fragmentRe = regexp.MustCompile(`(?i)^(the|an?|one|two|three|four|five|six|seven|eight|nine|ten|every|each|all|some|no|this|these|those|my|your|our|its|their)((?:\s+[a-z][a-z'’-]*){1,2}),\s+([a-z][a-z'’-]*)([^,;:]*)$`)
	// finiteRe matches a head word that is a verb, so a clause such as
	// "That said" is never read as a noun phrase.
	finiteRe = regexp.MustCompile(`(?i)^(is|are|was|were|be|been|has|have|had|do|does|did|will|would|can|could|should|may|might|must|said|says|means|runs|gets|makes)$`)
	// tailRe matches the word a postpositive tail opens with: a preposition,
	// a past participle or a predicate adjective.
	tailRe = regexp.MustCompile(`(?i)^(in|on|at|by|for|with|without|from|before|after|under|over|into|through|per|via|beyond|within|across|ahead|[a-z]{3,}ed|done|made|built|written|shown|kept|known|told|found|held|left|seen|given|taken|broken|chosen|drawn|grown|spoken|ready|plain|clear|simple|complete|intact|free|safe|whole|alone|visible|untouched|unchanged)$`)
)

// fragments returns each sentence shaped as a postpositive fragment.
func fragments(ss []sentence) []string {
	return windows(ss, 1, func(w []sentence) []string {
		return when(w[0].end != "?" && isFragment(w[0].text), w[0].text)
	})
}

// isFragment reports a short verbless noun phrase, a comma and a trailing
// modifier: "Four examples, in order".
func isFragment(s string) bool {
	m := fragmentRe.FindStringSubmatch(s)
	return m != nil && len(strings.Fields(s)) <= 10 && tailRe.MatchString(m[3]) && !hasFinite(m[2])
}

// hasFinite reports a verb among the words of a fragment's head.
func hasFinite(head string) bool {
	for _, w := range strings.Fields(head) {
		if finiteRe.MatchString(w) {
			return true
		}
	}
	return false
}

var (
	// negationRe matches one sentence that runs two negations into a "just":
	// "No setup, no config, just run it".
	negationRe = regexp.MustCompile(`^No\s+[^,;]+[,;]\s*no\s+[^,;]+[,;]?\s+(just|only)\s+\S`)
	// noRe and justRe match a short sentence that opens with "No" or "Just".
	noRe   = regexp.MustCompile(`^No(\s+\S+){1,4}$`)
	justRe = regexp.MustCompile(`^(Just|Only)\s+\S`)
)

// negationRuns returns each "No X. No Y. Just Z." run, in one sentence or
// across three: two short "No" sentences, then a "Just" or a third "No".
func negationRuns(ss []sentence) []string {
	one := windows(ss, 1, func(w []sentence) []string {
		return when(negationRe.MatchString(w[0].text), w[0].text)
	})
	return append(one, windows(ss, 3, threeRun)...)
}

// threeRun returns the run when three sentences in a row form one.
func threeRun(w []sentence) []string {
	ok := noRe.MatchString(w[0].text) && noRe.MatchString(w[1].text) &&
		(justRe.MatchString(w[2].text) || noRe.MatchString(w[2].text))
	return when(ok, w[0].text+". "+w[1].text+". "+w[2].text)
}

// capitalRe matches a capital first letter, so a `?` in a comment about code
// is never read as a question.
var capitalRe = regexp.MustCompile(`^[A-Z]`)

// selfAnswered returns each question of at most three words that the next
// sentence answers: "The result? A faster build."
func selfAnswered(ss []sentence) []string {
	return windows(ss, 2, func(w []sentence) []string {
		ok := isShortQuestion(w[0]) && w[1].end != "?" && capitalRe.MatchString(w[1].text)
		return when(ok, w[0].text+"? "+w[1].text)
	})
}

// isShortQuestion reports a capitalized question of at most three words.
func isShortQuestion(s sentence) bool {
	return s.end == "?" && len(strings.Fields(s.text)) <= 3 && capitalRe.MatchString(s.text)
}

// revealRe matches a sentence that opens by announcing its point.
var revealRe = regexp.MustCompile(`(?i)^here(['’]s| is) (why|the (thing|catch|kicker|twist|truth|deal|trick|secret|best part|good news|bad news|short version))(\s*[:—–]|$)`)

// reveals returns each sentence that opens with a "Here's the thing" reveal.
func reveals(ss []sentence) []string {
	return windows(ss, 1, func(w []sentence) []string {
		return when(revealRe.MatchString(w[0].text), w[0].text)
	})
}

// stockRe matches the stock words and signposts that mark generated prose.
var stockRe = regexp.MustCompile(`(?i)\b(delve|delves|delved|delving|tapestry|tapestries|testament to|multifaceted|game[- ]changer|` +
	`in today['’]s (fast-paced|digital|ever-changing|rapidly evolving)|ever-(evolving|changing) landscape|` +
	`(play|plays|playing) an? (crucial|pivotal|vital) role|(underscore|underscores|underscoring) the (importance|significance)|` +
	`unlock(s|ing)? the (full )?potential|embark(s|ing)? on a journey|` +
	`(navigate|navigates|navigating) the (complexities|intricacies|landscape)|let['’]s dive|dive right in|without further ado|` +
	`it['’]s worth noting|it is worth noting|it['’]s important to note|it is important to note|` +
	`i hope this helps)\b`)

// signpostRe matches a summary signpost that opens a sentence, so "ended in
// conclusion" mid-sentence passes.
var signpostRe = regexp.MustCompile(`(?i)^in (conclusion|summary),`)

// stockPhrases returns each stock phrase, quoted from its sentence.
func stockPhrases(ss []sentence) []string {
	return windows(ss, 1, func(w []sentence) []string {
		found := stockRe.FindAllString(w[0].text, -1)
		return append(found, signpostRe.FindAllString(w[0].text, -1)...)
	})
}
