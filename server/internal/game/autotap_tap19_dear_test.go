package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap19_dear_test.go — tap19's audit. A Forest enchanted with Gift
// of Paradise ("{T}: Add two mana of any one color.") was tapped for its
// own {G} beside Canopy Vista and a Plains for David and Carol Marcus
// {2}{G} (seed 93101 r6), two Treasures untapped. The Forest's two and
// the Plains pay, and Canopy Vista stays untapped. fullerPlanLocked's
// neighbour try left Canopy Vista out, but the greedy recruit then cracked
// a Treasure for the mana still owed before it reached the Forest's
// fuller ability, so the plan scored dearer and was dropped. Hippo-Cows
// {4}{G} beside a Forest under Weirding Wood (seed 93711 r8) is the same.

const (
	testTap19GiftedForest = "test-tap19-gifted-forest"
	testTap19Vista        = "test-tap19-canopy-vista"
	testTap19Plains       = "test-tap19-plains"
)

func tap19DearTable(t *testing.T) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap19GiftedForest:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		case testTap19Vista:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G|W}", Label: "Add {G} or {W}"}}
		case testTap19Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	ids := map[string]uuid.UUID{
		"the enchanted Forest": pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap19GiftedForest),
		"Canopy Vista":         pushBattlefieldForTest(g, p.ID, "Canopy Vista", "Land — Forest Plains", testTap19Vista),
		"Plains":               pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap19Plains),
	}
	for i, id := range pushTreasures(g, p, 2) {
		ids[[]string{"a Treasure", "the other Treasure"}[i]] = id
	}
	pushHandSpell(p, "Lotus Cobra", "Creature", "{1}{G}")
	return g, p, ids
}

// The 93101 board: the enchanted Forest's two and the Plains pay {2}{G};
// Canopy Vista and both Treasures stay.
func TestAutoTapPaysAnEnchantedLandsTwoBesideUntappedTreasures(t *testing.T) {
	g, p, ids := tap19DearTable(t)

	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"the enchanted Forest": ids["the enchanted Forest"], "Plains": ids["Plains"]},
		map[string]uuid.UUID{"Canopy Vista": ids["Canopy Vista"], "a Treasure": ids["a Treasure"], "the other Treasure": ids["the other Treasure"]})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Guard: {5}{G} needs every land and both Treasures, and still pays.
func TestAutoTapStillCracksTreasuresTheLandsCannotCover(t *testing.T) {
	g, p, ids := tap19DearTable(t)

	if err := castAutoTapped(g, p, "{5}{G}"); err != nil {
		t.Fatalf("auto-tapped {5}{G}: %v", err)
	}
	for _, name := range []string{"the enchanted Forest", "Canopy Vista", "Plains"} {
		if !tappedForTest(g, ids[name]) {
			t.Errorf("%s was not tapped", name)
		}
	}
	if left := tap15TreasuresLeft(g, []uuid.UUID{ids["a Treasure"], ids["the other Treasure"]}); left != 0 {
		t.Errorf("%d Treasures left, want 0", left)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
