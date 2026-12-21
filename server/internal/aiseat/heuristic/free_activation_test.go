package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_activation_test.go — #7120: activations that cost nothing.

func idleFree() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceFreeActivations = false })
}

// Mikaeus's team counter is used once combat is over on the turn before
// the bot's own, and not while a blocker may still be needed.
func TestTeamCounterForAFreeTap(t *testing.T) {
	mik := creature(cardID(1), 0, "Mikaeus, the Lunarch", 3, 3)
	mik.Counters = map[string]int{"+1/+1": 3}
	const label = "{T}, Remove a +1/+1 counter from Mikaeus: Put a +1/+1 counter on each other creature you control."
	mik.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, TapCost: true,
		CounterCostN: 1, CounterCostKind: "+1/+1", CounterCostSelf: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
	team := []protocol.CardView{mik, creature(cardID(2), 0, "Thalia", 2, 1), creature(cardID(3), 0, "Adeline", 4, 4), creature(cardID(4), 0, "Human", 1, 1)}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}
	for _, tc := range []struct {
		name     string
		policy   *heuristic.Policy
		active   int
		step     string
		upcoming []string
		board    []protocol.CardView
		want     bool
	}{
		{"the turn before the bot's, after combat", heuristic.New(), 2, "postcombat_main", []string{"end"}, team, true},
		{"switch off", idleFree(), 2, "postcombat_main", []string{"end"}, team, false},
		{"another combat to come", heuristic.New(), 2, "postcombat_main", []string{"declare_attackers", "end"}, team, false},
		{"before combat", heuristic.New(), 2, "begin_combat", []string{"declare_attackers", "end"}, team, false},
		{"another opponent's turn comes first", heuristic.New(), 1, "postcombat_main", []string{"end"}, team, false},
		{"no other creature", heuristic.New(), 2, "end", nil, team[:1], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView(seats, withBattlefield(tc.board...), withTurn(9, tc.active, tc.step), withUpcoming(tc.upcoming...))
			in := input(0, v, passMove(0), activateMove(t, 0, mik.InstanceID, label, nil))
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("used the row: %v, want %v", got, tc.want)
			}
		})
	}
}

// Carrion Feeder eats a tapped Elvish Mystic that Meren's end step brings
// back, and nothing the end step would not bring back.
func TestSacrificeTheEndStepReturns(t *testing.T) {
	const label = "Sacrifice a creature: put a +1/+1 counter on this creature"
	feeder := creature(cardID(1), 0, "Carrion Feeder", 1, 1)
	feeder.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump", "sac_outlet"}}}}
	meren := creature(cardID(2), 0, "Meren of Clan Nel Toth", 3, 4)
	meren.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label: "Return the chosen creature card to the battlefield if its mana value is at most your experience counters, otherwise to your hand"}}
	dork := creature(cardID(3), 0, "Elvish Mystic", 1, 1)
	dork.ManaCost, dork.Tapped = "{G}", true
	eat := activateMove(t, 0, feeder.InstanceID, label, nil)
	eat.Params = mustJSON(t, map[string]any{"source_card_id": feeder.InstanceID, "ability_index": 0, "sacrifice_ids": []string{dork.InstanceID}})
	edit := func(c protocol.CardView, f func(*protocol.CardView)) protocol.CardView { f(&c); return c }
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		board  []protocol.CardView
		grave  []protocol.CardView
		active int
		want   bool
	}{
		{"it comes back", heuristic.New(), []protocol.CardView{feeder, meren, dork}, nil, 0, true},
		{"switch off", idleFree(), []protocol.CardView{feeder, meren, dork}, nil, 0, false},
		{"no Meren", heuristic.New(), []protocol.CardView{feeder, dork}, nil, 0, false},
		{"a creature card to return already", heuristic.New(), []protocol.CardView{feeder, meren, dork},
			[]protocol.CardView{creature(cardID(8), 0, "Ogre", 3, 3)}, 0, false},
		{"mana value over the counters", heuristic.New(), []protocol.CardView{feeder, meren,
			edit(dork, func(c *protocol.CardView) { c.ManaCost = "{3}{G}" })}, nil, 0, false},
		{"a token", heuristic.New(), []protocol.CardView{feeder, meren,
			edit(dork, func(c *protocol.CardView) { c.IsToken = true; c.Power, c.Toughness = 3, 3 })}, nil, 0, false},
		{"an opponent's turn", heuristic.New(), []protocol.CardView{feeder, meren, dork}, nil, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(tc.grave...)), newSeat(1)}, withBattlefield(tc.board...),
				withTurn(9, tc.active, "begin_combat"), withUpcoming("declare_attackers", "postcombat_main", "end"))
			v.Seats[0].Counters = map[string]int{"experience": 1}
			in := input(0, v, []legal.Move{passMove(0), eat}...)
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("sacrificed: %v, want %v", got, tc.want)
			}
		})
	}
}
