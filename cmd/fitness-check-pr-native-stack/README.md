# pr-native-stack

Fails a pull request that says it is stacked unless GitHub holds it in a native stack ([#296](https://github.com/may-journal/fitness-checks/issues/296)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-stacked-pr-is-in-a-native-stack.md)

## Example

```
fitness pr-native-stack --body-file body.md --title "feat: add export" --pr may-journal/app#12
```
