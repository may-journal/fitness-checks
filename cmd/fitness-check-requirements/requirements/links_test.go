package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// rewrite is doc with each old text of pairs swapped for the new one after it.
func rewrite(doc string, pairs ...string) string {
	return strings.NewReplacer(pairs...).Replace(doc)
}

// needsTest stages doc changed from given, which fails as a change that its
// requirement test did not come with.
func needsTest(t *testing.T, given, changed string) {
	t.Helper()
	repo := acceptance.With(acceptance.PairedRepo(), map[string]string{acceptance.PairedDoc: given})
	out, code := stagedRun(t, repo, map[string]string{acceptance.PairedDoc: changed})
	acceptance.Sees(t, out, code, 1, acceptance.PairedDoc+" changed without its requirement test "+pairedTest+"; change both together")
}

// linkedPairs proves a doc that only gains, loses or redirects links needs no
// test change.
func linkedPairs(t *testing.T) {
	t.Helper()
	doc := acceptance.RequirementDoc("0001.1")
	linked := rewrite(doc, "add two numbers", "[add](add.md) [two numbers](two.md)")
	referenced := rewrite(doc, "## Measurement", "[hand work]: hand.md\n[two numbers]: <two numbers.md> 'Both of them'\n[sum]: https://example.com/a_(b) \"Sums\"\n\n## Measurement", "by hand", "[by hand][Hand  work]", "GIVEN two numbers", "GIVEN [two numbers][]", "their sum", "their [sum]")
	commented := rewrite(doc, "## Why\n\n", "## Why\n\n<!-- Parts: 0001 -->\n\n")
	// Blank lines part each nested item, and the deepest sits twelve spaces in.
	deep := rewrite(doc, "\n   1. GIVEN", "\n\n    1. GIVEN", "\n      1. WHEN", "\n\n        1. WHEN", "\n         1. THEN", "\n\n            1. THEN")
	deepLinked := rewrite(deep, "GIVEN two numbers", "GIVEN [two numbers](two.md)", "I add them", "I [add](add.md) them", "their sum", "their [sum](sum.md)")
	for _, change := range [][2]string{
		{doc, linked},
		{linked, doc},
		{linked, rewrite(linked, "(add.md)", "(plus.md)")},
		{doc, rewrite(doc, "by hand", "[by hand](hand.md \"What hands do\")")},
		{doc, referenced},
		{referenced, doc},
		{doc, rewrite(doc, "add two numbers", "add [two\nnumbers](two.md)", "I add them", "I [add](add.md) them", "Adds pair 1", "Adds [pair](pair.md) 1")},
		{commented, linked},
		{deep, deepLinked},
		{deepLinked, deep},
		{doc, rewrite(doc, "## Why\n\n", "## Why\n[add]: add.md\n\n", "can add", "can [add]")},
		{rewrite(doc, "by hand", "https://example.com"), rewrite(doc, "by hand", "<https://example.com>")},
	} {
		given := acceptance.With(acceptance.PairedRepo(), map[string]string{acceptance.PairedDoc: change[0]})
		files := map[string]string{acceptance.PairedDoc: change[1]}
		out, code := stagedRun(t, given, files)
		acceptance.Sees(t, out, code, 0)
		out, code = prRun(t, given, files, "docs(requirements): link the words")
		acceptance.Sees(t, out, code, 0)
	}
}

// linkPairsNoTest proves a link changes nothing a test proves, so it pairs
// with no test change.
func linkPairsNoTest(t *testing.T) {
	t.Helper()
	doc := acceptance.RequirementDoc("0001.1")
	out, code := stagedRun(t, acceptance.PairedRepo(), map[string]string{
		pairedTest:           edited(acceptance.TestFile("reqs", "Test0001_1")),
		acceptance.PairedDoc: rewrite(doc, "their sum", "their [sum](sum.md)"),
	})
	acceptance.Sees(t, out, code, 1, pairedTest+" changed without its requirement doc "+acceptance.PairedDoc+"; change both together")
}

func Test0006_5(t *testing.T) {
	t.Parallel()
	doc := acceptance.RequirementDoc("0001.1")
	why := func(more string) string { return rewrite(doc, "by hand.", "by hand.\n\n"+more) }
	t.Run("0006.5.1 a change to links alone neither needs nor gives a partner", func(t *testing.T) {
		t.Parallel()
		linkedPairs(t)
		linkPairsNoTest(t)
	})
	t.Run("0006.5.2 words changed in text or code still need the test", func(t *testing.T) {
		t.Parallel()
		linked := rewrite(doc, "add two numbers", "[add](add.md) [two numbers](two.md)")
		needsTest(t, linked, rewrite(linked, "doing it", "doing all of it"))
		needsTest(t, doc, rewrite(doc, "add two numbers", "add [three numbers](two.md)"))
		for _, sum := range []string{"[total](sum.md)", "[sum][nowhere]", "[sum](and more)", "![sum](sum.png)", "`[sum](sum.md)`", "sum [too](sum.md)"} {
			needsTest(t, doc, rewrite(doc, "their sum", "their "+sum))
		}
		// A definition its links left behind is words too.
		needsTest(t, why("See [hand].\n\n[hand]: hand.md"), why("See hand.\n\n[hand]: hand.md"))
		// Each case is what was written, then the part that changes, and to what.
		for _, written := range [][3]string{
			{"````\n```\n[a](x.md)\n```\n````", "x.md", "y.md"},
			{"    [a](x.md)", "x.md", "y.md"},
			{"- press\n\n      [a](x.md)", "x.md", "y.md"},
			{"1. press\n   - hold\n\n         [a](x.md)\n\n- let go", "x.md", "y.md"},
			{"1. press\n   - hold\n\n   let go\n\n       [a](x.md)", "x.md", "y.md"},
			{"- press ` key\n- type `[a](x.md)`", "x.md", "y.md"},
			{"[Limit]: 500", "500", "600"},
		} {
			needsTest(t, why(written[0]), why(rewrite(written[0], written[1], written[2])))
		}
	})
}
