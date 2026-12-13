# issue-kind-label

Matches an issue's `[Kind]` title prefix to its kind label.

Run `fitness explain issue-kind-label` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-issue-titles-match-kind-labels.md)

## Example

```
fitness issue-kind-label --body-file issue.json
echo '{"title": "[Plan] Short name", "labels": []}' | fitness --blob - --as .fitness/targets/issue.json --checks=issue-kind-label
```

```json
{
  "issueKindLabel": {
    "prefixes": {"[ADR]": "ADR", "[Epic]": "Epic", "[Plan]": "Plan"}
  }
}
```
