#!/usr/bin/env bash
# Exit 0 only when the pull request's current head has green checks and no conflict.
# Usage: check.sh PR_NUMBER [owner/repo]   (default repo: elaous/opendocs)
set -euo pipefail

pr="${1:?usage: check.sh PR_NUMBER [owner/repo]}"
repo="${2:-elaous/opendocs}"

read -r head state draft < <(gh api "repos/$repo/pulls/$pr" --jq '[.head.sha, .mergeable_state, .draft] | @tsv')
echo "head $head, mergeable_state $state, draft $draft"

runs=$(gh api "repos/$repo/commits/$head/check-runs?per_page=100" --jq '.check_runs[] | [.name, .status, (.conclusion // "-")] | @tsv')
printf '%s\n' "$runs"

bad=0
if [ -n "$runs" ]; then
  while IFS=$'\t' read -r name status conclusion; do
    case "$status:$conclusion" in
      completed:success | completed:skipped | completed:neutral) ;;
      *) echo "NOT READY: $name is $status/$conclusion"; bad=1 ;;
    esac
  done <<<"$runs"
fi
if [ "$state" != "clean" ]; then
  echo "NOT READY: mergeable_state is $state"
  bad=1
fi
if [ "$bad" -eq 0 ]; then
  echo "READY: head $head"
fi
exit "$bad"
