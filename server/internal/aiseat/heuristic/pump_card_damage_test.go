package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_card_damage_test.go pins #8715's Config.PricePumpDamageByLife.

func pumpDamageByLife(on bool) *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PricePumpDamageByLife = on })
}

func TestPumpCardOnAnUnblockedAttackerReadsTheSeatsLife(t *testing.T) {
	gg, mine, wall := giantGrowth(cardID(90)), cardID(3), cardID(2)
	attacker := creature(mine, 0, "Attacker", 2, 2, attacking(1), tapped())
	other := creature(cardID(4), 0, "Other", 9, 9, attacking(1), tapped())
	table := func(life int, step string, bf ...protocol.CardView) (protocol.GameView, []legal.Move) {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(gg)), newSeat(1, withLife(life))},
			withBattlefield(append([]protocol.CardView{land(cardID(91), 0)}, bf...)...), withTurn(7, 0, step))
		return v, []legal.Move{passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth", cardTarget(mine))}
	}
	for _, tc := range []struct {
		name    string
		life    int
		step    string
		bf      []protocol.CardView
		on, off bool
	}{
		{"a seat on 38 after blocks", 38, "declare_blockers", []protocol.CardView{attacker}, false, true},
		{"a seat on 38 nothing can block for", 38, "declare_attackers", []protocol.CardView{attacker}, false, true},
		{"a seat on 10", 10, "declare_blockers", []protocol.CardView{attacker}, true, true},
		{"a seat on 20 the swing leaves on 9", 20, "declare_blockers", []protocol.CardView{attacker, other}, true, true},
		{"the kill", 4, "declare_blockers", []protocol.CardView{attacker}, true, true},
		{"a blocked attacker the pump saves", 38, "declare_blockers",
			[]protocol.CardView{attacker, creature(wall, 1, "Wall", 3, 3, blocking(mine))}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := table(tc.life, tc.step, tc.bf...)
			for _, sw := range []struct{ on, want bool }{{true, tc.on}, {false, tc.off}} {
				if i, why := decideOn(t, pumpDamageByLife(sw.on), v, moves...); (i == 1) != sw.want {
					t.Errorf("switch %v: cast = %v (%s), want %v", sw.on, i == 1, why, sw.want)
				}
			}
		})
	}
}

// An activation spends no card: it keeps its price (#7797).
func TestPumpActivationKeepsItsPrice(t *testing.T) {
	v, src := shivanTable(38, nil, false)
	if i, why := decideOn(t, pumpDamageByLife(true), v, passMove(0), firebreathe(t, src)); i != 1 {
		t.Errorf("the bot kept seven spare Mountains (%s)", why)
	}
}
