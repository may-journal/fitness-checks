// Package requirements proves the text-readability check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// plain is 140 prose words of short, plain sentences.
var plain = strings.Repeat("The runner builds each check and then runs the full suite on every commit. ", 10)

// dense is 141 long words in one sentence.
var dense = strings.Repeat("extraordinary bureaucratic infrastructure considerations regarding administrative complexity ", 20) + "conclude.\n"

// hardToRead holds 104 long words in sentences within their limit.
var hardToRead = strings.Repeat("Configuration interdependencies necessitate comprehensive documentation regarding initialization sequencing, synchronization guarantees, and serialization compatibility. ", 8)

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 long words in one endless sentence fail with each piece of guidance", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{"dense.md": dense})
		acceptance.Sees(t, out, code, 1,
			"dense.md: readability alarm on 141 prose words",
			"(grade bands, alarm at 18)", "(alarm at 60)",
			"to fix: split sentences over ~25 words",
			"methodology: cmd/fitness-check-text-readability/config.go (bands)")
	})
	t.Run("0001.1.2 a plain or short file or one formula in alarm or dense text only in fenced code passes", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{"plain.md": plain})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		short := strings.Repeat("extraordinary bureaucratic infrastructure considerations ", 20) + "conclude.\n"
		out, code = textReadability(t, map[string]string{"short.md": short})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// Half seven-letter words in 21-word sentences: only the long-word score is high.
		lix := strings.Repeat(strings.Repeat("journey to ", 10)+"end. ", 6)
		out, code = textReadability(t, map[string]string{"lix.md": lix}, "--report")
		acceptance.Sees(t, out, code, 0, "LIX 68.6", "All 1 checks passed")
		doc := plain + "\n\n```text\n" + dense + "```\n"
		out, code = textReadability(t, map[string]string{"notation.md": doc})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a dense issue or pull request body fails", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{"body.md": dense}, "--body-file", "body.md")
		acceptance.Sees(t, out, code, 1, "(description): readability alarm on 141 prose words")
	})
	t.Run("0001.2.2 a repo lowers its readability bands", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{
			".fitnessrc.json": `{"textReadability": {"maxGrade": 5, "minWords": 10}}` + "\n",
			"plain.md":        plain,
		})
		acceptance.Sees(t, out, code, 1, "plain.md: readability alarm on 140 prose words", "(grade bands, alarm at 5)")
	})
	t.Run("0001.2.3 the report flag prints word counts with scores and leaves the verdict", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{"plain.md": plain}, "--report")
		acceptance.Sees(t, out, code, 0, "README.md 3 words (below 100; not judged)", "plain.md 140 words", "All 1 checks passed")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	comment := strings.TrimRight(hardToRead, " ")
	t.Run("0001.3.1 a dense comment block fails naming the block", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, commented(comment))
		acceptance.Sees(t, out, code, 1,
			"app/App.swift:3: readability alarm on 104 prose words",
			"app/index.ts:3: readability alarm on 104 prose words",
			"app/main.go:3: readability alarm on 104 prose words")
	})
	t.Run("0001.3.2 a dense block of fewer words passes", func(t *testing.T) {
		t.Parallel()
		sentence, _, _ := strings.Cut(comment, ". ")
		out, code := textReadability(t, commented(sentence+"."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// commented holds comment as one doc comment in a Go, a Swift and a TypeScript file.
func commented(comment string) map[string]string {
	return map[string]string{
		"app/main.go":   "package main\n\n// " + comment + "\nfunc main() {}\n",
		"app/App.swift": "import Foundation\n\n/// " + comment + "\nfunc run() {}\n",
		"app/index.ts":  "export {};\n\n// " + comment + "\nexport const x = 1;\n",
	}
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4.1 dense copy in a text file that is not Markdown fails naming the file", func(t *testing.T) {
		t.Parallel()
		out, code := textReadability(t, map[string]string{
			"fastlane/metadata/en-US/description.txt": strings.ReplaceAll(hardToRead, ". ", ".\n"),
			"store/copy.json":                         `{"lead": "` + strings.TrimSpace(hardToRead) + `"}` + "\n",
		})
		acceptance.Sees(t, out, code, 1,
			"fastlane/metadata/en-US/description.txt: readability alarm on 104 prose words",
			"store/copy.json: readability alarm on 104 prose words")
	})
	t.Run("0001.4.2 dense words in JSON keys or in lines of data pass", func(t *testing.T) {
		t.Parallel()
		words := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(hardToRead, ",", ""), ".", ""))
		out, code := textReadability(t, map[string]string{
			"store/keys.json": `{"` + strings.TrimSpace(hardToRead) + `": "Short"}` + "\n",
			"store/terms.txt": strings.Join(words, "\n") + "\n",
			"store/rows.dat":  strings.Join(words, "=1;\n") + "=1;\n",
		})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// textReadability runs text-readability with args on happyRepo with files
// written over it.
func textReadability(t *testing.T, files map[string]string, args ...string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, append([]string{"text-readability"}, args...)...)
}
