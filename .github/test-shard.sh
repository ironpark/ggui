#!/usr/bin/env bash
# test-shard.sh [--list] <core|ui|other> [packages...]
#
# Partitions the packages named by the arguments (or $TEST_PACKAGES, defaulting
# to ./...) into three disjoint shards whose union is 100% of `go list`:
#
#   core   root github.com/ironpark/ggui, ./widget/...
#   ui     ./ui/...
#   other  everything else
#
# With --list, prints the resolved import paths in the shard (one per line).
# Otherwise runs testfast (from ggstaxx/tools) on the shard's packages.
set -euo pipefail

list_only=false
if [ "${1:-}" = "--list" ]; then
  list_only=true
  shift
fi

shard="${1:?usage: test-shard.sh [--list] <core|ui|other> [packages...]}"
shift

if (( $# == 0 )); then
  read -ra input_pkgs <<<"${TEST_PACKAGES:-./...}"
else
  input_pkgs=("$@")
fi

mod=$(GOWORK=off go list -m)

in_core() {
  case "$1" in
    "$mod" | "$mod/widget" | "$mod/widget"/*) return 0 ;;
    *) return 1 ;;
  esac
}

in_ui() {
  case "$1" in
    "$mod/ui" | "$mod/ui"/*) return 0 ;;
    *) return 1 ;;
  esac
}

pkg_list=$(go list "${input_pkgs[@]}")
if [ -z "$pkg_list" ]; then
  echo "test-shard($shard): go list returned no packages for: ${input_pkgs[*]}" >&2
  exit 1
fi

pkgs=()
while IFS= read -r pkg; do
  [ -z "$pkg" ] && continue
  case "$shard" in
    core)
      if in_core "$pkg"; then pkgs+=("$pkg"); fi
      ;;
    ui)
      if in_ui "$pkg"; then pkgs+=("$pkg"); fi
      ;;
    other)
      if ! in_core "$pkg" && ! in_ui "$pkg"; then pkgs+=("$pkg"); fi
      ;;
    *)
      echo "test-shard.sh: unknown shard: $shard" >&2
      exit 2
      ;;
  esac
done < <(printf '%s\n' "$pkg_list" | sort -u)

if $list_only; then
  if (( ${#pkgs[@]} > 0 )); then
    printf '%s\n' "${pkgs[@]}"
  fi
  exit 0
fi

if (( ${#pkgs[@]} == 0 )); then
  echo "test-shard($shard): no packages to test"
  exit 0
fi

run_testfast() {
  if command -v testfast >/dev/null 2>&1; then
    testfast "$@"
  else
    go run github.com/ggstaxx/tools/cmd/testfast@v0.7.0 "$@"
  fi
}

args=(
  -j "${TESTFAST_JOBS:-4}"
  -count=1
  -title "${TESTFAST_TITLE:-test-$shard}"
)
if [ -n "${TESTFAST_CACHE:-}" ]; then
  args+=(-cache "$TESTFAST_CACHE")
fi
if [ "${TESTFAST_RACE:-false}" = "true" ]; then
  args+=(-race -timeout 20m)
fi
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  args+=(-summary "$GITHUB_STEP_SUMMARY")
fi
if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
  args+=(-gha-annotations)
fi

run_testfast "${args[@]}" "${pkgs[@]}"
