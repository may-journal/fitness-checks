package requirements

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// bundleProgram stands in for the program `fitness bundle` builds. Its
// `check <name>` answers like the sample's own program, while FAKE_SILENT names
// a check that crashes and FAKE_DRIFT one that describes other files.
const bundleProgram = `#!/bin/sh
check="$2"
files='\\.txt$'
[ "$check" = gamma ] && files='\\.md$'
[ "$check" = "${FAKE_DRIFT:-}" ] && files='\\.go$'
for arg; do
  [ "$arg" = --describe ] && { printf '{"name":"%s","scope":"files","files":"%s"}\n' "$check" "$files"; exit 0; }
done
[ "$check" = "${FAKE_SILENT:-}" ] && exit 2
echo '{"ok":true,"errors":[],"filesChecked":0}'
`

// bundleGo answers fitness bundle with bundleProgram in an archive and
// checksum per platform, and hands every other go command to the real go.
const bundleGo = `#!/bin/sh
case "$1 $2" in
"run github.com/may-journal/fitness-runner/go/cmd/fitness@"*)
  printf 'go %s\n' "$*" >> "$CALLS"
  while [ $# -gt 0 ]; do
    case "$1" in
    --version) version="$2" ;;
    --out) out="$2" ;;
    esac
    shift
  done
  work="$(mktemp -d)"
  cp "$FAKE_PROGRAM" "$work/fitness-bundle"
  for platform in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
    archive="fitness-bundle-$version-$platform.tar"
    tar -C "$work" -cf "$out/$archive" fitness-bundle
    (cd "$out" && shasum -a 256 "$archive" > "$archive.sha256")
  done
  exit 0
  ;;
esac
exec "$REAL_GO" "$@"
`

// bundleGh logs each call and finds no earlier draft or index. It serves the
// release of bundle 2.0.0 from FAKE_RELEASE, and refuses any other.
const bundleGh = `#!/bin/sh
printf 'gh %s\n' "$*" >> "$CALLS"
case "$1 $2" in
"release view") exit 1 ;;
"api "*/releases/tags/fitness-bundle-v2.0.0) cat "$FAKE_RELEASE" ;;
"api "*) exit 1 ;;
esac
exit 0
`

// bundleRun runs this checkout's script name in clone with go and gh
// standing in for the bundle command and GitHub. It returns what the script
// printed, the calls it made and its error.
func bundleRun(t *testing.T, clone, name string, env []string, args ...string) (string, string, error) {
	t.Helper()
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls.log")
	real, err := exec.LookPath("go")
	mustDo(t, err)
	for file, text := range map[string]string{"go": bundleGo, "gh": bundleGh, "program": bundleProgram} {
		mustDo(t, os.WriteFile(filepath.Join(bin, file), []byte(text), 0o755))
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", name))
	mustDo(t, err)
	cmd := exec.Command(script, args...)
	cmd.Dir = clone
	cmd.Env = append(append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CALLS="+calls, "REAL_GO="+real, "FAKE_PROGRAM="+filepath.Join(bin, "program")), env...)
	out, runErr := cmd.CombinedOutput()
	logged, err := os.ReadFile(calls)
	if !os.IsNotExist(err) {
		mustDo(t, err)
	}
	return string(out), string(logged), runErr
}

// bundlePlan runs release-bundle-plan.sh in clone and returns the tag it plans.
func bundlePlan(t *testing.T, clone string) string {
	t.Helper()
	return strings.TrimSpace(runScript(t, clone, "release-bundle-plan.sh"))
}

// commitAll commits every change in clone with message.
func commitAll(t *testing.T, clone, message string) {
	t.Helper()
	git(t, clone, "add", "-A")
	git(t, clone, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", message)
}

func Test0018_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"first bundle is 1.0.0", func(t *testing.T) {
			t.Parallel()
			if got := bundlePlan(t, sampleCopy(t)); got != "fitness-bundle-v1.0.0" {
				t.Errorf("first bundle = %q, want fitness-bundle-v1.0.0", got)
			}
		}},
		{"bundle takes its checks' largest change", func(t *testing.T) {
			t.Parallel()
			clone := sampleCopy(t)
			git(t, clone, "tag", "fitness-bundle-v1.0.0")
			for _, step := range []struct{ tag, want string }{
				{"fitness-check-alpha-v1.0.1", "fitness-bundle-v1.0.1"},
				{"fitness-check-beta-v1.1.0", "fitness-bundle-v1.1.0"},
				{"fitness-check-gamma-v2.0.0", "fitness-bundle-v2.0.0"},
			} {
				commitAll(t, clone, "fix: "+step.tag)
				git(t, clone, "tag", step.tag)
				if got := bundlePlan(t, clone); got != step.want {
					t.Errorf("after %s the bundle = %q, want %q", step.tag, got, step.want)
				}
			}
		}},
		{"added check is minor and removed check major", func(t *testing.T) {
			t.Parallel()
			clone := sampleCopy(t)
			git(t, clone, "tag", "fitness-bundle-v1.0.0")
			mustDo(t, writeTree(clone, map[string]string{"cmd/fitness-check-delta/main.go": "package main\n\nfunc main() {}\n"}))
			commitAll(t, clone, "feat: add delta")
			git(t, clone, "tag", "fitness-check-delta-v1.0.0")
			if got := bundlePlan(t, clone); got != "fitness-bundle-v1.1.0" {
				t.Errorf("an added check plans %q, want fitness-bundle-v1.1.0", got)
			}
			git(t, clone, "tag", "fitness-bundle-v1.1.0")
			git(t, clone, "rm", "-rq", "cmd/fitness-check-gamma")
			commitAll(t, clone, "feat!: remove gamma")
			if got := bundlePlan(t, clone); got != "fitness-bundle-v2.0.0" {
				t.Errorf("a removed check plans %q, want fitness-bundle-v2.0.0", got)
			}
		}},
		{"unchanged checks plan no bundle", func(t *testing.T) {
			t.Parallel()
			clone := sampleCopy(t)
			git(t, clone, "tag", "fitness-bundle-v1.0.0")
			commitAll(t, clone, "docs: change nothing a check releases")
			if got := bundlePlan(t, clone); got != "" {
				t.Errorf("unchanged checks plan %q, want no bundle", got)
			}
		}},
	})
}

