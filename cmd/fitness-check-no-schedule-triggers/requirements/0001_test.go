// cspell:ignore renovate gomod

// Package requirements proves the no-schedule-triggers check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// cronMap is a workflow whose `on` map holds `schedule` on line 4.
const cronMap = "name: Nightly\non:\n  push:\n  schedule:\n    - cron: \"23 * * * *\"\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make\n"

// cronList is a workflow whose `on` list holds `schedule` on line 2.
const cronList = "name: Gym\non: [push, schedule]\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make\n"

// manual is a workflow on workflow_dispatch alone, whose comment, string and
// input say schedule.
const manual = "name: Manual\n# no schedule: this runs by hand\non:\n  workflow_dispatch:\n    inputs:\n      schedule:\n        description: \"the schedule to print\"\n" +
	"jobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo schedule\n"

// onEvents is a workflow on events only.
const onEvents = "name: CI\non:\n  pull_request:\n  workflow_run:\n    workflows: [Release]\n    types: [completed]\n  repository_dispatch:\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make\n"

// dependabot is a Dependabot config whose schedule is on line 5.
const dependabot = "version: 2\nupdates:\n  - package-ecosystem: gomod\n    directory: /\n    schedule:\n      interval: daily\n"

// events is the list of triggers every workflow finding names.
const events = "Trigger it on an event instead: `push`, `pull_request`, `workflow_run`, `repository_dispatch`, `release` or `check_run`"

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a schedule under on, as a map or a list and in a template, fails naming file and line", func(t *testing.T) {
		t.Parallel()
		aliased := "x-triggers: &t\n  schedule:\n    - cron: \"0 * * * *\"\non: *t\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make\n"
		out, code := timerCheck(t, map[string]string{".github/workflows/nightly.yml": cronMap,
			"templates/gym/.github/workflows/gym.yaml": cronList, "workflow-templates/sweep.yml": cronList,
			".github/workflows/aliased.yml": aliased})
		acceptance.Sees(t, out, code, 1,
			".github/workflows/nightly.yml:4: `on: schedule` runs this workflow on a timer",
			"templates/gym/.github/workflows/gym.yaml:2: `on: schedule` runs this workflow on a timer",
			"workflow-templates/sweep.yml:2: `on: schedule` runs this workflow on a timer",
			".github/workflows/aliased.yml:2: `on: schedule` runs this workflow on a timer",
			"Nothing runs on a timer", events)
	})
	t.Run("0001.1.2 a schedule in a repo of another org fails with a message naming no org", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", map[string]string{".github/workflows/nightly.yml": cronMap})
		acceptance.Git(t, repo, "remote", "add", "origin", "git@github.com:acme/app.git")
		out, code := acceptance.Fitness(t, repo, []string{"GITHUB_REPOSITORY=acme/app"}, "no-schedule-triggers")
		acceptance.Sees(t, out, code, 1, ".github/workflows/nightly.yml:4: `on: schedule` runs this workflow on a timer", "Nothing runs on a timer")
		if strings.Contains(out, "may-journal") {
			t.Errorf("a finding in another org's repo must name no org:\n%s", out)
		}
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("a Dependabot schedule and a Renovate schedule key fail with what to use instead", func(t *testing.T) {
		t.Parallel()
		renovate := "{\n  \"extends\": [\"config:recommended\"],\n  \"schedule\": [\"before 5am\"]\n}\n"
		json5 := "{\n  // nightly\n  \"automergeSchedule\": [\"before 5am\"],\n}\n"
		out, code := timerCheck(t, map[string]string{".github/dependabot.yml": dependabot, "renovate.json": renovate,
			".github/renovate.json5": json5,
			"package.json":           "{\n  \"name\": \"app\",\n  \"renovate\": {\n    \"schedule\": [\"weekly\"]\n  }\n}\n"})
		acceptance.Sees(t, out, code, 1,
			".github/dependabot.yml:5: `schedule` runs Dependabot on a timer",
			"send `repository_dispatch` to a workflow that bumps it",
			"renovate.json:3: `schedule` runs this bot on a timer", "Remove the key so the bot acts on each change",
			".github/renovate.json5:3: `automergeSchedule` runs this bot on a timer",
			"package.json:4: `schedule` runs this bot on a timer")
		acceptance.AnnotatedAt(t, "no-schedule-triggers", map[string]string{".github/dependabot.yml": dependabot},
			"file=.github/dependabot.yml,line=5")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("event triggers and workflow_dispatch alone pass, as does the word schedule", func(t *testing.T) {
		t.Parallel()
		out, code := timerCheck(t, map[string]string{".github/workflows/manual.yml": manual, ".github/workflows/ci.yml": onEvents})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "no-schedule-triggers", "2")
		if strings.Contains(out, "on a timer") {
			t.Errorf("want no timer found in event-only workflows:\n%s", out)
		}
	})
}

// timerCheck runs no-schedule-triggers on happyRepo with files written over it.
func timerCheck(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "no-schedule-triggers")
}
