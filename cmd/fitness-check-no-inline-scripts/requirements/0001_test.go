// Package requirements proves the no-inline-scripts check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo, piping a Bash command as the
// runner gives it.
package requirements

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// nextStep is the step every inline-code failure names.
const nextStep = "Inline scripts vanish and nobody can review them. Save this as scripts/<name> with a usage comment, commit it, then run it."

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("inline code fails with why plus the next step", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", nil)
		fails(t, repo, []string{"inline code", nextStep},
			"python3 - <<'EOF'\nprint(1)\nEOF\n",
			"python -c 'print(1)'",
			"/usr/bin/python3.12 -Bc 'print(1)'",
			"node -e 'console.log(1)'",
			"ruby -e 'puts 1'",
			"perl -ne 'print' notes.md",
			"bash <<'EOF'\necho hi\nEOF\n",
			"cat notes.md | python3",
			"cd sub && env X=1 timeout 5 node --eval 'console.log(1)'",
			"bash -c \"python3 -c 'print(1)'\"",
			"php -r 'echo 1;'",
			"perl -i -pe 's/a/b/' notes.md",
			"python3 -v -c 'print(1)'",
			"ruby -v -e 'puts 1'",
			"node --import tsx -e 'console.log(1)'",
			"dash -c \"python3 -c 'print(1)'\"",
			"if python3 -c 'print(1)'; then echo ok; fi",
			"bash -o pipefail -c \"python3 -c 'print(1)'\"",
			"/usr/bin/env python3 -c 'print(1)'",
		)
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("a script outside scripts/ fails naming the file", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", nil)
		fails(t, repo, []string{"outside scripts/", "Save this as scripts/"},
			"cat > /tmp/check.py <<'EOF'\nprint(1)\nEOF\n",
			"cat <<'EOF' >/tmp/run.sh\necho hi\nEOF\n",
			"echo 'console.log(1)' > tools/x.js",
			"tee -a ~/go.sh <<< 'echo hi'",
			"cat > /tmp/hello <<'EOF'\n#!/bin/sh\necho hi\nEOF\n",
			"printf x > \"$TMPDIR/a.py\"",
			"echo 'print(1)'>/tmp/x.py",
		)
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("checked-in scripts, modules, versions and data pass", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", nil)
		passes(t, repo,
			"python3 scripts/report.py --since 7d",
			"cat data.json | python3 -m json.tool",
			"python3 --version",
			"node scripts/build.js",
			"bash scripts/run.sh <<< 'input'",
			"bash -c 'ls -la'",
			"cat > /tmp/body.md <<'EOF'\n# Notes\n\nShort and clean.\nEOF\n",
			"cat <<'EOF' > /tmp/review.json\n{\"event\": \"COMMENT\"}\nEOF\n",
			"cat > scripts/check.sh <<'EOF'\n#!/bin/sh\necho hi\nEOF\n",
			"go test ./... 2>&1 | tee /tmp/test.log",
			"echo ready > /dev/null",
			"grep '>' main.py",
			"git ls-files '*.py' | xargs python3",
			"node -v",
			"ruby -v",
		)
		other := acceptance.Example(t, "happyRepo", nil)
		passes(t, repo, "cd "+other+" && cat > scripts/x.sh <<'EOF'\necho hi\nEOF\n")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("the keys decide which commands count", func(t *testing.T) {
		t.Parallel()
		config := `{"noInlineScripts": {"interpreters": ["python3"], "scriptsDir": "tools", "dataExtensions": [".md", ".py"]}}`
		repo := acceptance.Example(t, "happyRepo", map[string]string{".fitnessrc.json": config + "\n"})
		fails(t, repo, []string{"Save this as tools/<name>"}, "python3 -c 'print(1)'")
		fails(t, repo, []string{"outside tools/", "Save this as tools/run.sh"}, "cat > scripts/run.sh <<'EOF'\necho hi\nEOF\n")
		passes(t, repo,
			"node -e 'console.log(1)'",
			"cat > tools/run.sh <<'EOF'\necho hi\nEOF\n",
			"cat > /tmp/data.py <<'EOF'\nVALUES = [1]\nEOF\n",
		)
	})
	t.Run("a key of the wrong type keeps the defaults", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", map[string]string{".fitnessrc.json": `{"noInlineScripts": {"interpreters": "python3"}}` + "\n"})
		fails(t, repo, []string{"Save this as scripts/<name>"}, "python3 -c 'print(1)'")
	})
}

// fails asserts each command fails, run from repo, with every want.
func fails(t *testing.T, repo string, want []string, commands ...string) {
	t.Helper()
	for _, command := range commands {
		out, code := judge(t, repo, command)
		acceptance.Sees(t, out, code, 1, append([]string{"no-inline-scripts"}, want...)...)
	}
}

// passes asserts each command passes, run from repo.
func passes(t *testing.T, repo string, commands ...string) {
	t.Helper()
	for _, command := range commands {
		out, code := judge(t, repo, command)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	}
}

// judge pipes command, run from repo, to the check as the runner gives a
// Bash command: JSON at its target path.
func judge(t *testing.T, repo, command string) (string, int) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"command": command, "cwd": filepath.Clean(repo)})
	acceptance.MustDo(t, err)
	return acceptance.Piped(t, repo, string(body), nil, "--blob", "-", "--as", ".fitness/targets/bash-command.json", "--checks=no-inline-scripts")
}