func Test0018_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"archive and checksum per platform plus check versions", func(t *testing.T) {
			t.Parallel()
			clone := sampleCopy(t)
			remoteOf(t, clone)
			tag := "fitness-bundle-v1.0.0"
			out, calls, err := bundleRun(t, clone, "release-bundle-publish.sh", nil, tag)
			if err != nil {
				t.Fatalf("release-bundle-publish.sh: %v\n%s", err, out)
			}
			dir := filepath.Join(clone, "out", "release", tag)
			wantArchives(t, dir, tag)
			var held map[string]any
			text, err := os.ReadFile(filepath.Join(dir, tag+".checks.json"))
			mustDo(t, err)
			mustDo(t, json.Unmarshal(text, &held))
			want := map[string]any{"checks": map[string]any{"alpha": "1.0.0", "beta": "1.0.0", "gamma": "1.0.0"}}
			if !reflect.DeepEqual(held, want) {
				t.Errorf("%s.checks.json = %v, want %v", tag, held, want)
			}
			holdsAll(t, "the publish calls", calls, "/go/cmd/fitness@v", "bundle --version v1.0.0 --module . --out",
				"gh release create "+tag)
		}},
		{"unreleased check stops the bundle", func(t *testing.T) {
			t.Parallel()
			clone := sampleCopy(t)
			git(t, clone, "tag", "-d", "fitness-check-gamma-v1.0.0")
			out, calls, err := bundleRun(t, clone, "release-bundle-publish.sh", nil, "fitness-bundle-v1.0.0")
			if err == nil || !strings.Contains(out, "no release yet for: gamma") || strings.Contains(calls, "release create") {
				t.Errorf("run = %v with %q and calls %q, want an error naming gamma and no release", err, out, calls)
			}
		}},
	})
}

// wantArchives fails t for each platform's archive or SHA-256 file of the
// bundle tag that dir lacks.
func wantArchives(t *testing.T, dir, tag string) {
	t.Helper()
	for _, platform := range []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64"} {
		for _, suffix := range []string{".tar", ".tar.sha256"} {
			if _, err := os.Stat(filepath.Join(dir, tag+"-"+platform+suffix)); err != nil {
				t.Errorf("the bundle lacks %s%s: %v", platform, suffix, err)
			}
		}
	}
}

// builtBundle builds the sample's bundle with the stand-in bundle command and
// returns the clone and the folder holding it.
func builtBundle(t *testing.T, tag string) (string, string) {
	t.Helper()
	clone := sampleCopy(t)
	out := filepath.Join(clone, "out", "bundle")
	if printed, _, err := bundleRun(t, clone, "release-bundle-build.sh", nil, tag, out); err != nil {
		t.Fatalf("release-bundle-build.sh: %v\n%s", err, printed)
	}
	return clone, out
}

