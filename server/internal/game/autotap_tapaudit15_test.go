package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit15_test.go — tapaudit15, #7325. Restricted mana a cast
// admits (Ancient Ziggurat's any colour, creature spells only) is spent
// before mana any spell could use (#3874, ADR 0040 §4), in both of the
// planner's comparators. The held-cards judge counted the Ziggurat's
// untapped mana as mana left for any spell, so when its climb weighed two
// plans of the same cost, one tapping the Ziggurat and one tapping a
// Forest, the two read the same and it kept the first it met, which left
// the Ziggurat untapped: Wistfulness {3}{G/U}{G/U} was paid with a
// Forest, two Islands and Fyndhorn Elder, and the Ziggurat's mana, good
// for creature spells only, stayed behind (seed 87002 r4, Kimahri,
// Valiant Guardian).

// ta15zBoard is the 87002 r4 board: Ancient Ziggurat, a Forest, two
// Islands and Fyndhorn Elder ({T}: Add {G}{G}), with an instant and a
// creature held.
func ta15zBoard(t *testing.T) (g *Game, me *Player, zig, forest uuid.UUID) {
	t.Helper()
	g, me = restrictedBoard(t)
	zig = pushIntrinsicPermanent(g, me, "Ancient Ziggurat", "Land", zigguratShape(), nil)
	forest = pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	pushIntrinsicPermanent(g, me, "Fyndhorn Elder", "Creature — Elf Druid", []ManaAbilityShape{tapAbility("{G}{G}")}, nil)
	pushTypedCardToHandWithCost(me, "Spellshift", "Instant", "{3}{U}")
	pushTypedCardToHandWithCost(me, "Gemhide Sliver", "Creature — Sliver", "{1}{G}")
	return g, me, zig, forest
}

func TestAutoTapSpendsTheZigguratBeforeAForestWhenHeldCardsWeighThePlan(t *testing.T) {
	g, me, zig, forest := ta15zBoard(t)
	autoCast(t, g, me, "Wistfulness", "Creature — Elemental Incarnation", "{3}{G/U}{G/U}", "")
	if !tappedOnBattlefield(t, g, zig) {
		t.Error("Ancient Ziggurat stayed untapped; its creature-only mana pays this creature spell before the Forest's")
	}
	if tappedOnBattlefield(t, g, forest) {
		t.Error("the Forest was tapped; it pays for any spell, the Ziggurat only for creatures")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("%d mana floats", me.ManaPool.Total())
	}
}

// Guard: an instant can't spend the Ziggurat's mana, so the Forest pays
// and the Ziggurat stays untapped.
func TestAutoTapLeavesTheZigguratForAnInstant(t *testing.T) {
	g, me, zig, forest := ta15zBoard(t)
	autoCast(t, g, me, "Spell", "Instant", "{3}{G/U}{G/U}", "")
	if tappedOnBattlefield(t, g, zig) {
		t.Error("Ancient Ziggurat was tapped for an instant")
	}
	if !tappedOnBattlefield(t, g, forest) {
		t.Error("the Forest stayed untapped; nothing else pays the instant")
	}
}
