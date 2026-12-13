# architecture-containers

Matches the containers view against the runtime products the repository builds and deploys. A new server, a missing native target, a wrong technology, or a source layer drawn as a runtime fails. The view comes from the model `architecture-contract` reads; this check adds no fields or columns. A view `architecture-components --fix` wrote fails only when it differs from what `--fix` writes.

## Behavior

[Requirement 0001](docs/requirements/0001-containers-match-what-ships.md)

## Example

```
fitness architecture-containers
```

It reads the grouping key `architecture-contract` declares.

