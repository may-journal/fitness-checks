package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/sources"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:     "workflow-ref-exists",
			Scope:    checkkit.ScopeFiles,
			Files:    match.Under(workflowDir),
			Requires: []checkkit.Requirement{checkkit.RequiresGitHub},
		},
		Run: run,
	})
}

// workflowDir holds the workflow files the check reads.
const workflowDir = ".github/workflows/"

// askBudget bounds the run's one GitHub request, inside the check's timeout, so a stalled network ends in a note.
const askBudget = 20 * time.Second

var (
	// usesRe matches a `uses:` key and its value, quoted or not.
	usesRe = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*['"]?([^'"\s]+)`)
	// blockRe matches a `|` or `>` block scalar header, such as a `run:`
	// script's, before any directive the code view keeps.
	blockRe = regexp.MustCompile(`:\s*[|>][-+0-9]*\s*(?:#.*)?$`)
	// shaRe matches a full commit sha.
	shaRe = regexp.MustCompile(`(?i)^[0-9a-f]{40}$`)
)

// call is one `uses:` line naming a repo of the checked repo's owner.
type call struct {
	file string
	line int
	// value is the whole `uses:` value, as written.
	value string
	repo  string
	// dir is the path inside repo: a workflow file or an action folder.
	dir string
	ref string
}

// at prefixes msg with where the call is written and what it names.
func (c call) at(msg string) string {
	return findings.Place(c.file, c.line) + c.value + ": " + msg
}

// verdict is what GitHub says about one call: a finding if its path is missing, a note if skipped, else neither.
type verdict struct {
	finding, note string
}

func run(root string, _ []string) (checkkit.Result, error) {
	files := workflowFiles(root)
	own := ownerOf(root)
	orgs := readOrgs(own)
	var calls []call
	var unread []string
	for _, f := range files {
		found, err := readCalls(root, f, orgs)
		if err != nil {
			unread = append(unread, walkfs.Unreadable(f, err))
		}
		calls = append(calls, found...)
	}
	read := len(files) - len(unread)
	result := checkkit.Pass(read)
	if len(calls) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), askBudget)
		defer cancel()
		result = judge(read, calls, newGitHub(ctx))
	}
	result.Info = append(append(unread, result.Info...), ownerNote(own, len(files))...)
	return result, nil
}

// ownerOf is the owner of the repo at root: the Actions repository's, else
// the GitHub origin's, else "" when neither names one.
func ownerOf(root string) string {
	owner, _, _ := strings.Cut(cmp.Or(os.Getenv("GITHUB_REPOSITORY"), gitx.OriginSlug(root)), "/")
	return owner
}

// ownerNote says calls into the repo's own org went unread when files hold
// calls but no owner, own, is known.
func ownerNote(own string, files int) []string {
	if own != "" || files == 0 {
		return nil
	}
	return []string{"this repo's owner is unknown, so calls into its own org were not read; set GITHUB_REPOSITORY or a GitHub origin"}
}

// readOrgs is the orgs whose calls are read, each once: own, when known,
// and the owners of the engine and checks repos. Calls into other orgs go
// unread.
func readOrgs(own string) []string {
	var orgs []string
	for _, repo := range []string{own + "/", sources.ReleaseRepo(), sources.ChecksRepo()} {
		owner, _, _ := strings.Cut(repo, "/")
		if owner != "" && !slices.ContainsFunc(orgs, func(o string) bool { return strings.EqualFold(o, owner) }) {
			orgs = append(orgs, owner)
		}
	}
	return orgs
}

// workflowFiles is the in-scope workflow files directly under
// .github/workflows.
func workflowFiles(root string) []string {
	var out []string
	for _, f := range walkfs.InScope(walkfs.FilesByExt(root, ".yml", ".yaml")) {
		if rest, ok := strings.CutPrefix(f, workflowDir); ok && !strings.Contains(rest, "/") {
			out = append(out, f)
		}
	}
	return out
}

// judge checks every call against GitHub and fails each missing path, keeping findings so far and noting calls it could not verify.
func judge(files int, calls []call, gh *github) checkkit.Result {
	if note := checkkit.Offline("the workflow ref reads"); note != "" {
		return checkkit.Info(files, note)
	}
	var errs, notes []string
	for i, o := range verifyAll(calls, gh) {
		if o.err != nil {
			notes = append(notes, skipNote(calls, i, o.err))
			break
		}
		errs = appendAt(errs, calls[i], o.verdict.finding)
		notes = appendAt(notes, calls[i], o.verdict.note)
	}
	result := checkkit.Pass(files)
	if len(errs) > 0 {
		result = checkkit.Fail(files, errs...)
	}
	result.Info = notes
	return result
}

