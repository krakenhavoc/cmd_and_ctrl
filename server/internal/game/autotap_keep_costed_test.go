package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_keep_costed_test.go — #6834. #6779 asked the costed planner
// (#2455) again when the ordinary plan spent a Treasure or life, but not
// when it tapped a utility land, a rock or a mana creature (#6690's
// Keep). So Sword of Fire and Ice was paid with Mountain, Plains and Mind
// Stone beside a Boros Signet the Mountain could fund, and Betor with
// Llanowar Elves beside a Simic Signet.

const (
	testKeepCostedMountain = "test-6834-mountain"
	testKeepCostedForest   = "test-6834-forest"
	testKeepCostedIsland   = "test-6834-island"
	testKeepCostedBoros    = "test-6834-boros-signet"
	testKeepCostedSimic    = "test-6834-simic-signet"
)

func keepCostedHook(oracleID string) []ManaAbilityShape {
	switch oracleID {
	case testKeepCostedMountain:
		return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
	case testKeepCostedForest:
		return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
	case testKeepCostedIsland:
		return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
	case testKeepCostedBoros:
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{W}", Label: "{1}, {T}: Add {R}{W}"}}
	case testKeepCostedSimic:
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
	}
	return nil
}

// keepCostedTable is costedTable with the Keep catalog (#6690) and the
// sources above wired in.
func keepCostedTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withKeepCatalog(t)
	withCatalogHook(t, keepCostedHook)
	g, p, _ := costedTable(t)
	return g, p
}

func keepCostedTapped(t *testing.T, g *Game, want, untapped map[string]uuid.UUID) {
	t.Helper()
	for name, id := range want {
		if !tappedForTest(g, id) {
			t.Errorf("%s was not tapped", name)
		}
	}
	for name, id := range untapped {
		if tappedForTest(g, id) {
			t.Errorf("%s was tapped; it should stay untapped", name)
		}
	}
}

// The issue's failing case: Mountain, Plains, Mind Stone and Boros Signet
// pay {3}. The Mountain funds the Signet, whose {R}{W} and the Plains pay
// it, and Mind Stone stays untapped.
func TestAutoTapFundsASignetBeforeTappingAUtilityRock(t *testing.T) {
	g, p := keepCostedTable(t)
	// The rock goes on the battlefield first, so board order alone picks it.
	mindStone := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	signet := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)

	if !topUpPays(g, p.ID, costFor(t, "{3}")) {
		t.Fatal("planner: the board should pay {3}")
	}
	if err := castAutoTapped(g, p, "{3}"); err != nil {
		t.Fatalf("auto-tapped {3}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": mountain, "Plains": plains, "Boros Signet": signet},
		map[string]uuid.UUID{"Mind Stone": mindStone})
}

// Betor's shape: Forest, Island, Llanowar Elves and Simic Signet pay
// {1}{G}{U}. The Forest funds the Signet, the Island pays the {1}, and
// the Elf stays untapped to attack or block.
func TestAutoTapFundsASignetBeforeTappingAManaCreature(t *testing.T) {
	g, p := keepCostedTable(t)
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	signet := pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testKeepCostedSimic)

	if err := castAutoTapped(g, p, "{1}{G}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Forest": forest, "Island": island, "Simic Signet": signet},
		map[string]uuid.UUID{"Llanowar Elves": elf})
}

// The guard: a plan that taps no Keep source is left alone. A {1} with
// Mind Stone, a Mountain and the Signet is paid by the Mountain alone,
// the Signet and Mind Stone untapped.
func TestAutoTapKeepRetryTakesNoPlanThatTapsMore(t *testing.T) {
	g, p := keepCostedTable(t)
	mindStone := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	signet := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)

	if err := castAutoTapped(g, p, "{1}"); err != nil {
		t.Fatalf("auto-tapped {1}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": mountain},
		map[string]uuid.UUID{"Mind Stone": mindStone, "Boros Signet": signet})
}

// The guard: when no Signet plan leaves the Keep source untapped, the
// ordinary plan still pays. Llanowar Elves, a Forest and a Boros Signet
// pay {1}{G}: the Forest could fund the Signet, but its {R}{W} pays no
// {G}, so the Elf is tapped as before.
func TestAutoTapKeepRetryStillPaysWhenTheKeepSourceIsNeeded(t *testing.T) {
	g, p := keepCostedTable(t)
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	signet := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)

	if err := castAutoTapped(g, p, "{1}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Llanowar Elves": elf, "Forest": forest},
		map[string]uuid.UUID{"Boros Signet": signet})
}
