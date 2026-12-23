package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit19_twins_test.go — tapaudit19, #7441. A plan that
// floats beside a source of more than one mana, where leaving out one
// of its one-mana lands pays exactly. With that land left out the
// planner recruited an untapped land of the same name, so
// fullerPlanLocked now leaves each planned one-mana source out together
// with its untapped twins.

const (
	testTA19TMountain = "test-ta19t-mountain"
	testTA19TForest   = "test-ta19t-forest"
	testTA19TRancher  = "test-ta19t-rancher"
)

// ta19RancherBoard is seed 115702 r9's mana without Mossfire Valley:
// two Mountains, four Forests and a creature that makes five {G}
// (Bighorner Rancher beside a 5-power creature).
func ta19RancherBoard(t *testing.T) (g *Game, p *Player, mountains, forests []uuid.UUID, rancher uuid.UUID) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA19TMountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "{T}: Add {R}"}}
		case testTA19TForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "{T}: Add {G}"}}
		case testTA19TRancher:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{G}{G}{G}{G}", Label: "{T}: Add {G}{G}{G}{G}{G}"}}
		}
		return nil
	})
	g, p = restrictedBoard(t)
	for i := 0; i < 2; i++ {
		mountains = append(mountains, pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTA19TMountain))
	}
	for i := 0; i < 4; i++ {
		forests = append(forests, pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTA19TForest))
	}
	rancher = pushBattlefieldForTest(g, p.ID, "Bighorner Rancher", "Creature — Human Ranger", testTA19TRancher)
	return g, p, mountains, forests, rancher
}

func ta19TappedCount(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if tappedForDearTest(g, id) {
			n++
		}
	}
	return n
}

// The board as filed: {5}{R}{R}{G} is both Mountains, one Forest and the
// five {G}. Nothing floats, and three Forests stay untapped.
func TestAutoTapPaysExactlyBesideABigManaCreatureWithTwinLands(t *testing.T) {
	g, p, mountains, forests, rancher := ta19RancherBoard(t)
	if _, err := tryAutoCast(g, p, "Test Elsdragon", "Legendary Creature — Elf Warrior", "{5}{R}{R}{G}"); err != nil {
		t.Fatalf("auto-tapped {5}{R}{R}{G}: %v", err)
	}
	if !tappedForDearTest(g, rancher) || ta19TappedCount(g, mountains) != 2 {
		t.Errorf("Rancher tapped = %v, Mountains tapped = %d, want the Rancher and both", tappedForDearTest(g, rancher), ta19TappedCount(g, mountains))
	}
	if n := ta19TappedCount(g, forests); n != 1 {
		t.Errorf("%d Forests tapped, want 1: the Rancher's five {G} and one Forest pay the {G} and the {5}", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: {6}{R}{R}{G} needs both Forests beside the Rancher, so two
// are tapped and nothing floats.
func TestAutoTapStillTapsTwoForestsBesideABigManaCreatureForNine(t *testing.T) {
	g, p, mountains, forests, rancher := ta19RancherBoard(t)
	if _, err := tryAutoCast(g, p, "Test Wurm", "Creature — Wurm", "{6}{R}{R}{G}"); err != nil {
		t.Fatalf("auto-tapped {6}{R}{R}{G}: %v", err)
	}
	if !tappedForDearTest(g, rancher) || ta19TappedCount(g, mountains) != 2 {
		t.Errorf("Rancher tapped = %v, Mountains tapped = %d, want the Rancher and both", tappedForDearTest(g, rancher), ta19TappedCount(g, mountains))
	}
	if n := ta19TappedCount(g, forests); n != 2 {
		t.Errorf("%d Forests tapped, want 2", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
