#!/usr/bin/env bash
# nightly-tracker.sh — one standing issue per red nightly job (#7509).
#
# Reads the jobs of one e2e-nightly.yml run and, for each job:
#   red    opens "Nightly job is red: <job>", or comments on it if it is open
#   green  closes that issue if it is open, and drops its `in-progress` claim
#          (no workflow sees a close made with Actions' own token)
# A matrix job counts as one: red if any shard is. A skipped job changes
# nothing, since it says nothing. A cancelled job is red: this runs only when
# the run itself was not cancelled, and then it means a timeout.
#
# Environment: GH_TOKEN; API (.../repos/<owner>/<repo>); RUN_ID; RUN_URL;
# SHA and BRANCH, what the run tested. Needs curl and jq.
set -euo pipefail

: "${GH_TOKEN:?}" "${API:?}" "${RUN_ID:?}" "${RUN_URL:?}" "${BRANCH:?}"
SHA="${SHA:-unknown}"
SELF=nightly-tracker
PREFIX="Nightly job is red: "

api() {
  curl -sS --fail-with-body --retry 3 \
    -H "Authorization: Bearer ${GH_TOKEN}" \
    -H "Accept: application/vnd.github+json" \
    -H "X-GitHub-Api-Version: 2022-11-28" \
    "$@"
}

# One line per job: name, verdict, then a Markdown list of its red shards
# as a JSON string.
jobs=$(api "${API}/actions/runs/${RUN_ID}/jobs?per_page=100" | jq -c --arg self "$SELF" '
  [.jobs[] | select(.name != $self) | . + {base: (.name | sub(" \\(.*\\)$"; ""))}]
  | group_by(.base)[]
  | [.[] | select(.conclusion as $c
      | ["failure", "timed_out", "cancelled", "startup_failure"] | index($c))] as $red
  | {name: .[0].base,
     verdict: (if ($red | length) > 0 then "red"
               elif all(.[]; .conclusion == "success") then "green"
               else "none" end),
     shards: ($red | map("- [\(.name)](\(.html_url)): \(.conclusion)"
       + ([.steps[]? | select(.conclusion == "failure") | .name]
          | if length > 0 then ", at " + (map("\"" + . + "\"") | join(", ")) else "" end))
       | join("\n"))}')
[ -n "$jobs" ] || { echo "::error::run ${RUN_ID} lists no jobs"; exit 1; }

# The list, not the search API: search is eventually consistent, and a stale
# answer is a duplicate issue.
open=$(api "${API}/issues?state=open&labels=bug,ci&per_page=100" |
  jq -c '[.[] | select(.pull_request == null) | {number, title, labels: [.labels[]?.name]}]')

status=0
ok=1 # whether the last try worked
try() { # try <what> <api args...>: report a failed write and carry on
  local what="$1"
  shift
  ok=1
  if api -o /dev/null "$@"; then
    echo "$what"
  else
    ok=0
    echo "::error::failed: $what"
    status=1
  fi
}

while IFS= read -r job; do
  name=$(jq -r .name <<<"$job")
  verdict=$(jq -r .verdict <<<"$job")
  title="${PREFIX}${name}"
  number=$(jq -r --arg t "$title" '[.[] | select(.title == $t)][0].number // empty' <<<"$open")
  tested="[This run](${RUN_URL}) tested \`${SHA}\` on \`${BRANCH}\`."

  case "$verdict" in
    red)
      body=$(printf '%s\n\n%s' "$tested" "$(jq -r .shards <<<"$job")")
      if [ -n "$number" ]; then
        try "$name is red: commented on #$number" -X POST \
          -d "$(jq -n --arg b "$body" '{body: $b}')" "${API}/issues/${number}/comments"
      else
        body=$(printf '%s\n\n%s' "$body" \
          "Later red nights comment here. The first green night closes this issue. The job is \`${name}\` in \`.github/workflows/e2e-nightly.yml\`.")
        try "$name is red: opened an issue" -X POST \
          -d "$(jq -n --arg t "$title" --arg b "$body" '{title: $t, body: $b, labels: ["bug", "ci"]}')" \
          "${API}/issues"
      fi
      ;;
    green)
      if [ -n "$number" ]; then
        try "$name is green: commented on #$number" -X POST \
          -d "$(jq -n --arg b "Green again. ${tested}" '{body: $b}')" "${API}/issues/${number}/comments"
        try "$name is green: closed #$number" -X PATCH \
          -d '{"state":"closed","state_reason":"completed"}' "${API}/issues/${number}"
        if [ "$ok" -eq 1 ] && jq -e --argjson n "$number" 'any(.[]; .number == $n and (.labels | index("in-progress")))' >/dev/null <<<"$open"; then
          try "dropped in-progress from #$number" -X DELETE "${API}/issues/${number}/labels/in-progress"
        fi
      fi
      ;;
    *) echo "$name did not run" ;;
  esac
done <<<"$jobs"

exit "$status"
