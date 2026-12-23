#!/bin/sh
# Downloads each archive back from its release and fails, naming it, unless GitHub's attestation proves this repo's release workflow built it.
# Usage: scripts/release-verify-attested.sh <archive>..., each named <tag>-<os>-<arch>.tar or .tar.gz and signed by one run; only an unmatched pattern is skipped.
set -eu
repo="${GITHUB_REPOSITORY:?the repo whose releases to read, as owner/name}"

# The workflow token may make 1,000 API requests an hour, shared by the whole run, and a full release has over 700 archives.
# Archives come from their public release address, and one API request fetches the attestation that names them all.
fetch() {
  tag="${1%.gz}"
  tag="${tag%.tar}"
  tag="${tag%-*-*}"
  # A download that stays under 100 kB/s for five seconds has stalled, and curl retries that like any failed one. HTTP/1.1 makes each try a new connection, where HTTP/2 stays on the stalled one.
  curl -fsSL --http1.1 --retry 5 --retry-delay 1 --retry-all-errors --connect-timeout 10 --speed-limit 100000 --speed-time 5 -o "$work/$1" "${GITHUB_SERVER_URL:-https://github.com}/$repo/releases/download/$tag/$1" ||
    { echo "release-verify-attested: cannot download published $1" >&2; exit 1; }
}

# The script calls itself with --one <folder> <name> to verify one archive, and prints the name only once GitHub's attestation proves it.
if [ "${1:-}" = --one ]; then
  work="$2"
  name="$3"
  fetch "$name"
  gh attestation verify "$work/$name" --repo "$repo" --signer-workflow "$repo/.github/workflows/release.yml" --bundle "$work/attestation.jsonl" --custom-trusted-root "$work/root.jsonl" > /dev/null ||
    { echo "release-verify-attested: GitHub cannot prove $repo's release workflow attested published $name" >&2; exit 1; }
  rm -f "$work/$name"
  echo "$name"
  exit
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

for file; do
  # A glob that matched nothing stays as written; any other missing path fails.
  case "$file" in
  *"*"*) [ -e "$file" ] || continue ;;
  *) [ -e "$file" ] || { echo "release-verify-attested: no archive $file" >&2; exit 1; } ;;
  esac
  basename "$file"
done > "$work/names"
total="$(grep -c . "$work/names")" || { echo "release-verify-attested: no archive to verify" >&2; exit 1; }

first="$(head -n 1 "$work/names")"
fetch "$first"
mkdir "$work/held"
(cd "$work/held" && gh attestation download "$work/$first" --repo "$repo" > /dev/null) ||
  { echo "release-verify-attested: GitHub holds no attestation for published $first" >&2; exit 1; }
cat "$work"/held/*.jsonl > "$work/attestation.jsonl"
# gh fetches the keys it trusts on every verify, which takes about three seconds, so the run fetches them once.
gh attestation trusted-root > "$work/root.jsonl"

# The run verifies eight archives at once. The pipe drops exit codes, so an archive counts only once its name comes back.
: > "$work/verified"
xargs -n 1 -P 8 "$0" --one "$work" < "$work/names" | while read -r name; do
  echo "$name" >> "$work/verified"
  echo "release-verify-attested: verified $(grep -c . "$work/verified") of $total, $name"
done
failed=0
while read -r name; do
  grep -qxF "$name" "$work/verified" || {
    echo "release-verify-attested: not verified: $name" >&2
    failed=1
  }
done < "$work/names"
[ "$failed" = 0 ] || exit 1
echo "release-verify-attested: GitHub proves this repo's release workflow attested all $total published archives"
