package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// recurred_sacrifice_test.go — #7150: a sacrifice the bot's own end step
// brings back, and what a returned creature's entry pays.

func sacrificesDoNotRecur() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.SacrificesRecur = false })
}

func recurOutlet(id, name, label string) protocol.CardView {
	c := creature(id, 0, name, 1, 1)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label,
		Purpose: &protocol.PurposeView{Answers: &[]string{"sac_outlet"}}}}
	return c
}

func meren(id string) protocol.CardView {
	c := creature(id, 0, "Meren of Clan Nel Toth", 3, 4)
	c.Tapped = true
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You get an experience counter"},
		{Kind: "triggered", Label: "Return the chosen creature card to the battlefield if its mana value is at most your experience counters, otherwise to your hand"}}
	return c
}

func mirko(id string, power int) protocol.CardView {
	c := creature(id, 0, "Mirko, Obsessive Theorist", power, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put a +1/+1 counter on Mirko"},
		{Kind: "triggered", Label: "You may return target creature card with power less than Mirko's from your graveyard to the battlefield with a finality counter on it"}}
	return c
}

const (
	seerLabel   = "Sacrifice a creature: Scry 1."
	zealotLabel = "Sacrifice another creature or artifact: Surveil 1."
)

// TestOutletTakesWhatTheEndStepReturns: a free outlet's sacrifice is made
// when the end step brings the creature back and it had nothing left to
// do, and only then.
func TestOutletTakesWhatTheEndStepReturns(t *testing.T) {
	seer := recurOutlet(cardID(1), "Viscera Seer", seerLabel)
	zealot := recurOutlet(cardID(1), "Umbral Collar Zealot", zealotLabel)
	// Tapped, the outlet is no attacker that could die in its food's place.
	restingSeer, restingZealot := seer, zealot
	restingSeer.Tapped, restingZealot.Tapped = true, true
	food := func(f func(*protocol.CardView)) protocol.CardView {
		c := creature(cardID(3), 0, "Elvish Mystic", 1, 1)
		c.ManaCost, c.SummoningSick = "{G}", true
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Label: "Add {G}", TapCost: true, Produced: "{G}"}}
		if f != nil {
			f(&c)
		}
		return c
	}
	dork := food(nil)
	golem := func(removes int) protocol.CardView {
		return food(func(c *protocol.CardView) {
			c.Name, c.ManaCost, c.ManaAbilities = "Meteor Golem", "{7}", nil
			c.Power, c.Toughness, c.Counters = 2, 2, map[string]int{"-1/-1": 1}
			c.Purpose = &protocol.PurposeView{EntersRemovesCreature: removes}
		})
	}
	main1 := []string{"begin_combat", "declare_attackers", "postcombat_main", "end"}
	main2 := []string{"end"}
	big := creature(cardID(20), 1, "Krosan Tusker", 6, 5)
	aura := protocol.CardView{InstanceID: cardID(9), Name: "Rancor", TypeLine: "Enchantment — Aura", Controller: seatID(0).String(), Owner: seatID(0).String(),
		AttachedTo: &protocol.TargetRefView{Kind: "card", ID: dork.InstanceID}}
	for _, tc := range []struct {
		name     string
		policy   *heuristic.Policy
		outlet   protocol.CardView
		food     protocol.CardView
		more     []protocol.CardView
		grave    []protocol.CardView
		active   int
		upcoming []string
		want     bool
	}{
		{"Meren returns it to the battlefield", heuristic.New(), seer, dork, []protocol.CardView{meren(cardID(2))}, nil, 0, main2, true},
		{"switch off", sacrificesDoNotRecur(), seer, dork, []protocol.CardView{meren(cardID(2))}, nil, 0, main2, false},
		{"nothing returns it", heuristic.New(), seer, dork, nil, nil, 0, main2, false},
		{"Meren has a creature card to take already", heuristic.New(), seer, dork, []protocol.CardView{meren(cardID(2))},
			[]protocol.CardView{creature(cardID(8), 0, "Ogre", 3, 3)}, 0, main2, false},
		{"no end step to come", heuristic.New(), seer, dork, []protocol.CardView{meren(cardID(2))}, nil, 0, nil, false},
		{"an opponent's turn", heuristic.New(), seer, dork, []protocol.CardView{meren(cardID(2))}, nil, 1, main2, false},
		{"it can still tap for mana", heuristic.New(), seer, food(func(c *protocol.CardView) { c.SummoningSick = false }),
			[]protocol.CardView{meren(cardID(2))}, nil, 0, main2, false},
		{"it can still attack", heuristic.New(), seer, food(func(c *protocol.CardView) { c.SummoningSick, c.ManaAbilities = false, nil }),
			[]protocol.CardView{meren(cardID(2))}, nil, 0, main1, false},
		{"a token does not come back", heuristic.New(), seer, food(func(c *protocol.CardView) { c.IsToken = true }),
			[]protocol.CardView{meren(cardID(2))}, nil, 0, main2, false},
		{"it would be exiled", heuristic.New(), seer, food(func(c *protocol.CardView) { c.ExiledIfItDies = []string{"finality"} }),
			[]protocol.CardView{meren(cardID(2))}, nil, 0, main2, false},
		{"its counters do not come back", heuristic.New(), seer, food(func(c *protocol.CardView) {
			c.Power, c.Toughness, c.Counters = 4, 4, map[string]int{"+1/+1": 3}
		}), []protocol.CardView{meren(cardID(2))}, nil, 0, main2, false},
		{"it wears an Aura", heuristic.New(), seer, dork, []protocol.CardView{meren(cardID(2)), aura}, nil, 0, main2, false},
		{"to hand, with an enters removal to cast again", heuristic.New(), zealot, golem(1), []protocol.CardView{meren(cardID(2)), big}, nil, 0, main2, true},
		{"to hand, a body alone", heuristic.New(), zealot, golem(0), []protocol.CardView{meren(cardID(2)), big}, nil, 0, main2, false},
		{"the surveil grows Mirko past it", heuristic.New(), restingZealot, dork, []protocol.CardView{mirko(cardID(2), 1)}, nil, 0, main1, true},
		{"a scry does not grow Mirko", heuristic.New(), restingSeer, dork, []protocol.CardView{mirko(cardID(2), 1)}, nil, 0, main1, false},
		{"the outlet may attack, die and be returned instead", heuristic.New(), zealot, dork, []protocol.CardView{mirko(cardID(2), 1)}, nil, 0, main1, false},
		{"an attacker that dies would be returned instead", heuristic.New(), restingZealot, dork,
			[]protocol.CardView{mirko(cardID(2), 1), creature(cardID(6), 0, "Goblin", 1, 1)}, nil, 0, main1, false},
		{"an attacker too big for Mirko", heuristic.New(), restingZealot, dork,
			[]protocol.CardView{mirko(cardID(2), 1), creature(cardID(6), 0, "Lamentation", 5, 4)}, nil, 0, main1, true},
		{"too big for Mirko", heuristic.New(), restingZealot, food(func(c *protocol.CardView) { c.Power = 2 }), []protocol.CardView{mirko(cardID(2), 1)}, nil, 0, main1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			label := tc.outlet.ActivatedAbilities[0].Label
			bf := append(append(manaLands(8, 0, 40), tc.outlet, tc.food), tc.more...)
			step := "postcombat_main"
			if len(tc.upcoming) > 1 {
				step = "precombat_main"
			}
			v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(tc.grave...)), newSeat(1), newSeat(2)},
				withBattlefield(bf...), withTurn(9, tc.active, step), withUpcoming(tc.upcoming...))
			eat := activateMove(t, 0, tc.outlet.InstanceID, label, nil)
			eat.Params = mustJSON(t, map[string]any{"source_card_id": tc.outlet.InstanceID, "ability_index": 0, "sacrifice_ids": []string{tc.food.InstanceID}})
			in := input(0, v, passMove(0), eat)
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("sacrificed: %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnearthPaysEnterPayoffs: a creature a graveyard row returns sets off
// the bot's own creature-enter payoffs.
func TestUnearthPaysEnterPayoffs(t *testing.T) {
	c := graveyardCreature(cardID(1), "Molten Gatekeeper", 0, 3, "Unearth {R}", "{R}", "unearth", true)
	label := "Molten Gatekeeper: Unearth {R}"
	pays := withEnterPayoff(rock(cardID(2), 0, "Impact Tremors", "{1}{R}"), protocol.CreatureEnterPayoffView{DamageEachOpponent: 1})
	theirs := pays
	theirs.Controller, theirs.Owner = seatID(1).String(), seatID(1).String()
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		payoff protocol.CardView
		want   bool
	}{
		{"with a payoff", heuristic.New(), pays, true},
		{"switch off", withConfig(func(c *heuristic.Config) { c.ReturnsPayEnters = false }), pays, false},
		{"an opponent's payoff", heuristic.New(), theirs, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(c)), newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(append(swamps(2, 40), tc.payoff)...), withTurn(9, 0, "precombat_main"), withUpcoming("declare_attackers", "postcombat_main", "end"))
			in := input(0, v, passMove(0), activateMove(t, 0, c.InstanceID, label, nil))
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("unearthed: %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRecurSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	if d := heuristic.DefaultConfig(); !d.SacrificesRecur || !d.ReturnsPayEnters {
		t.Error("DefaultConfig: a switch is off")
	}
	if b := heuristic.BaselineConfig(); b.SacrificesRecur || b.ReturnsPayEnters {
		t.Error("BaselineConfig: a switch is on")
	}
}
