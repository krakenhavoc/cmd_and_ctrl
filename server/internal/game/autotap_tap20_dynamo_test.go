package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap20_dynamo_test.go — #7446 (tap20's audit, seed 113201).

const (
	testTap20cDynamo = "test-7446-thran-dynamo"
	testTap20cIsland = "test-7446-island"
	testTap20cIzzet  = "test-7446-izzet-signet"
	testTap20cGruul  = "test-7446-gruul-signet"
	testTap20cForest = "test-7446-forest"
)

func tap20cTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap20cDynamo:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case testTap20cIsland:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap20cForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap20cIzzet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
		case testTap20cGruul:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// 113201 r10: Accursed Duneyard's {2} from Thran Dynamo, an Island, Izzet
// Signet and Gruul Signet. The engine tapped Thran Dynamo and floated a
// {C}; the Island funds Izzet Signet exactly and Thran Dynamo stays.
func TestAutoTapFundsASignetFromAnIslandBesideThranDynamo(t *testing.T) {
	g, p := tap20cTable(t)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testTap20cDynamo)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap20cIsland)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap20cIzzet)
	pushBattlefieldForTest(g, p.ID, "Gruul Signet", "Artifact", testTap20cGruul)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Izzet Signet": izzet},
		map[string]uuid.UUID{"Thran Dynamo": dynamo})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// A guard from 113201 r11's shape: Spitfire Handler's {R} from Thran
// Dynamo, a Forest and Izzet Signet. No plain source makes {R}, so the
// costed fallback pays (already weighed): the Forest funds the Signet,
// and Thran Dynamo stays untapped.
func TestAutoTapFundsASignetFromAForestForARedPipBesideThranDynamo(t *testing.T) {
	g, p := tap20cTable(t)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testTap20cDynamo)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap20cForest)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap20cIzzet)

	if err := castAutoTapped(g, p, "{R}"); err != nil {
		t.Fatalf("auto-tapped {R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Forest": forest, "Izzet Signet": izzet},
		map[string]uuid.UUID{"Thran Dynamo": dynamo})
}

// The guard: with no land to fund the Signet, Thran Dynamo pays {2}
// alone and the Signet stays untapped.
func TestAutoTapStillPaysWithThranDynamoAloneBesideAnUnfundedSignet(t *testing.T) {
	g, p := tap20cTable(t)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testTap20cDynamo)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap20cIzzet)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Thran Dynamo": dynamo},
		map[string]uuid.UUID{"Izzet Signet": izzet})
}

// The guard for #6933: two Islands pay {2} exactly and Thran Dynamo
// stays untapped, with no Signet tapped.
func TestAutoTapPaysWithTwoIslandsBesideThranDynamoAndASignet(t *testing.T) {
	g, p := tap20cTable(t)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testTap20cDynamo)
	a := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap20cIsland)
	b := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap20cIsland)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap20cIzzet)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": a, "second Island": b},
		map[string]uuid.UUID{"Thran Dynamo": dynamo, "Izzet Signet": izzet})
}
