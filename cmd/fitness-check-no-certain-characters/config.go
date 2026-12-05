package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// NoCertainCharacters holds the characters this check fails in copy.
	NoCertainCharacters options `json:"noCertainCharacters"`
}

// options holds what a repo sets under noCertainCharacters.
type options struct {
	// Characters lists each character that fails in copy, such as U+2014 or
	// the character itself. A hyphen fails only where it stands as a dash.
	Characters []string `json:"characters"`
}

// defaults fail the em dash alone.
var defaults = fileConfig{NoCertainCharacters: options{Characters: []string{"U+2014"}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
