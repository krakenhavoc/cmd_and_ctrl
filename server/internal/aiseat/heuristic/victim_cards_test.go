package heuristic_test

import (
	"context"
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// victim_cards_test.go — #8831: a kill is worth less by the cards the
// victim's own death gives its controller.

func noVictimCards() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceVictimCards = false
	return heuristic.NewWithConfig(cfg)
}

// dinosaurEgg is Dinosaur Egg, a 2/5 with its declared dies discover.
func dinosaurEgg(id string, controller int, p protocol.PurposeView) protocol.CardView {
	c := creature(id, controller, "Dinosaur Egg", 2, 5)
	p.Fires = "self_dies"
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Dinosaur Egg — discover X", Dies: true, Purpose: &p})
	return c
}

// eggChoice is seed 12320802's round-5 table: a removal spell in hand, and
// seat 3's Egg beside its commander and two others' creatures.
func eggChoice(t *testing.T, egg protocol.CardView) aiseat.Input {
	t.Helper()
	others := []protocol.CardView{
		creature(cardID(2), 2, "Bloodroot Apothecary", 3, 3),
		creature(cardID(3), 3, "Pantlaza, Sun-Favored", 4, 4),
		creature(cardID(4), 1, "Chittering Dispatcher", 2, 3),
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(38), withHand(mySorceryRemoval(cardID(20)))), newSeat(1, withLife(38)), newSeat(2, withLife(38)), newSeat(3, withLife(38))},
		withBattlefield(append(append([]protocol.CardView{egg}, others...), manaLands(5, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0)}
	for _, c := range append([]protocol.CardView{egg}, others...) {
		moves = append(moves, castMove(t, 0, cardID(20), "Terminate "+c.Name, cardTarget(c.InstanceID)))
	}
	return input(0, v, moves...)
}

func movePrice(t *testing.T, p *heuristic.Policy, in aiseat.Input, index int) float64 {
	t.Helper()
	for _, c := range p.Rank(context.Background(), in) {
		if c.Index == index {
			return c.Value
		}
	}
	t.Fatalf("no price for move %d", index)
	return 0
}

// The kill of the Egg is priced less the card and the free cast its
// discover 5 gives, and the other kills are priced as before. The removal
// goes at another creature.
func TestTerminateGoesPastTheDinosaurEgg(t *testing.T) {
	in := eggChoice(t, dinosaurEgg(cardID(1), 3, protocol.PurposeView{DiscoverCounted: "source_toughness"}))
	off, on := noVictimCards(), heuristic.New()
	if d := movePrice(t, off, in, 1) - movePrice(t, on, in, 1); d < 1 {
		t.Errorf("the Egg's kill is priced %.2f lower with the switch on, want the discover charged", d)
	}
	for i := 2; i <= 4; i++ {
		if a, b := movePrice(t, off, in, i), movePrice(t, on, in, i); a != b {
			t.Errorf("move %d is priced %.2f with the switch off and %.2f on; its victim gives no card", i, a, b)
		}
	}
	if got := chose(t, in, decide(t, on, in)); got == "Terminate Dinosaur Egg" {
		t.Error("Terminate still goes at the Egg")
	}
}

// A printed discover is priced as a counted one of the same N, a bigger
// Egg discovers more, and a printed draw is one card.
func TestVictimCardsReadTheDeclaredCount(t *testing.T) {
	cost := func(egg protocol.CardView) float64 {
		in := eggChoice(t, egg)
		return movePrice(t, noVictimCards(), in, 1) - movePrice(t, heuristic.New(), in, 1)
	}
	counted := cost(dinosaurEgg(cardID(1), 3, protocol.PurposeView{DiscoverCounted: "source_toughness"}))
	if printed := cost(dinosaurEgg(cardID(1), 3, protocol.PurposeView{Discover: 5})); math.Abs(printed-counted) > 1e-9 {
		t.Errorf("a printed discover 5 costs %.2f, a counted one %.2f", printed, counted)
	}
	big := dinosaurEgg(cardID(1), 3, protocol.PurposeView{DiscoverCounted: "source_toughness"})
	big.Toughness = 8
	if c := cost(big); c <= counted {
		t.Errorf("a 2/8 Egg's discover costs %.2f, a 2/5's %.2f", c, counted)
	}
	if draw := cost(dinosaurEgg(cardID(1), 3, protocol.PurposeView{Draws: 1})); draw <= 0 || draw >= counted {
		t.Errorf("a printed draw costs %.2f, want more than nothing and less than the discover's %.2f", draw, counted)
	}
}
