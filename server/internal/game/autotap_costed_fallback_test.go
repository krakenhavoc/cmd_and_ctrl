package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_costed_fallback_test.go — the costed fallback (#2455) is the
// plan an auto-tapped payment makes when no plan without a Signet pays.
// It takes the shortest Signet chain its order meets first, and none of
// the checks the ordinary plan gets ran on it: #6834's Keep retry,
// #6857's held cards, #6933's overshoot. So a second Signet that would
// have spared a mana creature, kept a held card's land or stopped Sol
// Ring floating a {C} was never tried.

func fallbackTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := keepCostedTable(t)
	withCatalogHook(t, solRingHook)
	p.Hand.Cards = nil
	return g, p
}

// Silverquill's shape (seed 36109, round 6): Llanowar Elves, a Forest, a
// Simic Signet and a Boros Signet pay {1}{R}{W}. No plan without a Signet
// pays, and the shortest chain (the Forest funds the Boros Signet) needs
// the Elf for the {1}. The Forest funds the Simic Signet, whose {G} funds
// the Boros Signet and whose {U} pays the {1}: the Elf stays untapped.
func TestAutoTapChainsASecondSignetBeforeTappingAManaCreature(t *testing.T) {
	g, p := fallbackTable(t)
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	simic := pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testKeepCostedSimic)
	boros := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)

	if err := castAutoTapped(g, p, "{1}{R}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}{W}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Forest": forest, "Simic Signet": simic, "Boros Signet": boros},
		map[string]uuid.UUID{"Llanowar Elves": elf})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Nature's Lore's shape (seed 36109, round 2): an Island, Sol Ring and a
// Simic Signet pay {1}{G}. Sol Ring funding the Signet floats a {C}; the
// Island funds it and pays in full, and Sol Ring's two stay.
func TestAutoTapFundsASignetFromALandBeforeSolRing(t *testing.T) {
	g, p := fallbackTable(t)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	simic := pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testKeepCostedSimic)

	if err := castAutoTapped(g, p, "{1}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Simic Signet": simic},
		map[string]uuid.UUID{"Sol Ring": ring})
}

// Mulldrifter's shape (seed 36111, round 5): the held card's only green
// is a land that could also fund the Signet. A Forest, a Mountain, a
// Simic Signet and a Boros Signet pay {3}{U}, with Llanowar Elves {G}
// held. The Mountain funds the Simic Signet, whose {G} funds the Boros
// Signet: the Forest stays for the Elves.
func TestAutoTapChainsASignetToKeepAHeldCardsLand(t *testing.T) {
	g, p := fallbackTable(t)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	simic := pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testKeepCostedSimic)
	boros := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)
	pushHandSpell(p, "Llanowar Elves", "Creature — Elf Druid", "{G}")

	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": mountain, "Simic Signet": simic, "Boros Signet": boros},
		map[string]uuid.UUID{"Forest": forest})
}

// The guard: no Treasure is cracked to spare an Elf. Llanowar Elves, a
// Forest, a Treasure and a Boros Signet pay {1}{R}{W}: the Treasure could
// pay the {1} instead of the Elf, but a Treasure is gone for good, so the
// Elf is tapped as before.
func TestAutoTapCostedFallbackCracksNoTreasureToSpareAnElf(t *testing.T) {
	g, p := fallbackTable(t)
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	boros := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{1}{R}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}{W}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Llanowar Elves": elf, "Forest": forest, "Boros Signet": boros}, nil)
	if !onBattlefieldForTest(g, treasure) {
		t.Error("the Treasure was cracked; the Elf pays the {1}")
	}
}

// Bedevil's shape (seed 36713, round 5): four Swamps, Thran Dynamo and a
// Rakdos Signet pay {B}{B}{R}. Only the Signet makes red, so only a costed
// plan pays; the Dynamo funded the Signet and floated two {C}. A Swamp
// funds it, another pays the second {B}, and the Dynamo's three stay.
func TestAutoTapFundsASignetFromASwampBeforeThranDynamo(t *testing.T) {
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case "test-fallback-thran-dynamo":
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case "test-fallback-rakdos-signet":
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		}
		return nil
	})
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", "test-fallback-thran-dynamo")
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", "test-fallback-rakdos-signet")
	for i := 0; i < 4; i++ {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "zz-swamp")
	}

	if err := castAutoTapped(g, p, "{B}{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Rakdos Signet": signet},
		map[string]uuid.UUID{"Thran Dynamo": dynamo})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
