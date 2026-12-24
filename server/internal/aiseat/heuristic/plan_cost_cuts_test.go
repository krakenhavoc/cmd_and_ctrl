package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_cost_cuts_test.go is #7614 (Config.PlanCostCuts): the card that
// makes the next one cheaper goes first when that lets the turn cast both.

// costCutBoard is judged-84c081bf-405-s1 (round 3, mono-green-stompy)
// with `forests` Forests: Goreclaw, Terror of Qal Sisma, Polukranos, World
// Eater and Rampaging Baloths to cast.
func costCutBoard(t *testing.T, forests, polukranosPower int) aiseat.Input {
	t.Helper()
	var bf []protocol.CardView
	for i := 0; i < forests; i++ {
		bf = append(bf, basicLand(cardID(1+i), "Forest", "Forest", "{G}"))
	}
	goreclaw := creature(cardID(20), 0, "Goreclaw, Terror of Qal Sisma", 4, 3, withCost("{3}{G}"))
	goreclaw.AbilityRows = []protocol.AbilityRowView{{
		Kind: "static", Label: "Creature spells you cast with power 4 or greater cost {2} less to cast.",
		Discounts: &protocol.SpellDiscountView{Amount: 2, TypeWords: "Creature", MinPower: 4},
	}}
	polukranos := creature(cardID(21), 0, "Polukranos, World Eater", polukranosPower, 5, withCost("{2}{G}{G}"))
	baloths := creature(cardID(22), 0, "Rampaging Baloths", 6, 6, withCost("{4}{G}{G}"))
	in := input(0, newView(
		[]protocol.PlayerView{newSeat(0, withHand(goreclaw, polukranos, baloths)), newSeat(1)},
		withTurn(3, 0, "precombat_main"),
		withBattlefield(bf...),
	),
		passMove(0),
		stampedCast(t, cardID(21), "Cast Polukranos, World Eater", "{2}{G}{G}"),
		stampedCast(t, cardID(20), "Cast Goreclaw, Terror of Qal Sisma", "{3}{G}"),
	)
	if forests >= 6 {
		in.Moves = append(in.Moves, stampedCast(t, cardID(22), "Cast Rampaging Baloths", "{4}{G}{G}"))
	}
	return in
}

// costCutsOnly and costCutsOff leave the two-turn comparison without
// reducers (PlanDiscountTwoTurns, #6659), which finds some of these plays
// by itself.
func costCutsOnly(c *heuristic.Config) { c.PlanDiscountTwoTurns = false }
func costCutsOff(c *heuristic.Config)  { c.PlanCostCuts, c.PlanDiscountTwoTurns = false, false }

// TestReducerGoesFirstWhenBothThenFit: Goreclaw for four leaves the {G}{G}
// Polukranos costs after it.
func TestReducerGoesFirstWhenBothThenFit(t *testing.T) {
	in := costCutBoard(t, 6, 5)
	off := decideWith(t, in, costCutsOff)
	if got := moveLabel(in, off); got != "Cast Rampaging Baloths" {
		t.Fatalf("with PlanCostCuts off the bot casts %q (%s); this board no longer shows the problem", got, off.Reason)
	}
	on := decideWith(t, in, costCutsOnly)
	if got := moveLabel(in, on); got != "Cast Goreclaw, Terror of Qal Sisma" {
		t.Errorf("the bot casts %q (%s), want Goreclaw, then Polukranos for {G}{G}", got, on.Reason)
	}
}

// TestReducerStrandsNoMana: the switch changes nothing when the pair still
// doesn't fit at the reduced price (five Forests), or when the discount
// does not reach the other spell (power 3).
func TestReducerStrandsNoMana(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"one mana short": costCutBoard(t, 5, 5),
		"power too low":  costCutBoard(t, 6, 3),
	} {
		off, on := decideWith(t, in, costCutsOff), decideWith(t, in, costCutsOnly)
		if moveLabel(in, on) != moveLabel(in, off) {
			t.Errorf("%s: with the switch the bot casts %q (%s), without it %q (%s)", name, moveLabel(in, on), on.Reason, moveLabel(in, off), off.Reason)
		}
	}
}

// TestArtifactGoesBeforeTheAffinitySpell is judged-87e2afac-759-s0:
// four mana, Chief of the Foundry ({3}) and Thought Monitor, {1}{U} by
// affinity now and {U} once the Chief is out.
func TestArtifactGoesBeforeTheAffinitySpell(t *testing.T) {
	board := func(chiefType string) aiseat.Input {
		chief := creature(cardID(20), 0, "Chief of the Foundry", 2, 3, withCost("{3}"))
		chief.TypeLine = chiefType
		monitor := creature(cardID(21), 0, "Thought Monitor", 2, 2, withCost("{6}{U}"))
		monitor.TypeLine = "Artifact Creature — Construct"
		monitor.Purpose = &protocol.PurposeView{Draws: 2, AffinityFor: "Artifact"}
		var bf []protocol.CardView
		for i := 0; i < 4; i++ {
			bf = append(bf, basicLand(cardID(1+i), "Island", "Island", "{U}"))
		}
		return input(0, newView(
			[]protocol.PlayerView{newSeat(0, withHand(chief, monitor)), newSeat(1)},
			withTurn(5, 0, "precombat_main"),
			withBattlefield(bf...),
		),
			passMove(0),
			stampedCast(t, cardID(21), "Cast Thought Monitor", "{1}{U}"),
			stampedCast(t, cardID(20), "Cast Chief of the Foundry", "{3}"),
		)
	}
	in := board("Artifact Creature — Construct")
	if off := decideWith(t, in, costCutsOff); moveLabel(in, off) != "Cast Thought Monitor" {
		t.Fatalf("with PlanCostCuts off the bot casts %q (%s); this board no longer shows the problem", moveLabel(in, off), off.Reason)
	}
	if on := decideWith(t, in, costCutsOnly); moveLabel(in, on) != "Cast Chief of the Foundry" {
		t.Errorf("the bot casts %q (%s), want the Chief, then Thought Monitor for {U}", moveLabel(in, on), on.Reason)
	}
	in = board("Creature — Construct")
	if on := decideWith(t, in, costCutsOnly); moveLabel(in, on) != "Cast Thought Monitor" {
		t.Errorf("a creature that is no artifact makes nothing cheaper, but the bot casts %q (%s)", moveLabel(in, on), on.Reason)
	}
}
