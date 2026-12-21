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
// base, title and body against the native stacks GitHub lists for its repo.
func run(_ string, args []string) (checkkit.Result, error) {
	pr, ok, err := prFrom(args)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	if !ok {
		return checkkit.Pass(0), nil
	}
	return bodycheck.RunIf(args, bodycheck.PRBody, func(body string) []string {
		return validate(pr, body)
	})
}

// validate reports each stacking phrase, and a base other than the default
// branch, that GitHub's stacks do not bear out. Any other PR reads no stacks.
func validate(pr prRef, body string) []string {
	target, err := branchesOf(pr)
	if err != nil {
		return []string{fmt.Sprintf("could not read the base branch of %s#%d from GitHub, so it fails: %v", pr.Repo, pr.Number, err)}
	}
	claims := append(titleClaims(pr.Title), bodyClaims(body)...)
	if len(claims) == 0 && target.Base == target.Default {
		return nil
	}
	stacks, err := listStacks(pr.Repo)
	if err != nil {
		return []string{fmt.Sprintf("could not read the native stacks of %s from GitHub, so a stacked PR fails: %v", pr.Repo, err)}
	}
	return judge(pr, target, claims, stacks)
}

// judge holds pr, which merges into target and makes claims, to stacks.
func judge(pr prRef, target branches, claims []claim, stacks []stack) []string {
	own, at := holding(stacks, pr.Number)
	if own == nil {
		return append(offDefault(target), unstacked(claims)...)
	}
	var errs []string
	for _, c := range claims {
		errs = append(errs, linkErrors(pr, c, stacks, own, at)...)
	}
	return errs
}

// offDefault fails the base of a PR that no open native stack holds, unless
// it is the default branch.
func offDefault(target branches) []string {
	if target.Base == target.Default {
		return nil
	}
	return []string{fmt.Sprintf("this PR merges into `%s`, not the default branch `%s`, but GitHub holds it in no native stack; "+
		"join a native stack with `gh stack link`, or change its base to `%s`", target.Base, target.Default, target.Default)}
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
