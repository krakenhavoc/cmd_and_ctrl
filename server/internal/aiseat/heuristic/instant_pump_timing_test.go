package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// instant_pump_timing_test.go — #7698: Giant Growth on the bot's own
// creature waits for the blocks, as #6598's team pump does.

func instantPumpsEarly() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldInstantPumps = false })
}

// TestInstantPumpWaitsForTheBlocksInTheFirstMainPhase: data59's board
// (seed 7820306, turn 4). In the bot's first main phase Giant
// Growth on its own creature makes no kill, so the bot keeps it; with
// the switch off it is cast there, as on develop before #7698.
func TestInstantPumpWaitsForTheBlocksInTheFirstMainPhase(t *testing.T) {
	gg := giantGrowth(cardID(90))
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
		pick  string
		life  int
	}{
		{"seed 7820306", []protocol.CardView{land(cardID(91), 0),
			creature(cardID(3), 0, "Mossborn Hydra", 2, 2), creature(cardID(4), 0, "Dwynen's Elite", 2, 2),
			creature(cardID(5), 0, "Beast-Kin Ranger", 3, 3),
			creature(cardID(10), 1, "Raging Redcap", 1, 2), creature(cardID(11), 1, "Viashino Pyromancer", 2, 1)}, cardID(3), 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(18)), newSeat(1, withLife(tc.life))},
				withBattlefield(tc.board...), withTurn(4, 0, "precombat_main"))
			moves := []legal.Move{passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth", cardTarget(tc.pick))}
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("the bot cast Giant Growth before attackers: %s", why)
			}
			if i, _ := decideOn(t, instantPumpsEarly(), v, moves...); i != 1 {
				t.Errorf("with HoldInstantPumps off the bot passed; it is meant to keep the old price")
			}
		})
	}
}

// TestInstantPumpBeforeAttackersForTheKill: the defender is on 5 with
// nothing untapped, and the bot's 2/2 can attack. Giant Growth makes the
// kill, so it is still worth casting before attackers.
func TestInstantPumpBeforeAttackersForTheKill(t *testing.T) {
	gg, mine := giantGrowth(cardID(90)), cardID(3)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg)), newSeat(1, withLife(5))},
		withBattlefield(land(cardID(91), 0), creature(mine, 0, "Bear", 2, 2),
			creature(cardID(10), 1, "Tapped Bear", 2, 2, tapped())),
		withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth", cardTarget(mine))}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("the bot kept the Giant Growth that kills: %s", why)
	}
}

// TestInstantPumpWaitsWhileABlockIsPossible: the bot's 2/2 attacks a
// player on 5 with an untapped 2/2. In the declare attackers step the
// pump would show itself before the block, so the bot passes.
func TestInstantPumpWaitsWhileABlockIsPossible(t *testing.T) {
	gg, mine := giantGrowth(cardID(90)), cardID(3)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg)), newSeat(1, withLife(5))},
		withBattlefield(land(cardID(91), 0), creature(mine, 0, "Attacker", 2, 2, attacking(1)),
			creature(cardID(10), 1, "Untapped Bear", 2, 2)),
		withTurn(5, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth", cardTarget(mine))}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("the bot cast Giant Growth before the block: %s", why)
	}
}
