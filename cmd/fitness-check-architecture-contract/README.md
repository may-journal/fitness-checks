# architecture-contract

Validates declarations beside all five architecture views before more specific checks resolve their proof. It reads one model from the diagrams and callout tables already in each view, and adds no fields or columns. Later checks share the model through `internal/architecture.Load` and requirement clauses through `internal/requirement.Load`.

## Model from code

`--model` prints, on standard error, the model a Go or Node repo's own files state, with no claim from any view. It changes no verdict.

- Each folder holding a module's product Go files is one unit.
- A `go.work` use naming no `go.mod` is listed as an error.
- Each Node workspace package is one unit. A package with no workspaces gives one unit per folder its `tsconfig.json` include names, or its `src` folder.
- A workspace pattern naming no `package.json` is listed as an error.
- Each import between units is an edge. Node imports reach a unit by relative path, `tsconfig.json` paths alias or package name; installed packages reach none.
- Each product is one container.
- Each unit is one component, which sits in the container whose entry imports reach it, or in the `Shared` group when several do.

Every unit, container, component and edge names the file and line that proves it. The `architecture` key regroups units. Each child of a `componentFolders` entry is one component. A named `groups` entry draws every path its patterns match as one container or component.

```
fitness architecture-contract --model
```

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

