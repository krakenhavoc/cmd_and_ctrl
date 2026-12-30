#!/usr/bin/env bash
# ci-test-shard.sh — what one CI test shard runs (#2766).
#
#   scripts/ci-test-shard.sh --names    the shard names, one per line, in
#                                       the order ci-cd.yml's matrix lists them
#   scripts/ci-test-shard.sh <name>     that shard's `go test` arguments, one
#                                       per line: -race unless the shard is
#                                       in NORACE, a -part flag if it is in
#                                       PARALLEL, then its packages'
#                                       import paths, sorted
#
# `server-test` in .github/workflows/ci-cd.yml is a matrix with one job per
# shard, each on its own runner, each running
#   go test -cover -timeout 30m <that shard's arguments>
# A test binary's wall clock is its package's, so the job used to last as
# long as internal/game. The heavy packages are PINNED below to shards of
# their own, chosen by measured package time (#2766); every other package
# lands in the last shard, `rest`, which `go list ./...` fills at run time.
# A new package is therefore tested with no edit here.
#
# A package of many serial tests is in PARALLEL: its shards run it with
# scripts/go-test-parallel.sh, one process per core, each shard taking one
# numbered part of the test list. Such a shard runs that one package.
#
# TestCITestShardsCoverEveryPackageOnce (server/internal/docsguard) holds
# the contract: every package in exactly one shard, or in exactly the
# parts of one PARALLEL package; the union is exactly `go list ./...`; and the
# workflow's matrix names every shard.
#
# To rebalance: move a package between the PINNED lines, change a package's
# parts, or add a line (and its name to the matrix in ci-cd.yml).
# A pinned package that no longer exists fails this script, so a rename
# cannot drop a package silently. A PINNED entry ending in /... pins every
# package of that tree (#5906: internal/cards/effects/... is the core, the
# card shards, effectstest and the test packages); it fails if the tree has
# no package. A PARALLEL line names one package, never a pattern. A package in
# EXCEPT is left out of a pinned tree and so lands in `rest`.
set -euo pipefail

MODULE=github.com/krakenhavoc/cmd_and_ctrl/server

# name, then the packages it runs, relative to the module.
# suite is pinned for its memory, not its time: under -race it holds every
# strength position at once and peaked at about 6 GiB (8 GB by #7426). In
# `rest`, beside other packages that each load the card catalog, that ran
# the 16 GB runner out of memory ("received a shutdown signal", exit 143).
# cmd/boteval runs the same whole strength suite (twice, current and
# pinned policy) and is pinned beside it for the same reason (#7426): in
# `rest` it reached 11 GB and ran the runner out of memory again. Both
# now set a soft memory limit near the suite's ~2 GB live size, which
# holds each to about 6 GB; together this shard peaks near 12 GB.
# protocol is pinned beside botarena for its memory too (#7408): under -race
# its tests peak at about 6.6 GB, legal's at 4.2 GB and decks' at 5.2 GB,
# and with all three in `rest` the runner ran out of memory again
# (shutdown signal, exit 143, five times on roll-up 46). botarena (3.4 GB)
# leaves room for it.
# coverage and deckcoverage are beside the card tests because, like them,
# each loads the whole catalog and starts no goroutine (NORACE below).
# services holds the packages that spend their time in SQLite and HTTP
# tests, about half of what `rest` used to run.
PINNED=(
  "effects internal/cards/effects/... internal/cards/coverage internal/deckcoverage"
  "bots internal/botarena internal/protocol"
  "suite internal/aiseat/suite cmd/boteval"
  "services cmd/server internal/accountdelete internal/db internal/draft internal/draftpacks internal/moderation internal/playmat internal/pods internal/users internal/ws"
)

# Packages a pinned tree leaves to `rest`. tests/cr holds the one card test
# written for the race detector (TestCachedLookupDefConcurrent), so it stays
# in a shard that has it.
EXCEPT=(
  internal/cards/effects/tests/cr
)

# Shards that run without -race (#7508). The card tests are serial, and
# under the detector they took 24 to 43 minutes on the 16 GB runner and
# sometimes ran it out of memory; without it the shard takes about 9 minutes
# from an empty cache and peaks under 8 GB. e2e-nightly.yml's `card-race`
# job runs these packages under -race every night. Only card packages may be
# here: TestOnlyCardPackagesSkipTheRaceDetector (internal/docsguard).
NORACE=(
  effects
)

