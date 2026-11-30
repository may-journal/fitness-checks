package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// The generated views, and the line every one of them starts with.
const (
	fixContainers = acceptance.AcRoot + acceptance.AcContainer
	fixComponents = acceptance.AcRoot + acceptance.AcComponent
	fixMarker     = "<!-- `fitness architecture-components --fix` writes this view from the code; edit only its people, external systems, their arrows and their rows. -->\n"
	fixStale      = " view differs from what the code states; run `fitness architecture-components --fix` to rewrite it"
	fixGroup      = `{"architecture": {"groups": {"Commands": ["src/cmd/*"]}}}` + "\n"
)

// fixRepo is the architecture fixture as a Go module whose service and
// worker commands both import src/store.
func fixRepo() map[string]string {
	cmd := "package main\n\nimport \"example.com/app/src/store\"\n\nfunc main() { store.Save() }\n"
	return with(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
		"go.mod":                  "module example.com/app\n\ngo 1.26\n",
		"src/cmd/service/main.go": cmd,
		"src/cmd/worker/main.go":  cmd,
		"src/store/store.go":      "package store\n\n// Save keeps a record.\nfunc Save() {}\n",
	})
}

// fixed runs the check with --fix in a new repo of files, expects a pass,
// and returns the repo.
func fixed(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := example(t, "happyRepo", files)
	out, code := fitness(t, repo, nil, aoCheck, "--fix")
	sees(t, out, code, 0)
	return repo
}

// read is a file of repo as text.
func read(t *testing.T, repo, file string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(file)))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// holds asserts the file of repo holds every want.
func holds(t *testing.T, repo, file string, want ...string) {
	t.Helper()
	body := read(t, repo, file)
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("%s is missing %q:\n%s", file, w, body)
		}
	}
}

// changed rewrites files in repo, commits them, and runs check there.
func changed(t *testing.T, repo, check string, files map[string]string) (string, int) {
	t.Helper()
	acceptance.Commit(t, repo, files, "feat(app): change it")
	return fitness(t, repo, nil, check)
}

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 --fix writes both views with the marker from the code", func(t *testing.T) {
		t.Parallel()
		repo := fixed(t, fixRepo())
		if !strings.HasPrefix(read(t, repo, fixContainers), fixMarker) || !strings.HasPrefix(read(t, repo, fixComponents), fixMarker) {
			t.Errorf("a written view does not start with the marker")
		}
		holds(t, repo, fixContainers, `Container(service, "2 service", "Go", "src/cmd/service")`, `Container(worker, "3 worker", "Go", "src/cmd/worker")`)
		holds(t, repo, fixComponents, `Container_Boundary(shared, "Shared") {`, `Component(src_store, "3 src/store", "Go", "src/store")`, `Rel(src_cmd_worker, src_store, "B")`,
			"| B | `src/cmd/worker` imports `src/store`. | [src/cmd/worker/main.go](../src/cmd/worker/main.go#L3) proves it. |")
		for _, check := range []string{aoCheck, acceptance.AccCheck, acCheck} {
			out, code := fitness(t, repo, nil, check)
			sees(t, out, code, 0)
		}
	})
	t.Run("0002.1.2 the person, its arrow and their rows are kept", func(t *testing.T) {
		t.Parallel()
		repo := fixed(t, fixRepo())
		holds(t, repo, fixContainers, `Person(user, "1 User")`, `System_Boundary(app, "App") {`, `Rel(user, service, "A")`,
			"| 1 | Same person. | Shared by later checks. |", "| A | Calls it. | Shared by later checks. |")
	})
	t.Run("0002.1.3 a stale view fails naming --fix", func(t *testing.T) {
		t.Parallel()
		repo := fixed(t, fixRepo())
		out, code := changed(t, repo, aoCheck, map[string]string{"src/store/store.go": "package store\n\nimport \"example.com/app/src/text\"\n\n// Save keeps a record.\nfunc Save() { text.Wrap() }\n", "src/text/text.go": "package text\n\n// Wrap wraps.\nfunc Wrap() {}\n"})
		sees(t, out, code, 1, fixComponents+":1: the generated components"+fixStale)
		out, code = changed(t, repo, acceptance.AccCheck, map[string]string{"src/cmd/admin/main.go": "package main\n\nfunc main() {}\n"})
		sees(t, out, code, 1, fixContainers+":1: the generated containers"+fixStale)
	})
	t.Run("0002.1.4 a hand edit to a generated row fails, and to a kept row passes", func(t *testing.T) {
		t.Parallel()
		repo := fixed(t, fixRepo())
		body := read(t, repo, fixComponents)
		out, code := changed(t, repo, aoCheck, map[string]string{fixComponents: strings.Replace(body, "| Holds the code in `src/store`.", "| Keeps records.", 1)})
		sees(t, out, code, 1, fixComponents+":1: the generated components"+fixStale)
		body = read(t, repo, fixContainers)
		out, code = changed(t, repo, acceptance.AccCheck, map[string]string{fixContainers: strings.Replace(body, "| Same person.", "| The one person.", 1)})
		sees(t, out, code, 0)
	})
	t.Run("0002.1.5 a view with no marker keeps today's verdict", func(t *testing.T) {
		t.Parallel()
		out, code := fitness(t, example(t, "happyRepo", fixRepo()), nil, aoCheck)
		sees(t, out, code, 1, "src/cmd/worker/main.go"+aoNoOwner)
	})
	t.Run("0002.1.6 a group draws both commands as one container", func(t *testing.T) {
		t.Parallel()
		files := fixRepo()
		files[".fitnessrc.json"] = fixGroup
		repo := fixed(t, files)
		holds(t, repo, fixContainers, `Container(commands, "2 Commands", "Go", "src/cmd/*")`)
		holds(t, repo, fixComponents, `Container_Boundary(commands, "Commands") {`, `Component(src_store, "2 src/store", "Go", "src/store")`)
		if strings.Contains(read(t, repo, fixComponents), `"Shared"`) {
			t.Errorf("one container's package sits in the shared group")
		}
	})
}
