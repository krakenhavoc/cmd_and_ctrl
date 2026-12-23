package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_loyalty_test.go pins Weights.SpareLoyalty (#6665,
// spare_loyalty.go): loyalty past what a planeswalker can use is worth
// less, so it is spent on cards.

const (
	sparkPlus = "The Aetherspark: +1: Attach."
	sparkDraw = "The Aetherspark: −5: Draw two cards."
)

// sparkView is a planeswalker with The Aetherspark's costs on loyalty.
func sparkView(loyalty int) protocol.CardView {
	w := walkerView(cardID(1), 0, loyalty)
	w.Name, w.StartingLoyalty = "The Aetherspark", 4
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: "+1: Attach.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
		{Index: 1, Ref: "own:1", Label: "−5: Draw two cards.", SorcerySpeed: true, LoyaltyCost: loyaltyp(-5), Purpose: &protocol.PurposeView{Draws: 2}},
		{Index: 2, Ref: "own:2", Label: "−10: Add ten mana.", SorcerySpeed: true, LoyaltyCost: loyaltyp(-10)},
	}
	return w
}

func walkerWindow(t *testing.T, w protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(w), withTurn(9, 0, "precombat_main"))
	return input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
}

func sparkWindow(t *testing.T, w protocol.CardView) aiseat.Input {
	return walkerWindow(t, w, walkerRow(t, w, 0, 1, sparkPlus), walkerRow(t, w, 1, -5, sparkDraw))
}

func loyaltyFlat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.Weights.SpareLoyalty = 0
	return heuristic.NewWithConfig(cfg)
}

func TestSpareLoyaltyIsSpentOnCards(t *testing.T) {
	in := sparkWindow(t, sparkView(31))
	if got := chose(t, in, decide(t, loyaltyFlat(), in)); got != sparkPlus {
		t.Fatalf("with SpareLoyalty off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != sparkDraw {
		t.Errorf("on 31 loyalty the heuristic chose %q, want the −5", got)
	}
}

// Every counter up to the −10's cost and one more is priced as before, so a
// walker still climbs to its ultimate and is not drained from it.
func TestUsableLoyaltyKeepsItsPrice(t *testing.T) {
	for _, loyalty := range []int{5, 9, 10, 11} {
		in := sparkWindow(t, sparkView(loyalty))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != sparkPlus {
			t.Errorf("on %d loyalty the heuristic chose %q, want the +1", loyalty, got)
		}
		if on, off := rankValue(t, heuristic.New(), in, sparkDraw), rankValue(t, loyaltyFlat(), in, sparkDraw); !nearly(on, off) {
			t.Errorf("on %d loyalty the −5 is worth %.2f, want %.2f as before", loyalty, on, off)
		}
	}
	// On 12 only the one spare counter is cheaper.
	in, w := sparkWindow(t, sparkView(12)), heuristic.DefaultWeights()
	got := rankValue(t, heuristic.New(), in, sparkDraw) - rankValue(t, loyaltyFlat(), in, sparkDraw)
	if want := w.Loyalty - w.SpareLoyalty; !nearly(got, want) {
		t.Errorf("on 12 loyalty the −5 gains %.2f, want %.2f", got, want)
	}
}

// A −X can spend any amount, a walker with no minus ability has no measure
// of enough, and no walker is discounted at the loyalty it enters with.
func TestLoyaltyKeptAtFullPrice(t *testing.T) {
	x := sparkView(31)
	x.ActivatedAbilities[2].LoyaltyCost, x.ActivatedAbilities[2].LoyaltyCostX = loyaltyp(0), true
	plusOnly := sparkView(31)
	plusOnly.ActivatedAbilities = plusOnly.ActivatedAbilities[:1]
	entered := sparkView(7)
	entered.StartingLoyalty = 7
	entered.ActivatedAbilities[1].LoyaltyCost = loyaltyp(-2)
	entered.ActivatedAbilities = entered.ActivatedAbilities[:2]
	flat := heuristic.DefaultWeights()
	flat.SpareLoyalty = 0
	for name, c := range map[string]protocol.CardView{"a −X": x, "no minus": plusOnly, "at its starting loyalty": entered} {
		if on, off := boardWith(heuristic.DefaultWeights(), c), boardWith(flat, c); !nearly(on, off) {
			t.Errorf("%s: the walker is worth %.2f, want %.2f as before", name, on, off)
		}
	}
}

// What an ability's cost charges is what the evaluation loses.
func TestSpareLoyaltyCostMatchesTheBoard(t *testing.T) {
	w := heuristic.DefaultWeights()
	in := sparkWindow(t, sparkView(13))
	free := walkerRow(t, sparkView(13), 1, 0, "free")
	in.Moves = append(in.Moves, free)
	cost := rankValue(t, heuristic.New(), in, "free") - rankValue(t, heuristic.New(), in, sparkDraw)
	if lost := boardWith(w, sparkView(13)) - boardWith(w, sparkView(8)); !nearly(cost, lost) {
		t.Errorf("the −5 is charged %.2f and the board loses %.2f", cost, lost)
	}
}

// Another permanent's cost paid in loyalty (Heart of Kiran) takes the spare
// counters at their price too.
func TestSpareLoyaltyPaysAnotherCost(t *testing.T) {
	spark, heart := sparkView(31), heartView(cardID(2), 0)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(spark, heart), withTurn(9, 0, "precombat_main"))
	crew := activateMove(t, 0, heart.InstanceID, "crew", counterCost(spark.InstanceID, "loyalty", 1))
	in := input(0, v, passMove(0), crew)
	w := heuristic.DefaultWeights()
	if got, want := rankValue(t, heuristic.New(), in, "crew")-rankValue(t, loyaltyFlat(), in, "crew"), w.Loyalty-w.SpareLoyalty; !nearly(got, want) {
		t.Errorf("a spare counter is %.2f cheaper to remove, want %.2f", got, want)
	}
}
