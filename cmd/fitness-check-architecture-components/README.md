# architecture-components

Gives every product source one owner among the components the components view draws. It keeps the references between components, and the runtimes that reach them, to what the view draws. It reads the model `architecture-contract` describes and adds no fields or columns.

## Generated views

`--fix` writes the containers and components views from the model `architecture-contract --model` prints, regrouped by the grouping that check declares. A view `--fix` wrote starts with a marker line.

- Each container, component and import between them is written, each row's Why linking the line that proves it.
- Each person and external system, the arrows touching them and their rows are kept as written.
- Nodes are numbered and arrows lettered again, in the order written.

The containers and components checks judge a generated view only by whether it matches what `--fix` writes. A view without the marker keeps the checks below.

## Behavior

[Requirements](docs/requirements)

## Example

```
fitness architecture-components
fitness architecture-components --fix
```

It reads the grouping key `architecture-contract` declares.
