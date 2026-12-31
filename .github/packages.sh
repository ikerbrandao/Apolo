#!/usr/bin/env bash
# Points Scoop and Homebrew at a release. The release workflow runs this:
#
#   .github/packages.sh v1.2.0 dist/checksums.txt
set -euo pipefail

version=${1#v} sums=$(realpath "$2")
cd "$(dirname "$0")/.."
files=(bucket/david.json bucket/apolo.json Formula/david.rb)

sed -i -E "s/[0-9]+\.[0-9]+\.[0-9]+/$version/" "${files[@]}"
# The sum of a file is on the line below its address.
while read -r sum name; do
  sed -i -E "\|/v$version/$name\"|{n;s/[0-9a-f]{64}/$sum/}" "${files[@]}"
done < "$sums"

for sum in $(grep -ohE '[0-9a-f]{64}' "${files[@]}"); do
  grep -q "^$sum " "$sums" || { echo "$sum is not in $2" >&2; exit 1; }
done
