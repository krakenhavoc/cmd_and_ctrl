package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// instant_pump_payer_test.go — a Giant Growth held for the blocks
// (#7698) is cast before attackers only for the kill it makes, and that
// kill is counted with the mana creature that pays for it tapped.

// pumpPayerBoard is seed 22100104 turn 6 (bot221): after Overrun the bot's
// only untapped mana is a 4/4 trampling Llanowar Elves; two 8/7 tramplers
// and a 4/4 can swing at a seat on 26 with two 2/1 blockers. The kill
// with Giant Growth counted the Elves' 4 trampling power, but the {G}
// for the pump is the Elves' tap.
func pumpPayerBoard(life int, forest bool) (protocol.GameView, protocol.CardView, string) {
	gg, pick := giantGrowth(cardID(90)), cardID(4)
	elves := manaDork(cardID(3), "Llanowar Elves", 4, 4, "{G}")
	elves.Abilities = []string{"trample"}
	mana := land(cardID(91), 0, tapped())
	if forest {
		mana = land(cardID(91), 0)
		mana.ManaAbilities[0].Produced = "{G}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(22)), newSeat(1, withLife(life))},
		withBattlefield(mana, elves,
			creature(pick, 0, "Cackling Prowler", 8, 7, keywords("trample")),
			creature(cardID(5), 0, "Cackling Prowler", 8, 7, keywords("trample")),
			creature(cardID(6), 0, "Elf Warrior", 4, 4, keywords("trample")),
			creature(cardID(10), 1, "Viashino Pyromancer", 2, 1), creature(cardID(11), 1, "Viashino Pyromancer", 2, 1)),
		withTurn(6, 0, "precombat_main"))
	return v, gg, pick
}

// TestInstantPumpKillCountsItsPayerTapped: at 25 life the swing without
// the Elves (11+8+4, less 2 the blockers absorb) is short, so the pump is
// kept for the blocks. With an untapped Forest to pay, all four swing
// (27, less 2) and the pump makes the kill, so the bot casts it as before.
func TestInstantPumpKillCountsItsPayerTapped(t *testing.T) {
	for _, tc := range []struct {
		forest bool
		want   int
	}{{false, 0}, {true, 1}} {
		v, gg, pick := pumpPayerBoard(25, tc.forest)
		moves := []legal.Move{passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth", cardTarget(pick))}
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != tc.want {
			t.Errorf("forest %v: decided %d, want %d: %s", tc.forest, i, tc.want, why)
		}
	}
}
