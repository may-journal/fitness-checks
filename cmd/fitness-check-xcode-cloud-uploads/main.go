// cspell:ignore testflight

package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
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

func run(root string, _ []string) (checkkit.Result, error) {
	commands := loadCommands(root)
	return walkfs.ScanFindings(root, append([]string{fastfile}, scriptExts...), render,
		func(file, content string) []checkkit.Finding {
			if !inScope(file) {
				return nil
			}
			return uploads(file, content, commands)
		}), nil
}

// inScope reports whether file is a Fastfile or a script, leaving out a
// name that only ends in Fastfile.
func inScope(file string) bool {
	return path.Base(file) == fastfile || slices.Contains(scriptExts, path.Ext(file))
}

// render is a finding's error line: where, what is wrong, and the fix.
func render(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s. %s", f.File, f.Line, f.Message, f.Fix)
}

// uploads finds each line of content that runs one of commands.
func uploads(file, content string, commands [][]string) []checkkit.Finding {
	var out []checkkit.Finding
	for i, line := range strings.Split(content, "\n") {
		if command := uploadIn(line, commands); command != "" {
			out = append(out, finding(file, i+1, command))
		}
	}
	return out
}

// finding is the finding for an upload by command at line.
func finding(file string, line int, command string) checkkit.Finding {
	return checkkit.Finding{File: file, Line: line, Rule: ruleUpload,
		Message: fmt.Sprintf("`%s` uploads a build to TestFlight from this machine", command),
		Fix: "Xcode Cloud is each app's only TestFlight uploader: it builds every merge to main from reviewed code, " +
			"signs it and numbers it in one place, so a build from a Mac skips review and can collide with its build numbers. " +
			"Remove the upload, keep any build or test steps, and ship by merging the PR to main, where Xcode Cloud uploads the build"}
}

// wordRe finds a word on a line: a name, flag or path. A Ruby symbol keeps
// its colon, so a lane named `:testflight` is no call to that action.
var wordRe = regexp.MustCompile(`:?[A-Za-z0-9_./-]+`)

// quotedRe finds a quoted string, which holds prose or a path more often
// than an action call.
var quotedRe = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'`)

// uploadIn is the upload command a line outside a comment runs, or "". A
// one-word action counts only outside quotes, so prose naming TestFlight passes.
func uploadIn(line string, commands [][]string) string {
	text := strings.TrimSpace(line)
	if strings.HasPrefix(text, "#") {
		return ""
	}
	all := wordRe.FindAllString(text, -1)
	unquoted := wordRe.FindAllString(quotedRe.ReplaceAllString(text, " "), -1)
	for _, command := range commands {
		words := unquoted
		if len(command) > 1 {
			words = all
		}
		if holdsInOrder(words, command) {
			return strings.Join(command, " ")
		}
	}
	return ""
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
