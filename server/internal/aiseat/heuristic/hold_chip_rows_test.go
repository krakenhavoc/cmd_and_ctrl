package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_chip_rows_test.go is #9030's Config.ChipSkipsNonHitRows: a
// triggered row marked for another event is no hit trigger, so a chip
// attack by its source still lets no held removal go.

func TestAChipAttackersOtherEventRowsLetNoHeldRemovalGo(t *testing.T) {
	sword := func(host string) []protocol.CardView {
		c := artifact(cardID(3), 1, "Sword")
		c.TypeLine = "Artifact — Equipment"
		c.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: cardID(1)}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Search for a land", HostTrigger: host}}
		return []protocol.CardView{c}
	}
	for _, tc := range []struct {
		name  string
		row   *protocol.AbilityRowView
		equip []protocol.CardView
		hold  bool
	}{
		// seed 24600300 t4: a lone 1/3 Aftermath Analyst at 40 life.
		{"an enters trigger", &protocol.AbilityRowView{Kind: "triggered", Label: "Mill three cards", Enters: true, Spent: true}, nil, true},
		{"an enrage trigger", &protocol.AbilityRowView{Kind: "triggered", Label: "Create a Treasure", DamagedPayoff: true}, nil, true},
		{"an Equipment's attack trigger", nil, sword("attacks"), true},
		{"an Equipment's hit trigger", nil, sword("combat_damage"), false},
		{"a trigger the wire says nothing of", &protocol.AbilityRowView{Kind: "triggered", Label: "Treasure, and exile their top card"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			atk := creature(cardID(1), 1, "Analyst", 1, 3, func(c *protocol.CardView) {
				c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
				if tc.row != nil {
					c.AbilityRows = append(c.AbilityRows, *tc.row)
				}
			})
			mine := cardID(20)
			cards := append([]protocol.CardView{atk}, tc.equip...)
			v := newView(
				[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
				withBattlefield(append(cards, manaLands(3, 0, 100)...)...),
				withTurn(9, 1, "declare_attackers"),
			)
			v.Turn.PriorityHolder = 0
			const label = "Mortify the Analyst"
			in := input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(atk.InstanceID)))
			want := label
			if tc.hold {
				want = "Pass priority"
				off := heuristic.DefaultConfig()
				off.ChipSkipsNonHitRows = false
				if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
					t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
				}
			}
			if d := decide(t, heuristic.New(), in); chose(t, in, d) != want {
				t.Errorf("chose %q (%q), want %q", chose(t, in, d), d.Reason, want)
			}
		})
	}
}
