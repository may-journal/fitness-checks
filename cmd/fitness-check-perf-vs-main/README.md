# perf-vs-main

Fails a check that takes more time on a pull request than on main, past a margin. No pull request may make fitness slower than main, so the suite stays fast enough to run on every change.

## Usage

CI runs main's runner and the pull request's runner by turns, several full runs each. It saves each run's `fitness --all --json=<file>` report in one folder as `main-1.json` to `main-N.json` and `pr-1.json` to `pr-N.json`. Then it runs this check on that folder:

```
fitness perf-vs-main --reports=<folder>
```

Without `--reports`, as in an ordinary suite run, the check judges nothing and passes.

## Behavior

[Requirement 0001](docs/requirements/0001-no-check-grows-slower-than-main.md)

## Notes

The check takes each check's median `cpuMs` on each side when every report records it, and its median wall time `ms` otherwise. A check that did not start adds no sample. A check's limit is main's median plus `perfMarginPct` percent of it or `perfMarginMs` milliseconds, whichever is larger. A check whose median on the pull request passes its limit fails.

Each failure names the check, both medians and the limit, says why the rule exists, and gives the next step. A check some of main's reports miss fails too, since each check needs main's number to compare.

A check no main report lists is new. It passes while its median stays within `perfNewCheckMs`, since it has no main number to compare.

## Median table

The median table lists each check, largest growth first, with `-` for main where its reports miss a check. Such a row reads `missing`, or `new` with the cap as its limit. A terminal run prints it, and under GitHub Actions it also goes to the step summary.

On a `pull_request` event the table is one comment that each run edits. A refused post is a note, never a failure.

## Example

```
fitness perf-vs-main --reports=perf
```

Run `fitness explain perf-vs-main` for what each key does. This sets each key to its default:

```json
{
  "perfMarginPct": 10,
  "perfMarginMs": 50,
  "perfNewCheckMs": 500
}
```

A missing, zero or negative value takes its default.
