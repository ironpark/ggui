#!/usr/bin/env bash
# ci-passed.sh RUN_ID [JOB_PREFIX]
#
# Exits 0 when the CI run RUN_ID passed: every one of its jobs, or with
# JOB_PREFIX every job whose name starts with it, succeeded or was skipped,
# except macOS jobs GitHub found no runner for. Those are common: macOS
# arm64 runners run short, and a job left in the queue is cancelled with
# "The job was not acquired by Runner of type hosted even after multiple
# attempts" before any of its steps has run. Such a job tested nothing and
# failed nothing, so it is reported as a warning. A job that ran and failed,
# or was cancelled once it had started, still fails the run, as does a run
# in which no job succeeded.
#
# The release workflows call it with GH_TOKEN and GH_REPO set.
set -euo pipefail

run=$1
prefix=${2:-}
repo=${GH_REPO:-$GITHUB_REPOSITORY}

jobs=$(gh api --paginate "repos/$repo/actions/runs/$run/jobs?per_page=100" --jq '.jobs[]' |
  jq -s --arg p "$prefix" '[.[] | select(.name | startswith($p))]')

passed=0
failed=0
while IFS=$'\t' read -r id conclusion steps macos name; do
  case $conclusion in
    success) passed=$((passed + 1)) ;;
    skipped | neutral) ;;
    cancelled)
      why=""
      if [ "$steps" = 0 ] && [ "$macos" = true ]; then
        why=$(gh api "repos/$repo/check-runs/$id/annotations" --jq '.[].message')
      fi
      if [[ $why == *"was not acquired by Runner"* ]]; then
        echo "::warning::$name got no macOS runner and did not run"
      else
        echo "::error::$name was cancelled"
        failed=1
      fi
      ;;
    *)
      echo "::error::$name: $conclusion"
      failed=1
      ;;
  esac
done < <(jq -r '.[] | [.id, (.conclusion // "unfinished"), (.steps | length),
  any(.labels[]?; startswith("macos")), .name] | @tsv' <<<"$jobs")

if [ "$failed" = 0 ] && [ "$passed" -gt 0 ]; then
  echo "CI run $run passed"
  exit 0
fi
echo "CI run $run did not pass"
exit 1