// outcome is one call's verdict, or the error that left it unverified.
type outcome struct {
	verdict verdict
	err     error
}

// verifyAll judges each distinct call once, all in one GitHub request, and returns the outcomes in call order.
func verifyAll(calls []call, gh *github) []outcome {
	distinct, where := distinctCalls(calls)
	judged := gh.judgeAll(distinct)
	out := make([]outcome, len(calls))
	for i := range calls {
		out[i] = judged[where[i]]
	}
	return out
}

// distinctCalls returns the calls that differ in repo, path or ref, in first-seen order, and where[i], the index of calls[i] among them.
func distinctCalls(calls []call) (distinct []call, where []int) {
	seen := map[string]int{}
	for _, c := range calls {
		key := c.repo + "\n" + c.dir + "\n" + c.ref
		at, ok := seen[key]
		if !ok {
			at = len(distinct)
			seen[key] = at
			distinct = append(distinct, c)
		}
		where = append(where, at)
	}
	return distinct, where
}

// appendAt appends msg, placed at c, to list unless msg is empty.
func appendAt(list []string, c call, msg string) []string {
	if msg == "" {
		return list
	}
	return append(list, c.at(msg))
}

// skipNote is the info note for the calls, from calls[i] on, that GitHub
// could not answer.
func skipNote(calls []call, i int, err error) string {
	if i == 0 {
		return fmt.Sprintf("workflow refs were not verified: %v", err)
	}
	return fmt.Sprintf("workflow refs from %s:%d on were not verified: %v", calls[i].file, calls[i].line, err)
}

// readCalls returns the `uses:` lines of one workflow's code view that pin
// orgs' repos to a literal ref. It skips the text of block scalars.
func readCalls(root, file string, orgs []string) ([]call, error) {
	content, err := comments.CodeFile(root, file)
	if err != nil {
		return nil, err
	}
	var out []call
	block := -1
	for i, line := range strings.Split(string(content), "\n") {
		if inBlock(line, &block) {
			continue
		}
		if c, ok := parseLine(line, orgs); ok {
			c.file, c.line = file, i+1
			out = append(out, c)
		}
	}
	return out, nil
}

// inBlock reports whether line is text inside a block scalar. block holds
// the indent of the key that opened the current block, or -1 outside one.
func inBlock(line string, block *int) bool {
	indent := len(line) - len(strings.TrimLeft(line, " "))
	if *block >= 0 && (strings.TrimSpace(line) == "" || indent > *block) {
		return true
	}
	*block = -1
	if blockRe.MatchString(line) {
		*block = indent
	}
	return false
}

// parseLine reads one workflow line as a call into orgs, if it is one.
func parseLine(line string, orgs []string) (call, bool) {
	m := usesRe.FindStringSubmatch(line)
	if m == nil {
		return call{}, false
	}
	return parseUses(m[1], orgs)
}

// parseUses splits `owner/repo[/path]@ref` into a call, keeping only
// orgs' repos at a literal ref.
func parseUses(value string, orgs []string) (call, bool) {
	target, ref, ok := literalRef(value)
	parts := strings.SplitN(target, "/", 3)
	if !ok || !ownedBy(parts, orgs) {
		return call{}, false
	}
	c := call{value: value, repo: parts[0] + "/" + parts[1], ref: ref}
	if len(parts) == 3 {
		c.dir = strings.Trim(parts[2], "/")
	}
	return c, true
}

// ownedBy reports whether parts, a `uses:` target split at its slashes,
// names a repo of one of orgs.
func ownedBy(parts []string, orgs []string) bool {
	return len(parts) >= 2 && slices.ContainsFunc(orgs, func(o string) bool { return strings.EqualFold(parts[0], o) })
}

// literalRef splits value at its `@`; ok is false without a ref or when an
// expression builds the ref.
func literalRef(value string) (target, ref string, ok bool) {
	target, ref, ok = strings.Cut(value, "@")
	return target, ref, ok && ref != "" && !strings.Contains(ref, "${{")
}

// isWorkflow reports whether dir names a reusable workflow file rather than
// an action folder.
func isWorkflow(dir string) bool {
	ext := path.Ext(dir)
	return ext == ".yml" || ext == ".yaml"
}
