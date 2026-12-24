package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_overshoot_test.go — #6933. A payment that taps a source
// making more mana than the cost still needs (Sol Ring for a lone {1},
// Thran Dynamo beside a land that already paid) floats the rest, which
// empties at the end of the step. When another payment of the same cost
// uses the mana in full and leaves the held cards no worse, the player
// keeps the bigger source for later.

const (
	testOvershootSignet = "test-overshoot-arcane-signet"
	testOvershootSea    = "test-overshoot-sea-of-clouds"
	testOvershootDynamo = "test-overshoot-thran-dynamo"
	testOvershootWastes = "test-overshoot-adarkar-wastes"
)

func overshootTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case solRingOracle:
			return solRingHook(oracleID)
		case testOvershootSignet:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add one mana of any color in your commander's color identity"}}
		case testOvershootSea:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		case testOvershootDynamo:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case testOvershootWastes:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", RiderSelfDamage: 1, Rider: func(*Game, uuid.UUID, uuid.UUID) error { return nil }},
			}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	p.Life = 20
	return g, p
}

// Seed 31001 (table 0), round 7: Kessig Flamebreather {1}{R} beside two
// Mountains, Sol Ring and a Treasure, with Purphoros {3}{R} held. The
// engine tapped a Mountain and Sol Ring, floating a {C}, to keep a
// Mountain for Purphoros, which the mana left could not pay either way.
// Two Mountains pay, and Sol Ring stays: three mana left, not two.
func TestAutoTapKeepsSolRingWhenTheLandsPayInFull(t *testing.T) {
	g, p := overshootTable(t)
	m1 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	m2 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushTreasures(g, p, 1)
	pushHandSpell(p, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", "{3}{R}")

	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}: %v", err)
	}
	if tappedForTest(g, ring) {
		t.Errorf("Sol Ring was tapped (pool %v); two Mountains pay {1}{R} in full", p.ManaPool)
	}
	if n := doomedTapped(g, m1, m2); n != 2 {
		t.Errorf("%d Mountains were tapped, want 2", n)
	}
}

// Seed 31201 (table 2), round 2: Three Visits {1}{G} beside a Forest,
// Sol Ring and Arcane Signet, with Lightning Greaves {2} and green cards
// held. The engine paid with the Signet and Sol Ring, leaving the Forest
// (one mana). The Signet and the Forest pay, and Sol Ring stays for the
// Greaves.
func TestAutoTapKeepsSolRingForAColorlessHeldCard(t *testing.T) {
	g, p := overshootTable(t)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	signet := pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", testOvershootSignet)
	pushHandSpell(p, "Herd Baloth", "Creature — Beast", "{3}{G}{G}")
	pushHandSpell(p, "Lightning Greaves", "Artifact — Equipment", "{2}")
	pushHandSpell(p, "Pridemalkin", "Creature — Cat", "{2}{G}")

	if err := castAutoTapped(g, p, "{1}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}: %v", err)
	}
	if tappedForTest(g, ring) {
		t.Errorf("Sol Ring was tapped (pool %v); the Forest and the Signet pay {1}{G} in full", p.ManaPool)
	}
	if !tappedForTest(g, forest) || !tappedForTest(g, signet) {
		t.Error("want the Forest and the Signet tapped")
	}
}

