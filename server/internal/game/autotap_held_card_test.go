package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_card_test.go — #6857. When more than one payment of a cost
// exists, the auto-tapper prefers one that leaves every held card (hand
// and command zone) payable from the sources left. The generic recruit's
// colour hold (#3604, #6777) ranks sources one at a time, colour by
// colour, so it missed a card that needs two colours from two sources,
// and the coloured pass paid a hybrid with the colour a held card needed.

const (
	testHeldTalisman = "test-6857-talisman-of-indulgence"
	testHeldSignet   = "test-6857-arcane-signet"
)

func withHeldCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testHeldTalisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}. 1 damage to you", RiderSelfDamage: 1, Rider: func(*Game, uuid.UUID, uuid.UUID) error { return nil }},
			}
		case testHeldSignet:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color in your commander's color identity"}}
		}
		return nil
	})
}

// heldTable is seat 0 at its precombat main with life to pay pain.
func heldTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withHeldCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Life = 40
	return g, p
}

// heldUntapped fails the test for each named source that was tapped.
func heldUntapped(t *testing.T, g *Game, want map[string]uuid.UUID) {
	t.Helper()
	for name, id := range want {
		if tappedForTest(g, id) {
			t.Errorf("%s was tapped; the held card needs it", name)
		}
	}
}

// Seed 22020, m3c-graveyard-overdrive: Sol Ring's {1} beside Terminate
// {B}{R}, with Forest ×2, Mountain and Talisman of Indulgence. A Forest
// pays; the Mountain and the Talisman stay for Terminate.
func TestAutoTapKeepsBothColorsOfAHeldTwoColorCard(t *testing.T) {
	g, p := heldTable(t)
	// The Mountain goes on the battlefield first, so board order alone
	// picks it.
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Indulgence", "Artifact", testHeldTalisman)
	pushHandSpell(p, "Terminate", "Instant", "{B}{R}")
	ring := pushHandSpell(p, "Sol Ring", "Artifact", "{1}")

	castHeld(t, g, p, ring)
	heldUntapped(t, g, map[string]uuid.UUID{"Mountain": mountain, "Talisman": talisman})
}

// Seed 21604, lcc-explorers-of-the-deep: Cultivate's {2}{G} beside
// Warkite Marauder {1}{U}, with four Forests and one Island. Three
// Forests pay.
func TestAutoTapKeepsTheIslandForAHeldBlueCard(t *testing.T) {
	g, p := heldTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	}
	pushHandSpell(p, "Warkite Marauder", "Creature — Human Pirate", "{1}{U}")
	pushHandSpell(p, "Thassa, Deep-Dwelling", "Legendary Enchantment Creature — God", "{2}{U}")
	cultivate := pushHandSpell(p, "Cultivate", "Sorcery", "{2}{G}")

	castHeld(t, g, p, cultivate)
	heldUntapped(t, g, map[string]uuid.UUID{"Island": island})
}

// Seed 21403, atraxa-superfriends: Mind Stone's {2} beside Assassin's
// Trophy {B}{G}, with Forest, Island, Plains and Arcane Signet. The
// Island and the Plains pay; the Forest and the Signet stay.
func TestAutoTapKeepsTheForestForAHeldTwoColorCard(t *testing.T) {
	g, p := heldTable(t)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	signet := pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", testHeldSignet)
	pushHandSpell(p, "Assassin's Trophy", "Instant", "{B}{G}")
	stone := pushHandSpell(p, "Mind Stone", "Artifact", "{2}")

	castHeld(t, g, p, stone)
	heldUntapped(t, g, map[string]uuid.UUID{"Forest": forest, "Arcane Signet": signet})
}

// Seed 21705, mkc-blame-game: Boros Reckoner's {R/W}{R/W}{R/W} beside
// Seal of Cleansing {1}{W}, with four Mountains and two Plains. Three
// Mountains pay the hybrid; the Plains stay.
func TestAutoTapPaysAHybridWithTheColorNoHeldCardNeeds(t *testing.T) {
	g, p := heldTable(t)
	p1 := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	p2 := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}
	pushHandSpell(p, "Seal of Cleansing", "Enchantment", "{1}{W}")
	pushHandSpell(p, "Immortal Obligation", "Enchantment", "{1}{W}")
	reckoner := pushHandSpell(p, "Boros Reckoner", "Creature — Minotaur Wizard", "{R/W}{R/W}{R/W}")

	castHeld(t, g, p, reckoner)
	heldUntapped(t, g, map[string]uuid.UUID{"Plains 1": p1, "Plains 2": p2})
}

// The guard: no payment of the cost keeps the held card castable, so
// the ordinary plan stands. Sol Ring's {1} with one Forest and one
// Mountain beside Terminate: whatever pays, Terminate cannot be cast.
func TestAutoTapPaysWhenNoPaymentKeepsTheHeldCard(t *testing.T) {
	g, p := heldTable(t)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushHandSpell(p, "Terminate", "Instant", "{B}{R}")
	ring := pushHandSpell(p, "Sol Ring", "Artifact", "{1}")
	castHeld(t, g, p, ring)
}

// The guard: a Treasure is never cracked to keep a held card castable.
// Sol Ring's {1} with a Mountain and a Treasure beside Lightning Bolt
// {R}: the Mountain pays and Bolt is left uncastable, as a player who
// would not spend the Treasure would pay.
func TestAutoTapSpendsNoTreasureToKeepAHeldCard(t *testing.T) {
	g, p := heldTable(t)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	treasure := pushTreasures(g, p, 1)[0]
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	ring := pushHandSpell(p, "Sol Ring", "Artifact", "{1}")

	castHeld(t, g, p, ring)
	if !tappedForTest(g, mountain) || !onBattlefield(g, treasure) {
		t.Error("the Treasure was spent to keep Lightning Bolt castable")
	}
}
