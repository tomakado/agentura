#!/usr/bin/env bash
# Find which test file creates an unwanted file, directory or other side effect.
# Runs test files one at a time and stops at the first one after which the
# path exists.
#
# Usage: find-polluter.sh <path-that-appears> <test-command> <test-file>...
#   <test-command> is run once per file with {} replaced by the file
#   (or with the file appended if there's no {}).
#
# Examples:
#   find-polluter.sh .git 'npx vitest run {}' $(git ls-files 'src/*.test.ts')
#   find-polluter.sh out.db 'pytest -q {}' tests/test_*.py
#   find-polluter.sh testdata/out.json 'go test -count=1 {}' ./internal/a ./internal/b

set -u

if [ $# -lt 3 ]; then
  sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
fi

check="$1"
cmd="$2"
shift 2

if [ -e "$check" ]; then
  echo "'$check' already exists; remove it first so the run starts clean." >&2
  exit 2
fi

total=$#
n=0
for file in "$@"; do
  n=$((n + 1))
  echo "[$n/$total] $file"
  case "$cmd" in
    *'{}'*) run="${cmd//\{\}/$file}" ;;
    *) run="$cmd $file" ;;
  esac
  bash -c "$run" >/dev/null 2>&1 || true
  if [ -e "$check" ]; then
    echo
    echo "Found it: '$file' creates '$check'."
    ls -la "$check"
    echo "Rerun alone: $run"
    exit 1
  fi
done

echo
echo "No single test file creates '$check'. If it appears in the full run,"
echo "it needs a combination of tests: bisect the set that runs before it."
exit 0
