package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomedAtHome at a Two-Headed Giant table: 40 trample power from each
// opponent at a team on 20 life, unless the teammate's blockers absorb it.
func TestDoomedAtHomeReadsTheTeams(t *testing.T) {
	body := func(id string, power, toughness int, keywords ...string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: id, TypeLine: "Creature — Giant", KnownByYou: true, Power: power, Toughness: toughness, Abilities: keywords}
	}
	for _, tc := range []struct {
		name   string
		off    bool
		noTeam bool
		mate   []protocol.CardView // the teammate's creatures
		hand   []protocol.CardView // and its hand
		mana   int                 // its open lands
		want   bool
	}{
		{name: "nothing at home stops it", want: true},
		{name: "switch off", off: true},
		{name: "four players for themselves", noTeam: true},
		{name: "the teammate's wall", mate: []protocol.CardView{body("wall", 0, 30)}},
		{name: "a wall the teammate can cast", hand: []protocol.CardView{body("held", 0, 30)}, mana: 2},
		{name: "a wall it can't cast", hand: []protocol.CardView{body("held", 0, 30)}, mana: 1, want: true},
	} {
		in := teamTurnInput(0, 0, "declare_attackers", nil)
		v := &in.View
		add := func(seat int, c protocol.CardView) {
			c.Controller, c.Owner = v.Seats[seat].ID, v.Seats[seat].ID
			v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		}
		for i := range v.Seats {
			v.Seats[i].Life = 20
			if tc.noTeam {
				v.Seats[i].Team = 0
			}
		}
		add(0, body("mine", 10, 2))
		for _, c := range tc.mate {
			add(1, c)
		}
		for i := range tc.hand {
			tc.hand[i].ManaCost = "{2}"
			v.Seats[1].Hand.Cards = append(v.Seats[1].Hand.Cards, tc.hand[i])
		}
		for i := range tc.mana {
			add(1, protocol.CardView{InstanceID: "land" + string(rune('a'+i)), Name: "Wastes", TypeLine: "Basic Land",
				ManaAbilities: []protocol.ManaAbilityView{{Label: "Add {C}", TapCost: true, Produced: "{C}"}}})
		}
		// The weakest quarter stays home, so 40 of the 60 comes.
		add(2, body("first", 40, 40, "trample"))
		add(3, body("second", 20, 20))
		cfg := DefaultConfig()
		cfg.TeamLastChance = !tc.off
		p := NewWithConfig(cfg)
		if got := p.doomedAtHome(p.newState(in)); got != tc.want {
			t.Errorf("%s: doomed %v, want %v", tc.name, got, tc.want)
		}
	}
}
