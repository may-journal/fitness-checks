// cspell:ignore testflight altool notarytool

package main

import (
	_ "embed"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// XcodeCloudUploads holds what this check counts as a TestFlight upload.
	XcodeCloudUploads uploadGate `json:"xcodeCloudUploads"`
}

// uploadGate holds what a repo sets under xcodeCloudUploads.
type uploadGate struct {
	// UploadCommands are the actions and commands, each of one or more words in order, that upload a build to
	// TestFlight. Notarizing, as `xcrun notarytool` does, uploads no build.
	UploadCommands []string `json:"uploadCommands"`
}

// defaults count fastlane's TestFlight actions and altool's app upload.
var defaults = fileConfig{XcodeCloudUploads: uploadGate{
	UploadCommands: []string{"upload_to_testflight", "testflight", "pilot", "altool --upload-app", "altool --upload-package"},
}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte

// loadCommands reads root's upload commands, each split into its words. A
// config it cannot read keeps the defaults, since a run of the suite
// reports that config.
func loadCommands(root string) [][]string {
	var file fileConfig
	commands := defaults.XcodeCloudUploads.UploadCommands
	if config.Read(root, &file) == nil && file.XcodeCloudUploads.UploadCommands != nil {
		commands = file.XcodeCloudUploads.UploadCommands
	}
	var out [][]string
	for _, c := range commands {
		if words := strings.Fields(c); len(words) > 0 {
			out = append(out, words)
		}
	}
	return out
}
