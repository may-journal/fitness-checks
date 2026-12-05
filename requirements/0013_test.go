package requirements

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// longCopy is LongSentence on one line, with no line break.
var longCopy = strings.TrimSpace(acceptance.LongSentence)

// tooLong is what prose-budget prints for longCopy, after the file and line.
const tooLong = ": a sentence has 30 words (max 23)"

// utf16File is text as a little-endian UTF-16 file that opens with its byte order mark.
func utf16File(text string) string {
	data := []byte{0xFF, 0xFE}
	for _, unit := range utf16.Encode([]rune(text)) {
		data = binary.LittleEndian.AppendUint16(data, unit)
	}
	return string(data)
}

// proseBudgetOn runs prose-budget on happyRepo with files written over it.
func proseBudgetOn(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return fitness(t, example(t, "happyRepo", files), nil, "prose-budget")
}

func Test0013_1(t *testing.T) {
	t.Parallel()
	t.Run("0013.1.1 a long sentence in a file with an unknown extension or none fails", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudgetOn(t, map[string]string{
			"store/listing.copy": "Short line.\n" + longCopy + "\n",
			"store/NOTES":        longCopy + "\n",
		})
		sees(t, out, code, 1, "store/listing.copy:2"+tooLong, "store/NOTES:1"+tooLong)
	})
	t.Run("0013.1.2 a file with a NUL byte or bytes that are not UTF-8 passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudgetOn(t, map[string]string{
			"store/icon.txt":  longCopy + "\x00\n",
			"store/latin.txt": longCopy + " caf\xe9\n",
		})
		sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0013.1.3 a file that reads as code or data passes though it opens like markup", func(t *testing.T) {
		t.Parallel()
		recipe := strings.Repeat("\t@rm -rf ./out/$(NAME) && mkdir -p ./out/$(NAME)\n", 4)
		out, code := proseBudgetOn(t, map[string]string{
			"Makefile":       "build: clean\n" + recipe + "# " + longCopy + "\n",
			"tools/sync.zzz": "x = load(a, b)\ny = x - 1\nemit(y) # " + longCopy + "\n",
			"tools/page.php": "<?php\n$n = count($items) - 1;\necho $n; // " + longCopy + "\n",
		})
		sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0013_2(t *testing.T) {
	t.Parallel()
	t.Run("0013.2.1 a lockfile or a license or a vendored file passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudgetOn(t, map[string]string{
			"package-lock.json":       `{"description": "` + longCopy + `"}` + "\n",
			"LICENSE":                 longCopy + "\n",
			"LICENSE-MIT":             longCopy + "\n",
			"COPYING.LESSER":          longCopy + "\n",
			"docs/license.md":         "# License\n\n" + longCopy + "\n",
			"vendor/lib/README.md":    "# Lib\n\n" + longCopy + "\n",
			"node_modules/lib/NOTES":  longCopy + "\n",
			"third_party/lib/use.txt": longCopy + "\n",
		})
		sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0013.2.2 a file marked generated passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudgetOn(t, map[string]string{
			".gitattributes":   "store/export.txt linguist-generated\n",
			"store/export.txt": longCopy + "\n",
		})
		sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0013_3(t *testing.T) {
	t.Parallel()
	t.Run("0013.3.1 a value in JSON or YAML or a string catalog or a strings file fails and a key or comment passes", func(t *testing.T) {
		t.Parallel()
		key := strings.ReplaceAll(strings.TrimSuffix(longCopy, "."), " ", "_")
		catalog := "{\n  \"strings\": {\n    \"" + longCopy + "\": {\n      \"comment\": \"" + longCopy + "\",\n" +
			"      \"localizations\": {\"en\": {\"stringUnit\": {\"state\": \"translated\",\n        \"value\": \"" + longCopy + "\"}}}\n    }\n  }\n}\n"
		out, code := proseBudgetOn(t, map[string]string{
			"store/screenshots.json":     "{\n  \"" + key + "\": \"Short\",\n  // A note.\n  \"lines\": [\n    \"" + longCopy + "\",\n  ],\n}\n",
			"app/Localizable.xcstrings":  catalog,
			"app/Base/Info.strings":      "/* " + longCopy + " */\n\"" + longCopy + "\" = \"" + longCopy + "\";\nCFBundleName = \"Short.\n" + longCopy + "\";\n",
			"app/Base/Old.strings":       utf16File("\"key\" = \"" + longCopy + "\";\n"),
			"app/Base/Notes.strings":     "// A note.\n\"a\" = \"Short\";\n/* A\nblock */\n\"b\" = \"" + longCopy + "\";\n",
			"app/Products.shop":          "{\"products\": [{\"description\": \"Short\"}]}\n",
			"app/Assets/Contents.config": "{\"" + longCopy + "\": 1}\n",
			"site/copy.yml":              "\"" + longCopy + "\": Short\ntitle: Short\nlead: " + longCopy + "\nbody: |\n  Short line.\n  " + longCopy + "\n---\nmore: " + longCopy + "\n",
		})
		sees(t, out, code, 1, "store/screenshots.json:5"+tooLong, "app/Localizable.xcstrings:6"+tooLong, "app/Base/Info.strings:2"+tooLong,
			"site/copy.yml:3"+tooLong, "site/copy.yml:6"+tooLong, "site/copy.yml:8"+tooLong,
			"app/Base/Info.strings:3"+tooLong, "app/Base/Old.strings:1"+tooLong, "app/Base/Notes.strings:5"+tooLong)
		if n := strings.Count(out, tooLong); n != 9 {
			t.Errorf("want 9 long sentences, one per value, got %d:\n%s", n, out)
		}
	})
	t.Run("0013.3.2 an HTML paragraph across inline tags fails at its first line, code passes and a heading starts a section", func(t *testing.T) {
		t.Parallel()
		half := strings.Repeat("word ", 15)
		page := "<!doctype html>\n<html>\n<head><style>/* " + longCopy + " */</style></head>\n<body>\n" +
			"<p>" + half + "<a href=\"/more\">link</a> <img src=\"a.png\" alt=\"A photo\">\n" + half + "end.</p>\n" +
			"<script>const s = '" + longCopy + "';</script>\n<p>Use <code>" + longCopy + "</code> here.</p>\n</body>\n</html>\n"
		features := "<h2>Features</h2>\n" + strings.Repeat("<p>Keep it with the photo.</p>\n", 4)
		out, code := proseBudgetOn(t, map[string]string{"site/index.html": page, "site/features.html": features})
		sees(t, out, code, 1, "site/index.html:5: a sentence has 32 words (max 23)",
			`site/features.html:1: section "Features" has 4 paragraphs (max 3)`)
		if n := strings.Count(out, "site/index.html:"); n != 1 {
			t.Errorf("want only the paragraph to fail, got %d errors:\n%s", n, out)
		}
	})
	t.Run("0013.3.3 a cell of a delimited file fails at its line", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudgetOn(t, map[string]string{
			"store/captions.csv": "id,caption\nfirst,Short caption here\nsecond,\"" + longCopy + "\"\n",
			"store/captions.tsv": "id\tcaption\nfirst\t\"Great\" app says the press\nsecond\t" + longCopy + "\n",
		})
		sees(t, out, code, 1, "store/captions.csv:3"+tooLong, "store/captions.tsv:3"+tooLong)
	})
}
