#!/usr/bin/env bash
# Closes the issues a develop → main promotion completed (#6532).
#
# GitHub applies closing keywords only to PRs into the default branch. Feature
# PRs here target develop and are squash-merged; a later merge-commit PR
# promotes them to main. Once that lands, this walks the promotion's commits
# back to each original develop PR, reads the closing directives at the start
# of lines in its `## Issues` section and closes those issues with a comment.
# A closing line anywhere else in the body closes nothing and prints a warning.
# It also drops their `in-progress` label: a close made with Actions' own token
# starts no workflow, so issue-claim-release.yml never sees it.
#
# The develop PR may come from a fork (#7607). Its author can still edit the
# body after the merge, and REST doesn't say that a body was edited, so an edit
# before the promotion can add or drop an issue here. The reach is small: only
# open issues of this repository are closed, each with a comment naming the PR,
# and reopening one undoes it.
#
# Usage (from .github/workflows/main-promotion-issue-close.yml):
#   scripts/main-promotion-issue-close.sh resolve <sha>   # print the merged promotion PR whose merge commit is <sha>, or nothing
#   scripts/main-promotion-issue-close.sh latest          # print the most recently merged promotion PR
#   scripts/main-promotion-issue-close.sh close <pr>      # close the issues promotion <pr> completed
#
# Environment: GH_TOKEN (gh's token), REPOSITORY (owner/name; default
# krakenhavoc/cmd_and_ctrl). DRY_RUN=true reads everything and prints
# "Would close" lines; it writes nothing.
#
# Idempotent: closed issues are skipped (bar a leftover `in-progress`), and
# the comment carries a marker keyed on promotion and issue, so a rerun (or a
# second run for the same promotion) never comments twice. It only makes REST
# calls keyed on numbers and SHAs; PR bodies are data, never code.
set -euo pipefail

REPOSITORY="${REPOSITORY:-krakenhavoc/cmd_and_ctrl}"
DRY_RUN="${DRY_RUN:-false}"
REPO_API="repos/${REPOSITORY}"
CLAIM_LABEL="in-progress"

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

# api_write METHOD PATH JSON: one attempt, the response discarded.
api_write() {
  printf '%s' "$3" | gh api -X "$1" -H "X-GitHub-Api-Version: 2022-11-28" --input - "$2" >/dev/null
}

# claimed ISSUE_JSON: whether the issue carries the claim label.
claimed() {
  jq -e --arg label "${CLAIM_LABEL}" 'any(.labels[]?; .name == $label)' >/dev/null <<<"$1"
}

# drop_claim ISSUE_PATH: one attempt, like api_write.
drop_claim() {
  gh api -X DELETE -H "X-GitHub-Api-Version: 2022-11-28" "$1/labels/${CLAIM_LABEL}" >/dev/null
}

# A promotion is a merged PR into main from this repository's develop, or from
# a promote/* branch cut from it (#7517).
# shellcheck disable=SC2016 # a jq program; $repository is a jq variable
PROMOTION_FILTER='.merged_at != null
  and .base.ref == "main"
  and (.head.ref == "develop" or (.head.ref | startswith("promote/")))
  and .head.repo.full_name == $repository'

cmd_resolve() {
  local sha="$1"
  [[ "${sha}" =~ ^[0-9a-f]{40}$ ]] || { echo "resolve: not a commit SHA: ${sha}" >&2; exit 2; }
  api_get "${REPO_API}/commits/${sha}/pulls" | jq -r \
    --arg repository "${REPOSITORY}" --arg sha "${sha}" \
    "[.[] | select(${PROMOTION_FILTER} and .merge_commit_sha == \$sha)] | first | .number // empty"
}

cmd_latest() {
  api_get "${REPO_API}/pulls?state=closed&base=main&sort=updated&direction=desc&per_page=50" | jq -r \
    --arg repository "${REPOSITORY}" \
    "[.[] | select(${PROMOTION_FILTER})] | sort_by(.merged_at) | last | .number // empty"
}

