package main

import (
	"fmt"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/bodycheck"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:             "pr-native-stack",
			Scope:            checkkit.ScopeBlob,
			Files:            match.Exact(checkkit.PullBodyPath, checkkit.BlobPath),
			ContextInlineArg: "--body",
			Requires:         []checkkit.Requirement{checkkit.RequiresGitHub},
			MinFitness:       match.VirtualSince,
		},
		Run: run,
	})
}

// fixes ends every failure that a stacking phrase triggers.
const fixes = "join a native stack with `gh stack link`, or remove the words"

// run passes inert without a PR to look up. Otherwise it judges the PR's
// title and body against the native stacks GitHub lists for its repo.
func run(_ string, args []string) (checkkit.Result, error) {
	pr, ok, err := prFrom(args)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	if !ok {
		return checkkit.Pass(0), nil
	}
	return bodycheck.RunIf(args, bodycheck.PRBody, func(body string) []string {
		return validate(pr, body, listStacks)
	})
}

// validate reports each stacking phrase in title or body that GitHub's
// stacks do not bear out. It asks list for the stacks only once a phrase
// appears, so a PR that says nothing of stacks costs no API call.
func validate(pr prRef, body string, list func(repo string) ([]stack, error)) []string {
	claims := append(titleClaims(pr.Title), bodyClaims(body)...)
	if len(claims) == 0 {
		return nil
	}
	stacks, err := list(pr.Repo)
	if err != nil {
		return []string{fmt.Sprintf("could not read the native stacks of %s from GitHub, so a PR that says it is stacked fails: %v", pr.Repo, err)}
	}
	own, at := holding(stacks, pr.Number)
	if own == nil {
		return unstacked(claims)
	}
	var errs []string
	for _, c := range claims {
		errs = append(errs, linkErrors(pr, c, stacks, own, at)...)
	}
	return errs
}

// unstacked fails each claim of a PR that no open native stack holds.
func unstacked(claims []claim) []string {
	errs := make([]string, len(claims))
	for i, c := range claims {
		errs[i] = fmt.Sprintf("%q in %s says this PR is stacked, but GitHub holds it in no native stack; %s", c.Phrase, c.Where, fixes)
	}
	return errs
}

// linkErrors fails each PR that the rest of claim c's sentence links, when
// it sits above this PR or in another open stack.
func linkErrors(pr prRef, c claim, stacks []stack, own *stack, at int) []string {
	var errs []string
	for _, n := range linkedPRs(c.Rest, pr.Repo) {
		if why := misplaced(n, stacks, own, at); why != "" {
			errs = append(errs, fmt.Sprintf("%s links #%d, which %s; %s", c.Where, n, why, fixes))
		}
	}
	return errs
}

// misplaced says why this PR, at place at in stack own, cannot stack on
// linked PR n. It returns "" when it can.
func misplaced(n int, stacks []stack, own *stack, at int) string {
	pos := own.position(n)
	if pos > at {
		return fmt.Sprintf("sits above this PR in native stack %d", own.Number)
	}
	if other, _ := holding(stacks, n); pos < 0 && other != nil {
		return fmt.Sprintf("is in native stack %d, not this PR's stack %d", other.Number, own.Number)
	}
	return ""
}
