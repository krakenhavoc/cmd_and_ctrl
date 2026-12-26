package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_tapped_rock_test.go is #8510 (Config.PlanSkipsTappedRockMana): a
// turn plan counts no mana this turn from a rock that enters tapped.

// powerstoneBoard is data112's seed 11201102 (mono-black-aristocrats,
// own turn 6) with Cabal Coffers read as a fourth Swamp: four mana, and
// Worn Powerstone {3}, Burnished Hart {3} and Viscera Seer {B} in hand.
// The Powerstone enters tapped, so it and Hart don't both fit this turn.
func powerstoneBoard(t *testing.T) aiseat.Input {
	t.Helper()
	powerstone := rock(cardID(10), 0, "Worn Powerstone", "{3}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}"})
	powerstone.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Enters tapped."}}
	hart := creature(cardID(11), 0, "Burnished Hart", 2, 2, withCost("{3}"))
	hart.TypeLine = "Artifact Creature — Elk"
	seer := creature(cardID(12), 0, "Viscera Seer", 1, 1, withCost("{B}"))
	seer.TypeLine = "Creature — Vampire Wizard"
	bf := []protocol.CardView{planSwamp(cardID(1)), planSwamp(cardID(2)), planSwamp(cardID(3)), planSwamp(cardID(4))}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(powerstone, hart, seer)), newSeat(1)},
		withTurn(6, 0, "precombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(10), "Cast Worn Powerstone", "{3}"),
		stampedCast(t, cardID(11), "Cast Burnished Hart", "{3}"),
		stampedCast(t, cardID(12), "Cast Viscera Seer", "{B}"),
	)
}

func tappedRocksCounted(c *heuristic.Config) { c.PlanSkipsTappedRockMana = false }

// planLabels is the turn plan the policy chose, as move labels.
func planLabels(t *testing.T, in aiseat.Input, tweak func(*heuristic.Config)) []string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if tweak != nil {
		tweak(&cfg)
	}
	_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range tr.Plan {
		out = append(out, s.Label)
	}
	return out
}

func planHasBoth(plan []string, a, b string) bool {
	seenA, seenB := false, false
	for _, l := range plan {
		seenA = seenA || l == a
		seenB = seenB || l == b
	}
	return seenA && seenB
}

// The plan that counted the Powerstone's {C}{C} this turn cast it and
// then Hart, which four Swamps can't pay. The plan that doesn't count it
// casts no more than the four Swamps pay.
func TestPlanDoesNotCountARockThatEntersTapped(t *testing.T) {
	in := powerstoneBoard(t)
	if off := planLabels(t, in, tappedRocksCounted); !planHasBoth(off, "Cast Worn Powerstone", "Cast Burnished Hart") {
		t.Fatalf("with PlanSkipsTappedRockMana off the plan is %q; this board no longer shows the problem", off)
	}
	if on := planLabels(t, in, nil); planHasBoth(on, "Cast Worn Powerstone", "Cast Burnished Hart") {
		t.Errorf("the plan is %q: it still counts the Powerstone's mana the turn it enters tapped", on)
	}
}

// A rock that enters untapped still pays for the next member: Mind
// Stone in the Powerstone's place makes Hart fit, as before.
func TestPlanStillCountsARockThatEntersUntapped(t *testing.T) {
	in := powerstoneBoard(t)
	for i := range in.View.Seats[0].Hand.Cards {
		if c := &in.View.Seats[0].Hand.Cards[i]; c.Name == "Worn Powerstone" {
			c.AbilityRows = nil
		}
	}
	if on := planLabels(t, in, nil); !planHasBoth(on, "Cast Worn Powerstone", "Cast Burnished Hart") {
		t.Errorf("the plan is %q, want the untapped rock to pay for Hart", on)
	}
}