# package, then the shards that share it (one -part each). One process per core
# took internal/game from about 35 minutes of tests to 12 on the 4-core runner,
# and internal/lobby from 15 to 9 (#7927, #7956), so one runner each is enough. To put
# a package on two runners, give its line a second shard name.
# internal/aiseat/heuristic (#9942, #10184): 4,670 serial tests. In `rest`,
# under -race -cover, they took 1174-1603 s of the 1800 s timeout, then all of
# it (promotion #10178, 2026-12-29: "test timed out after 30m0s", no test hung).
# The coverage counters cost most of that: alone on a 4-core machine it takes
# 202 s serially under -race, and its tests run about 10 times slower under
# -race -cover (874 s against 88 s for the first 565). Here it takes about
# 95 s of tests after a two-minute build. go-test-parallel.sh measures no coverage, here as in the
# game and lobby shards.
PARALLEL=(
  "internal/game game"
  "internal/lobby lobby"
  "internal/aiseat/heuristic heuristic"
)

REST=rest

die() {
  echo "ci-test-shard: $*" >&2
  exit 2
}

usage() {
  sed -n '2,9p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -eq 1 ] || usage
want="$1"

if [ "$want" = "--names" ]; then
  for line in "${PARALLEL[@]}"; do
    read -r -a f <<<"$line"
    printf '%s\n' "${f[@]:1}"
  done
  for line in "${PINNED[@]}"; do
    echo "${line%% *}"
  done
  echo "$REST"
  exit 0
fi

server_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../server" && pwd)"
all="$(cd "$server_dir" && go list ./...)" || die "go list ./... failed"

declare -A taken=() # package -> shard(s) that run it
declare -A names=()
declare -A except=() # packages a pinned tree leaves alone

for rel in "${EXCEPT[@]}"; do
  grep -qxF "$MODULE/$rel" <<<"$all" || die "$rel is in EXCEPT but go list ./... has no such package"
  except["$MODULE/$rel"]=1
done

claim() { # claim <package-relative> <owner>; a trailing /... claims the tree
  if [[ "$1" == */... ]]; then
    local base="$MODULE/${1%/...}" pkg found=
    while IFS= read -r pkg; do
      if [ "$pkg" = "$base" ] || [[ "$pkg" == "$base"/* ]]; then
        [ -z "${except[$pkg]:-}" ] || continue
        claim_one "$pkg" "${pkg#"$MODULE"/}" "$2"
        found=1
      fi
    done <<<"$all"
    [ -n "$found" ] || die "$1 is pinned to $2 but go list ./... has no package under it"
    return
  fi
  grep -qxF "$MODULE/$1" <<<"$all" || die "$1 is pinned to $2 but go list ./... has no such package"
  claim_one "$MODULE/$1" "$1" "$2"
}

claim_one() { # claim_one <import path> <package-relative> <owner>
  [ -z "${taken[$1]:-}" ] || die "$2 is in both ${taken[$1]} and $3"
  taken[$1]="$3"
}

name_ok() {
  [ "$1" != "$REST" ] || die "a pinned or parallel shard may not be called '$REST'"
  [ -z "${names[$1]:-}" ] || die "two shards are called '$1'"
  names[$1]=1
}

for line in "${PARALLEL[@]}"; do
  read -r -a f <<<"$line"
  [ "${#f[@]}" -ge 2 ] || die "a PARALLEL line is <package> <shard>...: '$line'"
  claim "${f[0]}" "${f[*]:1}"
  for ((i = 1; i < ${#f[@]}; i++)); do
    name_ok "${f[i]}"
    if [ "$want" = "${f[i]}" ]; then
      split_out=$(printf '%s\n' "-part=$i/$((${#f[@]} - 1))" "$MODULE/${f[0]}")
    fi
  done
done

for line in "${PINNED[@]}"; do
  read -r -a f <<<"$line"
  name_ok "${f[0]}"
  for rel in "${f[@]:1}"; do
    claim "$rel" "${f[0]}"
  done
done

race=-race
for name in "${NORACE[@]}"; do
  [ "$name" = "$REST" ] || [ -n "${names[$name]:-}" ] || die "NORACE names '$name', which is no shard"
  [ "$want" != "$name" ] || race=
done
[ "$want" = "$REST" ] || [ -n "${names[$want]:-}" ] || die "no shard named '$want' (see --names)"
[ -z "$race" ] || echo "$race"

if [ -n "${split_out:-}" ]; then
  echo "$split_out"
  exit 0
fi

if [ "$want" = "$REST" ]; then
  while IFS= read -r pkg; do
    [ -n "${taken[$pkg]:-}" ] || echo "$pkg"
  done <<<"$all" | sort
  exit 0
fi

for pkg in "${!taken[@]}"; do
  [ "${taken[$pkg]}" != "$want" ] || echo "$pkg"
done | sort
