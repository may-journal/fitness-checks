// Package requirements proves the no-certain-characters check's docs/requirements as a
// user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain keeps the host's git config out of the example repos.
func TestMain(m *testing.M) { acceptance.Main(m) }

// The em dash, the en dash and a look-alike, a horizontal bar, written as escapes so this file holds none.
const (
	em  = "\u2014"
	en  = "\u2013"
	bar = "\u2015"
)

// What the check prints after the file and line, for each character found.
const (
	emDash     = ": an em dash; write a comma, a colon or a period instead: "
	enDash     = `: an en dash; write "to" or a hyphen with no space instead: `
	barDash    = ": a horizontal bar; write a comma, a colon or a period instead: "
	hyphenDash = ": a hyphen used as a dash; write a comma, a colon or a period instead: "
)

// listing is where fastlane keeps the App Store subtitle.
const listing = "fastlane/metadata/en-US/subtitle.txt"

// rc is the config file the check reads its characters from.
const rc = ".fitnessrc.json"

// everyChar chooses the em dash, the en dash and the hyphen.
const everyChar = `{"noCertainCharacters": {"characters": ["U+2014", "U+2013", "-"]}}` + "\n"

// noCertainCharacters runs the check on happyRepo with files written over it, choosing every dash unless files sets the config.
func noCertainCharacters(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	if _, ok := files[rc]; !ok {
		files[rc] = everyChar
	}
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "no-certain-characters")
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 an em dash or an en dash fails naming the line, the character, the fix and the copy", func(t *testing.T) {
		t.Parallel()
		long := strings.Repeat("word ", 12) + em + strings.Repeat(" word", 12)
		out, code := noCertainCharacters(t, map[string]string{
			"README.md":     "# App\n\nShort " + em + " and clean.\n\nOpen 9" + en + "5 daily.\n\n" + long + "\n",
			"docs/notes.md": "# Notes\n\n```\n<!-- sample\n```\n\nBars " + bar + " and &mdash; marks.\n\n<!-- end -->\n",
		})
		acceptance.Sees(t, out, code, 1,
			`README.md:3`+emDash+`"Short `+em+` and clean."`,
			`docs/notes.md:7`+barDash+`"Bars `+bar+` and `+em+` marks."`,
			`README.md:5`+enDash+`"Open 9`+en+`5 daily."`,
			`README.md:7`+emDash+`"…word word word word word word `+em+` word word word word word wor…"`)
	})
	t.Run("0001.1.2 a hyphen between spaces or a double hyphen between words fails", func(t *testing.T) {
		t.Parallel()
		out, code := noCertainCharacters(t, map[string]string{
			"README.md": "# App\n\nCaptions - a photo journal.\n\nIt saves -- then it shares.\n\nSave--share--repeat.\n\nPrice - $4.99 today.\n\nIt waits-- then goes.\n",
		})
		acceptance.Sees(t, out, code, 1,
			`README.md:3`+hyphenDash+`"Captions - a photo journal."`,
			`README.md:5`+hyphenDash+`"It saves -- then it shares."`,
			`README.md:7`+hyphenDash+`"Save--share--repeat."`,
			`README.md:9`+hyphenDash+`"Price - $4.99 today."`,
			`README.md:11`+hyphenDash+`"It waits-- then goes."`)
	})
	t.Run("0001.1.3 a chosen character in store copy or a string catalog or a strings file or a site page fails in each", func(t *testing.T) {
		t.Parallel()
		catalog := "{\n  \"strings\": {\n    \"title\": {\n      \"localizations\": {\"en\": {\"stringUnit\": {\"state\": \"translated\",\n" +
			"        \"value\": \"Photos " + em + " captioned\"}}}\n    }\n  }\n}\n"
		out, code := noCertainCharacters(t, map[string]string{
			listing:                     "Captions - Photo Journal\n",
			"store/screenshots.json":    "{\n  \"frames\": [\n    {\"line\": \"Write it \\u2014 keep it\"},\n    {\"line\": \"Photos - Captions\"}\n  ]\n}\n",
			"app/Localizable.xcstrings": catalog,
			"app/Info.strings":          "\"CFBundleName\" = \"Captions " + en + " Journal\";\n",
			"site/index.html":           "<!doctype html>\n<html>\n<body>\n<h1>Captions &mdash; for your photos</h1>\n</body>\n</html>\n",
		})
		acceptance.Sees(t, out, code, 1,
			listing+`:1`+hyphenDash+`"Captions - Photo Journal"`,
			`store/screenshots.json:3`+emDash+`"Write it `+em+` keep it"`,
			`store/screenshots.json:4`+hyphenDash+`"Photos - Captions"`,
			`app/Localizable.xcstrings:5`+emDash+`"Photos `+em+` captioned"`,
			`app/Info.strings:1`+enDash+`"Captions `+en+` Journal"`,
			`site/index.html:4`+emDash+`"Captions `+em+` for your photos"`)
	})
	t.Run("0001.1.4 a string literal in source code with an em dash or an en dash fails naming the line", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"site/copy.ts":  "export const lead = 'Int. Kitchen " + em + " Morning';\n",
			"app/App.swift": "import Foundation\n\nlet range = \"Pages 1" + en + "4\"\n",
			"app/main.go":   "package main\n\nconst hint = `Saved " + em + " share it`\n\nfunc main() {}\n",
			"app/plain.go":  "package main\n\n// plain holds a dash " + em + " in its comment alone.\nconst plain = \"Saved\"\n",
			rc:              everyChar,
		}
		out, code := noCertainCharacters(t, files)
		acceptance.Sees(t, out, code, 1,
			`site/copy.ts:1`+emDash, `app/App.swift:3`+enDash, `app/main.go:3`+emDash)
		// Two checks in one run make the runner share each file's code view.
		repo := acceptance.Example(t, "happyRepo", files)
		out, code = acceptance.Fitness(t, repo, nil, "--all", "--policy=external", "--checks=no-certain-characters,gofmt")
		acceptance.Sees(t, out, code, 1,
			`site/copy.ts:1`+emDash, `app/App.swift:3`+enDash, `app/main.go:3`+emDash)
		if strings.Contains(out, "app/plain.go") {
			t.Errorf("a dash in a comment alone must pass:\n%s", out)
		}
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a hyphen with no space in a compound or a date or a range or a locale code passes", func(t *testing.T) {
		t.Parallel()
		out, code := noCertainCharacters(t, map[string]string{
			"README.md": "# App\n\nA full-screen view, since 2026-12-01, for 3-5 photos, in en-US.\n\n- One item\n- Two items\n",
			listing:     "A well-kept, easy-to-read journal\n- Full-screen photos\n",
		})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.2 a chosen character in code or a flag or a URL or front matter or a rule passes", func(t *testing.T) {
		t.Parallel()
		doc := "---\ntitle: App " + em + " notes\n---\n\n# App\n\nRun `a " + em + " b` or `x - y`, or pass --version twice.\n\n" +
			"See [the guide](https://example.com/a--b) and https://example.com/a_-_b now.\n\n<!-- hidden " + em + " note -->\n\n" +
			"```\nleft " + em + " right - done\n```\n\n---\n\n| Name | Use |\n| --- | --- |\n| A | B |\n\n" +
			"Run this:\n\n    git checkout main -- file\n\nSee [setup][guide] at xn--caf-dma.example today.\n\n[guide]: ./setup--mac.md\n"
		out, code := noCertainCharacters(t, map[string]string{"README.md": doc})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.3 a chosen character in a string catalog key or comment or a code comment or a test passes", func(t *testing.T) {
		t.Parallel()
		catalog := "{\n  \"strings\": {\n    \"Photos " + em + " captioned\": {\n      \"comment\": \"Shown - on the grid " + em + " once\",\n" +
			"      \"localizations\": {\"en\": {\"stringUnit\": {\"state\": \"translated\", \"value\": \"Captioned photos\"}}}\n    }\n  }\n}\n"
		out, code := noCertainCharacters(t, map[string]string{
			"app/Localizable.xcstrings": catalog,
			"app/Info.strings":          "/* Shown " + em + " once */\n\"Photos " + em + " key\" = \"Photos\";\n",
			"app/main.go":               "package main\n\n// main runs the app " + em + " once.\nfunc main() {}\n",
			"app/main_test.go":          "package main\n\nconst want = \"Saved " + em + " share it\"\n",
			"site/copy.test.ts":         "export const want = 'Int. Kitchen " + em + " Morning';\n",
		})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.4 a hyphen between spaces in source code or in a command held in a value passes", func(t *testing.T) {
		t.Parallel()
		out, code := noCertainCharacters(t, map[string]string{
			"app/main.go":              "package main\n\nconst row = \"left - right\"\n\nfunc main() { println(len(row) - 1) }\n",
			"site/copy.ts":             "export const width = `calc(100% - 2rem)`;\nexport const gap = 4 - 1;\n",
			".github/workflows/ci.yml": "name: CI\non: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: git diff --quiet HEAD -- docs\n",
			"package.json":             "{\n  \"scripts\": {\"lint\": \"npm run eslint -- src\"},\n  \"width\": \"calc(100% - 2rem)\"\n}\n",
		})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// mixed holds an em dash, an en dash, a hyphen used as a dash, a bullet and a compound, one per line.
