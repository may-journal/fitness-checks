# 0001 A Stacked PR Is in a Native Stack

## Why

I trust a PR that says it is stacked, because GitHub merges it as one.

## Measurement

PRs that say they are stacked and sit in a native stack

-

PRs that say they are stacked

## Requirements

1. A PR in a native stack may say so
   1. GIVEN Developer has a PR that a native stack of two holds
      1. WHEN its body says it stacks on its lower PR
         1. THEN `pr-native-stack` passes it
2. A plain PR that says it is stacked fails
   1. GIVEN Developer has a PR that no native stack holds
      1. WHEN its body says it stacks on another PR
         1. THEN it fails naming the words with their line
         2. THEN it names `gh stack link` as the fix
      2. WHEN only its title says it is stacked
         1. THEN it fails naming the title
3. A stacked PR links only the PRs below it
   1. GIVEN Developer has a PR in a native stack
      1. WHEN the rest of the sentence saying so links a PR above it
         1. THEN it fails naming the PR above
      2. WHEN it links a PR in another native stack
         1. THEN it fails naming the other stack
4. An unanswered stacks list fails
   1. GIVEN Developer has a PR whose body says it is stacked
      1. WHEN GitHub errors on the stacks list
         1. THEN it fails saying it could not read the stacks
5. Other uses of the word stack pass
   1. GIVEN Developer has a plain PR into the default branch
      1. WHEN its body says stack only in code or links or everyday phrases or denials
         1. THEN it passes without reading the stacks list
6. A body with no PR to look up passes
   1. GIVEN Developer runs the check without `--pr` or a GitHub event
      1. WHEN `pr-native-stack` runs
         1. THEN it passes
         2. THEN it judges zero files
7. A mistyped PR fails
   1. GIVEN Developer passes `--pr` in a form other than `owner/repo#N`
      1. WHEN `pr-native-stack` runs
         1. THEN it fails naming the form it needs
