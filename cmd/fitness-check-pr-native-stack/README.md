# pr-native-stack

Fails a stacked pull request unless GitHub holds it in a native stack ([#296](https://github.com/may-journal/fitness-checks/issues/296)).

## Behavior

[Requirements](docs/requirements)

## Example

```
fitness pr-native-stack --body-file body.md --title "feat: add export" --pr may-journal/app#12
```
