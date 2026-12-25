package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// surveil_growth_test.go — #7150: an instant that surveils grows the bot's
// "whenever you surveil" creatures, with mana nothing else can use.
func TestSurveilGrowsBoardWithIdleMana(t *testing.T) {
	grower := func(id, name string) protocol.CardView {
		c := creature(id, 0, name, 1, 1)
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put a +1/+1 counter on this creature",
			Purpose: &protocol.PurposeView{Fires: "you_surveil", SourceCounters: 1}}}
		return c
	}
	board := []protocol.CardView{grower(cardID(1), "Dimir Spybug"), grower(cardID(2), "Mirko, Obsessive Theorist")}
	briefing := handSpell(cardID(70), "Mission Briefing", "Instant", "{U}{U}")
	briefing.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Surveil: 2}
	counter := handSpell(cardID(71), "Counterspell", "Instant", "{U}{U}")
	dear := handSpell(cardID(72), "Confirm Suspicions", "Instant", "{3}{U}{U}")
	off := withConfig(func(c *heuristic.Config) { c.SurveilGrowsBoard = false })
	const label = "Cast Mission Briefing"
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		board  []protocol.CardView
		lands  int
		hand   protocol.CardView
		want   bool
	}{
		{"idle mana", heuristic.New(), board, 2, dear, true},
		{"switch off", off, board, 2, dear, false},
		{"nothing grows", heuristic.New(), []protocol.CardView{creature(cardID(1), 0, "Bear", 1, 1)}, 2, dear, false},
		{"a counterspell wants the mana", heuristic.New(), board, 2, counter, false},
		{"mana for both", heuristic.New(), board, 4, counter, true},
		{"a land still to play", heuristic.New(), board, 2, land(cardID(73), 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seat := newSeat(0, withHand(briefing, tc.hand))
			seat.LandDropsPerTurn, seat.Library.Count = 1, 50
			v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(append(manaLands(tc.lands, 0, 40), tc.board...)...), withTurn(6, 0, "postcombat_main"), withUpcoming("end"))
			cast := castMove(t, 0, briefing.InstanceID, label)
			cast.Cost = &legal.MoveCost{Mana: "{U}{U}"}
			in := input(0, v, passMove(0), cast)
			d := decide(t, tc.policy, in)
			if got := chose(t, in, d) == label; got != tc.want {
				t.Errorf("cast Mission Briefing: %v, want %v (%s)", got, tc.want, d.Reason)
			}
		})
	}
}
