// Package requirements proves the agent-rules-enforced check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo, with GitHub answering saved
// responses.
package requirements

// cspell:ignore mispell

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
	lostPlan = "https://github.com/may-journal/fitness-checks/issues/9"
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
	{Match: []string{"api repos/may-journal/fitness-checks/issues/9"}, Stderr: "gh: Not Found (HTTP 404)\n", Exit: 1},
	{Match: []string{"api repos/may-journal/fitness-checks --jq"}, Stdout: "may-journal/fitness-checks\n"},
	{Match: []string{"api repos/may-journal/private/"}, Stderr: "gh: Not Found (HTTP 404)\n", Exit: 1},
	{Match: []string{"api repos/may-journal/private --jq"}, Stderr: "gh: Not Found (HTTP 404)\n", Exit: 1},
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
	t.Run("0001.1.1 an untagged new rule fails naming the file and line and the next step", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- Never use Release Please."), github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:5: the rule "- Never use Release Please." names no check`,
			"Next: end the line with {check: <name>}")
		out, code = pull(t, given, withLine("- Never use Release Please."), github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:5: the rule "- Never use Release Please." names no check`)
	})
	t.Run("0001.1.2 a rule tagged with a registered check or an open Plan passes", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- Never misspell a word. {check: cspell}"), github)
		acceptance.Sees(t, out, code, 0, passed)
		out, code = staged(t, given, withLine("- Never use cron. {plan: "+openPlan+"}"), github)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.1.3 an unknown check or a closed or missing Plan fails naming the tag", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("- Never use cron. {check: no-cron}"), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: {check: no-cron} names no registered check")
		out, code = staged(t, given, withLine("- Never use cron. {plan: "+shutPlan+"}"), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: {plan: "+shutPlan+"} links a closed Plan")
		out, code = staged(t, given, withLine("- Never use cron. {plan: "+lostPlan+"}"), github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: {plan: "+lostPlan+"} links no Plan GitHub can find")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": agents}
	t.Run("0001.2.1 a typo fix or a deleted rule passes", func(t *testing.T) {
		t.Parallel()
		for _, body := range []string{
			strings.Replace(agents, "Never push to main.", "Never push to main!", 1),
			strings.Replace(agents, "- Keep notes in issues.\n", "", 1),
		} {
			out, code := staged(t, given, map[string]string{"AGENTS.md": body}, nil)
			acceptance.Sees(t, out, code, 0, passed)
		}
		tagged := map[string]string{"AGENTS.md": agents + "- Never misspell a word. {check: cspell}\n"}
		out, code := staged(t, tagged, map[string]string{"AGENTS.md": agents + "- Never mispell any word. {check: cspell}\n"}, github)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.2.2 a line that states no rule or quotes a tag in code needs no tag", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, withLine("The Mac is shared by several agents."), nil)
		acceptance.Sees(t, out, code, 0, passed)
		out, code = staged(t, given, withLine("Rules end with `{check: <name>}` or `{plan: <URL>}`; never leave one bare."), nil)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: the rule", "names no check")
		if strings.Contains(out, "names no registered check") {
			t.Errorf("a tag quoted in code was judged as a tag:\n%s", out)
		}
	})
	t.Run("0001.2.3 a rule under an added glob or in another case fails without a tag while a test folder is not judged", func(t *testing.T) {
		t.Parallel()
		config := map[string]string{".fitnessrc.json": `{"agentRulesEnforced": {"files": ["docs/agents/*.md"]}}` + "\n"}
		out, code := staged(t, config, map[string]string{"docs/agents/rules.md": "# Rules\n\nNever skip a hook.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `docs/agents/rules.md:3: the rule "Never skip a hook." names no check`)
		out, code = staged(t, nil, map[string]string{"skills/ship/SKILL.md": "# Ship\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `skills/ship/SKILL.md:3: the rule "Always sign commits." names no check`)
		out, code = staged(t, nil, map[string]string{"Agents.md": "# Agents\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 1, `Agents.md:3: the rule "Always sign commits." names no check`)
		out, code = staged(t, nil, map[string]string{"tests/examples/demo/AGENTS.md": "# Demo\n\nAlways sign commits.\n"}, nil)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0001.2.4 dropping the tag of a tagged rule fails naming the line", func(t *testing.T) {
		t.Parallel()
		tagged := map[string]string{"AGENTS.md": agents + "- Never misspell a word. {check: cspell}\n"}
		out, code := staged(t, tagged, withLine("- Never misspell a word."), github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:5: the rule "- Never misspell a word." drops the tag it had`)
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": "# Agents\n\n- Never use cron. {plan: " + shutPlan + "}\n"}
	t.Run("0001.3.1 a full scan fails the tag of a closed Plan once even through a symlink", func(t *testing.T) {
		t.Parallel()
		out, code := scanned(t, given, github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:3: {plan: "+shutPlan+"} links a closed Plan")
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": github})
		repo := acceptance.Example(t, "happyRepo", given)
		acceptance.MustDo(t, os.MkdirAll(filepath.Join(repo, "pkg"), 0o755))
		acceptance.MustDo(t, os.Symlink("../AGENTS.md", filepath.Join(repo, "pkg", "AGENTS.md")))
		acceptance.Git(t, repo, "add", "-A")
		acceptance.Git(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "docs(agents): link pkg/AGENTS.md")
		out, code = acceptance.Fitness(t, repo, rp.Env, check)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:3: {plan: "+shutPlan+"} links a closed Plan")
		if strings.Contains(out, "pkg/AGENTS.md:3") {
			t.Errorf("the symlink pkg/AGENTS.md was judged again:\n%s", out)
		}
	})
	t.Run("0001.3.2 GitHub that cannot answer or a Plan in an unreadable repo passes with a note", func(t *testing.T) {
		t.Parallel()
		out, code := scanned(t, given, offline)
		acceptance.Sees(t, out, code, 0, "some tags were not verified")
		out, code = scanned(t, map[string]string{"AGENTS.md": "# Agents\n\n- Never use cron. {plan: https://github.com/may-journal/private/issues/3}\n"}, github)
		acceptance.Sees(t, out, code, 0, "some tags were not verified: cannot read may-journal/private")
	})
}
