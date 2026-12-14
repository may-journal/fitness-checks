package main

import _ "embed"

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// MarkdownAllowlist holds options for this check.
	MarkdownAllowlist options `json:"markdownAllowlist"`
}

// options holds what a repo sets under markdownAllowlist.
type options struct {
	// Allow lists the globs, from the repo or package root, where Markdown and
	// text files may live. A repo's list adds to this one, and a repeat fails.
	Allow []string `json:"allow"`
}

// defaults allow the architecture, the requirements, READMEs, agent
// instructions, licenses, changelogs and test fixtures. They also allow the GitHub templates the org
// syncs and the text files build tools and stores read.
var defaults = fileConfig{MarkdownAllowlist: options{Allow: []string{
	"**/README.md",
	"**/AGENTS.md",
	"docs/architecture*",
	"docs/architecture*/**",
	"docs/requirements/**",
	"LICENSE*",
	"CHANGELOG.md",
	"changelog/**",
	"tests/**",
	".github/**",
	"**/testdata/**",
	"**/fastlane/**",
	"**/requirements*.txt",
	"**/CMakeLists.txt",
	"**/robots.txt",
	"**/llms.txt",
	"**/version.txt",
}}}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
