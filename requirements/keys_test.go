package requirements

// cspell:ignore testflight altool merg reconcil

// checkKeys maps each check that reads .fitnessrc.json keys to each leaf key
// it declares and that key's default, nil for none. No other check declares
// a key; adr-checks reads adrAsIssue, which adr-as-issue declares.
var checkKeys = map[string]map[string]any{
	"repeated-string-literals": {"repeatedStringLiterals.allow": nil},
	"text-readability":         {"textReadability.maxGrade": 18.0, "textReadability.maxLix": 60.0, "textReadability.minWords": 100.0},
	"prose-budget": {
		"proseBudget.maxSentenceWords": 23.0, "proseBudget.maxParagraphSentences": 4.0, "proseBudget.maxSectionParagraphs": 3.0,
		"proseBudget.maxListItemWords": 23.0, "proseBudget.maxListItems": 8.0, "proseBudget.maxWords": 300.0,
		"prose.comments.maxWordsPerToken": 3.0, "prose.comments.minBodyComments": 2.0,
	},
	"comment-structure":            {"comment.maxWords": 100.0, "comment.maxTables": 1.0},
	"adr-as-issue":                 {"adrAsIssue.allow": nil},
	"go-test-coverage":             {"goTestCoverage.entries": nil},
	"go-complexity":                {"goComplexity.max": 5.0},
	"localized-text":               {"localizedText.reference": nil, "localizedText.allow": nil},
	"toggle-owned-variants":        {"toggleOwnedVariants.modifiers": nil, "toggleOwnedVariants.words": nil, "toggleOwnedVariants.allow": nil},
	"requirements":                 {"requirements.maxAcceptances": 8.0, "requirements.maxDocs": nil, "requirements.maxSteps": 7.0, "requirements.testCommand": nil},
	"swift-storybook-requirements": {"swiftStorybookRequirements.maxPagesPerAcceptance": 1.0},
	"architecture-contract":        {"architecture.componentFolders": nil, "architecture.groups": nil},
	"no-certain-characters":        {"noCertainCharacters.characters": []any{"U+2014"}},
	"compile-in-hooks":             {"compile.debug": nil, "compile.release": nil},
	"perf-vs-main":                 {"perfMarginPct": 10.0, "perfMarginMs": 50.0, "perfNewCheckMs": 500.0},
	"markdown-allowlist": {"markdownAllowlist.allow": []any{
		"**/README.md", "**/AGENTS.md", "docs/architecture*", "docs/architecture*/**", "docs/requirements/**",
		"LICENSE*", "CHANGELOG.md", "changelog/**", "tests/**", ".github/**",
		"**/testdata/**", "**/fastlane/**", "**/requirements*.txt", "**/CMakeLists.txt", "**/robots.txt", "**/llms.txt", "**/version.txt",
	}},
	"no-inline-scripts": {
		"noInlineScripts.interpreters": []any{"python", "python3", "node", "nodejs", "deno", "bun", "ruby", "perl", "php",
			"lua", "bash", "sh", "zsh", "dash", "ksh", "fish"},
		"noInlineScripts.scriptsDir": "scripts",
		"noInlineScripts.dataExtensions": []any{".md", ".json", ".jsonl", ".txt", ".yml", ".yaml", ".toml", ".csv", ".tsv",
			".xml", ".html", ".svg", ".diff", ".patch"},
	},
	"xcode-cloud-uploads": {"xcodeCloudUploads.uploadCommands": []any{"upload_to_testflight", "testflight", "pilot",
		"altool --upload-app", "altool --upload-package"}},
	"agent-rules-enforced": {"agentRulesEnforced.files": nil},
	"issue-kind-label":     {"issueKindLabel.prefixes": map[string]any{"[ADR]": "ADR", "[Epic]": "Epic", "[Plan]": "Plan"}},
	"readme-dedupe": {"readmeDedupe.sections": []any{
		map[string]any{"heading": "Behavior", "reason": "readme-behavior reads the one link to the requirements here"},
		map[string]any{"heading": "Example", "reason": "readme-behavior v1 reads the command, flags and keys from its code blocks"},
	}},
	"rule-change-has-tests": {"ruleChangeHasTests.files": []any{
		`(^|/)(([^/]*[^/A-Za-z])?(merg|sync|conflict|reconcil|replica)|[^/]*(Merg|Sync|Conflict|Reconcil|Replica))[^/]*\.(go|swift|[cm]?[jt]sx?|kt)$`,
	}},
}
