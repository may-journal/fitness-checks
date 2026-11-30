# 0002 Go Code States Its Model

## Why

I get my Go repo's containers, components and their edges read from its modules and package folders, with no claim in any view.

## Measurement

Go repos whose printed model places every package

-

Go repos

## Requirements

1. A Go repo prints its model
   1. GIVEN Developer has a Go module with two commands
   2. GIVEN both commands import one package
   3. GIVEN it may set the `architecture` key in `.fitnessrc.json`
      1. WHEN the check runs with `--model`
         1. THEN each package folder prints as one unit at its package line
         2. THEN each import between units prints as an edge at its import line
         3. THEN each command prints as one container
      2. WHEN a command's imports reach a package
         1. THEN a component one container reaches sits in that container
         2. THEN a component both commands reach sits in the shared group
      3. WHEN the `architecture` key regroups units
         1. THEN a group draws the folders its patterns match as one component
         2. THEN each child of a component folder folds its folders into one component
         3. THEN component edges join the regrouped components
      4. WHEN a group pattern names nothing
         1. THEN the model lists the error
         2. THEN a `go.work` use naming no `go.mod` is listed at its line
      5. WHEN the check runs without `--model`
         1. THEN it prints no model
         2. THEN it judges the views as before
