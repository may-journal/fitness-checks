# no-inline-scripts

Fails a Bash command that runs inline interpreter code or writes a script file outside the repo's `scripts/` folder.

## Behavior

[Requirement 0001](docs/requirements/0001-bash-commands-run-checked-in-scripts.md)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

## Example

```
fitness no-inline-scripts --body-file command.json
echo '{"command": "python3 -c 1", "cwd": "."}' | fitness --blob - --as .fitness/targets/bash-command.json --checks=no-inline-scripts
```

```json
{
  "noInlineScripts": {
    "interpreters": ["python", "python3", "node", "nodejs", "deno", "bun", "ruby", "perl", "php", "lua", "bash", "sh", "zsh", "dash", "ksh", "fish"],
    "scriptsDir": "scripts",
    "dataExtensions": [".md", ".json", ".jsonl", ".txt", ".yml", ".yaml", ".toml", ".csv", ".tsv", ".xml", ".html", ".svg", ".diff", ".patch"]
  }
}
```
