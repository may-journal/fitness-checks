package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// Architecture regroups the units the code states into the
	// containers and components the model draws.
	Architecture settings `json:"architecture"`
}

// settings holds what a repo sets under architecture.
type settings struct {
	// ComponentFolders lists folders whose each child folder is one
	// component, with the folders under it folded in.
	ComponentFolders []string `json:"componentFolders"`
	// Groups names groups of paths, each pattern a folder or a folder
	// with a star such as cmd/fitness-check-*. Every product or package
	// folder a group's patterns match is drawn as one container or
	// component under the group's name.
	Groups map[string][]string `json:"groups"`
}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
