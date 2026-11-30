package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:             "plan-trailer",
			Scope:            checkkit.ScopeGit,
			Files:            checkkit.GitPattern,
			ContextInlineArg: "--message",
			MinFitness:       match.VirtualSince,
		},
		Run: run,
	})
}

var (
	// planRefRe matches a line that is only a plan reference: `Plan`, separators, an optional repo or URL, and a number. It skips prose like "Plan the rollout in 3 steps".
	planRefRe = regexp.MustCompile(`(?mi)^\s*plan[ :#]+\s*(?:https?://\S+/|[\w.-]+/[\w.-]+\s*#?\s*)?\d+\s*$`)
	// validPlanRe is the three accepted spellings: a Plan of this repo, a
	// Plan of another repo, and that Plan's URL.
	validPlanRe = regexp.MustCompile(`^Plan (?:#\d+|[\w.-]+/[\w.-]+#\d+|https://github\.com/[\w.-]+/[\w.-]+/issues/\d+)$`)
)

// planTrailerFix names the accepted spellings in every failure.
const planTrailerFix = `must read exactly "Plan #<number>", "Plan <owner>/<repo>#<number>" or "Plan https://github.com/<owner>/<repo>/issues/<number>"`

func run(root string, _ []string) (checkkit.Result, error) {
	msg, provided := checkkit.CtxMessage()
	if !provided {
		msgs, err := git.Messages(root, 1)
		if err != nil {
			return checkkit.Result{}, err
		}
		msg = strings.Join(msgs, "")
	}
	return judge(msg), nil
}

// judge flags every plan-reference line in none of the accepted spellings; a
// message with no plan reference passes.
func judge(msg string) checkkit.Result {
	var errs []string
	for _, line := range planRefRe.FindAllString(msg, -1) {
		t := strings.TrimSpace(line)
		if !validPlanRe.MatchString(t) {
			errs = append(errs, fmt.Sprintf("plan trailer \"%s\" %s", t, planTrailerFix))
		}
	}
	if len(errs) > 0 {
		return checkkit.Fail(1, errs...)
	}
	return checkkit.Pass(1)
}
