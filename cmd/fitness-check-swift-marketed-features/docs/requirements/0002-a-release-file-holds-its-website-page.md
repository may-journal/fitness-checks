# 0002 A Release File Holds Its Website Page

## Why

My website draws a release's page from its file, so I hear of a mistake in it before a visitor does.

## Measurement

release files whose website words have their shape

-

release files with website words

## Requirements

1. Words in their shape pass
   1. GIVEN Developer has a release file with words for a website
      1. WHEN each key they need holds what it should
         1. THEN the check passes
2. An unknown key fails
   1. GIVEN Developer has website words
      1. WHEN a key inside them is none of their own
         1. THEN the check fails naming the key with the ones it may hold
3. A missing key fails
   1. GIVEN Developer has website words
      1. WHEN they lack a key that the page needs
         1. THEN the check fails naming the key with the line of its object
4. A value of another kind fails
   1. GIVEN Developer has website words
      1. WHEN a key holds another kind of value
         1. THEN the check fails naming the kind it should hold
      2. WHEN an animation is none of its own
         1. THEN the check fails naming the ones it may be
