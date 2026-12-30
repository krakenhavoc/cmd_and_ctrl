package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_chip_attack_test.go is #7608's Config.HoldThroughChip: an attack
// that costs the bot next to nothing lets no held removal go.

func TestAChipAttackLetsNoHeldRemovalGo(t *testing.T) {
	row := func(r protocol.AbilityRowView) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.AbilityRows = append(c.AbilityRows, r) }
	}
	keyword := func(k string) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.Abilities = append(c.Abilities, k) }
	}
	sword := artifact(cardID(3), 1, "Sword")
	sword.TypeLine = "Artifact — Equipment"
	sword.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: cardID(1)}
	sword.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}}
	blocker := creature(cardID(4), 0, "Wall", 0, 4, func(c *protocol.CardView) {
		c.BlockingTarget = cardID(1)
		c.BlockingTargets = []string{cardID(1)}
	})
	with := func(cs ...protocol.CardView) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Battlefield.Cards = append(v.Battlefield.Cards, cs...) }
	}
	life := func(n int) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Seats[0].Life = n }
	}
	none := func(*protocol.GameView) {}
	for _, tc := range []struct {
		name  string
		power int
		card  func(*protocol.CardView)
		table func(*protocol.GameView)
		hold  bool
	}{
		{"a 1/1 at 40 life", 1, nil, none, true},
		{"a death trigger", 1, row(protocol.AbilityRowView{Kind: "triggered", Label: "Create a Treasure", Dies: true}), none, true},
		{"a 3/1 at 40 life", 3, nil, none, false},
		{"a 1/1 at 6 life", 1, nil, life(6), false},
		{"a trigger the wire says nothing of", 1, row(protocol.AbilityRowView{Kind: "triggered", Label: "Treasure, and exile their top card"}), none, false},
		{"infect", 1, keyword("infect"), none, false},
		{"double strike", 1, keyword("double strike"), none, false},
		{"an equipped 1/1", 1, nil, with(sword), false},
		{"a 1/1 the bot blocks", 1, nil, with(blocker), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			atk := creature(cardID(1), 1, "Raider", tc.power, 1, func(c *protocol.CardView) {
				c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
				c.Abilities = []string{"trample", "haste", "vigilance"}
			})
			if tc.card != nil {
				tc.card(&atk)
			}
			mine := cardID(20)
			v := newView(
				[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
				withBattlefield(append([]protocol.CardView{atk}, manaLands(3, 0, 100)...)...),
				withTurn(9, 1, "declare_attackers"),
			)
			v.Turn.PriorityHolder = 0
			tc.table(&v)
			const label = "Mortify the Raider"
			in := input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(atk.InstanceID)))
			// #10335's HeldAttackerKeepsRemoval holds Mortify at a Raider the
			// Wall blocks and survives: off in both, so this measures the
			// chip rule alone.
			on := heuristic.DefaultConfig()
			on.HeldAttackerKeepsRemoval = false
			off := on
			off.HoldThroughChip = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			want := label
			if tc.hold {
				want = "Pass priority"
			}
			if d := decide(t, heuristic.NewWithConfig(on), in); chose(t, in, d) != want {
				t.Errorf("chose %q (%q), want %q", chose(t, in, d), d.Reason, want)
			}
		})
	}
}
