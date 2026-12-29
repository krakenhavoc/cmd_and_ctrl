package heuristic

import (
	"strings"
	"testing"
)

// land_want_hand_internal_test.go pins Config.LandWantCountsHand (#9729, bot273's
// audit of hand size and discards, round 11). Seed 11820203 turn 5 (the
// Nauctis table N2, seat 1, lcc-ahoy-mateys): five lands out, and a hand of
// four Islands, Nephalia Drownyard, a Mountain, Prismari Command and Master
// of Dark Rites at the discard to hand size. Each land was wanted as though
// it were the only one in hand (+1.52 to keep), so Master of Dark Rites
// (+1.45), castable off the Swamps, was the card thrown away. With the
// other five lands in hand counted, the sixth is a dead extra land.
//
// In the game the seat's library asked for seven lands
// (LandsWantedReadsLibrary reads the decklist the runner hands the seat,
// which the recorded position doesn't carry), so the test sets
// LandsWanted to 7.

func cleanupSixthLand(t *testing.T, counts bool) string {
	t.Helper()
	in := loadTestdataInput(t, "testdata/cleanup-master-over-sixth-land.json.gz")
	cfg := DefaultConfig()
	cfg.LandsWanted = 7
	cfg.LandWantCountsHand = counts
	return decidedLabel(t, cfg, in)
}

func TestTheCleanupDiscardsASurplusLandOverASpell(t *testing.T) {
	if got := cleanupSixthLand(t, true); !strings.HasPrefix(got, "Discard to hand size: ") || strings.Contains(got, "Master of Dark Rites") || strings.Contains(got, "Prismari Command") {
		t.Errorf("chose %q, want a land discarded", got)
	}
	if got := cleanupSixthLand(t, false); got != "Discard to hand size: Master of Dark Rites" {
		t.Errorf("with LandWantCountsHand off chose %q; the test no longer shows the discard as played", got)
	}
	if BaselineConfig().LandWantCountsHand {
		t.Error("BaselineConfig must want a land by the sources out alone")
	}
}
