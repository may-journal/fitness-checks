# 0010 Requirement Docs Say Each Thing Once

## Why

I read each requirement in this repo once, so no doc repeats a condition or a result.

## Measurement

requirement docs whose acceptances repeat no WHEN opening and no THEN

-

requirement docs

## Requirements

1. Docs repeat nothing
   1. GIVEN Developer has every requirement doc of this repo
      1. WHEN the requirements parser reads each doc
         1. THEN no acceptance holds sibling WHENs that open alike
         2. THEN no acceptance holds a THEN that repeats another
2. The template sits once in the code docs
   1. GIVEN Developer has the link the requirement package gives to the numbered form
      1. WHEN the test reads the file it links
         1. THEN its package doc holds the template
         2. THEN the template parses as a requirement doc with no error
         3. THEN the link names today's checks repo with no setting
3. Each WHEN has one number
   1. GIVEN Developer has an acceptance whose GIVENs share their WHENs
   2. GIVEN Developer has another whose GIVENs each hold their own
      1. WHEN the requirements parser numbers its WHENs
         1. THEN they count from 1 through the whole acceptance
         2. THEN each keeps its line with its words
