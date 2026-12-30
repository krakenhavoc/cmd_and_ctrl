#!/usr/bin/env bash
# go-test-parallel.sh — run one package's tests in several processes at once.
#
#   scripts/go-test-parallel.sh [-part=I/N] [go test build flags...] <package>
#   scripts/go-test-parallel.sh -race ./internal/game
#
# -part=I/N runs the I-th of N equal parts, for a package split over machines.
#
# A package whose tests are serial uses one core however many the machine
# has: internal/game, internal/lobby and internal/aiseat/heuristic are like that. This builds the test binary once, lists its top-level
# tests, and lets one process per core take the next batch until none are
# left. Tests stay serial inside a process and share nothing between
# processes but the package's directory, so a test that reads package state
# needs no change.
#
# A batch prints only if it fails. The run fails if a batch fails, or if any
# listed test did not report a result, so no test can be dropped silently.
#
# JOBS (default: one per core) and BATCH (default 40 tests) tune it.
set -euo pipefail

part=1 parts=1 args=()
for a in "$@"; do
  case "$a" in
    -part=*) IFS=/ read -r part parts <<<"${a#-part=}" ;;
    *) args+=("$a") ;;
  esac
done
if [ "${#args[@]}" -eq 0 ] || ! [ "$part" -ge 1 ] || ! [ "$part" -le "$parts" ]; then
  sed -n '2,8p' "${BASH_SOURCE[0]}" >&2
  exit 2
fi
pkg="${args[-1]}"
cd "$(dirname "${BASH_SOURCE[0]}")/../server"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
start=$SECONDS
go test -c -o "$work/test.bin" "${args[@]}"
dir="$(go list -f '{{.Dir}}' "$pkg")"
cd "$dir"
"$work/test.bin" -test.list . | grep -E '^(Test|Example|Fuzz)' |
  awk -v i="$part" -v n="$parts" 'NR % n == i % n' >"$work/tests"
total=$(wc -l <"$work/tests")
echo "$pkg part $part/$parts: $total tests, built in $((SECONDS - start))s"

split -l "${BATCH:-40}" -d -a 4 "$work/tests" "$work/batch."
cat >"$work/run" <<'EOF'
#!/usr/bin/env bash
batch="$1"
names="$(paste -sd'|' "$batch")"
if ! "${batch%/*}/test.bin" -test.v -test.timeout=30m -test.run="^($names)\$" >"$batch.log" 2>&1; then
  touch "$batch.failed"
fi
EOF
chmod +x "$work/run"
begin=$SECONDS
printf '%s\n' "$work"/batch.???? | xargs -P "${JOBS:-$(nproc)}" -n 1 "$work/run"

status=0
for f in "$work"/batch.*.failed; do
  [ -e "$f" ] || continue
  status=1
  cat "${f%.failed}.log"
done
cat "$work"/batch.*.log | sed -nE 's/^--- (PASS|FAIL|SKIP): ([^ ]+) .*/\2/p' | sort -u >"$work/ran"
missing="$(sort -u "$work/tests" | comm -23 - "$work/ran")"
if [ -n "$missing" ]; then
  echo "these tests reported no result:"
  echo "$missing"
  status=1
fi
[ "$status" = 0 ] && result=ok || result=FAIL
echo "$result $pkg part $part/$parts: $(wc -l <"$work/ran") of $total tests in $((SECONDS - begin))s"
exit "$status"
