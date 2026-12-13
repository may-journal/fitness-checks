# swift-storybook-requirements

Fails each Swift Storybook page not named by a requirement acceptance, and each acceptance without exactly one page (#79, #129).

Run `fitness explain swift-storybook-requirements` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-each-acceptance-has-one-storybook-page.md)

## Example

```
fitness swift-storybook-requirements
```

```json
{
  "swiftStorybookRequirements": {
    "maxPagesPerAcceptance": 1
  }
}
```
