package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit13_float_test.go — tapaudit13, #7293. A plan that must spend
// one dear source (#7030's lessDearCostedLocked) was carried out as the
// costed planner first found it, never weighed by betterCostedLocked as
// the cheap costed plan above it is (tap12, #7163). Unexpected Windfall
// {2}{R}{R} beside City of Brass funded Rakdos Signet from a Swamp and
// floated Golgari Rot Farm's spare {G}, where the Rot Farm's {B} funds
// the Signet and nothing floats (seed 72206 r7).

func ta13NoopRider(*Game, uuid.UUID, uuid.UUID) error { return nil }

// pushTA13CityOfBrass is City of Brass: any colour for a point of life.
func pushTA13CityOfBrass(g *Game, p *Player) uuid.UUID {
	return pushPlannerSource(g, p, "City of Brass", "Land", "",
		ManaAbilityShape{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: ta13NoopRider, RiderSelfDamage: 1})
}

// pushTA13Karplusan is Karplusan Forest: {C}, or {R} or {G} for a point
// of life.
func pushTA13Karplusan(g *Game, p *Player) uuid.UUID {
	return pushPlannerSource(g, p, "Karplusan Forest", "Land", "",
		ManaAbilityShape{TapCost: true, Produced: "{C}", Label: "Add {C}"},
		ManaAbilityShape{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}. 1 damage to you", Rider: ta13NoopRider, RiderSelfDamage: 1})
}

func pushTA13RotFarm(g *Game, p *Player) uuid.UUID {
	return pushPlannerSource(g, p, "Golgari Rot Farm", "Land", "", ManaAbilityShape{TapCost: true, Produced: "{B}{G}", Label: "Add {B}{G}"})
}

func pushTA13RakdosSignet(g *Game, p *Player) uuid.UUID {
	return pushPlannerSource(g, p, "Rakdos Signet", "Artifact", "", ManaAbilityShape{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"})
}

// The 72206 r7 board: Golgari Rot Farm, Karplusan Forest, a Swamp, City
// of Brass and Rakdos Signet pay {2}{R}{R}. One point of life is
// unavoidable (the Signet makes one {R}). The Rot Farm's {B} funds the
// Signet, so the Swamp stays untapped and nothing floats.
func TestAutoTapFundsASignetFromABounceLandBesideCityOfBrass(t *testing.T) {
	g, p := fallbackTable(t)
	farm := pushTA13RotFarm(g, p)
	pushTA13Karplusan(g, p)
	swamp := pushPlannerSource(g, p, "Swamp", "Basic Land — Swamp", "", tapAbility("{B}"))
	pushTA13CityOfBrass(g, p)
	signet := pushTA13RakdosSignet(g, p)

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Golgari Rot Farm": farm, "Rakdos Signet": signet}, map[string]uuid.UUID{"Swamp": swamp})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
	if lost := 40 - p.Life; lost > 1 {
		t.Errorf("paid %d life, want at most 1", lost)
	}
}

// Guard: with a Mountain in City of Brass's place nothing dear is needed,
// and the plan is the one the cheap costed retry already found (the
// Swamp funds the Signet, Karplusan Forest's {C} pays the {1}).
func TestAutoTapPaysWindfallWithoutLifeBesideAMountain(t *testing.T) {
	g, p := fallbackTable(t)
	farm := pushTA13RotFarm(g, p)
	pushTA13Karplusan(g, p)
	pushPlannerSource(g, p, "Swamp", "Basic Land — Swamp", "", tapAbility("{B}"))
	pushPlannerSource(g, p, "Mountain", "Basic Land — Mountain", "", tapAbility("{R}"))
	pushTA13RakdosSignet(g, p)

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Golgari Rot Farm": farm})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
	if p.Life != 40 {
		t.Errorf("life %d, want 40: nothing dear is needed", p.Life)
	}
}