func Test0018_3(t *testing.T) {
	t.Parallel()
	tag := "fitness-bundle-v1.0.0"
	runCases(t, []edgeCase{
		{"every check answers like its own program", func(t *testing.T) {
			t.Parallel()
			clone, out := builtBundle(t, tag)
			printed, calls, err := bundleRun(t, clone, "release-bundle-smoke.sh", nil, tag, out)
			if err != nil || !strings.Contains(printed, "runs its 3 checks") {
				t.Errorf("smoke = %v with %q, want all 3 checks proved", err, printed)
			}
			if strings.Contains(calls, "gh ") {
				t.Errorf("the smoke asked GitHub %q, want no call", calls)
			}
		}},
		{"check without a result fails", func(t *testing.T) {
			t.Parallel()
			clone, out := builtBundle(t, tag)
			printed, _, err := bundleRun(t, clone, "release-bundle-smoke.sh", []string{"FAKE_SILENT=beta"}, tag, out)
			if err == nil || !strings.Contains(printed, "beta exited 2 with no result") {
				t.Errorf("smoke = %v with %q, want beta named for its missing result", err, printed)
			}
		}},
		{"describe unlike its own program fails", func(t *testing.T) {
			t.Parallel()
			clone, out := builtBundle(t, tag)
			printed, _, err := bundleRun(t, clone, "release-bundle-smoke.sh", []string{"FAKE_DRIFT=gamma"}, tag, out)
			if err == nil || !strings.Contains(printed, "gamma describes") || strings.Contains(printed, "alpha describes") {
				t.Errorf("smoke = %v with %q, want gamma alone named", err, printed)
			}
		}},
		{"pattern the engine rejects fails", func(t *testing.T) {
			t.Parallel()
			clone, out := builtBundle(t, tag)
			main := filepath.Join(clone, "cmd", "fitness-check-gamma", "main.go")
			text, err := os.ReadFile(main)
			mustDo(t, err)
			mustDo(t, os.WriteFile(main, []byte(strings.Replace(string(text), "md$", "md($", 1)), 0o644))
			printed, _, err := bundleRun(t, clone, "release-bundle-smoke.sh", nil, tag, out)
			if err == nil || !strings.Contains(printed, "describe-patterns: gamma:") {
				t.Errorf("smoke = %v with %q, want gamma's pattern named", err, printed)
			}
		}},
	})
}

// publishedIndex is an index from before checks stopped releasing alone. It
// lists gofmt's own release and the bundle 1.1.0.
const publishedIndex = `{"format":1,"repository":"may-journal/fitness-checks","checks":{"gofmt":{
 "latest":"1.9.0","majors":{"1":"1.9.0"},"versions":{
  "1.9.0":{"tag":"fitness-check-gofmt-v1.9.0","files":"\\.go$","artifacts":{"linux-arm64":{"url":"https://example.test/a.tar","sha256":"aaa"}}}}}},
 "bundle":{"latest":"1.1.0","majors":{"1":"1.1.0"},"versions":{
  "1.1.0":{"tag":"fitness-bundle-v1.1.0","checks":{"gofmt":"1.9.0"},
   "artifacts":{"linux-arm64":{"url":"https://example.test/1.1.0.tar","sha256":"b","size":99}}}}}}`

// bundleIndex is the bundle entry indexRun makes over publishedIndex. It holds
// the newest bundle of each major with its size and check versions.
const bundleIndex = `{"latest":"2.0.0","majors":{"1":"1.1.0","2":"2.0.0"},"versions":{
 "1.1.0":{"tag":"fitness-bundle-v1.1.0","checks":{"gofmt":"1.9.0"},
  "artifacts":{"linux-arm64":{"url":"https://example.test/1.1.0.tar","sha256":"b","size":99}}},
 "2.0.0":{"tag":"fitness-bundle-v2.0.0","checks":{"gofmt":"1.10.0","vet":"1.0.0"},
  "artifacts":{"linux-arm64":{"url":"https://example.test/2.0.0.tar","sha256":"c","size":999}}}}}`

// builtIndex is the part of index.json the cases read.
type builtIndex struct {
	Checks map[string]any `json:"checks"`
	Bundle any            `json:"bundle"`
}

