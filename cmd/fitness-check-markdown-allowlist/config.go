package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// MarkdownAllowlist holds options for this check.
	MarkdownAllowlist options `json:"markdownAllowlist"`
}

// options holds what a repo sets under markdownAllowlist.
type options struct {
	// Allow lists exact repo paths of Markdown or text files no check owns
	// that may stay, such as a fixture a test reads. It takes no globs.
	Allow []string `json:"allow"`
}

// defaults allow no file beyond those a check owns.
var defaults = fileConfig{}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
