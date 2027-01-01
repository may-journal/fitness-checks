package main

import (
	"testing"

	"github.com/may-journal/fitness-runner/go/check"
)

// judged is what the check finds in a repo of files that has src/App.swift.
func judged(t *testing.T, files map[string]string) []check.Finding {
	t.Helper()
	files["src/App.swift"] = ""
	return check.Judge(t, Rule, check.Repo(t, files)).Findings
}

// fails fails t unless the one finding is on line of file.
func fails(t *testing.T, files map[string]string, file string, line int) {
	t.Helper()
	got := judged(t, files)
	if len(got) != 1 || got[0].File != file || got[0].Line != line {
		t.Errorf("want one finding on line %d of %s, got %v", line, file, got)
	}
}

func Test0001_1(t *testing.T) {
	fails(t, map[string]string{"docs/a.png": "x", "art/b.png": "x"}, "docs/a.png", 0)
}

func Test0001_2(t *testing.T) {
	t.Run("0001.2.1 a path that is gone", func(t *testing.T) {
		fails(t, map[string]string{"docs/a.md": "See `src/Old.swift`.\n"}, "docs/a.md", 1)
		fails(t, map[string]string{"README.md": "# A\n\nSee `src/Old.swift`.\n"}, "README.md", 3)
	})
	t.Run("0001.2.2 a path that exists", func(t *testing.T) {
		if got := judged(t, map[string]string{"docs/a.md": "`src/App.swift` in `src/`\n"}); len(got) != 0 {
			t.Errorf("want none, got %v", got)
		}
	})
	t.Run("0001.2.2 a pattern and a path outside the repo", func(t *testing.T) {
		if got := judged(t, map[string]string{"docs/a.md": "`src/*.swift`, `src/<name>/a` and `other/repo`\n"}); len(got) != 0 {
			t.Errorf("want none, got %v", got)
		}
	})
	t.Run("0001.2.2 a line, a release and a name without its extension", func(t *testing.T) {
		if got := judged(t, map[string]string{"docs/a.md": "`src/App.swift:12`, `src/App.swift#L3-L9`, `src/v1.20.3` and `src/App`\n"}); len(got) != 0 {
			t.Errorf("want none, got %v", got)
		}
		fails(t, map[string]string{"docs/a.md": "See `src/Old.swift:12`.\n"}, "docs/a.md", 1)
	})
	t.Run("0001.2.2 build output that git ignores", func(t *testing.T) {
		if got := judged(t, map[string]string{".gitignore": "src/bin/\n", "docs/a.md": "`src/bin` and `src/bin/app`\n"}); len(got) != 0 {
			t.Errorf("want none, got %v", got)
		}
	})
	t.Run("0001.2.2 a folder of another repo named like a root file", func(t *testing.T) {
		if got := judged(t, map[string]string{"go.mod": "", "docs/a.md": "`go/pkg`\n"}); len(got) != 0 {
			t.Errorf("want none, got %v", got)
		}
	})
}

func Test0001_3(t *testing.T) {
	settings := `{"docsAreText":{"folders":["guide"]}}`
	fails(t, map[string]string{".fitnessrc.json": settings, "docs/a.png": "x", "guide/b.png": "x"}, "guide/b.png", 0)
}
