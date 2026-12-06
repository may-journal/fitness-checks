package requirements

import (
	"os"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a repo with nothing changed passes again without running go test", func(t *testing.T) {
		t.Parallel()
		out, code, runs := goTestTwice(t, goTestModule("", goTestFine))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		acceptance.PassedWith(t, out, "go-test", "1")
		goTestRan(t, runs, 1)
	})
	t.Run("0002.1.2 a change to go.sum, a Go setting, a file the tests read or a Go file is tested again", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-test", acceptance.With(goTestModule("", goTestReads), map[string]string{"testdata/want.txt": "ok"}))
		r.Fitness(t)
		acceptance.Write(t, r.Repo, map[string]string{"go.sum": goTestSum})
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		goTestRan(t, r.Judged("test"), 2)
		acceptance.MustDo(t, os.WriteFile(r.Settings, []byte("GOFLAGS=-mod=mod\n"), 0o644))
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		goTestRan(t, r.Judged("test"), 3)
		acceptance.Write(t, r.Repo, map[string]string{"testdata/want.txt": "no"})
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestReads", "m_test.go:10: read no")
		acceptance.Write(t, r.Repo, goTestModule("", goTestBroken))
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestBroken", "m_test.go:5: boom")
		goTestRan(t, r.Judged("test"), 5)
	})
	t.Run("0002.1.2 a doc a test reads outside testdata is tested again", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-test", acceptance.With(goTestModule("", goTestReadsDoc), map[string]string{goTestDoc: "# Greet\n\nSay hello.\n"}))
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.Write(t, r.Repo, map[string]string{goTestDoc: "# Greet\n\nSay goodbye.\n"})
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestDocSaysHello")
		goTestRan(t, r.Judged("test"), 2)
	})
	t.Run("0002.1.3 a repo that failed is tested again", func(t *testing.T) {
		t.Parallel()
		out, code, runs := goTestTwice(t, goTestModule("", goTestBroken))
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestBroken", "m_test.go:5: boom")
		goTestRan(t, runs, 2)
	})
	t.Run("0002.1.4 a CI run tests every time", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-test", goTestModule("", goTestFine), "CI=true")
		r.Fitness(t)
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		goTestRan(t, r.Judged("test"), 2)
	})
	t.Run("0002.1.5 a run asked to test each time remembers no pass", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-test", goTestModule("", goTestFine), "GOFLAGS=-count=1")
		r.Fitness(t)
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		goTestRan(t, r.Judged("test"), 2)
	})
	t.Run("0002.1.6 an ignored file in testdata is tested again while one no build reads is not", func(t *testing.T) {
		t.Parallel()
		reads := strings.Replace(goTestReads, "want.txt", "local.txt", 1)
		r := acceptance.NewRerun(t, "go-test", acceptance.With(goTestModule("", reads), map[string]string{".gitignore": "testdata/local.txt\nbuild/\n"}))
		acceptance.Write(t, r.Repo, map[string]string{"testdata/local.txt": "ok"})
		r.Fitness(t)
		acceptance.Write(t, r.Repo, map[string]string{"build/out.txt": "built"})
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed · 1 files scanned")
		goTestRan(t, r.Judged("test"), 1)
		acceptance.Write(t, r.Repo, map[string]string{"testdata/local.txt": "no"})
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestReads", "m_test.go:10: read no")
		goTestRan(t, r.Judged("test"), 2)
		e := acceptance.NewRerun(t, "go-test", acceptance.With(goTestModule("", goTestEmbeds), map[string]string{".gitignore": "assets/\n", "m.go": goTestEmbedder}))
		acceptance.Write(t, e.Repo, map[string]string{"assets/local.txt": "ok"})
		e.Fitness(t)
		acceptance.Write(t, e.Repo, map[string]string{"assets/local.txt": "no"})
		out, code = e.Fitness(t)
		acceptance.Sees(t, out, code, 1, "--- FAIL: TestEmbeds", "m_test.go:7: embedded no")
		goTestRan(t, e.Judged("test"), 2)
	})
}

// goTestEmbedder is Go source that embeds assets/local.txt, which the repo
// ignores.
const goTestEmbedder = "package m\n\nimport _ \"embed\"\n\n//go:embed assets/local.txt\nvar Local string\n"

// goTestEmbeds is a test that fails on line 7 unless the embedded file holds
// "ok".
const goTestEmbeds = "func TestEmbeds(t *testing.T) {\n\tif Local != \"ok\" {\n\t\tt.Errorf(\"embedded %s\", Local)\n\t}\n}\n"

// goTestTwice runs go-test twice on a repo holding module. It returns what the
// second run printed, its exit code, and how often go test ran.
func goTestTwice(t *testing.T, module map[string]string) (out string, code, runs int) {
	t.Helper()
	r := acceptance.NewRerun(t, "go-test", module)
	r.Fitness(t)
	out, code = r.Fitness(t)
	return out, code, r.Judged("test")
}

// goTestRan fails the test unless go test ran want times.
func goTestRan(t *testing.T, runs, want int) {
	t.Helper()
	if runs != want {
		t.Errorf("go test ran %d times, want %d", runs, want)
	}
}

// goTestFine is a test that passes.
const goTestFine = "func TestFine(t *testing.T) {}\n"

// goTestReads is a test that fails on line 10 unless testdata/want.txt
// holds "ok". Its import joins the one goTestModule writes.
const goTestReads = "import \"os\"\n\nfunc TestReads(t *testing.T) {\n\tgot, _ := os.ReadFile(\"testdata/want.txt\")\n\tif string(got) != \"ok\" {\n\t\tt.Errorf(\"read %s\", got)\n\t}\n}\n"

// goTestDoc is a requirement doc outside testdata that goTestReadsDoc reads.
const goTestDoc = "docs/requirements/0001-greet.md"

// goTestReadsDoc is a test that fails once goTestDoc no longer says hello.
const goTestReadsDoc = "import (\n\t\"os\"\n\t\"strings\"\n)\n\nfunc TestDocSaysHello(t *testing.T) {\n" +
	"\tdoc, _ := os.ReadFile(\"" + goTestDoc + "\")\n\tif !strings.Contains(string(doc), \"hello\") {\n\t\tt.Errorf(\"the doc says %s\", doc)\n\t}\n}\n"

// cspell:ignore Sgzr

// goTestSum is a go.sum line for a module the test module never imports.
const goTestSum = "github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=\n"
