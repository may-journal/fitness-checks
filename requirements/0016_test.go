package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/clonedetect"
)

// bumpGo answers `go list -m` with v1.81.1 and logs `go get`, so the bump needs no network.
const bumpGo = "#!/bin/sh\nprintf 'go %s\\n' \"$*\" >> \"$CALLS\"\n[ \"$1\" = list ] && echo v1.81.1\nexit 0\n"

// bumpGh logs each call and stands in for a repo with one older and one newer
// bump PR. It holds the branch only when $LEFT is set.
const bumpGh = "#!/bin/sh\nprintf 'gh %s\\n' \"$*\" >> \"$CALLS\"\n" +
	"case \"$*\" in\n*--search\\ head:*) printf '5 deps/fitness-runner-v1.85.0\\n6 deps/fitness-runner-v1.95.0\\n' ;;\n" +
	"\"api repos/acme/checks/branches/\"*) [ -n \"$LEFT\" ] || exit 1 ;;\n\"issue create\"*) echo https://github.com/acme/checks/issues/7 ;;\nesac\nexit 0\n"

// bump returns the calls bumpRepo's run made.
func bump(t *testing.T, version string, env ...string) string {
	t.Helper()
	calls, _ := bumpRepo(t, version, env...)
	return calls
}

// bumpRepo runs a copy of scripts/engine-bump.sh in a scratch repo with VERSION set, and returns the calls it made and the repo.
// LEFT in env, when set, leaves the branch behind from a failed run.
func bumpRepo(t *testing.T, version string, env ...string) (string, string) {
	t.Helper()
	repo, bin := t.TempDir(), t.TempDir()
	calls := filepath.Join(bin, "calls.log")
	script, err := os.ReadFile(filepath.Join("..", "scripts", "engine-bump.sh"))
	mustDo(t, err)
	mustDo(t, os.MkdirAll(filepath.Join(repo, "scripts"), 0o755))
	mustDo(t, os.MkdirAll(filepath.Join(repo, "changelog"), 0o755))
	mustDo(t, os.WriteFile(filepath.Join(repo, "scripts", "engine-bump.sh"), script, 0o755))
	mustDo(t, os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module acme\n"), 0o644))
	mustDo(t, os.WriteFile(filepath.Join(repo, "go.sum"), nil, 0o644))
	mustDo(t, os.WriteFile(filepath.Join(bin, "go"), []byte(bumpGo), 0o755))
	mustDo(t, os.WriteFile(filepath.Join(bin, "gh"), []byte(bumpGh), 0o755))
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "start"}} {
		git := exec.Command("git", args...)
		git.Dir = repo
		out, err := git.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	cmd := exec.Command(filepath.Join(repo, "scripts", "engine-bump.sh"))
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CALLS="+calls, "VERSION="+version, "GITHUB_REPOSITORY=acme/checks", "LEFT=")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("engine-bump.sh: %v\n%s", err, out)
	}
	// A run that stops before any call leaves no log.
	got, err := os.ReadFile(calls)
	if !os.IsNotExist(err) {
		mustDo(t, err)
	}
	return string(got), repo
}

// bumpEntry is the changelog entry a bump to version writes, as duplicate-code reads it.
func bumpEntry(t *testing.T, version string) clonedetect.File {
	t.Helper()
	_, repo := bumpRepo(t, version)
	entries, err := filepath.Glob(filepath.Join(repo, "changelog", "*-bump-fitness-runner.md"))
	mustDo(t, err)
	if len(entries) != 1 {
		t.Fatalf("the bump to %s wrote entries %v, want one", version, entries)
	}
	text, err := os.ReadFile(entries[0])
	mustDo(t, err)
	return clonedetect.File{Path: version, Tokens: clonedetect.Lex(string(text)), Lines: clonedetect.CountLines(string(text))}
}

func Test0016_1(t *testing.T) {
	t.Parallel()
	holdsAll(t, "the bump's calls", bump(t, "1.90.0"), "go get github.com/may-journal/fitness-runner/go@v1.90.0",
		"gh api repos/acme/checks/git/refs -f ref=refs/heads/deps/fitness-runner-v1.90.0", "gh api graphql --input -",
		"gh issue create --repo acme/checks --title Bump fitness-runner", "gh pr create --repo acme/checks --base main --head deps/fitness-runner-v1.90.0",
		"Closes #7. fitness-runner sent `fitness-runner-released` for v1.90.0", "gh pr close 5 --repo acme/checks --delete-branch")
	if calls := bump(t, "1.90.0"); strings.Contains(calls, "gh pr close 6") || strings.Contains(calls, "DELETE") {
		t.Errorf("want the newer bump pull request kept and no branch deleted, got:\n%s", calls)
	}
	text, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "engine-bump.yml"))
	mustDo(t, err)
	holdsAll(t, "engine-bump.yml", string(text), "repository_dispatch:\n    types: [fitness-runner-released]", "run: scripts/engine-bump.sh")
	if _, err := os.Stat(filepath.Join("..", ".github", "dependabot.yml")); !os.IsNotExist(err) {
		t.Errorf("want no .github/dependabot.yml, got %v", err)
	}
}

// holdsAll fails t for each of want that text, named what, does not hold.
func holdsAll(t *testing.T, what, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s does not hold %q:\n%s", what, w, text)
		}
	}
}

func Test0016_2(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"1.81.1", "1.70.0", "1.90.0-rc.1"} {
		if calls := bump(t, version); strings.Contains(calls, "gh ") || strings.Contains(calls, "go get") {
			t.Errorf("release %s: want no branch or pull request, got:\n%s", version, calls)
		}
	}
}

func Test0016_3(t *testing.T) {
	t.Parallel()
	holdsAll(t, "the bump's calls", bump(t, "1.90.0", "LEFT=1"), "gh api -X DELETE repos/acme/checks/git/refs/heads/deps/fitness-runner-v1.90.0",
		"gh api repos/acme/checks/git/refs -f ref=refs/heads/deps/fitness-runner-v1.90.0", "gh pr create --repo acme/checks")
}

func Test0016_4(t *testing.T) {
	t.Parallel()
	entries := []clonedetect.File{bumpEntry(t, "1.90.0"), bumpEntry(t, "1.91.0")}
	if stats := clonedetect.Detect(entries, clonedetect.Options{MinLines: 5, MinTokens: 50}); stats.DuplicatedLines != 0 {
		t.Errorf("two bumps' entries share %d duplicated lines, want none", stats.DuplicatedLines)
	}
}
