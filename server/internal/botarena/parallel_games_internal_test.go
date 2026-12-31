package botarena

import "testing"

// parallelGames bounds how many of the package's slow lockstep games run
// at once (#10342). Under -race each holds a few hundred MB of shadow
// memory, and on CI the bots shard runs this package beside
// internal/protocol (about 6.6 GB) on a 16 GB runner
// (scripts/ci-test-shard.sh), so the package must not open every game
// at once. Two, with TestPerf4AnswersAsBefore beside them, took the
// package 963 s under -race on 4 cores against 990 s for three and 1268 s
// serially, with less CPU and memory than three: the games slow each other
// down (Perf4 took 648 s instead of 392), so more slots add little.
var parallelGames = make(chan struct{}, 2)

// ParallelGame runs a slow test beside the others like it, at most two
// at once (#10342, as #2766 did for the exert and monolith tables). Only
// a test that plays lockstep games may call it: a lockstep run owns its
// games, rooms and seeds and decides one window at a time, so a neighbour
// on the same cores changes only how long it takes, never a move. It
// must touch no package variable, environment or engine clock. Its Wall
// must leave room for the slowdown of sharing the cores. Call it once per
// test, never in a subtest of a test that holds it: the slot is given back
// only when the whole test ends.
//
// It is exported for the external botarena_test files.
func ParallelGame(t *testing.T) {
	t.Helper()
	t.Parallel()
	parallelGames <- struct{}{}
	t.Cleanup(func() { <-parallelGames })
}
