package main

import (
	"cmp"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
)

// diff is what the branch changes since it left the branch it merges into.
type diff struct {
	// base is the merge base, and rev the revision the branch's files are
	// read at: HEAD, or the index in the commit hook.
	base, rev string
	// changed maps each changed file to its changed lines.
	changed map[string]*fileChange
	// testLines are the lines the branch adds to test files, joined.
	testLines string
}

// fileChange is the lines a diff changes in one file.
type fileChange struct {
	// added are the branch's lines a hunk adds or changes.
	added []int
	// removed are the base's lines a hunk only removes.
	removed []int
}

// hunk reads a zero-context hunk header: the base's start and size, then the
// branch's.
var hunk = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// branchDiff diffs the branch from its merge base with the branch a pull
// request targets, main unless GitHub Actions names another. The commit hook
// diffs the index, so a test the commit stages counts.
func branchDiff(root string) (diff, error) {
	target := "origin/" + cmp.Or(os.Getenv("GITHUB_BASE_REF"), "main")
	base, err := git.Output(root, "merge-base", "HEAD", target)
	if err != nil {
		return diff{}, err
	}
	d := diff{base: strings.TrimSpace(base), rev: "HEAD"}
	args := []string{"-c", "core.quotePath=false", "diff", "-U0", "--no-color", "--no-ext-diff", "--no-renames",
		"--src-prefix=a/", "--dst-prefix=b/", d.base}
	if os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit" {
		args, d.rev = append(args, "--cached"), ""
	} else {
		args = append(args, "HEAD")
	}
	out, err := git.Output(root, args...)
	d.changed, d.testLines = parseDiff(out)
	return d, err
}

// source reads file at rev, the base or the branch, empty when it is not there.
func (d diff) source(root, rev, file string) string {
	src, err := git.Output(root, "show", rev+":"+file)
	if err != nil {
		return ""
	}
	return src
}

// parseDiff reads a zero-context diff into each file's changed lines, and
// the lines it adds to test files.
func parseDiff(out string) (map[string]*fileChange, string) {
	changed := map[string]*fileChange{}
	var file string
	var tests strings.Builder
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "+++ "):
			file = strings.TrimSuffix(strings.TrimPrefix(line, "+++ b/"), "\t")
			changed[file] = &fileChange{}
		case hunk.MatchString(line):
			changed[file].read(hunk.FindStringSubmatch(line))
		case addedTest(file, line):
			tests.WriteString(line[1:] + "\n")
		}
	}
	return changed, tests.String()
}

// addedTest reports whether a diff line adds a line to a test file.
func addedTest(file, line string) bool {
	return strings.HasPrefix(line, "+") && testFile.MatchString(file)
}

// read adds the lines of one hunk header. A hunk that only removes counts its
// base lines, and any other its branch lines.
func (c *fileChange) read(m []string) {
	if size(m[4]) == 0 {
		c.removed = append(c.removed, span(m[1], m[2])...)
		return
	}
	c.added = append(c.added, span(m[3], m[4])...)
}

// size is a hunk's line count, which a header leaves out when it is 1.
func size(count string) int {
	if count == "" {
		return 1
	}
	n, _ := strconv.Atoi(count)
	return n
}

// span is the lines from start, count of them.
func span(start, count string) []int {
	first, _ := strconv.Atoi(start)
	lines := make([]int, size(count))
	for i := range lines {
		lines[i] = first + i
	}
	return lines
}