// Seed 31301 (table 3), round 9: Windfall {2}{U} beside Sea of Clouds,
// Thran Dynamo and Adarkar Wastes. The engine tapped all three (five mana
// for three, two floating): the generic recruit took the Wastes' {C}
// because it fit the {2} better, then still needed the Dynamo. Sea of
// Clouds and the Dynamo pay, and the Wastes stays.
func TestAutoTapDoesNotTapALandBesideADynamoThatPaysAlone(t *testing.T) {
	g, p := overshootTable(t)
	sea := pushBattlefieldForTest(g, p.ID, "Sea of Clouds", "Land", testOvershootSea)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testOvershootDynamo)
	wastes := pushBattlefieldForTest(g, p.ID, "Adarkar Wastes", "Land", testOvershootWastes)
	pushHandSpell(p, "Chromatic Lantern", "Artifact", "{3}")

	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	if tappedForTest(g, wastes) {
		t.Errorf("Adarkar Wastes was tapped (pool %v); Sea of Clouds and the Dynamo pay", p.ManaPool)
	}
	if !tappedForTest(g, sea) || !tappedForTest(g, dynamo) {
		t.Error("want Sea of Clouds and the Dynamo tapped")
	}
	if p.Life != 20 {
		t.Errorf("life = %d, want 20", p.Life)
	}
}

// The guard: a bigger source is still spent when the colour it saves is
// one a held card needs and nothing else makes. Two Mountains and Sol
// Ring pay {1}{R} with a Mountain and Sol Ring while Lightning Bolt {R}
// waits: the other Mountain is its only red.
func TestAutoTapStillOvershootsToKeepAHeldCardsColor(t *testing.T) {
	g, p := overshootTable(t)
	m1 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	m2 := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")

	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}: %v", err)
	}
	if !tappedForTest(g, ring) {
		t.Error("Sol Ring was not tapped; the second Mountain is the Bolt's only red")
	}
	if n := doomedTapped(g, m1, m2); n != 1 {
		t.Errorf("%d Mountains were tapped, want 1", n)
	}
}

const testOvershootWorkshop = "test-overshoot-mishras-workshop"

// #7358: Mishra's Workshop's {C}{C}{C} spends only on artifact spells, so it
// is restricted mana the cast may spend (Restricted). A {2} artifact beside
// it and Sol Ring: the generic recruit ranks the Workshop first (it makes
// more than the {2}), and the overshoot fit must not trade it for Sol Ring,
// which makes mana any spell could use. The Workshop pays alone and Sol
// Ring stays up. A non-artifact {2} cannot use the Workshop at all, so Sol
// Ring pays it, as before.
func TestAutoTapOvershootFitKeepsRestrictedWorkshop(t *testing.T) {
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case solRingOracle:
			return solRingHook(oracleID)
		case testOvershootWorkshop:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}. Spend this mana only to cast artifact spells or activate abilities of artifacts.",
				Restrictions: []string{ManaRestrictCast, ManaRestrictType("Artifact")}}}
		}
		return nil
	})

	t.Run("artifact spell pays with the Workshop", func(t *testing.T) {
		g, p := overshootTable(t)
		workshop := pushBattlefieldForTest(g, p.ID, "Mishra's Workshop", "Artifact Land", testOvershootWorkshop)
		ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)

		if _, err := tryAutoCast(g, p, "Prismatic Lens", "Artifact", "{2}"); err != nil {
			t.Fatalf("auto-tapped {2} artifact: %v", err)
		}
		if tappedForTest(g, ring) {
			t.Errorf("Sol Ring was tapped (pool %v); the Workshop pays {2} for an artifact in full", p.ManaPool)
		}
		if !tappedForTest(g, workshop) {
			t.Error("want Mishra's Workshop tapped")
		}
	})

	t.Run("non-artifact spell pays with Sol Ring", func(t *testing.T) {
		g, p := overshootTable(t)
		workshop := pushBattlefieldForTest(g, p.ID, "Mishra's Workshop", "Artifact Land", testOvershootWorkshop)
		ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)

		if _, err := tryAutoCast(g, p, "Spell {2}", "Instant", "{2}"); err != nil {
			t.Fatalf("auto-tapped {2}: %v", err)
		}
		if !tappedForTest(g, ring) {
			t.Error("want Sol Ring tapped; the Workshop cannot pay a non-artifact spell")
		}
		if tappedForTest(g, workshop) {
			t.Errorf("Mishra's Workshop was tapped for a non-artifact spell (pool %v)", p.ManaPool)
		}
	})
}
