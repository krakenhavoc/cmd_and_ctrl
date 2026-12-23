package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_land_refunds_test.go covers Config.PlanLandRefunds (#6767) through
// the decision: Frantic Search, then a card only its three untapped lands
// pay for, on a board shaped like judged-baaf2a72-962-s3.

func franticSearch(id string) protocol.CardView {
	c := spell(id, 0, "Frantic Search", "{2}{U}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Draws: 2, Discards: 2, RefundsLands: 3, Answers: &[]string{"value"}}
	return c
}

func talisman(id string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Talisman of Dominance", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"},
			{Index: 1, TapCost: true, Produced: "{U|B}", ColorOptions: [][]string{{"U", "B"}}}}}
}

// refundBoard is Frantic Search and a six-power creature of the given cost
// in hand, over the given permanents.
func refundBoard(t *testing.T, cost string, bf ...protocol.CardView) aiseat.Input {
	t.Helper()
	big := creature(cardID(21), 0, "Big Drop", 6, 6)
	big.ManaCost = cost
	v := newView([]protocol.PlayerView{newSeat(0, withHand(franticSearch(cardID(20)), big)), newSeat(1)},
		withTurn(6, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(20), "Cast Frantic Search", "{2}{U}"),
		stampedCast(t, cardID(21), "Cast Big Drop", cost),
	)
}

func refundPlan(t *testing.T, in aiseat.Input, on bool) (string, []string) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.PlanLandRefunds = on
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	var plan []string
	for _, m := range tr.Plan {
		plan = append(plan, m.Label)
	}
	return moveLabel(in, d), plan
}

// Three lands and a Talisman make four mana: the Search and then a
// four-drop on the lands it untaps.
func TestPlanCastsFranticSearchThenWhatItsLandsPayFor(t *testing.T) {
	in := refundBoard(t, "{2}{U}{U}",
		planIsland(cardID(1)), planIsland(cardID(2)), planSwamp(cardID(3)), talisman(cardID(4)))
	if got, plan := refundPlan(t, in, false); got == "Cast Frantic Search" || len(plan) != 0 {
		t.Fatalf("with PlanLandRefunds off the bot chose %q with plan %v; this board no longer shows the problem", got, plan)
	}
	got, plan := refundPlan(t, in, true)
	if got != "Cast Frantic Search" || len(plan) != 2 || plan[1] != "Cast Big Drop" {
		t.Errorf("chose %q with plan %v, want Frantic Search and then the Big Drop", got, plan)
	}
}

// The Search is free, not urgent: eight lands pay a five-drop first, and
// the Search after it untaps the mana for the two-drop.
func TestPlanCastsFranticSearchOnlyWhenItsLandsAreNeeded(t *testing.T) {
	in := refundBoard(t, "{3}{U}{U}",
		planIsland(cardID(1)), planIsland(cardID(2)), planIsland(cardID(3)), planIsland(cardID(4)),
		planIsland(cardID(5)), planIsland(cardID(6)), planIsland(cardID(7)), planIsland(cardID(8)))
	small := creature(cardID(22), 0, "Small Drop", 2, 2)
	small.ManaCost = "{1}{U}"
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, small)
	in.Moves = append(in.Moves, stampedCast(t, cardID(22), "Cast Small Drop", "{1}{U}"))
	got, plan := refundPlan(t, in, true)
	if got != "Cast Big Drop" || len(plan) != 3 {
		t.Errorf("chose %q with plan %v, want the Big Drop first of all three", got, plan)
	}
}

// The untapped lands give back only what they make: one Island among them
// and a colourless rock is one blue, not the two the four-drop needs.
func TestPlanCountsNoColourTheUntappedLandsCannotMake(t *testing.T) {
	stone := talisman(cardID(4))
	stone.Name, stone.ManaAbilities = "Mind Stone", stone.ManaAbilities[:1]
	board := []protocol.CardView{planIsland(cardID(1)), planSwamp(cardID(2)), planSwamp(cardID(3)), stone}
	in := refundBoard(t, "{2}{U}{U}", board...)
	if got, plan := refundPlan(t, in, true); len(plan) != 0 {
		t.Errorf("chose %q with plan %v: one Island never makes {U}{U}", got, plan)
	}
	// The same four mana does pay for {3}{U}.
	in = refundBoard(t, "{3}{U}", board...)
	if got, plan := refundPlan(t, in, true); got != "Cast Frantic Search" || len(plan) != 2 {
		t.Errorf("chose %q with plan %v, want the Search and then the {3}{U} drop", got, plan)
	}
	// Nor is it ever more than was tapped: a five-drop on four mana.
	in = refundBoard(t, "{4}{U}", board...)
	if got, plan := refundPlan(t, in, true); len(plan) != 0 {
		t.Errorf("chose %q with plan %v: four sources never make five mana", got, plan)
	}
}

// The plan pays the Search with lands, so the payment must keep the rock:
// tapped for the Search it would not untap.
func TestALandRefundIsPaidWithLands(t *testing.T) {
	search, bolt := franticSearch(cardID(20)), spell(cardID(21), 0, "Lightning Strike", "{1}{R}")
	rock := talisman(cardID(4))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(search, bolt)), newSeat(1)}, withTurn(6, 0, "precombat_main"),
		withBattlefield(planIsland(cardID(1)), planIsland(cardID(2)), planSwamp(cardID(3)), rock))
	price := keepPrice(t, heuristic.New(), v, search)
	for _, id := range []string{cardID(1), cardID(2), cardID(3)} {
		if price(rock.InstanceID) <= price(id) {
			t.Errorf("the Talisman is priced %.2f and a land %.2f for Frantic Search; the rock must be kept first", price(rock.InstanceID), price(id))
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PlanLandRefunds = false
	for name, got := range map[string]float64{
		"with the switch off":        keepPrice(t, heuristic.NewWithConfig(cfg), v, search)(rock.InstanceID),
		"for a spell without refund": keepPrice(t, heuristic.New(), v, bolt)(rock.InstanceID),
	} {
		if got >= price(rock.InstanceID) {
			t.Errorf("%s the Talisman is priced %.2f, as high as for Frantic Search", name, got)
		}
	}
}

func TestPlanLandRefundsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PlanLandRefunds {
		t.Error("DefaultConfig: PlanLandRefunds off")
	}
	if heuristic.BaselineConfig().PlanLandRefunds {
		t.Error("BaselineConfig: PlanLandRefunds on")
	}
}
