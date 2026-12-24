#!/usr/bin/env bash
set -euo pipefail

git log --diff-filter=A --format=%H -1 -- .github/workflows/release.yml