const mixed = "# App\n\nSave " + em + " share.\n\nOpen 9" + en + "5 daily.\n\nCaptions - a photo journal.\n\nTap \u2022 save.\n\nA full-screen view.\n"

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 with no characters listed only the em dash fails", func(t *testing.T) {
		t.Parallel()
		out, code := noCertainCharacters(t, map[string]string{rc: "{}\n", "README.md": mixed})
		acceptance.Sees(t, out, code, 1, `README.md:3`+emDash)
		for _, line := range []string{"README.md:5", "README.md:7", "README.md:9", "README.md:11"} {
			if strings.Contains(out, line) {
				t.Errorf("want only the em dash to fail, got %s:\n%s", line, out)
			}
		}
	})
	t.Run("0001.3.2 the listed en dash plus hyphen plus bullet fail while the em dash passes", func(t *testing.T) {
		t.Parallel()
		config := `{"noCertainCharacters": {"characters": ["\u2013", "-", "U+2022"]}}` + "\n"
		out, code := noCertainCharacters(t, map[string]string{rc: config, "README.md": mixed})
		acceptance.Sees(t, out, code, 1,
			`README.md:5`+enDash, `README.md:7`+hyphenDash,
			"README.md:9: the character \u2022 (U+2022); write it another way: \"Tap \u2022 save.\"")
		for _, line := range []string{"README.md:3", "README.md:11"} {
			if strings.Contains(out, line) {
				t.Errorf("want the em dash and the compound to pass, got %s:\n%s", line, out)
			}
		}
	})
	t.Run("0001.3.3 an entry that is no single character or code point fails the run", func(t *testing.T) {
		t.Parallel()
		out, code := noCertainCharacters(t, map[string]string{rc: `{"noCertainCharacters": {"characters": ["dash"]}}` + "\n", "README.md": mixed})
		acceptance.Sees(t, out, code, 1, `.fitnessrc.json: noCertainCharacters.characters: "dash" is neither one character nor a code point such as U+2014`)
	})
}
