# 0017 Monorepo Packages Keep Their Own Architecture

## Why

I keep each monorepo package's views and requirement docs beside its code, and every architecture check judges them together.

## Measurement

packages judged on their own views and docs

-

packages with views of their own

## Requirements

1. Monorepo packages keep their own architecture
   1. GIVEN Developer has a monorepo whose package holds its own views
   2. GIVEN the package holds its own requirement docs
      1. WHEN the architecture checks judge the repo
         1. THEN each judges the package on its own files
