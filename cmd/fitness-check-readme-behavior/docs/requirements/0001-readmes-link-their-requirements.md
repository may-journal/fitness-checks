# 0001 READMEs Link Their Requirements

## Why

I read a check's behavior in its requirement docs, and its README only links there.

## Measurement

READMEs whose Behavior is one link to their own requirements

-

READMEs the check judges

## Requirements

1. Behavior is one link
   1. GIVEN Developer has a README with a Behavior section
      1. WHEN the section holds one link to its folder's requirements
         1. THEN it passes
      2. WHEN the section holds more than that link
         1. THEN it fails naming the line
      3. WHEN the section holds no link
         1. THEN it fails naming the heading
2. The link is the README's own requirements
   1. GIVEN Developer has a README whose Behavior holds one link
      1. WHEN the link names a doc in its folder's `docs/requirements`
         1. THEN it passes
      2. WHEN the link names another folder or nothing that exists
         1. THEN it fails naming the line
3. Removed in 2026.12.13.1700: a check README needs no Example since `fitness explain` shows its command
4. Removed in 2026.12.13.1700: the Example lists no flags since `fitness explain` shows them
5. Removed in 2026.12.13.1700: the Example lists no keys since `fitness explain` shows them
6. Steps stay out of the README
   1. GIVEN Developer has a README
      1. WHEN a bulleted or numbered item opens with GIVEN or WHEN or THEN in any case
         1. THEN it fails naming the line
      2. WHEN the same words sit in a code fence or open a plain sentence
         1. THEN it passes
