#!/usr/bin/env bash
# Deletes the lane branches a merged roll-up took (#7510, docs/lanes.md).
#
# A roll-up cherry-picks its branches, so GitHub's "Automatically delete head
# branches" never removes them. When the roll-up lane takes branches it records
# them on the queue issue (#6980):
#   TAKEN into #<pr> ...
#   - `<branch>` at <full sha>
# Once that PR is on develop, this deletes each branch that still points at the
# recorded commit.
#
# Usage (from .github/workflows/rollup-branch-cleanup.yml):
#   scripts/rollup-branch-cleanup.sh resolve <sha>   # print the develop PR whose merge commit is <sha>, or nothing
#   scripts/rollup-branch-cleanup.sh latest          # print the newest merged PR that has a TAKEN record, or nothing
#   scripts/rollup-branch-cleanup.sh clean <pr>      # delete the branches <pr> took
#
# Environment: GH_TOKEN (gh's token), REPOSITORY (owner/name; default
# krakenhavoc/cmd_and_ctrl), QUEUE_ISSUE (default 6980). `clean` runs in a
# checkout whose `origin` it may push to. DRY_RUN=true prints "Would delete"
# and deletes nothing.
#
# The queue issue is public, so a comment counts only when its author is the
# owner, a member or a collaborator. A branch is kept when:
#   - it is develop, main, a promote/ branch, or has no "/" in its name;
#   - a later comment returned it (its first word is RETURNED);
#   - an open PR has it as its head or its base;
#   - it moved: it holds work the roll-up did not take. The delete itself is a
#     push with a lease on the recorded commit, so a push that lands between
#     the check and the delete still wins.
# Comments are data, never code. A rerun finds the branches gone.
set -euo pipefail
# A failed read stops the run; it must never look like "no open PR".
shopt -s inherit_errexit

REPOSITORY="${REPOSITORY:-krakenhavoc/cmd_and_ctrl}"
QUEUE_ISSUE="${QUEUE_ISSUE:-6980}"
DRY_RUN="${DRY_RUN:-false}"
REPO_API="repos/${REPOSITORY}"

# api_get PATH: GET with three attempts, body on stdout.
api_get() {
  local attempt
  for attempt in 1 2 3; do
    if gh api -H "X-GitHub-Api-Version: 2022-11-28" "$1"; then
      return 0
    fi
    [ "${attempt}" -lt 3 ] && sleep $((attempt * 5))
  done
  return 1
}

# queue_comments SINCE: the trusted comments on the queue updated since then,
# as one JSON array, oldest first.
queue_comments() {
  local page=1 body all='[]'
  while :; do
    body=$(api_get "${REPO_API}/issues/${QUEUE_ISSUE}/comments?since=$1&per_page=100&page=${page}")
    all=$(jq -c --slurpfile more <(printf '%s' "${body}") '. + $more[0]' <<<"${all}")
    [ "$(jq length <<<"${body}")" -eq 100 ] || break
    page=$((page + 1))
  done
  jq -c '[.[] | select(.author_association | IN("OWNER", "MEMBER", "COLLABORATOR"))] | sort_by(.created_at)' <<<"${all}"
}

resolve() {
  api_get "${REPO_API}/commits/$1/pulls" | jq -r --arg sha "$1" \
    '[.[] | select(.merged_at != null and .base.ref == "develop" and .merge_commit_sha == $sha)][0].number // empty'
}

latest() {
  local since pr
  since=$(date -u -d '7 days ago' +%Y-%m-%dT%H:%M:%SZ)
  for pr in $(queue_comments "${since}" | jq -r '[.[].body | capture("^TAKEN into #(?<pr>[0-9]+)\\b") | .pr] | reverse | reduce .[] as $p ([]; if index($p) then . else . + [$p] end) | .[]'); do
    if api_get "${REPO_API}/pulls/${pr}" | jq -e '.merged_at != null and .base.ref == "develop"' >/dev/null; then
      echo "${pr}"
      return
    fi
  done
}

