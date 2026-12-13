# perf-vs-main

Fails a check that takes more time on a pull request than on main, past a margin.

## Behavior

[Requirement 0001](docs/requirements/0001-no-check-grows-slower-than-main.md)

## Example

```
fitness perf-vs-main --reports=perf
```

```json
{
  "perfMarginPct": 10,
  "perfMarginMs": 50,
  "perfNewCheckMs": 500
}
```
