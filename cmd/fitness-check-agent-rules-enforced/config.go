package main

import (
	_ "embed"

	"github.com/may-journal/fitness-checks/internal/config"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// AgentRulesEnforced holds options for this check.
	AgentRulesEnforced options `json:"agentRulesEnforced"`
}

// options holds what a repo sets under agentRulesEnforced.
type options struct {
	// Files lists more globs, from the repo root, that hold agent
	// instructions. They add to the default globs, such as **/AGENTS.md.
	Files []string `json:"files"`
}

// defaults add no globs to the default agent Markdown.
var defaults = fileConfig{}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte

// extraGlobs reads the globs a repo adds. A config it cannot read adds none,
// since a run of the suite reports that config.
func extraGlobs(root string) []string {
	var file fileConfig
	if config.Read(root, &file) != nil {
		return nil
	}
	return file.AgentRulesEnforced.Files
}
