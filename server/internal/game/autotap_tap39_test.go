package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap39_test.go — tap39 (#8058): a bounce land beside basics on a
// cost that is all generic. With one Island left out, the planner's
// generic recruit took two Islands, the Forest and the bounce land and
// floated a mana, so the held-cards climb never reached the exact plan.

const (
	testTap39Tomb   = "test-tap39-ancient-tomb"
	testTap39Island = "test-tap39-island"
)

func tap39Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := twinsTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTwinsChamber:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{U}", Label: "Add {G}{U}"}}
		case testTwinsForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap39Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap39Tomb:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}. 2 damage to you", RiderSelfDamage: 2}}
		}
		return nil
	})
	return g, p
}

// Seed 3939002 (tap39, game 3 of seeds 3939000–002 rotated, turn 31): a
// {4} tax on the player's own turn, from Simic Growth Chamber, three
// Islands and a Forest, with Temporal Adept {1}{U}{U} held and Ancient Tomb
// the land drop. The engine tapped the three Islands and the Forest,
// leaving the Chamber ({G}{U}): with the Tomb's mana that is one blue, so
// the Adept is stranded. The Chamber, an Island and the Forest pay {4}
// exactly with one tap fewer and leave two Islands for it.
func TestAutoTapSpendsTheBounceLandOnAGenericCostToKeepTwoIslands(t *testing.T) {
	g, p := tap39Table(t)
	chamber := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTwinsChamber)
	var islands []uuid.UUID
	for i := 0; i < 3; i++ {
		islands = append(islands, pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap39Island))
	}
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTwinsForest)
	pushHandSpell(p, "Temporal Adept", "Creature — Human Wizard", "{1}{U}{U}")
	pushHandSpell(p, "Tower Above", "Sorcery", "{2/G}{2/G}{2/G}")
	tomb := NewCard("Ancient Tomb", p.ID)
	tomb.TypeLine = "Land"
	tomb.OracleID = testTap39Tomb
	p.Hand.PushTop(tomb)
	if err := castAutoTapped(g, p, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	tapped := tappedNames(g, p.ID)
	left := 0
	for _, id := range islands {
		if !tapped[id] {
			left++
		}
	}
	if !tapped[chamber] || left != 2 {
		t.Errorf("Chamber tapped %v, %d Islands left; want the Chamber tapped and two Islands left for Temporal Adept", tapped[chamber], left)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

// The guard: with nothing held the plan is the planner's own, four basics
// for {4}, and nothing floats.
func TestAutoTapGenericCostBesideABounceLandNothingHeld(t *testing.T) {
	g, p := tap39Table(t)
	chamber := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTwinsChamber)
	for i := 0; i < 3; i++ {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap39Island)
	}
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTwinsForest)
	if err := castAutoTapped(g, p, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	if tappedNames(g, p.ID)[chamber] {
		t.Error("Simic Growth Chamber tapped with nothing held; the four basics pay")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}
