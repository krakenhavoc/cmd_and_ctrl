#!/usr/bin/env bash
# go-test-budget.sh — hold each test binary of a CI shard to a time budget
# (#9942, churn audit #9917 cause 3).
#
#   scripts/go-test-budget.sh <go test output file>
#
# server-test runs `go test -timeout 30m`, and that timeout applies to each
# test binary, so it is a per-package limit. A package that grows past it
# fails with a goroutine dump and no test to blame. In December
# internal/aiseat/heuristic reached 1603 s of the 1800 s in `rest`, and
# nothing in CI said so. This script reads what the shard's `go test` (or
# scripts/go-test-parallel.sh) printed and checks each package's time:
#
#   WARN  (default 900 s, half the timeout)  a ::warning:: annotation
#   FAIL  (default 1500 s)                   an ::error:: annotation, exit 1
#
# It reads `ok|FAIL <pkg> <N>s` lines from go test and `ok|FAIL <pkg> part
# I/N: ... in <N>s` lines from go-test-parallel.sh (test time, not the
# build). Override the limits with GO_TEST_BUDGET_WARN and
# GO_TEST_BUDGET_FAIL (seconds). TestGoTestBudget (internal/docsguard) holds
# its contract.
set -euo pipefail

warn="${GO_TEST_BUDGET_WARN:-900}"
fail="${GO_TEST_BUDGET_FAIL:-1500}"

if [ $# -ne 1 ] || [ ! -r "$1" ]; then
  sed -n '2,22p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//' >&2
  exit 2
fi

awk -v warn="$warn" -v fail="$fail" '
  # go test: "ok  \t<pkg>\t12.345s[\tcoverage: ...]" (also "FAIL\t<pkg>\t...")
  /^(ok|FAIL)[ \t]+[^ \t]+[ \t]+[0-9.]+s([ \t]|$)/ {
    pkg = $2; secs = $3; sub(/s$/, "", secs); check(pkg, secs); next
  }
  # go-test-parallel.sh: "ok <pkg> part 1/1: 4245 of 4245 tests in 77s"
  /^(ok|FAIL) [^ ]+ part [0-9]+\/[0-9]+: .* in [0-9]+s$/ {
    secs = $NF; sub(/s$/, "", secs); part = $4; sub(/:$/, "", part); check($2 " part " part, secs); next
  }
  function check(pkg, secs) {
    n++
    if (secs + 0 >= fail + 0) {
      printf "::error title=Test time budget::%s took %ds, over its %ds budget (go test -timeout is 30m). Move it out of a crowded shard or split it: scripts/ci-test-shard.sh.\n", pkg, secs, fail
      over = 1
    } else if (secs + 0 >= warn + 0) {
      printf "::warning title=Test time budget::%s took %ds, past its %ds warning line (it fails at %ds; go test -timeout is 30m). See scripts/ci-test-shard.sh.\n", pkg, secs, warn, fail
    }
  }
  END {
    printf "go-test-budget: %d package times read; warn at %ds, fail at %ds\n", n, warn, fail
    if (n == 0) { print "::error title=Test time budget::no package times found in the go test output"; exit 1 }
    exit over
  }
' "$1"