// indexRun runs release-index.sh over the published index in a repo tagged
// with bundles 1.0.0, 1.1.0 and 2.0.0, where GitHub serves 2.0.0 alone. It
// returns the index, what the script printed and its error.
func indexRun(t *testing.T, published string) (builtIndex, string, error) {
	t.Helper()
	clone, dir := sampleCopy(t), t.TempDir()
	for _, version := range []string{"1.0.0", "1.1.0", "2.0.0"} {
		git(t, clone, "tag", "fitness-bundle-v"+version)
	}
	held, release, before := filepath.Join(dir, "checks.json"), filepath.Join(dir, "release.json"), filepath.Join(dir, "published.json")
	mustDo(t, os.WriteFile(held, []byte(`{"checks":{"gofmt":"1.10.0","vet":"1.0.0"}}`), 0o644))
	mustDo(t, os.WriteFile(release, []byte(`{"tag_name":"fitness-bundle-v2.0.0","assets":[
  {"name":"fitness-bundle-v2.0.0-linux-arm64.tar","browser_download_url":"https://example.test/2.0.0.tar","digest":"sha256:c","size":999},
  {"name":"fitness-bundle-v2.0.0-linux-arm64.tar.sha256","browser_download_url":"https://example.test/2.0.0.sha256","digest":"sha256:s","size":1},
  {"name":"fitness-bundle-v2.0.0.checks.json","browser_download_url":"file://`+held+`","digest":"sha256:j","size":30}]}`), 0o644))
	mustDo(t, os.WriteFile(before, []byte(published), 0o644))
	out, _, err := bundleRun(t, clone, "release-index.sh", []string{"FAKE_RELEASE=" + release}, before)
	var index builtIndex
	if err == nil {
		mustDo(t, json.Unmarshal([]byte(out), &index))
	}
	return index, out, err
}

func Test0018_4(t *testing.T) {
	t.Parallel()
	before := filepath.Join(t.TempDir(), "published.json")
	mustDo(t, os.WriteFile(before, []byte(publishedIndex), 0o644))
	if printed, _, err := bundleRun(t, sampleCopy(t), "release-index.sh", nil, before); err == nil || !strings.Contains(printed, "no bundle tag") {
		t.Errorf("without tags, run = %v with %q, want an error that keeps the published bundle", err, printed)
	}
	index, out, err := indexRun(t, publishedIndex)
	if err != nil {
		t.Fatalf("release-index.sh: %v\n%s", err, out)
	}
	var want any
	mustDo(t, json.Unmarshal([]byte(bundleIndex), &want))
	if !reflect.DeepEqual(index.Bundle, want) {
		t.Errorf("index bundle = %v, want %v", index.Bundle, want)
	}
}

// wantPushed fails t for each tag that does not mark commit in the remote.
func wantPushed(t *testing.T, bare, commit string, tags []string) {
	t.Helper()
	for _, tag := range tags {
		if got := tagCommit(bare, tag); got != commit {
			t.Errorf("GitHub's %s marks %q, want %q", tag, got, commit)
		}
	}
}

// wantFewRequests fails t unless the logged gh calls release the bundle alone
// in under 50 API requests. Each call is one, and so is each file it uploads.
func wantFewRequests(t *testing.T, calls string) {
	t.Helper()
	if strings.Contains(calls, "gh release create fitness-check-") {
		t.Errorf("a check published a release of its own: %s", calls)
	}
	files := strings.Count(calls, " out/release/fitness-bundle-v1.0.1/")
	if files != 9 || files+strings.Count(calls, "gh ") >= 50 {
		t.Errorf("the bundle uploads %d files, want its 9 in under 50 requests: %s", files, calls)
	}
}

