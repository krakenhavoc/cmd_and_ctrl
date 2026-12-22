package game

import "testing"

// autotap_tapaudit9_twins_test.go — tapaudit9, #7161: a bounce land beside basics
// of its colour that the plan taps ALL of. #7091 taught the held-cards
// climb to leave a planned basic out together with its unplanned twins;
// when both twins are planned, leaving one out lets the planner take the
// bounce land beside the other, which floats a mana and scores no better,
// so the climb never reached the plan that leaves both out.

const (
	testRotFarm = "test-tapaudit9-golgari-rot-farm"
	testSwamp9  = "test-tapaudit9-swamp"
	testForest9 = "test-tapaudit9-forest"
)

func rotFarmTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := twinsTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testRotFarm:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}{G}", Label: "Add {B}{G}"}}
		case testSwamp9:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testForest9:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		}
		return nil
	})
	return g, p
}

// Convert to Slime {3}{B}{G} (seed 39406 r6): Golgari Rot Farm, three
// Forests and two Swamps, with Mask of Griselbrand {1}{B}{B} held. The
// engine tapped the Forests and both Swamps, leaving the Rot Farm ({B}{G}),
// which cannot pay {B}{B}. The Forests and the Rot Farm pay and leave both
// Swamps for the Mask.
func TestAutoTapLeavesBothSwampsBesideABounceLandForAHeldCard(t *testing.T) {
	g, p := rotFarmTable(t)
	farm := pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testRotFarm)
	for i := 0; i < 3; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testForest9)
	}
	s1 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testSwamp9)
	s2 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testSwamp9)
	pushHandSpell(p, "Mask of Griselbrand", "Creature", "{1}{B}{B}")
	if err := castAutoTapped(g, p, "{3}{B}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}{G}: %v", err)
	}
	tapped := tappedNames(g, p.ID)
	if !tapped[farm] || tapped[s1] || tapped[s2] {
		t.Errorf("Rot Farm tapped %v, Swamps tapped %v/%v; want the Rot Farm and the Forests, both Swamps left", tapped[farm], tapped[s1], tapped[s2])
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

// The guard: with nothing held, either payment leaves the same mana; the
// plan pays exactly, and nothing floats.
func TestAutoTapBounceLandBesideTwoPlannedBasicsNothingHeld(t *testing.T) {
	g, p := rotFarmTable(t)
	pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testRotFarm)
	for i := 0; i < 3; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testForest9)
	}
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testSwamp9)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testSwamp9)
	if err := castAutoTapped(g, p, "{3}{B}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}{G}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}
