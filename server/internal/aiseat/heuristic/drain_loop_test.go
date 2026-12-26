package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_loop_test.go pins Config.DrainLoopLethal's sweep (#8011, the bot76
// audit's seed 7610607, turn 12): at 12 life with a creature of its own,
// the bot does not cast Day of Judgment into Syr Konrad beside Sanguine
// Bond and Exquisite Blood, whose loop Konrad's 1 damage starts.

func loopWindow(t *testing.T, blood bool) (on, off string) {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Day of Judgment", "{2}{W}{W}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	var bf []protocol.CardView
	for i := 0; i < 4; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	bf = append(bf, creature(cardID(30), 0, "Y'shtola, Night's Blessed", 2, 4))
	konrad := creature(cardID(40), 1, "Syr Konrad, the Grim", 5, 4)
	konrad.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}
	bond := enchantment(cardID(41), 1, "Sanguine Bond", "{3}{B}{B}")
	bond.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Target opponent loses that much life",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	bf = append(bf, konrad, bond)
	if blood {
		eb := enchantment(cardID(42), 1, "Exquisite Blood", "{4}{B}")
		eb.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You gain that much life",
			Purpose: &protocol.PurposeView{Fires: "opponent_loses_life", GainLifeThatMuch: true}}}
		bf = append(bf, eb)
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe), withLife(12)), newSeat(1, withHandCount(3), withLife(8)),
	}, withBattlefield(bf...), withTurn(12, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Day of Judgment"))
	// #8116: with the last opponent counted once, trading Y'shtola and
	// the card for Konrad prices at +0.03, below the bar, so the loop's
	// difference is shown at the old heads-up weight on both paths.
	cur := heuristic.DefaultConfig()
	cur.CountLastOpponentOnce = false
	cfg := cur
	cfg.DrainLoopLethal = false
	return chose(t, in, decide(t, heuristic.NewWithConfig(cur), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestAWipeIntoAnAssembledDrainLoopIsRefused(t *testing.T) {
	on, off := loopWindow(t, true)
	if on != "Pass priority" {
		t.Errorf("Day of Judgment into Konrad, Bond and Blood: chose %q, want the wipe refused", on)
	}
	if off != "Cast Day of Judgment" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", off)
	}
}

// Without Exquisite Blood Konrad's 1 damage is a price: the wipe is cast.
func TestAWipeBesideHalfALoopIsCast(t *testing.T) {
	if on, _ := loopWindow(t, false); on != "Cast Day of Judgment" {
		t.Errorf("Konrad and Bond alone: chose %q, want the wipe", on)
	}
}
