// cspell:ignore merg reconcil

package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// RuleChangeHasTests holds options for this check.
	RuleChangeHasTests options `json:"ruleChangeHasTests"`
}

// options holds what a repo sets under ruleChangeHasTests.
type options struct {
	// Files lists RE2 patterns for the repo-relative paths that hold merge
	// and sync rules. Setting it replaces the default, which finds a source
	// file whose name says merge, sync, conflict, reconcile or replicate.
	Files []string `json:"files"`
}

// defaultFiles finds a merge or sync rule file by a word in its name. The
// word opens the name or a part of it, so async and emergency miss.
const defaultFiles = `(^|/)(([^/]*[^/A-Za-z])?(merg|sync|conflict|reconcil|replica)|[^/]*(Merg|Sync|Conflict|Reconcil|Replica))[^/]*\.(go|swift|[cm]?[jt]sx?|kt)$`

// defaults set the one pattern that finds rule files by name.
var defaults = fileConfig{RuleChangeHasTests: options{Files: []string{defaultFiles}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
