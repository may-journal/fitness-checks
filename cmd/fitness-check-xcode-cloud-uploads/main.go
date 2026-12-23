// cspell:ignore testflight

package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "xcode-cloud-uploads",
			Scope: checkkit.ScopeFiles,
			Files: match.Any(match.Base(fastfile), match.Exts(scriptExts...)),
		},
		Run: run,
	})
}

// fastfile is the name of the file that holds a repo's fastlane lanes.
const fastfile = "Fastfile"

// scriptExts are the extensions of the Ruby and shell scripts it reads.
var scriptExts = []string{".rb", ".sh", ".bash", ".zsh"}

// ruleUpload is the rule every finding names.
const ruleUpload = "upload-outside-xcode-cloud"

// run fails each line that uploads a build to TestFlight from the tracked
// Fastfile files and scripts it reads, which it never runs. Xcode Cloud is
// each app's only TestFlight uploader, so every build testers get comes from
// a reviewed merge to main.
func run(root string, _ []string) (checkkit.Result, error) {
	commands := loadCommands(root)
	files := uploadFiles(root)
	var found []checkkit.Finding
	var skipped []string
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			skipped = append(skipped, walkfs.Unreadable(file, err))
			continue
		}
		found = append(found, uploads(file, string(data), commands)...)
	}
	res := checkkit.Found(len(files)-len(skipped), render, found...)
	res.Info = skipped
	return res, nil
}

// uploadFiles is the in-scope Fastfile files and scripts, leaving out a name
// that only ends in Fastfile. A pull request or a staged commit puts only its
// changed files in scope.
func uploadFiles(root string) []string {
	var out []string
	for _, f := range walkfs.InScope(walkfs.FilesByExt(root, append([]string{fastfile}, scriptExts...)...)) {
		if path.Base(f) == fastfile || slices.Contains(scriptExts, path.Ext(f)) {
			out = append(out, f)
		}
	}
	return out
}

// render is a finding's error line: where, what is wrong, and the fix.
func render(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s. %s", f.File, f.Line, f.Message, f.Fix)
}

// uploads finds each line of content that runs one of commands. A line
// that ends in a backslash goes on, so a split command is read whole.
func uploads(file, content string, commands [][]string) []checkkit.Finding {
	var out []checkkit.Finding
	lines := strings.Split(content, "\n")
	for i := 0; i < len(lines); i++ {
		start := i
		var text string
		text, i = joined(lines, i)
		if command := uploadIn(text, commands); command != "" {
			out = append(out, finding(file, start+1, command))
		}
	}
	return out
}

// joined is lines[i] with each line a trailing backslash continues, and the
// index of the last line it took.
func joined(lines []string, i int) (string, int) {
	text := lines[i]
	for strings.HasSuffix(text, `\`) && i+1 < len(lines) {
		i++
		text = strings.TrimSuffix(text, `\`) + " " + lines[i]
	}
	return text, i
}

// finding is the finding for an upload by command at line.
func finding(file string, line int, command string) checkkit.Finding {
	return findings.At(file, line, findings.Problem{Rule: ruleUpload,
		Message: fmt.Sprintf("`%s` uploads a build to TestFlight from this machine", command),
		Fix: "Xcode Cloud is each app's only TestFlight uploader: it builds every merge to main from reviewed code, " +
			"signs it and numbers it in one place, so a build from a Mac skips review and can collide with its build numbers. " +
			"Remove the upload, keep any build or test steps, and ship by merging the PR to main, where Xcode Cloud uploads the build"})
}

// wordRe finds a word, split at dots, and the `:` or `=` right after it.
// A Ruby symbol keeps its colon, so a lane named `:testflight` is no call.
var wordRe = regexp.MustCompile(`(:?[A-Za-z0-9_/-]+)([:=]?)`)

// quotedRe finds a quoted string, which holds prose or a path more often
// than an action call.
var quotedRe = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'`)

// commentRe finds where a comment starts on a line whose quotes are masked.
var commentRe = regexp.MustCompile(`(^|\s)#`)

// uploadIn is the upload command a line runs outside comments, or "". A
// one-word action counts only outside quotes, so prose naming TestFlight passes.
func uploadIn(line string, commands [][]string) string {
	masked := quotedRe.ReplaceAllStringFunc(line, func(s string) string { return strings.Repeat(" ", len(s)) })
	if at := commentRe.FindStringIndex(masked); at != nil {
		line, masked = line[:at[0]], masked[:at[0]]
	}
	all, unquoted := words(line), words(masked)
	for _, command := range commands {
		if runs(command, unquoted, all) {
			return strings.Join(command, " ")
		}
	}
	return ""
}

// runs reports whether a line with words unquoted, and all its words, runs
// command. Only a command of more words counts inside quotes.
func runs(command, unquoted, all []string) bool {
	return holdsInOrder(unquoted, command) || len(command) > 1 && holdsInOrder(all, command)
}

// words is the command and argument words of text. It leaves out a key or
// variable that a `:` or `=` follows, such as `testflight: false`.
func words(text string) []string {
	var out []string
	for _, m := range wordRe.FindAllStringSubmatch(text, -1) {
		if m[2] == "" {
			out = append(out, m[1])
		}
	}
	return out
}

// holdsInOrder reports whether words hold each of want, in order.
func holdsInOrder(words, want []string) bool {
	next := 0
	for _, w := range words {
		if next < len(want) && w == want[next] {
			next++
		}
	}
	return next == len(want)
}
