#!/usr/bin/env bash
set -euo pipefail

sha=${1:?usage: next-version.sh <sha>}

last=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' "$sha" 2>/dev/null || true)
baseline=$("$(dirname "$0")/release-baseline.sh")
if [ -z "$baseline" ]; then
  echo "::error::Could not find the release baseline commit (.github/workflows/release.yml)" >&2
  exit 1
fi

start=${last:-$baseline}
range="$start..$sha"
subjects=$(git log --format=%s "$range")
bodies=$(git log --format=%b "$range")
scope='(\([^)]*\))?'

if grep -qE "^[a-z]+$scope!:" <<<"$subjects" || grep -qE '^BREAKING[ -]CHANGE:' <<<"$bodies"; then
  bump=major
elif grep -qE "^feat$scope:" <<<"$subjects"; then
  bump=minor
elif grep -qE "^(fix|perf)$scope:" <<<"$subjects"; then
  bump=patch
else
  echo "release=false"
  exit 0
fi

if [ -z "$last" ]; then
  version=v0.9.0
else
  IFS=. read -r major minor patch <<<"${last#v}"
  if [ "$bump" = major ] && [ "$major" = 0 ]; then
    bump=minor
  fi
  case "$bump" in
    major) version="v$((major + 1)).0.0" ;;
    minor) version="v$major.$((minor + 1)).0" ;;
    patch) version="v$major.$minor.$((patch + 1))" ;;
  esac
fi

echo "version=$version"
echo "range_start=$start"
