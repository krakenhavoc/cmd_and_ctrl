#!/usr/bin/env bash
# printed-ability-rows.sh — propose the declared printed-ability groupings
# (S82 GAP12, #6479): for every catalogued creature face whose grouping
# game.PrintedAbilitiesOf cannot derive, write a declaration to
# server/internal/cards/effects/printed_ability_rows.txt, and rewrite
# server/internal/cards/coverage/testdata/creature_faces.txt from the dump.
# Lines already in the file that still fit are kept, so hand fixes survive
# a re-run. What it cannot place is written to the report; hand-fix those
# lines (the grouping spelling is game.FormatPrintedAbilityRows'), then
# re-run until TestEveryCreatureFaceHasACompletePrintedGrouping passes.
#
#   scripts/printed-ability-rows.sh <scryfall dump.json> [report file] [-fresh]
#
# A hand-fixed line ends in a fourth tab-separated field, "hand"; with
# -fresh every other line is proposed again from scratch.
#
# Run it from the repository root. It uses the Go on PATH; without one
# (AGENTS.md §5) it runs under scripts/go-docker.sh.
set -euo pipefail

dump="${1:?usage: scripts/printed-ability-rows.sh <scryfall dump.json> [report file]}"
report="${2:-${TMPDIR:-/tmp}/printed-ability-rows-report.txt}"
dump="$(cd "$(dirname "$dump")" && pwd)/$(basename "$dump")"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

args=(test -count=1 -p 1 ./internal/cards/coverage/ -run 'TestProposePrintedAbilityRows$' -v
  -propose-printed-rows -printed-rows-report "$report")
if [ "${3:-}" = "-fresh" ]; then
  args+=(-printed-rows-fresh)
fi
if command -v go >/dev/null 2>&1; then
  (cd "$root/server" && CMDCTRL_SCRYFALL_DUMP="$dump" go "${args[@]}")
else
  echo "no local go: copy the dump under the repository and run scripts/go-docker.sh go ${args[*]} with CMDCTRL_SCRYFALL_DUMP set" >&2
  exit 1
fi
echo "report: $report"
