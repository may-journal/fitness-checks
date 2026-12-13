# agent-rules-enforced

Fails a change to agent instructions that adds a rule no fitness check enforces. A rule in prose alone drifts, so each names its check, or the open Plan that adds one ([Plan](https://github.com/may-journal/fitness-checks/issues/289)).

## Behavior

[Requirements](docs/requirements)

## CLAUDE.md

A `CLAUDE.md` at any depth, a file or a symlink, fails too: agent instructions live in `AGENTS.md` alone. Claude Code reads `AGENTS.md` when no `CLAUDE.md` is present.

## Tags

A rule line ends with `{check: <name>}`, naming a check in the [release index](../../README.md#release-index) or one this repo builds in `cmd/`. A rule with no check yet ends with `{plan: <URL>}`, linking the open Plan that will add it. A line may hold more than one tag.

A rule line says what an agent must or must not do. It holds a word such as never, always, must, do not, should or avoid. Headings, code blocks, comments and front matter hold no rules.

## Agent Markdown

Agent Markdown is `AGENTS.md`, `GEMINI.md`, `skills/**/SKILL.md`, `llms.txt`, Markdown under `.claude/` and `.cursor/`, and `.github/copilot-instructions.md`, at any depth for the root names. `markdown-allowlist` counts these files as owned by this check.

## Scope

A commit or pull request judges only the lines it adds or changes, so a deleted line passes.

A line that rewords a removed line needs no new tag. It rewords one when at most a fifth of its letters differ.

A full scan judges every tag, so a Plan that closed without its check fails. It reads a symlink, such as `pkg/AGENTS.md` to `AGENTS.md`, once through its target.

## GitHub access

The check reads the release index with `gh release download` and each Plan's state with `gh api`, so it uses `gh`'s login or `GH_TOKEN`. It asks once per check index and once per Plan. When GitHub cannot answer, it never fails a tag it could not see: it notes the tags left unverified.

## Example

```
fitness agent-rules-enforced
```

Run `fitness explain agent-rules-enforced` for what each key does. This sets each key to its default:

```json
{
  "agentRulesEnforced": {
    "files": []
  }
}
```
