package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// syncRules is a sync file with two rules: titles merge, and the newest edit
// wins. MergeTitles opens on line 4 and KeepNewest on line 9.
const syncRules = "package adder\n\n// MergeTitles keeps the local title.\nfunc MergeTitles(local, remote string) string {\n\treturn local\n}\n\n" +
	"// KeepNewest keeps the newer of two edits.\nfunc KeepNewest(a, b int) int {\n\treturn max(a, b)\n}\n"

// renamed is syncRules with MergeTitles taking the remote rename.
var renamed = strings.Replace(syncRules, "\treturn local\n", "\treturn remote\n", 1)

// renameTest is a test that calls MergeTitles.
const renameTest = "package adder\n\nimport \"testing\"\n\nfunc TestRemoteRenameWins(t *testing.T) {\n\tif MergeTitles(\"a\", \"b\") != \"b\" {\n\t\tt.Fatal(\"lost the rename\")\n\t}\n}\n"

// swiftMerger is a Swift merge rule, which opens on line 2.
const swiftMerger = "struct ItemMerger {\n    static func merge(_ a: String, _ b: String) -> String {\n        a\n    }\n}\n"

// branched commits given on main, then files on a branch off it, and runs
// the check there.
func branched(t *testing.T, given, files map[string]string) (string, int) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), given))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, files, "fix(sync): take the remote rename")
	return acceptance.Fitness(t, repo, nil, "rule-change-has-tests")
}

// untested is the failure for rule at file and line.
func untested(file, line, rule string) string {
	return file + ":" + line + ": rule `" + rule + "` changed, but no test this branch adds or changes calls it; add or change a unit test that calls `" + rule + "`"
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a changed rule no test names fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code := branched(t, map[string]string{"sync.go": syncRules}, map[string]string{"sync.go": renamed})
		acceptance.Sees(t, out, code, 1, untested("sync.go", "4", "MergeTitles"))
	})
	t.Run("0001.1.2 a changed rule a new test calls passes", func(t *testing.T) {
		t.Parallel()
		out, code := branched(t, map[string]string{"sync.go": syncRules}, map[string]string{"sync.go": renamed, "sync_test.go": renameTest})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a file named for merging is judged", func(t *testing.T) {
		t.Parallel()
		const file = "Sources/Store/ItemMerger.swift"
		out, code := branched(t, map[string]string{file: swiftMerger}, map[string]string{file: strings.Replace(swiftMerger, "        a\n", "        b\n", 1)})
		acceptance.Sees(t, out, code, 1, untested(file, "2", "merge"))
	})
	t.Run("0001.2.2 a function in another file passes", func(t *testing.T) {
		t.Parallel()
		adder := acceptance.GoRepo()["adder.go"]
		out, code := branched(t, nil, map[string]string{"adder.go": strings.Replace(adder, "a + b", "b + a", 1)})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.3 a file whose name only ends in sync passes", func(t *testing.T) {
		t.Parallel()
		out, code := branched(t, map[string]string{"async_loader.go": syncRules}, map[string]string{"async_loader.go": renamed})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3 a file the repo lists is judged", func(t *testing.T) {
		t.Parallel()
		rc := `{"ruleChangeHasTests": {"files": ["^store/"]}}` + "\n"
		out, code := branched(t, map[string]string{".fitnessrc.json": rc, "store/items.go": syncRules}, map[string]string{"store/items.go": renamed})
		acceptance.Sees(t, out, code, 1, untested("store/items.go", "4", "MergeTitles"))
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 only the changed rule of two is named", func(t *testing.T) {
		t.Parallel()
		out, code := branched(t, map[string]string{"sync.go": syncRules}, map[string]string{"sync.go": renamed})
		acceptance.Sees(t, out, code, 1, "rule `MergeTitles` changed")
		if strings.Contains(out, "KeepNewest") {
			t.Errorf("the check named a rule the branch left alone:\n%s", out)
		}
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a staged test that calls the rule passes the commit hook", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{"sync.go": syncRules}))
		acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
		acceptance.Commit(t, repo, map[string]string{"sync.go": renamed}, "fix(sync): take the remote rename")
		acceptance.Write(t, repo, map[string]string{"sync_test.go": renameTest})
		acceptance.Git(t, repo, "add", "sync_test.go")
		out, code := acceptance.Fitness(t, repo, []string{"FITNESS_INTERNAL_HOOK=pre-commit"}, "rule-change-has-tests")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	t.Run("0001.6 a changed line between rules passes", func(t *testing.T) {
		t.Parallel()
		between := strings.Replace(syncRules, "keeps the newer of two edits", "keeps the later of two edits", 1)
		out, code := branched(t, map[string]string{"sync.go": syncRules}, map[string]string{"sync.go": between})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_7(t *testing.T) {
	t.Parallel()
	t.Run("0001.7 an empty list of rule files passes", func(t *testing.T) {
		t.Parallel()
		rc := `{"ruleChangeHasTests": {"files": []}}` + "\n"
		out, code := branched(t, map[string]string{".fitnessrc.json": rc, "sync.go": syncRules}, map[string]string{"sync.go": renamed})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}
