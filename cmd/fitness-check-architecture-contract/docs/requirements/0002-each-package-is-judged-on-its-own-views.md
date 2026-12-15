# 0002 Each Package Is Judged on Its Own Views

## Why

I keep a monorepo package's architecture views beside its code, judged against its own requirement docs.

## Measurement

packages whose own views form one valid model

-

packages with views of their own

## Requirements

1. A package's views resolve inside the package
   1. GIVEN Developer has a monorepo whose package holds its own views
   2. GIVEN the package holds its own requirement docs
      1. WHEN `architecture-contract` runs
         1. THEN it passes judging the package's five views
      2. WHEN a package view cites a requirement doc outside the package
         1. THEN it fails naming the link
2. Package code needs views in the package or at the root
   1. GIVEN Developer has a monorepo whose package holds product code
   2. GIVEN the package holds no views
      1. WHEN root views exist
         1. THEN it passes
      2. WHEN no view exists anywhere
         1. THEN it fails naming the package's architecture folder
