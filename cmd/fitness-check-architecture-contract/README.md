# architecture-contract

Validates declarations beside all five architecture views before more specific checks resolve their proof. It reads one model from the diagrams and callout tables already in each view, and adds no fields or columns. Later checks share the model through `internal/architecture.Load` and requirement clauses through `internal/requirement.Load`.

## Model from code

Each language prints the model its own files state with `architecture-model-go`, `architecture-model-node`, `architecture-model-swift` and `architecture-model-java`, run with `--model`.

## Behavior

[Requirements](docs/requirements)

## Example

```
fitness architecture-contract
```

Run `fitness explain architecture-contract` for what each key does. This sets each key to its default:

```json
{
  "architecture": {
    "componentFolders": [],
    "groups": {}
  }
}
```

