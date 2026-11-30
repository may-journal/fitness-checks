# architecture-contract

Validates declarations beside all five architecture views before more specific checks resolve their proof. It reads one model from the diagrams and callout tables already in each view, and adds no fields or columns. Later checks share the model through `internal/architecture.Load` and requirement clauses through `internal/requirement.Load`.

## Model from code

`--model` prints, on standard error, the model a Go, Node, Swift or Java repo's own files state, with no claim from any view. It changes no verdict.

- Each folder holding a module's product Go files is one unit.
- Each Node workspace package is one unit.
- A Node package with no workspaces gives one unit per folder its `tsconfig.json` includes name, or its `src` folder.
- Each `Package.swift` target is one unit, at its `path:` or `Sources/<target>`, and test targets are left out.
- Each XcodeGen target's source folder, and each Xcode target's folder named as it, is one unit.
- Each Java package folder of a main source set is one unit, and test source sets stay out.
- A main source set is `src/main/java`, or the folders a `sourceDirectory` or `srcDirs` names.
- A `go.work` use naming no `go.mod`, or a workspace pattern naming no `package.json`, is listed as an error.
- Each import between units, each Swift target dependency, and each Java `import static`, is an edge.
- A Node import reaches a unit by relative path, `tsconfig.json` paths alias or package name, and an installed package reaches none.
- Each product, and each Swift `executableTarget`, is one container.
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

