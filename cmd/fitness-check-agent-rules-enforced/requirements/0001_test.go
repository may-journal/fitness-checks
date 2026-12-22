// Package requirements proves the agent-rules-enforced check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo, with GitHub answering saved
// responses.
package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m, "gh")
}

const (
	check    = "agent-rules-enforced"
	passed   = "All 1 checks passed"
	openPlan = "https://github.com/may-journal/fitness-checks/issues/7"
	shutPlan = "https://github.com/may-journal/fitness-checks/issues/8"
	first    = "Next: build the check that enforces it first, then end the line with {check: <name>}"
)

// agents is an AGENTS.md whose old rules carry no tag, as a repo has before
// the check.
const agents = "# Agents\n\n- Never push to main.\n- Keep notes in issues.\n"

// index is the check index in its index.json format, with cspell's entry in
// full.
const index = `{"format":1,"repository":"may-journal/fitness-checks","checks":{"gofmt":{},"cspell":{` +
	`"latest":"1.2.0","majors":{"1":"1.2.0"},"versions":{"1.2.0":{"tag":"fitness-check-cspell-v1.2.0",` +
	`"files":"\\.(md)$","exclude":"(^|/)vendor/","artifacts":{"linux-arm64":{"url":"https://example.com/a.tar",` +
	`"sha256":"0f3a","gz":{"url":"https://example.com/a.tar.gz","sha256":"9c1d"}}}}}}}}`

// github answers the check index and the state of each Plan.
var github = []acceptance.Response{
	{Match: []string{"release download fitness-check-index"}, Stdout: index},
	{Match: []string{"api repos/may-journal/fitness-checks/issues/7"}, Stdout: "open\n"},
	{Match: []string{"api repos/may-journal/fitness-checks/issues/8"}, Stdout: "closed\n"},
}

// offline is a gh that cannot reach GitHub.
var offline = []acceptance.Response{{Match: []string{""}, Stderr: "dial tcp: lookup api.github.com: no such host\n", Exit: 1}}

// withLine is AGENTS.md with one more line.
func withLine(text string) map[string]string {
	return map[string]string{"AGENTS.md": agents + text + "\n"}
}

// staged stages files over a repo holding given and runs the check, GitHub
// answering saved.
func staged(t *testing.T, given, files map[string]string, saved []acceptance.Response) (string, int) {
	t.Helper()
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": saved})
	repo := acceptance.Example(t, "happyRepo", given)
	acceptance.Write(t, repo, files)
	acceptance.Git(t, repo, "add", "-A")
	return acceptance.Fitness(t, repo, rp.Env, check)
}

// pull commits files on a pull request branch off main in a repo holding
// given and runs the check there, GitHub answering saved.
func pull(t *testing.T, given, files map[string]string, saved []acceptance.Response) (string, int) {
	t.Helper()
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": saved})
	repo := acceptance.Example(t, "happyRepo", given)
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, files, "docs(agents): add a rule")
	return acceptance.Fitness(t, repo, append(rp.Env, acceptance.PullRequestEnv...), check)
}

