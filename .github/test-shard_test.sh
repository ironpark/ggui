#!/usr/bin/env bash
# Verifies that .github/test-shard.sh partitions 100% of packages with zero
# gaps and zero overlap, and fails loudly on invalid package patterns.
set -euo pipefail
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

GOWORK=off go list ./... | sort -u > "$tmp/all"
GOWORK=off bash .github/test-shard.sh --list core ./... > "$tmp/core"
GOWORK=off bash .github/test-shard.sh --list ui ./... > "$tmp/ui"
GOWORK=off bash .github/test-shard.sh --list other ./... > "$tmp/other"

for s in core ui other; do
  if [ ! -s "$tmp/$s" ]; then
    printf 'all: shard %s is unexpectedly empty\n' "$s" >&2
    exit 1
  fi
done

for pair in "core ui" "core other" "ui other"; do
  a=${pair% *}
  b=${pair#* }
  overlap=$(comm -12 "$tmp/$a" "$tmp/$b")
  if [ -n "$overlap" ]; then
    printf 'overlap between %s and %s:\n%s\n' "$a" "$b" "$overlap" >&2
    exit 1
  fi
done

cat "$tmp/core" "$tmp/ui" "$tmp/other" | sort > "$tmp/union"
if ! diff -u "$tmp/all" "$tmp/union" >&2; then
  printf 'shard union does not equal go list\n' >&2
  exit 1
fi

if GOWORK=off bash .github/test-shard.sh --list other ./nonexistent/package/path >/dev/null 2>&1; then
  printf 'expected test-shard.sh to fail on invalid package pattern\n' >&2
  exit 1
fi

echo ok
