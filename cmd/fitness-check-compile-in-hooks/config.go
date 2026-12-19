package main

import _ "embed"

// fileConfig holds the check's top-level key in .fitnessrc.json, which
// --describe lists.
type fileConfig struct {
	// Compile holds the shell commands that build the repo.
	Compile compileConfig `json:"compile"`
}

// compileConfig holds the build commands a repo picks. Each runs from the
// repo root; an empty one takes the default for each language the repo holds.
type compileConfig struct {
	// Debug is the shell command the commit hook runs for an incremental
	// Debug build. Empty takes each folder's package.json script, else `make
	// build`, else its language default, such as `go build ./...`.
	Debug string `json:"debug"`
	// Release is the shell command the push hook adds for a Release build,
	// such as `true` for none. Empty takes the Swift default, even beside a set
	// Debug: `xcodebuild build -configuration Release` or `swift build -c release`.
	Release string `json:"release"`
}

// defaults sets no command, so each language takes its own.
var defaults = fileConfig{}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
