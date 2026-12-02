package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const dreadSlagOracle = "4fd87eb8-624b-48f4-b6f0-ee2e09f91387"

func TestDreadSlagShrinksFourPerCardInItsControllersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Hand.Cards = nil
	opp.Hand.Cards = nil
	slag := effectstest.B12Push(g, me.ID, "Dread Slag", "Creature — Horror", dreadSlagOracle, 9, 9)
	if got := effectstest.EffectivePower(t, g, slag); got != 9 {
		t.Fatalf("empty hand: power %d, want 9", got)
	}
	effectstest.HandCardForTest(me, "A", "Instant", "")
	effectstest.S29Bump(g)
	if got := effectstest.EffectivePower(t, g, slag); got != 5 {
		t.Errorf("one card: power %d, want 5", got)
	}
	effectstest.HandCardForTest(me, "B", "Instant", "")
	effectstest.S29Bump(g)
	if got, tough := effectstest.EffectivePower(t, g, slag), effectstest.EffectiveToughness(t, g, slag); got != 1 || tough != 1 {
		t.Errorf("two cards: %d/%d, want 1/1", got, tough)
	}
	// An opponent's hand does not count.
	effectstest.HandCardForTest(opp, "C", "Instant", "")
	effectstest.S29Bump(g)
	effectstest.HandCardForTest(opp, "D", "Instant", "")
	effectstest.S29Bump(g)
	if got := effectstest.EffectivePower(t, g, slag); got != 1 {
		t.Errorf("opponent's cards changed the power to %d", got)
	}
	// Three cards: -3/-3 and it dies to state-based actions.
	effectstest.HandCardForTest(me, "E", "Instant", "")
	effectstest.S29Bump(g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(slag) {
		t.Error("Dread Slag survived with three cards in hand")
	}
}
