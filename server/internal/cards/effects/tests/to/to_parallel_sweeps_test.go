package teststo

import "testing"

// parallelUnlessRace runs a slow, self-contained test beside the others
// like it (#10342). Each one deals its own NewCatalogGame and touches no
// registry, environment, clock or file, so they share nothing to race on;
// the registering tests stay serial and finish before any of these resume.
//
// Under -race they stay serial. The detector already needs about 6 GB for
// this package run one test at a time, and four at once took it to about
// 9 GB; the nightly card-race job runs card packages under -race -p 2 on a
// 16 GB runner (scripts/ci-test-shard.sh, NORACE). The effects shard runs
// them without -race, which is where the time is saved.
func parallelUnlessRace(t *testing.T) {
	t.Helper()
	if !raceEnabled {
		t.Parallel()
	}
}
