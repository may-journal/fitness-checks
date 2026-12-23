# prose-budget

Caps how much prose a text file holds.

## Behavior

[Requirements](docs/requirements)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

## Example

```
fitness prose-budget
fitness prose-budget --body-file body.md
```

```json
{
  "proseBudget": {
    "maxSentenceWords": 23,
    "maxParagraphSentences": 4,
    "maxSectionParagraphs": 3,
    "maxListItemWords": 23,
    "maxListItems": 8,
    "maxWords": 300
  },
  "prose": {
    "comments": {
      "maxWordsPerToken": 3,
      "minBodyComments": 2
    }
  }
}
```