func Test0018_5(t *testing.T) {
	t.Parallel()
	tag := "fitness-bundle-v1.0.1"
	// fixed is the sample after a fix to every check, tagged as the workflow tags it.
	fixed := func(t *testing.T) string {
		t.Helper()
		clone := releaseClone(t, "build(deps): change go.mod", true, "go.mod")
		git(t, clone, "tag", "fitness-bundle-v1.0.0", "HEAD~1")
		runScript(t, clone, "release-tag.sh")
		return clone
	}
	runCases(t, []edgeCase{
		{"one push carries every check tag", func(t *testing.T) {
			t.Parallel()
			clone := fixed(t)
			bare := remoteOf(t, clone)
			if got := bundlePlan(t, clone); got != tag {
				t.Fatalf("bundle = %q, want %q", got, tag)
			}
			out, calls, err := bundleRun(t, clone, "release-bundle-publish.sh", nil, tag)
			if err != nil {
				t.Fatalf("release-bundle-publish.sh: %v\n%s", err, out)
			}
			wantPushed(t, bare, gitOut(t, clone, "rev-parse", "HEAD"), tagsFor(t, clone, "1.0.1"))
			wantFewRequests(t, calls)
		}},
		{"refused push publishes nothing", func(t *testing.T) {
			t.Parallel()
			clone := fixed(t)
			git(t, clone, "remote", "add", "origin", filepath.Join(t.TempDir(), "missing.git"))
			out, calls, err := bundleRun(t, clone, "release-bundle-publish.sh", nil, tag)
			if err == nil || strings.Contains(calls, "gh release") {
				t.Errorf("run = %v with %q and calls %q, want a failure before any release", err, out, calls)
			}
		}},
		{"workflow tags checks before the bundle", func(t *testing.T) {
			t.Parallel()
			text, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "release.yml"))
			mustDo(t, err)
			workflow, last := string(text), -1
			for _, script := range []string{"release-tag.sh", "release-bundle-plan.sh", `release-bundle-publish.sh "$TAG"`, "release-index-publish.sh"} {
				at := strings.Index(workflow, "scripts/"+script)
				if at <= last {
					t.Errorf("release.yml runs %s at %d, want it after %d", script, at, last)
				}
				last = at
			}
			if strings.Contains(workflow, "matrix:") {
				t.Error("release.yml runs a job per check, whose requests grow with the checks")
			}
		}},
	})
}

// attestGh logs each call, writes the attestation it is asked to download, and
// refuses to verify the file FAKE_UNATTESTED names. FAKE_CRASH names a file
// whose verification kills the process that asked for it.
const attestGh = `#!/bin/sh
printf 'gh %s\n' "$*" >> "$CALLS"
case "$1 $2" in
"attestation download") echo attestation > held.jsonl ;;
"attestation verify")
  if [ "$(basename "$3")" = "${FAKE_UNATTESTED:-}" ]; then
    echo "no attestations found for subject" >&2
    exit 1
  fi
  [ "$(basename "$3")" != "${FAKE_CRASH:-}" ] || kill -9 "$PPID"
  ;;
esac
exit 0
`

