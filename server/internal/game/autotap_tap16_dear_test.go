package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap16_dear_test.go — tap16, #7293. When one dear source is
// unavoidable, #7030's lessDearCostedLocked plan was carried out as the
// costed planner first built it, never weighed by betterCostedLocked as
// the cheap costed plan above it is. Seed 72206 r7: Unexpected Windfall
// {2}{R}{R} from Golgari Rot Farm, Karplusan Forest, a Swamp, City of
// Brass and Rakdos Signet. The Swamp funded the Signet and the Rot Farm's
// spare {G} floated; the Rot Farm's {B} funds it instead. The sources are
// tap16Table's (autotap_tap16_test.go).

// #7293's board: the Rot Farm's {B} funds the Rakdos Signet, and its
// {B}{R}, the Rot Farm's {G} and one painful {R} (City of Brass or
// Karplusan Forest) pay {2}{R}{R}: three permanents and one life, the
// Swamp untapped, nothing floating.
func TestAutoTapFundsASignetFromABounceLandBesideCityOfBrass(t *testing.T) {
	g, p := tap16Table(t)
	farm := pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testTap16RotFarm)
	karplusan := pushBattlefieldForTest(g, p.ID, "Karplusan Forest", "Land", testTap16Karplusan)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap16Swamp)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap16City)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTap16Rakdos)
	p.Life = 20

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Golgari Rot Farm": farm, "Rakdos Signet": signet},
		map[string]uuid.UUID{"Swamp": swamp})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if n := doomedTapped(g, karplusan, city); n != 1 {
		t.Errorf("%d of Karplusan Forest and City of Brass were tapped, want 1", n)
	}
	if p.Life < 19 {
		t.Errorf("life = %d, want at least 19: one dear source pays", p.Life)
	}
}

// The guard: with a Mountain in City of Brass's place, no life is paid
// and the Rot Farm stays untapped.
func TestAutoTapPaysNoLifeBesideTheRotFarmWithAMountain(t *testing.T) {
	g, p := tap16Table(t)
	farm := pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testTap16RotFarm)
	pushBattlefieldForTest(g, p.ID, "Karplusan Forest", "Land", testTap16Karplusan)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap16Swamp)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap16Mountain)
	pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTap16Rakdos)
	p.Life = 20

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	if p.Life != 20 {
		t.Errorf("life = %d, want 20", p.Life)
	}
	if tappedForTest(g, farm) {
		t.Error("Golgari Rot Farm was tapped; the Swamp funds the Signet, the Mountain and the Karplusan's {C} pay")
	}
}
