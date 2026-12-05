package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// NoDashes holds the characters this check fails.
	NoDashes options `json:"noDashes"`
}

// options holds what a repo sets under noDashes.
type options struct {
	// Characters lists each character that fails in copy, written as a code
	// point such as U+2014 or as the character itself. U+2014 brings the em
	// dash look-alikes, U+2013 the figure dash, and a hyphen fails only when
	// used as a dash. An empty list keeps the default, the em dash alone.
	Characters []string `json:"characters"`
}

// defaults fail the em dash alone.
var defaults = fileConfig{NoDashes: options{Characters: []string{"U+2014"}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
