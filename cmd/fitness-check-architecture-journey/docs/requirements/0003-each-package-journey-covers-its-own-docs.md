# 0003 Each Package Journey Covers Its Own Docs

## Why

I keep a monorepo package's journey and requirement docs together, so its IDs never collide with the root's.

## Measurement

package journeys that cover exactly their own docs

-

packages with a journey

## Requirements

1. A package journey reads its own requirement docs
   1. GIVEN Developer has a monorepo whose root holds a journey with its requirement 0001
   2. GIVEN its package holds its own journey with its own requirement 0001
      1. WHEN each journey names its own 0001
         1. THEN `architecture-journey` passes
      2. WHEN the package journey cites a step only the root's 0001 chains
         1. THEN it fails naming the step at the package journey
      3. WHEN a package doc sits on no step of the package journey
         1. THEN it fails naming the doc at the package journey
