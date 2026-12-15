# 0002 Package Givens Start With the Package Actors

## Why

I name in a monorepo package's requirement docs only the roles its own system context declares.

## Measurement

package Givens that start with an actor the package declares

-

Givens in packages with architecture views

## Requirements

1. A package's Givens start with its own actors
   1. GIVEN Developer has a monorepo whose package declares its own actors
      1. WHEN a package doc's GIVEN starts with one of them
         1. THEN `architecture-actors` passes
      2. WHEN it starts with a role the package does not declare
         1. THEN it fails naming the package's system context
