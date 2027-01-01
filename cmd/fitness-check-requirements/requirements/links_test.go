package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// linkedPairs proves a doc that only gains, loses or redirects links needs no
// test change, unlike one whose words change beside them.
func linkedPairs(t *testing.T) {
	t.Helper()
	doc := acceptance.RequirementDoc("0001.1")
	edit := func(from string, pairs ...string) string {
		return strings.NewReplacer(pairs...).Replace(from)
	}
	linked := edit(doc, "add two numbers", "[add](add.md) [two numbers](two.md)")
	referenced := edit(doc, "## Measurement", "[hand work]: hand.md\n[two numbers]: <two numbers.md> 'Both of them'\n[sum]: https://example.com/a_(b) \"Sums\"\n\n## Measurement", "by hand", "[by hand][Hand  work]", "GIVEN two numbers", "GIVEN [two numbers][]", "their sum", "their [sum]")
	commented := edit(doc, "## Why\n\n", "## Why\n\n<!-- Parts: 0001 -->\n\n")
	free := [][2]string{
		{doc, linked},
		{linked, doc},
		{linked, edit(linked, "(add.md)", "(plus.md)")},
		{doc, edit(doc, "by hand", "[by hand](hand.md \"What hands do\")")},
		{doc, referenced},
		{referenced, doc},
		{doc, edit(doc, "add two numbers", "add [two\nnumbers](two.md)", "I add them", "I [add](add.md) them", "Adds pair 1", "Adds [pair](pair.md) 1")},
		{commented, linked},
		{doc, edit(doc, "## Why\n\n", "## Why\n[add]: add.md\n\n", "can add", "can [add]")},
		{edit(doc, "by hand", "https://example.com"), edit(doc, "by hand", "<https://example.com>")},
	}
	for _, change := range free {
		given := acceptance.With(acceptance.PairedRepo(), map[string]string{acceptance.PairedDoc: change[0]})
		files := map[string]string{acceptance.PairedDoc: change[1]}
		out, code := stagedRun(t, given, files)
		acceptance.Sees(t, out, code, 0)
		out, code = prRun(t, given, files, "docs(requirements): link the words")
		acceptance.Sees(t, out, code, 0)
	}
	unpairedDoc := acceptance.PairedDoc + " changed without its requirement test " + pairedTest + "; change both together"
	for _, changed := range []string{
		edit(doc, "add two numbers", "add [three numbers](two.md)"),
		edit(linked, "doing it", "doing all of it"),
		edit(doc, "their sum", "their [total](sum.md)"),
		edit(doc, "their sum", "their [sum][nowhere]"),
		edit(doc, "their sum", "their [sum](and more)"),
		edit(doc, "their sum", "their ![sum](sum.png)"),
		edit(doc, "their sum", "their `[sum](sum.md)`"),
		edit(doc, "their sum", "their sum [too](sum.md)"),
	} {
		out, code := stagedRun(t, acceptance.PairedRepo(), map[string]string{acceptance.PairedDoc: changed})
		acceptance.Sees(t, out, code, 1, unpairedDoc)
	}
	// A link changes nothing a test proves, so it pairs with no test change.
	out, code := stagedRun(t, acceptance.PairedRepo(), map[string]string{
		pairedTest:           edited(acceptance.TestFile("reqs", "Test0001_1")),
		acceptance.PairedDoc: edit(doc, "their sum", "their [sum](sum.md)"),
	})
	acceptance.Sees(t, out, code, 1, pairedTest+" changed without its requirement doc "+acceptance.PairedDoc+"; change both together")
}

// codedPairs proves code and an unused definition are words as written,
// so a change to a link inside them needs its test.
func codedPairs(t *testing.T) {
	t.Helper()
	why := func(more string) string {
		return strings.Replace(acceptance.RequirementDoc("0001.1"), "by hand.", "by hand.\n\n"+more, 1)
	}
	unpairedDoc := acceptance.PairedDoc + " changed without its requirement test " + pairedTest + "; change both together"
	for _, written := range [][2]string{
		{"````\n```\n[a](x.md)\n```\n````", "x.md"},
		{"    [a](x.md)", "x.md"},
		{"- press the ` key\n- type `[a](x.md)`", "x.md"},
		{"[Limit]: 500", "500"},
	} {
		given := acceptance.With(acceptance.PairedRepo(), map[string]string{acceptance.PairedDoc: why(written[0])})
		changed := why(strings.Replace(written[0], written[1], "600", 1))
		out, code := stagedRun(t, given, map[string]string{acceptance.PairedDoc: changed})
		acceptance.Sees(t, out, code, 1, unpairedDoc)
	}
}
