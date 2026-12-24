# swift-storybook-requirements

Fails each Swift Storybook page not named for a requirement, and each acceptance without one page or one for each WHEN ([#79](https://github.com/may-journal/fitness-checks/issues/79), [#129](https://github.com/may-journal/fitness-checks/issues/129)).

## Behavior

[Requirements](docs/requirements)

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
