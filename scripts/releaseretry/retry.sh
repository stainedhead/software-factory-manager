#!/usr/bin/env bash
# Re-run a release that GitHub never started because it had no free macOS runner.
#
# GitHub cancels a job that waits 15 minutes for a hosted runner. This script
# re-runs such a release, waiting longer before each try. It gives up at once if
# the release failed for any other reason: a runner that started may have found a
# real problem, or already published some files.
#
# Usage: scripts/releaseretry/retry.sh <run-id>
# Needs gh with a token that has the actions: write permission. Environment:
#   GITHUB_REPOSITORY  owner/name (GitHub Actions sets it)
#   RETRY_WAITS        minutes to wait before each try; default "5 10 20 40 60"
set -euo pipefail

say() { echo "releaseretry: $*"; }
die() { echo "releaseretry: $*" >&2; exit 1; }

[ $# -eq 1 ] || die "usage: retry.sh <run-id>"
run=$1
case $run in ''|*[!0-9]*) die "invalid run id: $run" ;; esac
[ -n "${GITHUB_REPOSITORY:-}" ] || die "GITHUB_REPOSITORY is not set"
api=repos/$GITHUB_REPOSITORY/actions/runs/$run
read -r -a waits <<<"${RETRY_WAITS:-5 10 20 40 60}"

# Sets path, status, conclusion and attempt. A failed request is tried again,
# because one lost request must not end a watch that lasts hours.
read_run() {
  local out try
  for try in 1 2 3 4 5; do
    if out=$(gh api "$api" --jq '[.path, .status, .conclusion // "none", .run_attempt] | join(" ")'); then
      read -r path status conclusion attempt <<<"$out"
      return
    fi
    [ "$try" = 5 ] || sleep 60
  done
  die "cannot read run $run"
}

# Follows the run until it completes.
watch_run() {
  read_run
  while [ "$status" != completed ]; do
    sleep 60
    read_run
  done
}

read_run
[ "$path" = .github/workflows/release.yml ] || die "run $run is not a release (it runs $path)"

next=0
while :; do
  watch_run
  if [ "$conclusion" = success ]; then
    say "attempt $attempt succeeded"
    exit 0
  fi
  [ "$conclusion" = failure ] || die "attempt $attempt ended as $conclusion; not retrying"
  started=$(gh api "$api/jobs" --jq '[.jobs[] | select(.runner_id > 0)] | length') || die "cannot read the jobs of run $run"
  [ "$started" = 0 ] || die "attempt $attempt failed on a runner; read its log, it is not retried"
  [ "$next" -lt "${#waits[@]}" ] || die "no macOS runner after ${#waits[@]} retries; re-run the release later"

  say "attempt $attempt got no runner; next try in ${waits[$next]} minutes"
  sleep $((waits[next] * 60))
  next=$((next + 1))

  # Someone may have re-run it during the wait: then follow that attempt instead.
  failed=$attempt
  read_run
  [ "$attempt" = "$failed" ] || continue
  gh api -X POST "$api/rerun" >/dev/null || die "GitHub refused to re-run the release"
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    read_run
    [ "$attempt" = "$failed" ] || break
    sleep 30
  done
  [ "$attempt" != "$failed" ] || die "the re-run did not start"
  say "started attempt $attempt"
done
