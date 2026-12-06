package requirements

import "testing"

// proseChecksOn runs prose-budget beside text-readability on happyRepo with files written over it, so the runner shares its views.
func proseChecksOn(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return fitness(t, example(t, "happyRepo", files), nil, "--all", "--policy=external", "--checks=prose-budget,text-readability")
}

func Test0014_1(t *testing.T) {
	t.Parallel()
	t.Run("0014.1.1 JSON in a file with a source extension fails at the line of the value", func(t *testing.T) {
		t.Parallel()
		out, code := proseChecksOn(t, map[string]string{
			"site/data.js":   "{\n  \"lead\": \"" + longCopy + "\"\n}\n",
			"site/marked.ts": "\xEF\xBB\xBF[\"" + longCopy + "\"]\n",
		})
		sees(t, out, code, 1, "site/data.js:2"+tooLong, "site/marked.ts:1"+tooLong)
	})
	t.Run("0014.1.2 a long sentence in a string of code passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseChecksOn(t, map[string]string{
			"app/copy.go":    "package main\n\n// lead is the opening line.\nconst lead = \"" + longCopy + "\"\n",
			"app/Copy.swift": "import Foundation\n\n/// The opening line of the page.\nlet lead = \"" + longCopy + "\"\n",
		})
		sees(t, out, code, 0, "All 2 checks passed")
	})
}
