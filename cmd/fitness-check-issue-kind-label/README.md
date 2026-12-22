# issue-kind-label

Fails an issue whose `[Kind]` title prefix and kind label disagree.

## Behavior

[Requirement 0001](docs/requirements/0001-issue-titles-match-kind-labels.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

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
