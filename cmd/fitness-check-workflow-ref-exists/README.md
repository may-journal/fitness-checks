# workflow-ref-exists

Fails a workflow calling a may-journal workflow or action at a tag or sha lacking that path ([#485](https://github.com/may-journal/fitness-runner/issues/485)). Such a caller fails every event in its repo with a missing-workflow error, as fitness-runner#249 did.

## Behavior

[Requirements](docs/requirements)

## Notes

Run `fitness explain workflow-ref-exists` for the files it reads.

In a pull request, or a staged commit, it reads only the changed workflow files. Composite actions outside `.github/workflows` are out of scope.

## GitHub access

The check asks GitHub through `gh api`, so it uses `gh`'s login or `GH_TOKEN`. The org's `fitness-suite` and CI workflows pass `GH_TOKEN` to the suite for it. It verifies up to eight calls at once and reads each path once.

A call at a tag or branch reads its ref and its likely next path side by side. It then waits about as long as one read.

## Remembered calls

A call GitHub verified is remembered in `workflow-ref-exists` under the fitness cache folder. A run whose calls are all remembered asks GitHub nothing. That folder is `FITNESS_CACHE_DIR`, else `fitness` under `XDG_CACHE_HOME`, else `~/.cache/fitness`.

| Call pinned to | Remembered for | Why |
| --- | --- | --- |
| A full commit sha | For good, in CI too | A sha names one commit, which never changes. |
| A tag or a branch | 24 hours, and never in CI | A tag can move and a branch can go, so a local pass is at most a day old and CI reads each one live. |

A finding, a skipped call and a call GitHub could not answer are never remembered. Delete the folder to read every call again.

## When GitHub cannot answer

When GitHub cannot answer, it never passes or fails a ref it could not see. No `gh`, no network, a bad token, a rate limit, or 20 seconds of reads stops it. It keeps the findings so far and notes the calls left unverified. When the runner's probe found GitHub's API host unreachable, it asks nothing and reports info naming the host and proxy.

GitHub refusing one request, such as a 403, skips that call with a note. A repo that answers 404 is one the token cannot read, so its calls are skipped with a note too. A workflow token reads only its own repo and public ones, so private repos are skipped in CI.

## Example

```
fitness workflow-ref-exists
```

It reads no `.fitnessrc.json` key.

