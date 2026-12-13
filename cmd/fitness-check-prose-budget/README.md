# prose-budget

Caps how much prose a text file holds.

Run `fitness explain prose-budget` for its keys and their defaults.

## Behavior

[Requirements](docs/requirements)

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
