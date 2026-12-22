# 0001 Nothing Runs On A Timer

## Why

Every run in my repos follows the change that needs it, so none runs for nothing and none waits for its time slot.

## Measurement

Tracked workflow, Dependabot and bot config files with no time trigger

-

Tracked workflow, Dependabot and bot config files

## Requirements

1. Fails a time trigger
   1. GIVEN Developer has a tracked workflow whose `on` holds `schedule`
      1. WHEN the check runs
         1. THEN it fails naming the line of `schedule` in its file
         2. THEN it lists the events to use instead
         3. THEN `on` fails as a map or a list or an alias
         4. THEN a workflow in a template folder fails
      2. WHEN the repo belongs to another org
         1. THEN its message names no org
2. Fails a bot on a timer
   1. GIVEN Developer has a Dependabot `schedule` or a Renovate schedule key
      1. WHEN the check runs
         1. THEN it fails naming the line of the key in its file
         2. THEN it says what to use instead
         3. THEN Renovate config in JSON5 or in `package.json` fails too
         4. THEN GitHub gets the annotation at its line
3. Passes event triggers
   1. GIVEN Developer has workflows on events or on `workflow_dispatch` alone
      1. WHEN the check runs
         1. THEN it passes
         2. THEN a comment or a string that says "schedule" passes
