package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trample_pump_hold_test.go — #8201: an instant pump that grants trample
// waits for the blocks, and after blocks is priced by the damage it
// tramples over them.

func tramplePumpsEarly() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldTramplePumps = false })
}

// overprotect is Overprotect's declared pick: +3/+3, trample, hexproof
// and indestructible until end of turn.
func overprotect(id string) protocol.CardView {
	return trick(id, "Overprotect", "{1}{G}", "benefit",
		&protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample", "hexproof", "indestructible"}})
}

// bruteStrength is Brute Strength's: +3/+1 and trample.
func bruteStrength(id string) protocol.CardView {
	return trick(id, "Brute Strength", "{1}{R}", "benefit",
		&protocol.PumpView{Power: 3, Toughness: 1, Keywords: []string{"trample"}})
}

// TestTramplePumpWaitsForTheBlocksInTheFirstMainPhase: bot119's seed
// 11900406 round 6 and 11900205 round 10. In its first main phase, with
// opponents' creatures untapped and no kill in it, the bot kept the
// trick; with the switch off it is cast there, as on develop.
func TestTramplePumpWaitsForTheBlocksInTheFirstMainPhase(t *testing.T) {
	for _, tc := range []struct {
		name  string
		trick protocol.CardView
		mine  protocol.CardView
	}{
		{"Overprotect on Goreclaw (11900406 r6)", overprotect(cardID(90)), creature(cardID(3), 0, "Goreclaw, Terror of Qal Sisma", 4, 3)},
		{"Brute Strength on Danitha (11900205 r10)", bruteStrength(cardID(90)), creature(cardID(3), 0, "Danitha Capashen, Paragon", 2, 2, keywords("first strike", "vigilance", "lifelink"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withHand(tc.trick)), newSeat(1, withLife(34))},
				withBattlefield(land(cardID(91), 0), land(cardID(92), 0), tc.mine,
					creature(cardID(10), 1, "Vampire", 2, 2), creature(cardID(11), 1, "Creeping Bloodsucker", 2, 3)),
				withTurn(6, 0, "precombat_main"))
			moves := []legal.Move{passMove(0), castMove(t, 0, tc.trick.InstanceID, "Cast "+tc.trick.Name, cardTarget(tc.mine.InstanceID))}
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("the bot cast %s before attackers: %s", tc.trick.Name, why)
			}
			if i, _ := decideOn(t, tramplePumpsEarly(), v, moves...); i != 1 {
				t.Errorf("with HoldTramplePumps off the bot passed; it is meant to keep the old price")
			}
		})
	}
}

// TestTramplePumpOnAChumpBlockedAttacker: the bot's 4/3 attacks and a 1/1
// chump-blocks it. Brute Strength now puts 6 over the chump (CR 702.19b):
// the after-blocks price counts that damage, more than the price without it.
func TestTramplePumpOnAChumpBlockedAttacker(t *testing.T) {
	bs, mine, chump := bruteStrength(cardID(90)), cardID(3), cardID(10)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bs)), newSeat(1, withLife(34))},
		withBattlefield(land(cardID(91), 0), land(cardID(92), 0), creature(mine, 0, "Goreclaw, Terror of Qal Sisma", 4, 3, attacking(1)),
			creature(chump, 1, "Chump", 1, 1, blocking(mine))),
		withTurn(6, 0, "declare_blockers"))
	moves := []legal.Move{passMove(0), castMove(t, 0, bs.InstanceID, "Cast Brute Strength", cardTarget(mine))}
	price := func(pol *heuristic.Policy) float64 {
		for _, c := range pol.Rank(context.Background(), input(0, v, moves...)) {
			if c.Index == 1 {
				return c.Value
			}
		}
		t.Fatal("the cast was not ranked")
		return 0
	}
	on, off := price(heuristic.New()), price(tramplePumpsEarly())
	if on <= off {
		t.Errorf("Brute Strength on the chump-blocked attacker is %.2f, want more than %.2f without the trample it puts over", on, off)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("the bot kept Brute Strength with 6 to trample over a chump: %s", why)
	}
}
