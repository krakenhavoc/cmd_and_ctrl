package aiseat_test

import (
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// permove_cost_test.go measures what one applied move costs in a
// four-heuristic game (#3615). The nightly's whole-game tests are
// bounded by the wall clock, and between 11-28 and 12-11 the cost of a
// move rose ~40% without any single commit standing out (#6561), so
// the number needs a fixed, replayable game to be read off.
//
// The game is seed 7354 (TestAFreeTableSpendsNothing's) played
// LOCKSTEP to turn 20, so the same moves are made in the same order on
// every run and two builds are measured on the same work. Opt in:
//
//	AISEAT_PERF=1 go test ./internal/aiseat/ -run TestPerMoveCost -v
//
// AISEAT_PERF_SEEDS (comma-separated) plays other seeds, and
// AISEAT_PERF_MOVES=<path> writes each game's move log to
// <path>.<seed>, so an optimisation can show that the same seeds make
// the same moves before and after it. Add -cpuprofile / -memprofile
// for profiles.
//
// AISEAT_PERF_FIXED_IDS=1 draws every UUID from a seeded stream, so two
// builds mint the same IDs; with AISEAT_DECISION_LOG=<dir> and
// AISEAT_DECISION_LOG_MODE=all the recorded windows then carry the very
// views each seat decided on, comparable byte for byte across builds.
func TestPerMoveCost(t *testing.T) {
	if os.Getenv("AISEAT_PERF") == "" {
		t.Skip("per-move cost measurement: set AISEAT_PERF=1 to run")
	}
	if os.Getenv("AISEAT_PERF_FIXED_IDS") != "" {
		var seed [32]byte
		uuid.SetRand(rand.NewChaCha8(seed))
		t.Cleanup(func() { uuid.SetRand(nil) })
	}
	seeds := []uint64{7354}
	if s := os.Getenv("AISEAT_PERF_SEEDS"); s != "" {
		seeds = seeds[:0]
		for _, f := range strings.Split(s, ",") {
			n, err := strconv.ParseUint(strings.TrimSpace(f), 10, 64)
			if err != nil {
				t.Fatalf("AISEAT_PERF_SEEDS: %v", err)
			}
			seeds = append(seeds, n)
		}
	}
	const turnBudget = 20
	for _, seed := range seeds {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start := time.Now()
		res := playLockstepGame(t, seed, heuristicSeats(4), turnBudget, 30*time.Minute)
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		n := len(res.moves)
		if n == 0 {
			t.Fatalf("seed %d: no moves recorded", seed)
		}
		allocs := after.Mallocs - before.Mallocs
		bytes := after.TotalAlloc - before.TotalAlloc
		t.Logf("seed %d: turn %d, %d moves in %s: %d ns/move, %d allocs/move, %d B/move",
			seed, res.turns, n, elapsed.Round(time.Millisecond),
			elapsed.Nanoseconds()/int64(n), allocs/uint64(n), bytes/uint64(n))
		if p := os.Getenv("AISEAT_PERF_MOVES"); p != "" {
			if err := os.WriteFile(p+"."+strconv.FormatUint(seed, 10), []byte(strings.Join(res.moves, "\n")+"\n"), 0o644); err != nil {
				t.Fatalf("write move log: %v", err)
			}
		}
	}
}
