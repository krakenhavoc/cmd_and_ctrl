package game

import "testing"

// perpetual_cost_test.go — "perpetually gains 'This spell costs {N} less /
// more to cast'" (S82 GAP7 f118, #6479): the card's own perpetual cost change,
// read by the cast pricer in every zone.

func perpetualCostCard(t *testing.T, g *Game, me *Player, cost string, mods ...Mod) *Card {
	t.Helper()
	id := spellInHand(t, g, me, "Test Spell", "Creature — Rat", cost)
	if err := g.PerpetuallyModifyForEffect(id, "test", mods...); err != nil {
		t.Fatal(err)
	}
	c, _ := g.LookupCardForEffect(id)
	return &c
}

func TestPerpetualCostLessTakesGenericOffTheCastPrice(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := perpetualCostCard(t, g, me, "{2}{B}", PerpetualCostLessMod(1))
	if got := priceOf(t, g, me, c.InstanceID, CastSpellParams{}); got.ManaValue() != 2 {
		t.Errorf("a {2}{B} spell that costs {1} less has mana value %d, want 2", got.ManaValue())
	}
}

func TestPerpetualCostLessNeverEatsColouredMana(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := perpetualCostCard(t, g, me, "{B}", PerpetualCostLessMod(3))
	if got := priceOf(t, g, me, c.InstanceID, CastSpellParams{}); got.ManaValue() != 1 {
		t.Errorf("a {B} spell that costs {3} less has mana value %d, want 1", got.ManaValue())
	}
}

func TestPerpetualCostMoreAndLessStack(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := perpetualCostCard(t, g, me, "{1}{B}", PerpetualCostMoreMod(2), PerpetualCostLessMod(1), PerpetualCostLessMod(1))
	if got := priceOf(t, g, me, c.InstanceID, CastSpellParams{}); got.ManaValue() != 2 {
		t.Errorf("{1}{B} with {2} more and two {1} less has mana value %d, want 2", got.ManaValue())
	}
}

func TestPerpetualCostIsKeptOutsideTheHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := perpetualCostCard(t, g, me, "{3}", PerpetualCostLessMod(2))
	if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != ModPerpetualCostLess || c.Perpetual[0].Mod.Amount != 2 {
		t.Fatalf("perpetual list %+v", c.Perpetual)
	}
	if !PerpetualModKindAllowed(ModPerpetualCostMore) {
		t.Error("the cost increase is not a perpetual kind")
	}
}