# remote_sha BRANCH: the commit origin's branch points at, or nothing.
remote_sha() {
  git ls-remote origin "refs/heads/$1" | cut -f1
}

# open_prs BRANCH: how many open PRs have the branch as their head or base.
open_prs() {
  local ref heads bases owner="${REPOSITORY%%/*}"
  ref=$(jq -rn --arg b "$1" '$b | @uri')
  heads=$(api_get "${REPO_API}/pulls?state=open&head=${owner}:${ref}")
  bases=$(api_get "${REPO_API}/pulls?state=open&base=${ref}")
  jq -n --argjson h "${heads}" --argjson b "${bases}" '($h | length) + ($b | length)'
}

clean() {
  local pr="$1" pull since comments taken branch sha returned now prs failed=0
  [[ "${pr}" =~ ^[0-9]+$ ]] || { echo "::error::not a PR number: ${pr}"; return 1; }
  pull=$(api_get "${REPO_API}/pulls/${pr}")
  if ! jq -e '.merged_at != null and .base.ref == "develop"' >/dev/null <<<"${pull}"; then
    echo "#${pr} is not merged into develop; nothing to delete."
    return
  fi
  # The record is written once the PR exists, so none is older than it.
  since=$(jq -r .created_at <<<"${pull}")
  comments=$(queue_comments "${since}")
  # One line per branch: name, recorded commit, whether it was returned later.
  # A branch taken twice into one PR keeps its last record.
  taken=$(jq -r --arg pr "${pr}" '
    . as $all
    | [ .[] | select(.body | test("^TAKEN into #" + $pr + "\\b")) | .created_at as $at
        | .body | scan("`([^`\\s]+)` at ([0-9a-f]{40})\\b") | {branch: .[0], sha: .[1], at: $at} ]
    | group_by(.branch) | map(max_by(.at)) | .[]
    | . as $t
    | [ .branch, .sha, (any($all[]; .created_at > $t.at and (.body | test("^RETURNED\\b")) and (.body | contains("`" + $t.branch + "`"))) | tostring) ]
    | @tsv' <<<"${comments}")
  if [ -z "${taken}" ]; then
    echo "#${pr} has no TAKEN record on #${QUEUE_ISSUE}; nothing to delete."
    return
  fi

  while IFS=$'\t' read -r branch sha returned; do
    case "${branch}" in
      develop | main | promote/*) echo "Kept ${branch}: never deleted here"; continue ;;
      */*) ;;
      *) echo "Kept ${branch}: not a lane branch name"; continue ;;
    esac
    if ! git check-ref-format "refs/heads/${branch}"; then
      echo "Kept an entry that is not a branch name"
      continue
    fi
    if [ "${returned}" = true ]; then
      echo "Kept ${branch}: returned after it was taken"
      continue
    fi
    now=$(remote_sha "${branch}")
    if [ -z "${now}" ]; then
      echo "Already gone: ${branch}"
      continue
    fi
    if [ "${now}" != "${sha}" ]; then
      echo "Kept ${branch}: it moved from ${sha} to ${now}"
      continue
    fi
    prs=$(open_prs "${branch}")
    if [ "${prs}" -gt 0 ]; then
      echo "Kept ${branch}: an open PR uses it"
      continue
    fi
    if [ "${DRY_RUN}" = true ]; then
      echo "Would delete ${branch} at ${sha}"
    elif git push --quiet --force-with-lease="refs/heads/${branch}:${sha}" origin ":refs/heads/${branch}"; then
      echo "Deleted ${branch} at ${sha}"
    elif [ "$(remote_sha "${branch}")" != "${sha}" ]; then
      echo "Kept ${branch}: it moved while this ran"
    else
      echo "::error::could not delete ${branch} at ${sha}"
      failed=1
    fi
  done <<<"${taken}"
  return "${failed}"
}

case "${1:-}" in
  resolve) resolve "${2:?resolve needs a commit}" ;;
  latest) latest ;;
  clean) clean "${2:?clean needs a PR number}" ;;
  *) echo "usage: $0 resolve <sha> | latest | clean <pr>" >&2; exit 2 ;;
esac
