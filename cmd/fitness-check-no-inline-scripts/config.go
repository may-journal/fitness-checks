package main

import (
	"cmp"
	_ "embed"

	"github.com/may-journal/fitness-checks/internal/config"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// NoInlineScripts holds what this check counts as a throwaway script.
	NoInlineScripts scriptGate `json:"noInlineScripts"`
}

// scriptGate holds what a repo sets under noInlineScripts.
type scriptGate struct {
	// Interpreters names the commands, such as python3, that may not run code
	// given inline: by -c, a heredoc, a pipe or `-`.
	Interpreters []string `json:"interpreters"`
	// ScriptsDir is the folder, relative to the repo root, where scripts are
	// checked in. A Bash command may write a script file only there.
	ScriptsDir string `json:"scriptsDir"`
	// DataExtensions are the extensions, such as .md or .json, that a Bash
	// command may write anywhere. Such a file holds data, never a script.
	DataExtensions []string `json:"dataExtensions"`
}

// defaults count every common interpreter and shell, check scripts in to
// scripts/, and let a command write data files anywhere.
var defaults = fileConfig{NoInlineScripts: scriptGate{
	Interpreters: []string{"python", "python3", "node", "nodejs", "deno", "bun", "ruby", "perl", "php",
		"lua", "bash", "sh", "zsh", "dash", "ksh", "fish"},
	ScriptsDir:     "scripts",
	DataExtensions: []string{".md", ".json", ".jsonl", ".txt", ".yml", ".yaml", ".toml", ".csv", ".tsv", ".xml", ".html", ".svg", ".diff", ".patch"},
}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte

// loadGate reads root's noInlineScripts key, each unset key taking its
// default. A config it cannot read keeps the defaults, since a run of the
// suite reports that config.
func loadGate(root string) scriptGate {
	var file fileConfig
	gate := defaults.NoInlineScripts
	if config.Read(root, &file) != nil {
		return gate
	}
	set := file.NoInlineScripts
	gate.Interpreters = orList(set.Interpreters, gate.Interpreters)
	gate.ScriptsDir = cmp.Or(set.ScriptsDir, gate.ScriptsDir)
	gate.DataExtensions = orList(set.DataExtensions, gate.DataExtensions)
	return gate
}

// orList is set, or fallback when the config leaves set out.
func orList(set, fallback []string) []string {
	if set == nil {
		return fallback
	}
	return set
}
