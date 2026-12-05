# prose-budget

Caps how much prose a text file holds. It is the volume sibling of [text-readability](../fitness-check-text-readability/README.md), which scores density. Where that check asks whether prose is dense, this one asks whether there is too much of it.

Each Markdown file is masked the same way `text-readability` masks it. Front matter, fenced code, tables, headings, and dash-only lines such as a Measurement's `-` are dropped. Only flowing paragraphs, blockquotes, and list items remain. The check then enforces six hard limits on what is left.

## Limits

A repo can override each limit in `.fitnessrc.json`. Run `fitness explain prose-budget` for the six limits, their keys and defaults.

A paragraph is a run of consecutive prose lines. A section runs from one heading to the next, and its paragraphs and lists count toward its word limit. Prose before the first heading is its own section. A list is a run of consecutive items; nested items count individually.

Each nested level holds at most half the items of the level above. A requirement doc's numbered steps, in the repo or a package root, may chain as many as the [requirements](../fitness-check-requirements/README.md) check's step limit allows. A numbered doc's THENs, like its GIVENs, hold half the list limit, and its `Removed` lines count toward no limit.

## Behavior

[Requirements](docs/requirements)

## Notes

It shares its prose extraction and sentence splitting with `text-readability` through `pkg/mdx`. Run `fitness explain prose-budget` for the files it reads.

## Copy in other text files

The check judges every tracked text file, whatever its extension. [Requirement 0013](../../docs/requirements/0013-prose-checks-judge-every-text-file.md) says which files are text and which parsers find their copy.

Copy outside Markdown keeps all six limits, found the way Markdown finds them:

- A paragraph is a run of lines between blank lines.
- A line with no closing stop ends its sentence when the next line opens with a capital.
- A list is a run of lines that open with a bullet or a number, and an item's indent sets its level.
- A section starts at an HTML heading or a heading line: a lone line with no stop before more copy.
- Each value a parser reads, such as one JSON string, starts its own section, so short values never add up.

A heading line also keeps the sentence limit. A paragraph that reads as code or data, such as a keyword list, is not judged. Each error names the line as `path:line`.

## Code comments

The check also judges each code comment block that `fitness comments` lists, by the same limits except the section ones. A comment has no headings, so it holds no sections. Its markers are removed first, and an indented line that carries on no list item is code, which is skipped.

A commit or pull request run judges only the blocks that touch a changed line. A full scan, such as `fitness --all prose-budget`, judges every block. Each error names the block as `path:line`, the line it starts on. Tool directives, license headers and generated files are never judged.

## Comment statements

Two more rules keep every comment terse:

- `comment-fragment` fails a sentence that starts with So, And, But, Then, Also, Thus, Hence, Because, Which or Plus.
- `comment-fragment` fails a sentence of three words or fewer, but a doc heading, identifier-led doc line or colon lead-in passes.
- `comment-fragment` passes a paragraph that is only one Markdown link or one quoted literal, since it holds no sentence.
- `comment-one-statement` fails a comment of more than two sentences, doc comments included; only a Go package comment keeps the paragraph limits.

## Comment slop

Six rules fail what a comment should not hold, each naming what to delete or say instead:

- `commented-out-code` fails a block when at least half its unindented lines look like code in the file's language.
- `restates-code` fails a one-line body comment of five words or fewer whose words all appear in the next code line.
- `decoration` fails an emoji, a box-drawing character, or a run of five or more `=`, `-`, `*` or `#`; arrows pass.
- `change-narration` fails history words: `previously`, `used to` after a subject or before `be`, and `we changed`.
- `hedging` fails filler: `basically`, `simply`, `essentially`, `obviously`, `actually` and `I think`.
- `tutorial-tone` fails a sentence that opens with `Note that`, `Let's`, `As you can see` or `First we`.

A history or filler word before a past participle, as in `previously stored`, passes. A word or symbol inside quotes, a code span or an indented example passes too, and Markdown files meet none of these rules.

## Comment length

`overlong` fails a function body holding two or more comments with more than three comment words per code token. Two keys change those two numbers; `fitness explain prose-budget` lists them.

- A token is a run of letters, digits and underscores, or one other visible character.
- String literals and tool directives count as code, so the rule leans toward passing.
- Words in a fenced or indented example inside a comment do not count.
- One error names the body by the line of its opening brace.
- A commit or pull request run judges a body when one of its changed comments sits in it.

## Example

```
fitness prose-budget
fitness prose-budget --body-file body.md
```

Run `fitness explain prose-budget` for what each key does. This sets each key to its default:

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

