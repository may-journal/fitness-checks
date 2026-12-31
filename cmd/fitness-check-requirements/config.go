package main

import (
	_ "embed"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// Requirements holds options for this check.
	Requirements options `json:"requirements"`
}

// options holds what a repo sets under requirements.
type options struct {
	// MaxAcceptances is the most acceptances one requirement doc may hold.
	MaxAcceptances int `json:"maxAcceptances"`
	// MaxDocs is the most requirement docs the repo may hold, counted across every package. Unset or 0 sets no cap.
	MaxDocs int `json:"maxDocs"`
	// MaxSteps is the most When and Then steps one acceptance may chain.
	MaxSteps int `json:"maxSteps"`
	// TestCommand is the shell command that runs the repo's requirement tests, such as make requirements. The requirement-tests check runs it in the tests stage, and fails on any failed test.
	TestCommand string `json:"testCommand"`
	// TestFolders lets a commit run the changed Swift files' tests. Each entry has folders, a command for the tests in $TESTS, and an optional platform such as iOS.
	TestFolders []requirement.TestFolders `json:"testFolders"`
}

// defaults hold the caps when the config sets none.
var defaults = fileConfig{Requirements: options{MaxAcceptances: 8, MaxSteps: requirement.DefaultMaxSteps}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