// attestServer serves every release file, logs each path to calls and returns its address.
// In env, FAKE_MISSING names a file it never finds, and FAKE_FLAKY one it misses once.
func attestServer(t *testing.T, calls string, env []string) string {
	t.Helper()
	log, err := os.OpenFile(calls, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustDo(t, err)
	t.Cleanup(func() { log.Close() })
	var asked sync.Map
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(log, "download %s\n", r.URL.Path)
		name := filepath.Base(r.URL.Path)
		_, again := asked.LoadOrStore(name, true)
		if slices.Contains(env, "FAKE_MISSING="+name) || !again && slices.Contains(env, "FAKE_FLAKY="+name) {
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// attestRun runs release-verify-attested.sh on archives in a temporary folder
// with gh and a server standing in for GitHub. It returns what the script printed,
// the calls it made and its error.
func attestRun(t *testing.T, env []string, archives ...string) (string, string, error) {
	t.Helper()
	bin, built := t.TempDir(), t.TempDir()
	calls := filepath.Join(bin, "calls.log")
	mustDo(t, os.WriteFile(filepath.Join(bin, "gh"), []byte(attestGh), 0o755))
	var args []string
	for _, name := range archives {
		path := filepath.Join(built, name)
		mustDo(t, os.WriteFile(path, []byte("built\n"), 0o644))
		args = append(args, path)
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "release-verify-attested.sh"))
	mustDo(t, err)
	cmd := exec.Command(script, append(args, filepath.Join(built, "*.tar.gz"))...)
	cmd.Env = append(append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CALLS="+calls, "GITHUB_REPOSITORY=acme/checks", "GITHUB_SERVER_URL="+attestServer(t, calls, env)), env...)
	out, runErr := cmd.CombinedOutput()
	logged, err := os.ReadFile(calls)
	if !os.IsNotExist(err) {
		mustDo(t, err)
	}
	return string(out), string(logged), runErr
}

// badArchiveFails runs archives with env, which makes one of them bad. The run
// must fail, print says and name at most want unverified archives.
func badArchiveFails(t *testing.T, env, says string, want int, archives []string) {
	t.Helper()
	out, _, err := attestRun(t, []string{env}, archives...)
	if err == nil || strings.Contains(out, "attested all") {
		t.Errorf("%s: run = %v with %q, want a failure", env, err, out)
	}
	holdsAll(t, "the output with "+env, out, says)
	if named := strings.Count(out, "not verified: "); named < 1 || named > want {
		t.Errorf("%s: the run names %d unverified archives in %q, want 1 to %d", env, named, out, want)
	}
}

func Test0018_6(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"the release workflow's jobs", func(t *testing.T) {
			t.Parallel()
			text, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "release.yml"))
			mustDo(t, err)
			workflow := string(text)
			_, attest, _ := strings.Cut(workflow, "\n  attest:\n")
			holdsAll(t, "the attest job", attest, "needs: release\n", "      attestations: write\n", "      id-token: write\n",
				"uses: actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8 # v4.2.2", "subject-path: out/attest/*.tar\n",
				"run: scripts/release-verify-attested.sh out/attest/*.tar\n")
			holdsAll(t, "release.yml", workflow, "name: attest-${{ steps.bundle.outputs.tag }}")
			if strings.Count(workflow, "id-token:") != 1 || strings.Count(workflow, "attestations: write") != 1 {
				t.Errorf("only the attest job may sign, but release.yml grants id-token %d times and attestations: write %d times", strings.Count(workflow, "id-token:"), strings.Count(workflow, "attestations: write"))
			}
		}},
		{"published archives GitHub proves", func(t *testing.T) {
			t.Parallel()
			out, calls, err := attestRun(t, nil, "fitness-bundle-v1.2.0-linux-arm64.tar", "fitness-check-gofmt-v1.4.0-darwin-arm64.tar")
			if err != nil {
				t.Fatalf("release-verify-attested.sh: %v\n%s", err, out)
			}
			holdsAll(t, "the verify calls", calls,
				"download /acme/checks/releases/download/fitness-bundle-v1.2.0/fitness-bundle-v1.2.0-linux-arm64.tar\n",
				"download /acme/checks/releases/download/fitness-check-gofmt-v1.4.0/fitness-check-gofmt-v1.4.0-darwin-arm64.tar\n",
				"fitness-bundle-v1.2.0-linux-arm64.tar --repo acme/checks --signer-workflow acme/checks/.github/workflows/release.yml")
			holdsAll(t, "the output", out, "verified 1 of 2,", "verified 2 of 2,", "attested all 2 published archives")
			if downloads := strings.Count(calls, "gh attestation download"); downloads != 1 {
				t.Errorf("the run asked GitHub for the attestation %d times, want once however many archives it names", downloads)
			}
		}},
		{"a download that fails once", func(t *testing.T) {
			t.Parallel()
			flaky := "fitness-check-gofmt-v1.4.0-darwin-arm64.tar"
			out, calls, err := attestRun(t, []string{"FAKE_FLAKY=" + flaky}, "fitness-bundle-v1.2.0-linux-arm64.tar", flaky)
			if err != nil || !strings.Contains(out, "attested all 2 published archives") {
				t.Errorf("run = %v with %q, want both archives verified", err, out)
			}
			if asked := strings.Count(calls, "/"+flaky+"\n"); asked != 2 {
				t.Errorf("the run asked for %s %d times, want once more after the failure", flaky, asked)
			}
		}},
		{"one bad archive among many", func(t *testing.T) {
			t.Parallel()
			var archives []string
			for i := range 40 {
				archives = append(archives, fmt.Sprintf("fitness-check-gofmt-v1.%d.0-linux-arm64.tar", i))
			}
			bad := archives[17]
			badArchiveFails(t, "FAKE_UNATTESTED="+bad, "release workflow attested published "+bad, 1, archives)
			badArchiveFails(t, "FAKE_MISSING="+bad, "cannot download published "+bad, 1, archives)
			// xargs stops at a killed worker, so the archives after it go unverified and are named too.
			badArchiveFails(t, "FAKE_CRASH="+bad, "not verified: "+bad+"\n", 40, archives)
		}},
		{"a published bundle GitHub cannot prove", func(t *testing.T) {
			t.Parallel()
			out, _, err := attestRun(t, []string{"FAKE_UNATTESTED=fitness-bundle-v1.2.0-linux-arm64.tar"}, "fitness-bundle-v1.2.0-linux-arm64.tar")
			if err == nil || !strings.Contains(out, "cannot prove acme/checks's release workflow attested published fitness-bundle-v1.2.0-linux-arm64.tar") {
				t.Errorf("run = %v with %q, want a failure naming the bundle", err, out)
			}
		}},
	})
}
