package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// ReadmeDedupe holds options for this check.
	ReadmeDedupe options `json:"readmeDedupe"`
}

// options holds what a repo sets under readmeDedupe.
type options struct {
	// Sections lists the level 2 headings a README keeps for links and code.
	// Each names the reason a check needs it, and a repo's list replaces it.
	Sections []section `json:"sections"`
	// Skip lists READMEs, or one section of them, the check leaves alone,
	// each with its reason.
	Skip []skip `json:"skip"`
}

// section is one heading a README may keep.
type section struct {
	// Heading is the heading's text, without its hashes.
	Heading string `json:"heading"`
	// Reason names the check that needs the section and why.
	Reason string `json:"reason"`
}

// skip is one README, or one section of it, the check leaves alone.
type skip struct {
	// Path is a glob, from the repo root, of the READMEs to leave alone.
	Path string `json:"path"`
	// Heading, when set, leaves only that section alone, named by its text
	// without its hashes. It runs to the next heading of its level or higher.
	Heading string `json:"heading"`
	// Reason says why the README or section keeps its text.
	Reason string `json:"reason"`
}

// defaults keep the two sections readme-behavior reads: the Behavior link to
// the requirements, and the Example code its released v1 asks for.
var defaults = fileConfig{ReadmeDedupe: options{Sections: []section{
	{Heading: "Behavior", Reason: "readme-behavior reads the one link to the requirements here"},
	{Heading: "Example", Reason: "readme-behavior v1 reads the command, flags and keys from its code blocks"},
}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
