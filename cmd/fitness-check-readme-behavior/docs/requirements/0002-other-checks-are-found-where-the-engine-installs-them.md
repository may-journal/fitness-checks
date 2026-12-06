# 0002 Other Checks Are Found Where The Engine Installs Them

## Why

I install a set of checks and still see each missing flag named.

## Measurement

installed check sets whose missing flags the check names

-

installed check sets the check judges

## Requirements

1. Other checks are found where the engine installs them
   1. GIVEN Developer has each check built from its code as it is now in a folder of its own
      1. WHEN the Example of a check README leaves out a flag the check declares
         1. THEN it fails naming the flag
