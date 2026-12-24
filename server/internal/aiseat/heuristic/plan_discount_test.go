package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_discount_test.go covers Config.PlanCastDiscounts and
// Config.PlanLandfallTwoTurns (#6659) through the decision.

type handSpell struct {
	card protocol.CardView
	cost string
}

func discounter() handSpell {
	c := creature(cardID(30), 0, "Goreclaw", 4, 3)
	c.TypeLine = "Legendary Creature — Bear"
	c.Purpose = &protocol.PurposeView{CastDiscount: &protocol.CastDiscountView{Amount: 2, Types: "creature", MinPower: 4}}
	return handSpell{c, "{3}{G}"}
}

func body(n int, name string, power int, cost string) handSpell {
	c := creature(cardID(n), 0, name, power, power)
	c.TypeLine = "Creature — Beast"
	return handSpell{c, cost}
}

// discountBoard is the given spells in hand over so many Forests, each on
// offer when the Forests pay for it.
func discountBoard(t *testing.T, forests int, hand ...handSpell) aiseat.Input {
	t.Helper()
	var cards, bf []protocol.CardView
	moves := []legal.Move{passMove(0)}
	for _, h := range hand {
		h.card.ManaCost = h.cost
		cards = append(cards, h.card)
		if h.cost != "" {
			moves = append(moves, stampedCast(t, h.card.InstanceID, "Cast "+h.card.Name, h.cost))
		}
	}
	for i := range forests {
		bf = append(bf, planForest(cardID(100+i)))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cards...)), newSeat(1)},
		withTurn(6, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, moves...)
}

func chosenWith(t *testing.T, in aiseat.Input, off func(*heuristic.Config)) (string, int) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if off != nil {
		off(&cfg)
	}
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return moveLabel(in, d), len(tr.Plan)
}

func noDiscounts(c *heuristic.Config) { c.PlanCastDiscounts = false }
func noLandfall(c *heuristic.Config)  { c.PlanLandfallTwoTurns = false }

// judged-84c081bf-405-s1: six mana is Goreclaw and then the {2}{G}{G}
// creature at {G}{G}, where the six-drop alone spends it all on one card.
func TestDiscountGoesFirstWhenItPaysForASecondCreature(t *testing.T) {
	in := discountBoard(t, 6, discounter(), body(31, "Polukranos", 5, "{2}{G}{G}"), body(32, "Baloths", 6, "{4}{G}{G}"))
	if got, n := chosenWith(t, in, noDiscounts); got == "Cast Goreclaw" || n != 0 {
		t.Fatalf("with PlanCastDiscounts off the bot chose %q with a plan of %d; this board no longer shows the problem", got, n)
	}
	if got, n := chosenWith(t, in, nil); got != "Cast Goreclaw" || n != 2 {
		t.Errorf("chose %q with a plan of %d, want Goreclaw and then a creature it makes cheaper", got, n)
	}
}

// The discount is only generic mana (CR 601.2f): {G}{G}{G}{G} costs four
// under Goreclaw too, and a creature with power 3 gets nothing off.
func TestDiscountTakesOnlyWhatItSays(t *testing.T) {
	for _, second := range []handSpell{body(31, "All Green", 5, "{G}{G}{G}{G}"), body(31, "Small", 3, "{2}{G}{G}")} {
		in := discountBoard(t, 6, discounter(), second, body(32, "Baloths", 6, "{4}{G}{G}"))
		if got, n := chosenWith(t, in, nil); n != 0 {
			t.Errorf("%s: chose %q with a plan of %d, which six mana does not pay for", second.card.Name, got, n)
		}
	}
}

// Two creatures the mana pays for anyway: the discount still goes first.
func TestDiscountGoesBeforeWhatItCheapens(t *testing.T) {
	in := discountBoard(t, 9, discounter(), body(31, "Hydra", 7, "{3}{G}{G}"))
	if got, _ := chosenWith(t, in, noDiscounts); got != "Cast Hydra" {
		t.Fatalf("with PlanCastDiscounts off the bot chose %q; this board no longer shows the problem", got)
	}
	if got, n := chosenWith(t, in, nil); got != "Cast Goreclaw" || n != 2 {
		t.Errorf("chose %q with a plan of %d, want Goreclaw before the Hydra", got, n)
	}
}

func landfallBoard(t *testing.T, landsPlayed int) aiseat.Input {
	t.Helper()
	druid := creature(cardID(30), 0, "Druid", 3, 3)
	druid.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Draws: 1, LifeGain: 1}}}}
	forest := planForest(cardID(33))
	in := discountBoard(t, 6, handSpell{druid, "{3}{G}{G}"}, body(31, "Wurm", 6, "{4}{G}{G}"), handSpell{card: forest})
	in.View.Seats[0].LandDropsPerTurn, in.View.Seats[0].LandsPlayedThisTurn = 1, landsPlayed
	return in
}

// judged-29aa56f7-757-s1: the druid and the wurm are priced alike, and
// only the druid loses a card by waiting for the land to go first.
func TestLandfallPayoffIsWeighedByTheLandItWouldMiss(t *testing.T) {
	in := landfallBoard(t, 0)
	if got, _ := chosenWith(t, in, noLandfall); got != "Cast Wurm" {
		t.Fatalf("with PlanLandfallTwoTurns off the bot chose %q; this board no longer shows the problem", got)
	}
	if got, _ := chosenWith(t, in, nil); got != "Cast Druid" {
		t.Errorf("chose %q, want the druid before the turn's land", got)
	}
	// With the land already played there is nothing to miss.
	if got, _ := chosenWith(t, landfallBoard(t, 1), nil); got != "Cast Wurm" {
		t.Errorf("chose %q with the land drop used, want the wurm", got)
	}
}

func TestPlanDiscountSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	on, off := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !on.PlanCastDiscounts || !on.PlanLandfallTwoTurns {
		t.Error("DefaultConfig leaves a #6659 switch off")
	}
	if off.PlanCastDiscounts || off.PlanLandfallTwoTurns {
		t.Error("BaselineConfig turns a #6659 switch on")
	}
}
