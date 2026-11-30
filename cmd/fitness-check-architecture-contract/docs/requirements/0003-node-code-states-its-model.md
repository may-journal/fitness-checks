# 0003 Node Code States Its Model

## Why

I get my Node repo's packages, source folders and their import edges read from its `package.json` and `tsconfig.json` files, so its components view gets edges as a Go repo's does.

## Measurement

Node repos whose printed model places every package

-

Node repos

## Requirements

1. A Node repo prints its model
   1. GIVEN Developer has a Node workspace with a service and two packages
   2. GIVEN the service imports one package by name and one by a `tsconfig.json` alias
   3. GIVEN it also imports an installed package
      1. WHEN the check runs with `--model`
         1. THEN each workspace package prints as one unit at its name line
         2. THEN each import by name, alias or relative path prints as an edge at its line
         3. THEN the import of an installed package prints no edge
         4. THEN the service prints as one container
      2. WHEN a package declares no workspaces
         1. THEN each folder its `tsconfig.json` include names prints as one unit
         2. THEN without a `tsconfig.json` its `src` folder prints as one unit
      3. WHEN a workspace pattern names nothing
         1. THEN the model lists the error at its line
