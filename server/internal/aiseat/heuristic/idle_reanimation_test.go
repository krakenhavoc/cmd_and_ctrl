package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// idle_reanimation_test.go pins Config.ChargeIdleReanimations (#8547,
// idle_return.go): Necromancy with no creature card in any graveyard is
// a bare enchantment whose trigger is removed (CR 603.3d), so it is kept.

func noIdleReanimationCharge() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ChargeIdleReanimations = false })
}

// Seed 19400002's turn 2: every graveyard empty. Off, it was cast at the
// bare enchantment's +0.90 over passing.
func TestNecromancyWithEveryGraveyardEmptyIsKept(t *testing.T) {
	in := necromancyWindow(t, true, "precombat_main")
	if got := pickWith(t, heuristic.New(), in); got == castNecromancy {
		t.Errorf("cast Necromancy with every graveyard empty, want it kept")
	}
	if got := pickWith(t, noIdleReanimationCharge(), in); got != castNecromancy {
		t.Errorf("switch off picks %q, want the old cast (the charge is what keeps it)", got)
	}
}

// An opponent's Drana is a target: the cast is not charged.
func TestNecromancyOverAnOpponentsCreatureIsNotCharged(t *testing.T) {
	in := necromancyWindow(t, true, "precombat_main", drana())
	on, off := rankValue(t, heuristic.New(), in, castNecromancy), rankValue(t, noIdleReanimationCharge(), in, castNecromancy)
	if !nearly(on, off) {
		t.Errorf("Necromancy over Drana is %.2f, %.2f with the switch off: want no charge", on, off)
	}
	if got := pickWith(t, heuristic.New(), in); got != castNecromancy {
		t.Errorf("with Drana in a graveyard picks %q, want Necromancy", got)
	}
}
