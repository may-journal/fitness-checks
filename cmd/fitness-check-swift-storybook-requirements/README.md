# swift-storybook-requirements

Fails each Swift Storybook page not named by a requirement acceptance, and each acceptance without exactly one page ([#79](https://github.com/may-journal/fitness-checks/issues/79), [#129](https://github.com/may-journal/fitness-checks/issues/129)).

## Behavior

[Requirement 0001](docs/requirements/0001-each-acceptance-has-one-storybook-page.md)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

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
