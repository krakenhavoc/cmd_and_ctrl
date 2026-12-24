package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unblocked_pump_test.go is Config.PumpUnblockedAttackers (#7797).

func noUnblockedPumps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PumpUnblockedAttackers = false
	return heuristic.NewWithConfig(cfg)
}

// shivanDragon is a seat-0 Shivan Dragon attacking seat 1, with its
// firebreathing row as the catalog declares it.
func shivanDragon(id string, opts ...func(*protocol.CardView)) protocol.CardView {
	c := creature(id, 0, "Shivan Dragon", 5, 5, attacking(1), tapped())
	answers := []string{"pump"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{R}: This creature gets +1/+0 until end of turn.", ManaCost: "{R}",
		Purpose: &protocol.PurposeView{Answers: &answers, Pump: &protocol.PumpView{Power: 1}},
	}}
	for _, o := range opts {
		o(&c)
	}
	return c
}

func firebreathe(t *testing.T, src string) legal.Move {
	return activateMove(t, 0, src, "Shivan Dragon: {R}: +1/+0", &legal.MoveCost{Mana: "{R}"})
}

// shivanTable is data65's seed 7965214, turn 8: the bot's declare
// blockers step, its Shivan Dragon unblocked at seat 1 (oppLife), seven
// untapped Mountains, and hand in hand. blocker, if set, blocks the
// Dragon.
func shivanTable(oppLife int, hand []protocol.CardView, blocker bool) (protocol.GameView, string) {
	src := cardID(1)
	bf := append(manaLands(7, 0, 90), shivanDragon(src))
	if blocker {
		bf = append(bf, creature(cardID(2), 1, "Elfsworn Giant", 5, 3, blocking(src)))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(13), withHand(hand...)), newSeat(1, withLife(oppLife))},
		withBattlefield(bf...), withTurn(8, 0, "declare_blockers")), src
}

func TestFirebreathingPumpsAnUnblockedAttacker(t *testing.T) {
	sevenDrop := creature(cardID(5), 0, "Hand Dragon", 5, 5)
	sevenDrop.ManaCost = "{5}{R}{R}"
	for _, tc := range []struct {
		name    string
		life    int
		hand    []protocol.CardView
		blocker bool
		want    bool
	}{
		// 5 + 2 pumps kill; the seven-drop in hand doesn't hold it back.
		{"lethal at 7 with a seven-drop in hand", 7, []protocol.CardView{sevenDrop}, false, true},
		// Nothing in hand to spend the mana on: free damage.
		{"spare mana at 14", 14, nil, false, true},
		// Not lethal, and the mana casts the seven-drop after combat.
		{"the mana casts a seven-drop", 14, []protocol.CardView{sevenDrop}, false, false},
		// Blocked: the pump deals no damage to the player.
		{"blocked by a 5/3", 7, nil, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, src := shivanTable(tc.life, tc.hand, tc.blocker)
			moves := []legal.Move{passMove(0), firebreathe(t, src)}
			i, why := decideOn(t, heuristic.New(), v, moves...)
			if got := i == 1; got != tc.want {
				t.Errorf("pumped = %v (%s), want %v", got, why, tc.want)
			}
			if i, _ := decideOn(t, noUnblockedPumps(), v, moves...); i == 1 && tc.want {
				t.Errorf("with PumpUnblockedAttackers off the Dragon was pumped too; the test no longer shows the difference")
			}
		})
	}
}

func TestPumpUnblockedAttackersIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PumpUnblockedAttackers || heuristic.BaselineConfig().PumpUnblockedAttackers {
		t.Fatal("PumpUnblockedAttackers wants on in DefaultConfig and off in BaselineConfig")
	}
}
