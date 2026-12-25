package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_float_test.go — #7905 (owner decision, 2026-12-24): the
// held-cards judge counts the mana a payment leaves floating toward a
// held card the player could cast in the same step (CR 500.4: the pool
// empties as the step ends). A card that could only be cast in a later
// step reads the untapped sources alone, as before.

// floatTable is tap32's table with Sol Ring's ability in the catalog.
func floatTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := tap32Table(t)
	withCatalogHook(t, solRingHook)
	return g, p
}

func floatSolRing(g *Game, p *Player) uuid.UUID {
	return pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
}

// The filed board: Simic Signet, a Swamp and Sol Ring, {1}{U} cast with
// {1}{G} held. The Swamp funding the Signet strands the {1}{G} beside
// Sol Ring; Sol Ring funding it floats the {G}, which with the Swamp
// pays the held card in the same step.
func TestAutoTapCountsFloatingManaTowardAHeldCardCastThisStep(t *testing.T) {
	g, p := floatTable(t)
	tap34Board(t, g, p, "Simic Signet", "Swamp")
	floatSolRing(g, p)
	held := pushHandSpell(p, "Giant Growth's cousin", "Instant", "{1}{G}")
	tap34CastsAll(t, g, p, pushHandSpell(p, "Mana Leak's cousin", "Instant", "{1}{U}"), held)
}

// tap34's second board: Mountain ×2, a Forest and Sol Ring, {1}{G} cast
// with {R} and {1}{R} held. The Forest and Sol Ring pay, and the {C} they
// float with both Mountains pays the two held cards.
func TestAutoTapFloatsSolRingsSecondManaForTwoHeldRedCards(t *testing.T) {
	g, p := floatTable(t)
	tap34Board(t, g, p, "Mountain", "Mountain", "Forest")
	floatSolRing(g, p)
	a := pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	b := pushHandSpell(p, "Fiery Temper's cousin", "Instant", "{1}{R}")
	tap34CastsAll(t, g, p, pushHandSpell(p, "Grizzly Bears", "Creature — Bear", "{1}{G}"), a, b)
}

// Guard: the same board at the beginning of combat, with the two red
// cards sorceries. They can't be cast before the pool empties, so the
// floating {C} is not counted and Sol Ring stays untapped, as before.
func TestAutoTapCountsNoFloatingManaForAHeldSorceryOutsideAMainPhase(t *testing.T) {
	g, p := floatTable(t)
	advanceTo(t, g, StepBeginCombat)
	b := tap34Board(t, g, p, "Mountain", "Mountain", "Forest")
	ring := floatSolRing(g, p)
	pushHandSpell(p, "Lava Spike's cousin", "Sorcery", "{R}")
	pushHandSpell(p, "Flame Slash's cousin", "Sorcery", "{1}{R}")
	castHeld(t, g, p, pushHandSpell(p, "Giant Growth's cousin", "Instant", "{1}{G}"))
	heldUntapped(t, g, map[string]uuid.UUID{"Sol Ring": ring})
	if !tappedForTest(g, b["Forest"][0]) {
		t.Error("the Forest stayed untapped; it pays the {G}")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Guard: no held card at stake. Sol Ring stays untapped and nothing
// floats (#6933).
func TestAutoTapStillFloatsNothingWithNoHeldCard(t *testing.T) {
	g, p := floatTable(t)
	tap34Board(t, g, p, "Mountain", "Mountain", "Forest")
	ring := floatSolRing(g, p)
	castHeld(t, g, p, pushHandSpell(p, "Grizzly Bears", "Creature — Bear", "{1}{G}"))
	heldUntapped(t, g, map[string]uuid.UUID{"Sol Ring": ring})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
