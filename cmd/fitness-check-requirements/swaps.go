package main

import (
	"errors"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/lang/swift/localized"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

// withoutSwaps drops each changed Swift test that only refers to words it
// typed at base. What it proves stays the same, and localized-text and
// repeated-string-literals ask for that edit.
func (p pairs) withoutSwaps(root, base string, changed []string) ([]string, error) {
	var objects []string
	for _, f := range changed {
		if p.isSwiftTest(f) {
			objects = append(objects, base+":"+f, gitx.JudgedObject(f))
		}
	}
	if base == "" || len(objects) == 0 {
		return changed, nil
	}
	swaps, swapErr := localized.ReadSwaps(root)
	text, err := gitx.ShowAll(root, objects)
	return slices.DeleteFunc(slices.Clone(changed), func(f string) bool {
		before, held := text[base+":"+f]
		return held && swaps.Only(before, text[gitx.JudgedObject(f)])
	}), errors.Join(swapErr, err)
}

// isSwiftTest reports a Swift file that proves a requirement.
func (p pairs) isSwiftTest(file string) bool {
	return len(p.numbers[file]) > 0 && strings.HasSuffix(file, swift.Ext)
}
