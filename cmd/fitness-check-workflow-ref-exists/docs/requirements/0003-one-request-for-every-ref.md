# 0003 One Request For Every Ref

## Why

I run this check on every push. It costs the same whatever the network does, because it asks GitHub one question and starts no `gh api`.

## Measurement

GitHub requests per run

-

runs with pinned calls

## Requirements

1. All refs in one request
   1. GIVEN Developer has workflow files calling many public repos at many refs
      1. WHEN a token variable is set
         1. THEN GitHub gets one request
         2. THEN no `gh` process starts
      2. WHEN no token variable is set
         1. THEN it asks `gh auth token` once
         2. THEN the one request carries that token
      3. WHEN GitHub limits the rate
         1. THEN the calls are noted as not verified
         2. THEN it never fails
