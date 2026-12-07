# issue-kind-label

Fails an issue whose `[Kind]` title prefix and kind label disagree. Issue-check judges an issue by its kind label, so a `[Plan]` with no Plan label is never checked. The failure says which label to add or which prefix to use.

## What it reads

The runner gives the check each issue's title and labels at `.fitness/targets/issue.json`. That JSON holds `title` and `labels`, and issue-check adds the check's findings to the issue's verdict.

## What fails

- A title that starts with a kind's prefix, such as `[Plan] Short name`, on an issue without that kind's label.
- A kind label, such as Plan, on an issue whose title starts with none of that kind's prefixes.

A label that names no kind, such as `bug` with no prefix, passes.

## Prefixes

`[Plan]`, `[Epic]` and `[ADR]` name their kinds by default. Each issue template whose front matter title opens with a bracketed prefix, such as `title: "[Bug] "`, ties that prefix to its first label. A repo maps more prefixes under `issueKindLabel.prefixes` in `.fitnessrc.json`, and a prefix mapped to `""` is dropped.

## Behavior

[Requirement 0001](docs/requirements/0001-issue-titles-match-kind-labels.md)

## Example

```
fitness issue-kind-label --body-file issue.json
echo '{"title": "[Plan] Short name", "labels": []}' | fitness --blob - --as .fitness/targets/issue.json --checks=issue-kind-label
```

Run `fitness explain issue-kind-label` for what each key does. This sets each key to its default:

```json
{
  "issueKindLabel": {
    "prefixes": {"[ADR]": "ADR", "[Epic]": "Epic", "[Plan]": "Plan"}
  }
}
```
