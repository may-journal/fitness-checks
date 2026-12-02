package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// Failure messages of each tic rule, up to the quoted snippet.
const (
	fragment = `README.md: postpositive-fragment: a verbless noun phrase trails a comma and a modifier; write a full sentence with a verb: `
	negation = `README.md: negation-run: a "No X. No Y. Just Z." run; say what it does: `
	question = `README.md: self-answered-question: a short question answers itself; state the answer: `
	reveal   = `README.md: here-reveal: a "Here's the thing" reveal; state the point: `
	stock    = `README.md: stock-phrase: a stock phrase; use the plain word or delete it: `
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a postpositive fragment fails quoting it and a heading names its line", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "## Every rule, in one place\n\nThe work, ready before you asked. Four examples, in order.\n\n"+
			"- One thing, stated plainly.\n")
		acceptance.Sees(t, out, code, 1, `README.md:9: postpositive-fragment: `,
			fragment+`"The work, ready before you asked"`, fragment+`"Four examples, in order"`,
			fragment+`"One thing, stated plainly"`)
	})
	t.Run("0002.1.2 two short No sentences then a Just fails", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "No setup. No config. Just run it.\n\nNo flags, no files, just one command.\n")
		acceptance.Sees(t, out, code, 1, negation+`"No setup. No config. Just run it"`,
			negation+`"No flags, no files, just one command"`)
	})
	t.Run("0002.1.3 a short question the next sentence answers fails", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "The result? A faster build.\n")
		acceptance.Sees(t, out, code, 1, question+`"The result? A faster build"`)
	})
	t.Run("0002.1.4 a sentence opening with a reveal fails", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "Here’s the thing: the cache is cold.\n\nHere's why. The build reads every file.\n")
		acceptance.Sees(t, out, code, 1, reveal+`"Here’s the thing: the cache is cold"`, reveal+`"Here's why"`)
	})
	t.Run("0002.1.5 a stock phrase fails quoting the phrase", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "We delve into the logs. The suite is a testament to care.\n\nIn conclusion, it works.\n")
		acceptance.Sees(t, out, code, 1, stock+`"delve"`, stock+`"testament to"`, stock+`"In conclusion,"`)
	})
	t.Run("0002.1.6 any subject that is not just one thing then restates fails as a reframing", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "Fitness isn’t just a check — it’s a habit.\n\nThe tool is not merely fast, it is correct.\n")
		acceptance.Sees(t, out, code, 1, hint+`"Fitness isn’t just a check — it’s a habit"`,
			hint+`"The tool is not merely fast, it is correct"`)
	})
	t.Run("0002.1.7 sentences with verbs, lists, dates, greetings, code and longer questions pass", func(t *testing.T) {
		t.Parallel()
		out, code := reframing(t, "The work is ready before you ask. That said, the app runs in order.\n\n"+
			"It shipped on June 5, 2026. Hello, world. Apples, pears and plums.\n\n"+
			"The tests, the build and the docs ran. No tests failed. No lint failed. No docs changed.\n\n"+
			"The build failed, with three errors. This works, in practice. What does cmd.Run return? It returns early.\n\n"+
			"How does the cache work? It reads every file once. The run ended in conclusion.\n\n"+
			"Use `The work, ready before you asked.` as a bad example.\n\n```\nThe result? A faster build.\n```\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	tics := "The work, ready before you asked. We delve into it.\n"
	repo := acceptance.Example(t, "happyRepo", map[string]string{
		".gitattributes":  "book/** linguist-vendored\ngen/*.go linguist-generated\n",
		"book/chapter.md": "# Chapter\n\n" + tics,
		"gen/api.go":      "package gen\n\n// " + tics + "func Run() {}\n",
	})
	out, code := acceptance.Fitness(t, repo, nil, "no-contrastive-reframing")
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
}