# extract_issue_numbers BODY [WHOLE]: the issue numbers of the closing
# directives in BODY's `## Issues` section, one per line; with WHOLE=1, of
# those anywhere in BODY. Prints digits only.
extract_issue_numbers() {
  local pr_body="$1" whole="${2:-0}"
  local issues_section

  # Track fences and comments across the whole body. That prevents a
  # documentation example containing its own ## Issues heading from
  # becoming the real automation section. Indented code and quotes
  # are ignored for the same reason.
  issues_section=$(
    printf '%s\n' "${pr_body}" | awk -v whole="${whole}" '
      function opens_fence(s,    text, char, n) {
        text = s
        sub(/^[ ]*/, "", text)
        char = substr(text, 1, 1)
        if (char != "`" && char != "~") { return 0 }
        n = 0
        while (substr(text, n + 1, 1) == char) { n++ }
        if (n < 3) { return 0 }
        fence_char = char
        fence_length = n
        return 1
      }
      function closes_fence(s,    text, n, rest) {
        if (s ~ /^    / || s ~ /^\t/) { return 0 }
        text = s
        sub(/^[ ]*/, "", text)
        n = 0
        while (substr(text, n + 1, 1) == fence_char) { n++ }
        rest = substr(text, n + 1)
        return n >= fence_length && rest ~ /^[[:space:]]*$/
      }
      BEGIN { active = whole; fenced = 0; comment = 0 }
      {
        line = $0
        if (fenced) {
          if (closes_fence(line)) { fenced = 0 }
          next
        }
        if (comment) {
          if (line ~ /-->/) { comment = 0 }
          next
        }
        if (line ~ /^    / || line ~ /^\t/) { next }
        if (opens_fence(line)) {
          fenced = 1
          next
        }
        if (line ~ /<!--/) {
          if (line !~ /-->/) { comment = 1 }
          next
        }
        if (line ~ /^[[:space:]]*>/) { next }
        if (tolower(line) ~ /^[ ]*##[[:space:]]+issues[[:space:]]*$/) {
          active = 1
          next
        }
        if (active && !whole && line ~ /^[ ]*##[[:space:]]+/) { exit }
        if (active) { print line }
      }
    '
  )

  # A directive must begin the line. This accepts either
  # "Closes #1, #2" or GitHub's "Closes #1, fixes #2" form, and
  # stops before a later "Relates"/"Tracker" clause. The boundary
  # check rejects prose, cross-repo references and malformed #12abc.
  printf '%s\n' "${issues_section}" | perl -ne '
    my $kw = qr/(?:close(?:s|d)?|fix(?:es|ed)?|resolve(?:s|d)?)/i;
    if (/^\s*(?:[-*]\s*)?($kw(?:\s*:\s*|\s+)#[1-9]\d*(?:\s*,\s*(?:$kw(?:\s*:\s*|\s+))?#[1-9]\d*)*)(?=$|[\s,.;:·—–()])/) {
      my $directives = $1;
      while ($directives =~ /#([1-9]\d*)/g) { print "$1\n" }
    }
  '
}

cmd_close() {
  local promotion="$1"
  [[ "${promotion}" =~ ^[1-9][0-9]*$ ]] || { echo "close: not a PR number: ${promotion}" >&2; exit 2; }

  local pr_json
  pr_json=$(api_get "${REPO_API}/pulls/${promotion}")
  if ! jq -e --arg repository "${REPOSITORY}" "${PROMOTION_FILTER}" >/dev/null <<<"${pr_json}"; then
    echo "::error::#${promotion} is not a merged develop → main promotion."
    exit 1
  fi

  # GitHub's pull-request commits endpoint is capped at 250. Failing is
  # safer than silently leaving issues open; normal promotions here are
  # a few dozen commits.
  local commits
  commits=$(jq -r '.commits' <<<"${pr_json}")
  if [ "${commits}" -gt 250 ]; then
    echo "::error::Promotion #${promotion} has ${commits} commits; the GitHub API can expose only 250. Split the promotion or close its issues manually."
    exit 1
  fi

  # GitHub preserves the association between a develop PR and its
  # squash commit. Promotion PRs use merge commits, so their commit list
  # is the lossless bridge back to each original PR body. The PR's base must
  # be this repository's develop; its head may be a fork, or null once that
  # fork is deleted.
  declare -A source_pr_bodies=()
  local page=1 commits_json commit_count commit_sha pulls_json source_pr body_base64
  local -a commit_shas
  while :; do
    commits_json=$(api_get "${REPO_API}/pulls/${promotion}/commits?per_page=100&page=${page}")
    commit_count=$(jq 'length' <<<"${commits_json}")
    mapfile -t commit_shas < <(jq -r '.[].sha' <<<"${commits_json}")

    for commit_sha in "${commit_shas[@]}"; do
      pulls_json=$(api_get "${REPO_API}/commits/${commit_sha}/pulls")
      while IFS=$'\t' read -r source_pr body_base64; do
        [ -n "${source_pr}" ] || continue
        source_pr_bodies["${source_pr}"]="${body_base64}"
      done < <(
        jq -r \
          --arg repository "${REPOSITORY}" \
          --argjson promotion "${promotion}" \
          '.[]
            | select(
                .number != $promotion
                and .base.repo.full_name == $repository
                and .base.ref == "develop"
                and .merged_at != null
              )
            | [.number, ((.body // "") | @base64)]
            | @tsv' <<<"${pulls_json}"
      )
    done

    if [ "${commit_count}" -lt 100 ]; then
      break
    fi
    page=$((page + 1))
  done

  if [ "${#source_pr_bodies[@]}" -eq 0 ]; then
    echo "Promotion PR #${promotion} contains no associated develop PRs."
    return 0
  fi

  declare -A issue_sources=() directives_read=()
  local -a source_pr_numbers
  local pr_body issue_number
  mapfile -t source_pr_numbers < <(printf '%s\n' "${!source_pr_bodies[@]}" | sort -n)
  for source_pr in "${source_pr_numbers[@]}"; do
    pr_body=$(printf '%s' "${source_pr_bodies[${source_pr}]}" | base64 --decode)
    directives_read=()
    while read -r issue_number; do
      [ -n "${issue_number}" ] || continue
      directives_read["${issue_number}"]=1
      if [ -z "${issue_sources[${issue_number}]+present}" ]; then
        issue_sources["${issue_number}"]="${source_pr}"
      fi
    done < <(extract_issue_numbers "${pr_body}")
    # PR text can hold workflow commands: print only the two numbers.
    while read -r issue_number; do
      if [ -n "${issue_number}" ] && [ -z "${directives_read[${issue_number}]+present}" ]; then
        echo "::warning::PR #${source_pr} has a closing line for #${issue_number} outside its '## Issues' section, so it closes nothing. If #${issue_number} is done, close it by hand."
      fi
    done < <(extract_issue_numbers "${pr_body}" 1 | sort -nu)
  done

  if [ "${#issue_sources[@]}" -eq 0 ]; then
    echo "The promoted develop PRs contain no explicit close directives in ## Issues sections."
    return 0
  fi

  local -a failures=() issue_numbers
  local issue_path issue_json marker marker_found comment_page comments_json comment_payload
  mapfile -t issue_numbers < <(printf '%s\n' "${!issue_sources[@]}" | sort -n)
  for issue_number in "${issue_numbers[@]}"; do
    source_pr="${issue_sources[${issue_number}]}"
    issue_path="${REPO_API}/issues/${issue_number}"

    if ! issue_json=$(api_get "${issue_path}"); then
      failures+=("read #${issue_number}")
      continue
    fi
    if jq -e 'has("pull_request")' >/dev/null <<<"${issue_json}"; then
      echo "Skipping #${issue_number}: it is a pull request, not an issue."
      continue
    fi
    if [ "$(jq -r '.state' <<<"${issue_json}")" != "open" ]; then
      echo "Skipping #${issue_number}: it is already closed."
      # Left by a run that closed the issue and then failed on the label.
      if claimed "${issue_json}"; then
        if [ "${DRY_RUN}" = "true" ]; then
          echo "Would drop ${CLAIM_LABEL} from #${issue_number}."
        elif drop_claim "${issue_path}"; then
          echo "Dropped ${CLAIM_LABEL} from #${issue_number}."
        else
          failures+=("drop ${CLAIM_LABEL} from #${issue_number}")
        fi
      fi
      continue
    fi

    marker="<!-- cmdctrl-main-closeout:promotion-${promotion}:issue-${issue_number} -->"
    marker_found=0
    comment_page=1
    while :; do
      if ! comments_json=$(api_get "${issue_path}/comments?per_page=100&page=${comment_page}"); then
        failures+=("read comments for #${issue_number}")
        marker_found=-1
        break
      fi
      if jq -e --arg marker "${marker}" \
        'any(.[]; .body | contains($marker))' \
        >/dev/null <<<"${comments_json}"; then
        marker_found=1
        break
      fi
      if [ "$(jq 'length' <<<"${comments_json}")" -lt 100 ]; then
        break
      fi
      comment_page=$((comment_page + 1))
    done
    if [ "${marker_found}" -lt 0 ]; then
      continue
    fi

    if [ "${DRY_RUN}" = "true" ]; then
      echo "Would close #${issue_number}: PR #${source_pr} reached main in #${promotion}$([ "${marker_found}" -eq 1 ] && echo ' (already commented)')."
      continue
    fi

    if [ "${marker_found}" -eq 0 ]; then
      comment_payload=$(jq -nc \
        --arg marker "${marker}" \
        --arg source "#${source_pr}" \
        --arg promotion "#${promotion}" \
        '{body: ($marker + "\nClosing automatically because feature PR " + $source + ", which explicitly marked this issue complete in its `## Issues` section, reached `main` in promotion PR " + $promotion + ".")}')
      if ! api_write POST "${issue_path}/comments" "${comment_payload}"; then
        failures+=("comment on #${issue_number}")
        continue
      fi
    fi

    if ! api_write PATCH "${issue_path}" '{"state":"closed","state_reason":"completed"}'; then
      failures+=("close #${issue_number}")
      continue
    fi
    echo "Closed #${issue_number}: PR #${source_pr} reached main in #${promotion}."
    if claimed "${issue_json}" && ! drop_claim "${issue_path}"; then
      failures+=("drop ${CLAIM_LABEL} from #${issue_number}")
    fi
  done

  if [ "${#failures[@]}" -gt 0 ]; then
    printf '::error::Issue closeout failure: %s\n' "${failures[@]}"
    exit 1
  fi
}

case "${1:-}" in
  resolve) [ $# -eq 2 ] || { echo "usage: $0 resolve <sha>" >&2; exit 2; }; cmd_resolve "$2" ;;
  latest) cmd_latest ;;
  close) [ $# -eq 2 ] || { echo "usage: $0 close <pr>" >&2; exit 2; }; cmd_close "$2" ;;
  *) sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//' >&2; exit 2 ;;
esac
