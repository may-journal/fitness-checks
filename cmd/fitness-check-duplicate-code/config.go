package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// DuplicateCode holds options for this check.
	DuplicateCode options `json:"duplicateCode"`
}

// options holds what a repo sets under duplicateCode.
type options struct {
	// PackageJSONProperties lists the top-level package.json properties whose
	// repeated lines never count, in every package.json of the repo. It works
	// only in an npm monorepo, whose root package.json declares workspaces.
	PackageJSONProperties []string `json:"packageJsonProperties"`
}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
