package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/changelog"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
)

const (
	minOverlap   = 3
	minWordLen   = 3
	suggestWords = 10

	msgStageEntry    = "Stage a changelog/<yyyy-mm-dd-HHMM>-<change>.md entry file that mentions your staged changes"
	msgOverlapHead   = " additions should mention at least "
	msgOverlapTail   = " words from your staged changes (found "
	msgSuggestPrefix = "e.g. use words like: "
	msgAmendHead     = "this branch already has its entry "
	msgAmendTail     = "; add your bullets to it instead of a new entry: "

	// labelEntryFile names an entry file in messages.
	labelEntryFile = "Changelog entry file"
)

// stagedDiff returns raw `git diff --cached` output for root.
func stagedDiff(root string) (string, error) {
	return git.Output(root, "diff", "--cached")
}

// replayHeads are the state files Git keeps while it replays a commit.
var replayHeads = []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD"}

// replayInProgress reports whether Git is mid-merge, mid-cherry-pick, or
// mid-revert, which replays old entry additions the freshness gates must skip.
// One `git rev-parse --git-path` call finds every state file, so a .git file
// works too.
func replayInProgress(root string) (bool, error) {
	args := []string{"rev-parse"}
	for _, ref := range replayHeads {
		args = append(args, "--git-path", ref)
	}
	out, err := git.Output(root, args...)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(strings.Split(strings.TrimSpace(out), "\n"), func(path string) bool {
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		_, statErr := os.Stat(path)
		return statErr == nil
	}), nil
}

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:     "changelog-updated",
			Scope:    checkkit.ScopeGit,
			Requires: []checkkit.Requirement{checkkit.RequiresDiff},
		},
		Run: run,
	})
}

func run(root string, _ []string) (checkkit.Result, error) {
	staged, err := stagedFiles(root)
	if err != nil || len(staged) == 0 {
		return checkkit.Pass(0), err
	}
	return judgeStaged(root)
}

// stagedFiles is the files to judge, none while a replay is in progress.
func stagedFiles(root string) ([]string, error) {
	staged, err := resolveStagedFiles(root)
	if err != nil || len(staged) == 0 {
		return nil, err
	}
	if replaying, err := replayInProgress(root); err != nil || replaying {
		return nil, err
	}
	return staged, nil
}

// judgeStaged fails a commit with a wrong entry file, else judges the diff.
func judgeStaged(root string) (checkkit.Result, error) {
	if errs, err := entryErrors(root); err != nil || len(errs) > 0 {
		return checkkit.Fail(1, errs...), err
	}
	diff, err := stagedDiff(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	return judge(parseStagedDiff(diff)), nil
}

// entryErrors fails a commit that edits an entry file a release holds.
// It also fails one adding a second entry file to its branch, or one named
// for the wrong date.
func entryErrors(root string) ([]string, error) {
	if released, err := changelog.StagedReleasedEdits(root); err != nil || len(released) > 0 {
		return released, err
	}
	if msg, ok := checkOneEntry(root); !ok {
		return []string{msg}, nil
	}
	return changelog.StagedNameErrors(root)
}

// checkOneEntry keeps a branch to one entry file: after an earlier commit
// added one, a later commit amends it and adds none. The message
// names the branch's first entry file and every one the commit adds.
func checkOneEntry(root string) (msg string, ok bool) {
	own := changelog.BranchEntryFiles(root)
	if len(own) == 0 {
		return "", true
	}
	extra := changelog.StagedEntryFiles(root)
	if len(extra) == 0 {
		return "", true
	}
	return fmt.Sprintf("%s%s%s%s", msgAmendHead, own[0], msgAmendTail, strings.Join(extra, ", ")), false
}

// resolveStagedFiles prefers the runner-provided FITNESS_STAGED_FILES (even
// when present but empty); standalone runs fall back to asking git.
func resolveStagedFiles(root string) ([]string, error) {
	if _, present := os.LookupEnv("FITNESS_STAGED_FILES"); present {
		return checkkit.StagedFiles(), nil
	}
	return gitx.Repo(root).StagedFiles()
}

// diffFile is one file's added lines from the staged diff, space-joined to read,
// in first-appearance order.
type diffFile struct {
	path  string
	added []string
}

// parseStagedDiff walks `git diff --cached` output with the TS parser's
// quirks: "+++ " headers set the file, and "+" lines join per file.
func parseStagedDiff(diff string) []diffFile {
	var files []diffFile
	index := map[string]int{}
	current := ""
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+++ ") {
			current = strings.TrimPrefix(strings.TrimSpace(line[4:]), "b/")
			continue
		}
		if isAddedLine(current, line) {
			files = accumulateAdded(files, index, current, line[1:])
		}
	}
	return files
}