// scanned runs the check over the whole of a repo holding given.
func scanned(t *testing.T, given map[string]string, saved []acceptance.Response) (string, int) {
	t.Helper()
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": saved})
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", given), rp.Env, check)
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": agents}
	t.Run("0001.1.1 an untagged bullet with no directive word fails naming the line and the next step", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- No Plan or report hands the owner a manual test; automated tests prove the app."), github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:5: the rule "- No Plan or report hands the owner a manual test; automated…" names no check`, first)
	})
	t.Run("0001.1.1 an untagged bullet that gives a condition fails on a pull request", func(t *testing.T) {
		t.Parallel()
		out, code := pull(t, given, withLine("- When a PR's base stays after the PR below it merges, point it at `main`, then rebase."), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: the rule \"- When a PR's base stays", "names no check", first)
	})
	t.Run("0001.1.1 an untagged table row fails", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, map[string]string{"AGENTS.md": table}, map[string]string{"AGENTS.md": table + "| 10 | Tests run on simulators. | Action | Phones stay free. |\n"}, github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:6: the rule "|10|Tests run on simulators.|Action|Phones stay free.|" names no check`, first)
	})
	t.Run("0001.1.1 a rule on a bullet's wrapped line or in a table without outer pipes fails too", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("  Automated tests prove the app."), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:4: the rule", "names no check")
		out, code = staged(t, given, withLine("\nStep | Why\n--- | ---\nTests run on simulators | Phones stay free"), github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:8: the rule "Tests run on simulators|Phones stay free" names no check`)
	})
	t.Run("0001.1.2 an untagged step or paragraph fails only with a directive word", func(t *testing.T) {
		t.Parallel()
		for _, text := range []string{"1. Always sign commits.", "\nAlways sign commits."} {
			out, code := staged(t, given, withLine(text), github)
			acceptance.Sees(t, out, code, 1, `Always sign commits." names no check`, first)
		}
		out, code := staged(t, given, withLine("1. Open the app.\n\nThe Mac is shared by several agents."), github)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.1.3 a rule tagged with a registered check passes", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- Words are spelled right. {check: cspell}"), github)
		acceptance.Sees(t, out, code, 0, passed)
		out, code = staged(t, given, withLine("- Words are spelled right in every\n  file. {check: cspell}"), github)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.1.4 a table header or a line that states no rule needs no tag while a tag quoted in code is none", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("\nThe Mac is shared by several agents.\n\n---\n\n| Required | Why |\n| :-- | --- |\n\n-\n\n```\n- Sign commits.\n```"), nil)
		acceptance.Sees(t, out, code, 0, passed)
		out, code = staged(t, given, withLine("\nRules end with `{check: <name>}`; never leave one bare."), nil)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:6: the rule", "names no check")
		if strings.Contains(out, "names no registered check") {
			t.Errorf("a tag quoted in code was judged as a tag:\n%s", out)
		}
	})
	t.Run("0001.1.5 an unknown check fails naming the tag", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- Never use cron. {check: no-cron}"), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: {check: no-cron} names no registered check")
	})
	t.Run("0001.1.6 a plan tag fails on an added or edited line even while its Plan is open", func(t *testing.T) {
		t.Parallel()
		promise := "AGENTS.md:%: {plan: " + openPlan + "} names a Plan, which enforces nothing yet. Next: build the check first"
		out, code := staged(t, given, withLine("- Never use cron. {plan: "+openPlan+"}"), github)
		acceptance.Sees(t, out, code, 1, strings.Replace(promise, "%", "5", 1))
		out, code = staged(t, given, map[string]string{"AGENTS.md": strings.Replace(agents, "main.", "main. {plan: "+openPlan+"}", 1)}, github)
		acceptance.Sees(t, out, code, 1, strings.Replace(promise, "%", "3", 1))
	})
	t.Run("0001.1.7 a repo of another org reads the index of the checks repo it names", func(t *testing.T) {
		t.Parallel()
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {{Match: []string{"release download fitness-check-index --repo acme/fitness-checks"}, Stdout: index}}})
		repo := acceptance.Example(t, "happyRepo", given)
		acceptance.Write(t, repo, withLine("- Words are spelled right. {check: cspell}"))
		acceptance.Git(t, repo, "add", "-A")
		out, code := acceptance.Fitness(t, repo, append(rp.Env, "GITHUB_REPOSITORY=acme/app", "FITNESS_CHECKS_REPO=acme/fitness-checks"), check)
		acceptance.Sees(t, out, code, 0, passed)
		if calls := rp.Calls("gh"); len(calls) != 1 || !strings.Contains(calls[0], "--repo acme/fitness-checks") {
			t.Errorf("want one index read from acme/fitness-checks, got gh calls %q", calls)
		}
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a rule in any Markdown file of a skill folder fails without a tag", func(t *testing.T) {
		t.Parallel()
		old := map[string]string{"skills/ship/runbooks/device.md": table}
		out, code := staged(t, old, map[string]string{
			"skills/ship/runbooks/device.md": table + "| 10 | Tests run on simulators. | Action | Phones stay free. |\n\n- Simulators are shut down after a run.\n",
			"skills/ship/notes.md":           "# Notes\n\n- Builds land on one phone.\n",
		}, nil)
		acceptance.Sees(t, out, code, 1, "skills/ship/runbooks/device.md:6: the rule", "skills/ship/runbooks/device.md:8: the rule", "skills/ship/notes.md:3: the rule")
	})
	t.Run("0001.2.2 a rule under an added glob or in another case fails without a tag", func(t *testing.T) {
		t.Parallel()
		config := map[string]string{".fitnessrc.json": `{"agentRulesEnforced": {"files": ["docs/agents/*.md"]}}` + "\n"}
		out, code := staged(t, config, map[string]string{"docs/agents/rules.md": "# Rules\n\nNever skip a hook.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `docs/agents/rules.md:3: the rule "Never skip a hook." names no check`)
		out, code = staged(t, nil, map[string]string{"skills/ship/SKILL.md": "# Ship\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `skills/ship/SKILL.md:3: the rule "Always sign commits." names no check`)
		out, code = staged(t, nil, map[string]string{"Agents.md": "# Agents\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `Agents.md:3: the rule "Always sign commits." names no check`)
	})
	t.Run("0001.2.4 an agent file in a test folder is not judged", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, nil, map[string]string{"tests/examples/demo/AGENTS.md": "# Demo\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.2.3 a file renamed into agent Markdown has each rule judged while a renamed agent file passes", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, map[string]string{"notes.md": agents}, map[string]string{"notes.md": "", "skills/ship/SKILL.md": agents}, nil)
		acceptance.Sees(t, out, code, 1, `skills/ship/SKILL.md:3: the rule "- Never push to main." names no check`, "skills/ship/SKILL.md:4: the rule")
		out, code = staged(t, map[string]string{"pkg/AGENTS.md": agents}, map[string]string{"pkg/AGENTS.md": "", "skills/ship/SKILL.md": agents}, nil)
		acceptance.Sees(t, out, code, 0, passed)
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": "# Agents\n\n- Never use cron. {check: no-cron}\n"}
	t.Run("0001.3.1 a full scan passes the plan tag of a closed Plan without asking GitHub", func(t *testing.T) {
		t.Parallel()
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": github})
		repo := acceptance.Example(t, "happyRepo", map[string]string{"AGENTS.md": "# Agents\n\n- Never use cron. {plan: " + shutPlan + "}\n"})
		out, code := acceptance.Fitness(t, repo, rp.Env, check)
		acceptance.Sees(t, out, code, 0, passed)
		if calls := rp.Calls("gh"); len(calls) != 0 {
			t.Errorf("want no GitHub call for a plan tag, got %q", calls)
		}
	})
	t.Run("0001.3.2 a full scan fails an unknown check tag once even through a symlink", func(t *testing.T) {
		t.Parallel()
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": github})
		repo := acceptance.Example(t, "happyRepo", given)
		acceptance.MustDo(t, os.MkdirAll(filepath.Join(repo, "pkg"), 0o755))
		acceptance.MustDo(t, os.Symlink("../AGENTS.md", filepath.Join(repo, "pkg", "AGENTS.md")))
		acceptance.Git(t, repo, "add", "-A")
		acceptance.Git(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "docs(agents): link pkg/AGENTS.md")
		out, code := acceptance.Fitness(t, repo, rp.Env, check)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:3: {check: no-cron} names no registered check")
		if strings.Contains(out, "pkg/AGENTS.md:3") {
			t.Errorf("the symlink pkg/AGENTS.md was judged again:\n%s", out)
		}
	})
	t.Run("0001.3.3 GitHub that cannot answer passes with a note", func(t *testing.T) {
		t.Parallel()
		out, code := scanned(t, given, offline)
		acceptance.Sees(t, out, code, 0, "some tags were not verified")
	})
}
