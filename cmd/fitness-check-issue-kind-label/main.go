package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/bodycheck"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:       "issue-kind-label",
			Scope:      checkkit.ScopeBlob,
			Files:      match.Exact(issueTargetPath),
			MinFitness: match.VirtualSince,
		},
		Run: run,
	})
}

// issueTargetPath is the virtual path the runner gives an issue's title and
// labels at.
const issueTargetPath = ".fitness/targets/issue.json"

// issue is the JSON the runner writes at issueTargetPath.
type issue struct {
	Title  string   `json:"title"`
	Labels []string `json:"labels"`
}

// run fails an issue whose `[Kind]` title prefix and kind label disagree.
func run(root string, args []string) (checkkit.Result, error) {
	return bodycheck.RunIf(args, isIssue, func(body string) []string {
		var i issue
		_ = json.Unmarshal([]byte(body), &i)
		return titleErrors(i, kindPrefixes(root))
	})
}

// isIssue reports whether body holds an issue, so a piped text of another
// kind passes inert.
func isIssue(body string) bool {
	var i issue
	return json.Unmarshal([]byte(body), &i) == nil && i.Title != ""
}

// titleErrors names where i's title prefix and its kind labels disagree.
func titleErrors(i issue, prefixes map[string]string) []string {
	sorted := slices.Sorted(maps.Keys(prefixes))
	titled := func(prefix string) bool { return strings.HasPrefix(i.Title, prefix) }
	errs := unlabeledPrefix(i, sorted, prefixes, titled)
	for _, label := range i.Labels {
		errs = append(errs, missingPrefix(label, sorted, prefixes, titled)...)
	}
	return errs
}

// unlabeledPrefix is the finding for a title prefix whose label i lacks,
// or none.
func unlabeledPrefix(i issue, sorted []string, prefixes map[string]string, titled func(string) bool) []string {
	at := slices.IndexFunc(sorted, titled)
	if at < 0 || slices.ContainsFunc(i.Labels, sameLabel(prefixes[sorted[at]])) {
		return nil
	}
	prefix, label := sorted[at], prefixes[sorted[at]]
	return []string{fmt.Sprintf("Issue-check judges issues by label, so this %s is never checked. "+
		"Add the %s label, or drop the %s prefix.", prefix, label, prefix)}
}

// missingPrefix is the finding for a kind label whose prefixes the title
// lacks, or none.
func missingPrefix(label string, sorted []string, prefixes map[string]string, titled func(string) bool) []string {
	own := slices.DeleteFunc(slices.Clone(sorted), func(p string) bool { return !strings.EqualFold(prefixes[p], label) })
	if len(own) == 0 || slices.ContainsFunc(own, titled) {
		return nil
	}
	return []string{fmt.Sprintf("Issue-check reads an issue's kind from its title too, so the %s label needs a title that starts with %s. "+
		"Rename it to `%s Short name`, or swap the label for the kind it is.", label, own[0], own[0])}
}

// sameLabel matches a label named like label, since GitHub label names
// ignore case.
func sameLabel(label string) func(string) bool {
	return func(l string) bool { return strings.EqualFold(l, label) }
}
