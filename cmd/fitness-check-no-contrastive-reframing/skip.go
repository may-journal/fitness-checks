package main

import (
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/gitx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// vendoredAttr is the .gitattributes attribute that marks third-party text,
// the same mark GitHub's linguist reads.
const vendoredAttr = "linguist-vendored"

// thirdParty returns the tracked files under root that .gitattributes marks
// linguist-vendored or linguist-generated, whose prose no one here wrote.
// When git fails, it returns the generated files walkfs already knows.
func thirdParty(root string) map[string]bool {
	files := walkfs.FilesByExt(root, "")
	skip := vendored(root, files)
	kept := map[string]bool{}
	for _, f := range walkfs.WithoutGenerated(root, files) {
		kept[f] = true
	}
	for _, f := range files {
		if !kept[f] {
			skip[f] = true
		}
	}
	return skip
}

// vendored returns the files whose linguist-vendored attribute is on, read
// from `git check-attr -z` triples of path, attribute and value.
func vendored(root string, files []string) map[string]bool {
	if len(files) == 0 {
		return map[string]bool{}
	}
	out, err := gitx.Repo(root).CheckAttr(vendoredAttr, files)
	if err != nil {
		return map[string]bool{}
	}
	return attrOn(out)
}

// attrOn returns the paths whose value is "set" or "true" in `git check-attr
// -z` output.
func attrOn(out string) map[string]bool {
	set := map[string]bool{}
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	for i := 0; i+2 < len(fields); i += 3 {
		if fields[i+2] == "set" || fields[i+2] == "true" {
			set[fields[i]] = true
		}
	}
	return set
}

// skipping wraps judge so it finds nothing in a file skip names. A comment
// block's name is its path, a colon and its line.
func skipping(skip map[string]bool, judge func(name, content string) []string) func(name, content string) []string {
	return func(name, content string) []string {
		path := name
		if i := strings.LastIndex(name, ":"); i >= 0 {
			path = name[:i]
		}
		if skip[path] || skip[name] {
			return nil
		}
		return judge(name, content)
	}
}