// isAddedLine reports whether line is added content attributable to a known
// current file: a "+" prefix but not "++" (which would be a "+++" header).
func isAddedLine(current, line string) bool {
	return current != "" && strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "++")
}

// accumulateAdded appends an added line's text to path's entry in files,
// creating it on first sight and keeping order via index.
// Leading empty lines are dropped to match the TS parser's concatenation.
func accumulateAdded(files []diffFile, index map[string]int, path, text string) []diffFile {
	i, seen := index[path]
	if !seen {
		i = len(files)
		index[path] = i
		files = append(files, diffFile{path: path})
	}
	if len(files[i].added) > 0 || text != "" {
		files[i].added = append(files[i].added, text)
	}
	return files
}

// extractWords lowercases text, treats every non-alphanumeric rune as a
// separator, and returns the distinct words of at least minWordLen characters
// in first-occurrence order.
func extractWords(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	seen := map[string]bool{}
	var words []string
	for _, w := range fields {
		if len(w) < minWordLen || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
	}
	return words
}

// judge applies the check's gates in order: changelog additions present,
// rest-of-diff words present, then word overlap.
func judge(files []diffFile) checkkit.Result {
	entryAdded, changelogAdded, restParts := splitDiff(files)
	if !entryAdded {
		return checkkit.Fail(1, msgStageEntry)
	}
	restWords := extractWords(strings.Join(restParts, " "))
	if len(restWords) == 0 {
		return checkkit.Pass(1)
	}
	return judgeOverlap(extractWords(changelogAdded), restWords)
}

// splitDiff splits added lines into entry text, without version stamps, and
// the rest. entryAdded reports whether any entry adds a line.
func splitDiff(files []diffFile) (entryAdded bool, changelogAdded string, restParts []string) {
	var entryParts []string
	for _, f := range files {
		if changelog.IsEntryPath(f.path) {
			entryAdded = entryAdded || len(f.added) > 0
			entryParts = append(entryParts, strings.Join(withoutStamps(f.added), " "))
		} else {
			restParts = append(restParts, strings.Join(f.added, " "))
		}
	}
	return entryAdded, strings.Join(entryParts, " "), restParts
}

// headingStamp matches the version stamp that opens an entry's heading.
var headingStamp = regexp.MustCompile(`^( {0,3}#{1,6}\s+)\d{4}\.\d{2}\.\d{2}\.\d{4}`)

// withoutStamps drops the version stamp from each heading line in lines,
// keeping the heading's other words and every other line.
func withoutStamps(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = headingStamp.ReplaceAllString(l, "$1")
	}
	return out
}

// judgeOverlap passes when changelog additions share at least minOverlap
// distinct words with the staged diff, or every word of a diff holding fewer.
// Otherwise it reports the first five shared words and suggests the first
// suggestWords diff words.
func judgeOverlap(changelogWords, restWords []string) checkkit.Result {
	overlap := overlapWords(changelogWords, restWords)
	need := min(minOverlap, len(restWords))
	if len(overlap) >= need {
		return checkkit.Pass(1)
	}
	shown := overlap
	if len(shown) > 5 {
		shown = shown[:5]
	}
	suggested := restWords
	if len(suggested) > suggestWords {
		suggested = suggested[:suggestWords]
	}
	return checkkit.Fail(1,
		fmt.Sprintf("%s%s%d%s%d: %s)", labelEntryFile,
			msgOverlapHead, need, msgOverlapTail, len(overlap), strings.Join(shown, ", ")),
		msgSuggestPrefix+strings.Join(suggested, ", "))
}

// overlapWords returns the changelog words also present in the rest of the
// staged diff, in changelog first-occurrence order.
func overlapWords(changelogWords, restWords []string) []string {
	restSet := make(map[string]bool, len(restWords))
	for _, w := range restWords {
		restSet[w] = true
	}
	var overlap []string
	for _, w := range changelogWords {
		if restSet[w] {
			overlap = append(overlap, w)
		}
	}
	return overlap
}
