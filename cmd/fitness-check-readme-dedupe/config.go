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
}

// section is one heading a README may keep.
type section struct {
	// Heading is the heading's text, without its hashes.
	Heading string `json:"heading"`
	// Reason names the check that needs the section and why.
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
