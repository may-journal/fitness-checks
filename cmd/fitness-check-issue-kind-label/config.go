package main

import (
	_ "embed"
	"maps"
	"regexp"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/mdtemplate"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// IssueKindLabel holds the title prefixes this check ties to kind labels.
	IssueKindLabel options `json:"issueKindLabel"`
}

// options holds what a repo sets under issueKindLabel.
type options struct {
	// Prefixes maps each issue title prefix, such as "[Plan]", to the kind
	// label an issue with that prefix carries. It adds to the built-in kinds
	// and template title prefixes, and an empty label drops a prefix.
	Prefixes map[string]string `json:"prefixes"`
}

// defaults tie the prefix of each kind every repo has to its label.
var defaults = fileConfig{IssueKindLabel: options{Prefixes: map[string]string{
	"[Plan]": "Plan", "[Epic]": "Epic", "[ADR]": "ADR",
}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte

// kindPrefixes reads root's title prefixes by label: the defaults, each
// template title's bracketed prefix, then the repo's prefixes over them. A
// config it cannot read keeps the rest, since a run of the suite reports it.
func kindPrefixes(root string) map[string]string {
	prefixes := maps.Clone(defaults.IssueKindLabel.Prefixes)
	for label, template := range mdtemplate.IssueTemplates(root) {
		if m := templateTitle.FindStringSubmatch(template); m != nil {
			prefixes[m[1]] = label
		}
	}
	var file fileConfig
	if config.Read(root, &file) == nil {
		maps.Copy(prefixes, file.IssueKindLabel.Prefixes)
	}
	maps.DeleteFunc(prefixes, func(_, label string) bool { return label == "" })
	return prefixes
}

// templateTitle matches an issue template's front matter title that opens
// with a bracketed prefix, such as `title: "[Bug] Short name"`.
var templateTitle = regexp.MustCompile(`(?m)^title:\s*["']?(\[[^\]\s]+\])`)
