package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_oneshot_refunds_test.go covers Config.PlanOneShotRefunds (#7628)
// through the decision, on boards shaped like judged-8dd0799e-1488-s1:
// the lands tapped, a Mind Stone and a Treasure open.

func openTreasure(id string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Treasure", TypeLine: "Token Artifact — Treasure", IsToken: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, SacrificeCost: true,
			Produced: "{W|U|B|R|G}", ColorOptions: [][]string{{"W", "U", "B", "R", "G"}}}}}
}

// oneShotBoard is Frantic Search at the given cost beside a one-mana
// creature, over a Mind Stone, a Treasure and n tapped Islands.
func oneShotBoard(t *testing.T, searchCost string, n int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	drop := creature(cardID(21), 0, "One Drop", 2, 2)
	drop.ManaCost = "{U}"
	stone := talisman(cardID(11))
	stone.Name, stone.ManaAbilities = "Mind Stone", stone.ManaAbilities[:1]
	bf := []protocol.CardView{stone, openTreasure(cardID(12))}
	for i := range n {
		island := planIsland(cardID(1 + i))
		island.Tapped = true
		bf = append(bf, island)
	}
	hand = append([]protocol.CardView{franticSearch(cardID(20)), drop}, hand...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withTurn(8, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(20), "Cast Frantic Search", searchCost),
		stampedCast(t, cardID(21), "Cast One Drop", "{U}"),
	)
}

func oneShotPlan(t *testing.T, in aiseat.Input, on bool) (string, []string) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.PlanOneShotRefunds = on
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

// The Treasure's blue starts the Search, whose lands pay for the drop.
func TestATreasureStartsTheSearchThatPaysForTheRest(t *testing.T) {
	in := oneShotBoard(t, "{1}{U}", 3)
	if got, plan := oneShotPlan(t, in, false); got != "Cast One Drop" || len(plan) != 0 {
		t.Fatalf("with PlanOneShotRefunds off the bot chose %q with plan %v; this board no longer shows the problem", got, plan)
	}
	if got, plan := oneShotPlan(t, in, true); got != "Cast Frantic Search" || len(plan) != 2 || plan[1] != "Cast One Drop" {
		t.Errorf("chose %q with plan %v, want Frantic Search and then the drop", got, plan)
	}
}

// One land back for a two-mana Search is a mana lost: no plan.
func TestATreasureStartsNoSearchThatGivesBackLessThanItCosts(t *testing.T) {
	if got, plan := oneShotPlan(t, oneShotBoard(t, "{1}{U}", 1), true); len(plan) != 0 || got != "Cast One Drop" {
		t.Errorf("chose %q with plan %v, want the drop alone", got, plan)
	}
}

// Without a spell that untaps lands a Treasure is still no source of the
// plan's (ADR 0136, "Out of scope").
func TestATreasurePaysForNoOtherSet(t *testing.T) {
	in := oneShotBoard(t, "{1}{U}", 3)
	in.View.Seats[0].Hand.Cards[0].Purpose.RefundsLands = 0
	if _, plan := oneShotPlan(t, in, true); len(plan) != 0 {
		t.Errorf("planned %v with no lands untapped", plan)
	}
}
