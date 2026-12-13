package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// ReadmeDedupe holds options for this check.
	ReadmeDedupe options `json:"readmeDedupe"`
}

// options holds what a repo sets under readmeDedupe.
type options struct {
	// Skip lists READMEs the check leaves alone, each with its reason.
	Skip []skip `json:"skip"`
}

// skip is one README the check leaves alone.
type skip struct {
	// Path is a glob, from the repo root, of the READMEs to leave alone.
	Path string `json:"path"`
	// Reason says why the READMEs keep their copies.
	Reason string `json:"reason"`
}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
