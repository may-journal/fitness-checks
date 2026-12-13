# no-inline-scripts

Fails a Bash command that runs inline interpreter code or writes a script file outside the repo's `scripts/` folder. Inline scripts vanish once they run, so nobody can review or rerun them. The failure says to save the script in `scripts/` with a usage comment, commit it, then run it.

## What it reads

The runner gives the check each Bash command an agent is about to run, at `.fitness/targets/bash-command.json`. That JSON holds `command` and `cwd`, and the Claude hook denies a command the check fails.

## What fails

- An interpreter that gets code inline, such as `python3 -c`, `node -e`, `ruby -e`, `perl -ne` or `php -r`.
- An interpreter that reads code from a heredoc, a pipe or `-`, such as `python3 - <<'EOF'` or `bash <<'EOF'`.
- A redirect or `tee` that writes a script file outside `scripts/`, such as `cat > /tmp/check.py`.
- A file written with a `#!` heredoc, whatever its name, unless its extension marks data.

A shell's `-c` script is judged command by command, so `bash -c 'ls -la'` passes. Running a file, such as `python3 scripts/report.py`, passes too, as do `--version` and a module run such as `python3 -m json.tool`.

## Behavior

[Requirement 0001](docs/requirements/0001-bash-commands-run-checked-in-scripts.md)

## Example

```
fitness no-inline-scripts --body-file command.json
echo '{"command": "python3 -c 1", "cwd": "."}' | fitness --blob - --as .fitness/targets/bash-command.json --checks=no-inline-scripts
```

Run `fitness explain no-inline-scripts` for what each key does. Each key a repo leaves out keeps its default, and this sets each key to its default:

```json
{
  "noInlineScripts": {
    "interpreters": ["python", "python3", "node", "nodejs", "deno", "bun", "ruby", "perl", "php", "lua", "bash", "sh", "zsh", "dash", "ksh", "fish"],
    "scriptsDir": "scripts",
    "dataExtensions": [".md", ".json", ".jsonl", ".txt", ".yml", ".yaml", ".toml", ".csv", ".tsv", ".xml", ".html", ".svg", ".diff", ".patch"]
  }
}
```
