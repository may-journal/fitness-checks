# 0021 Base Comparisons Stay Cheap

## Why

I add requirement docs with no fear that a check comparing them with the base branch slows down.

## Measurement

runs that start git as often for many docs as for one

-

runs that compare requirement docs with their base

## Requirements

1. Many docs cost no more git calls than one
   1. GIVEN Developer has a Storybook app whose nested pages name WHENs
      1. WHEN one of its many docs gives a WHEN another number
         1. THEN git starts as often as with a single doc
