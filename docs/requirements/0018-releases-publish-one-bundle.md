# 0018 Releases Publish One Bundle

## Why

Fitness downloads every check as one file and starts one process for them. Each release builds every check's newest version into that bundle and lists it in the index. Each check still releases on its own for older fitness releases.

## Measurement

releases whose bundle holds every check's newest version

-

releases

## Requirements

1. Plans a bundle when a check version changes
   1. GIVEN Developer has released checks with or without an earlier bundle
      1. WHEN the release workflow plans the bundle
         1. THEN the first bundle is 1.0.0
         2. THEN it takes the largest change of the checks it holds
         3. THEN it plans none for unchanged check versions
2. Publishes the bundle with its own version
   1. GIVEN Developer has a bundle tag for released checks
      1. WHEN the release workflow publishes the bundle
         1. THEN it publishes an archive plus SHA-256 per platform
         2. THEN it lists the check versions the bundle holds
         3. THEN it refuses a check without a release
3. Proves the bundle against each check's release
   1. GIVEN Developer has a built bundle
      1. WHEN the release workflow proves it
         1. THEN every check answers with a result
         2. THEN a check that describes itself unlike its release fails it
         3. THEN a check whose release has no describe line still runs
4. The index lists the bundle
   1. GIVEN Developer has published bundles
      1. WHEN the release workflow builds the release index
         1. THEN it lists the newest bundle per major with its size plus check versions
5. Checks keep their own releases
   1. GIVEN Developer has the release workflow
      1. WHEN a push releases checks
         1. THEN each check still publishes its own release
         2. THEN the bundle follows only once every check release succeeded
6. Proves who published each archive
   1. GIVEN Developer has a push that released checks or a bundle
      1. WHEN the attest job runs
         1. THEN it attests every archive the run built
         2. THEN no other job may sign
         3. THEN a published archive GitHub cannot prove fails the run by name
         4. THEN a download that fails once is tried again
