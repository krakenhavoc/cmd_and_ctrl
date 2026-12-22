package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap15_costed_test.go — tap15, #7248. A costed plan that funds a
// filter land or a Signet from a plain source, beside a second costed
// source left untapped that the plan could fund in the plain source's
// place. betterCostedLocked's climb ran only while a held card was
// unpayable, a Keep source was tapped or the plan overshot, so the plan
// that leaves the plain source's mana to make was never weighed: Snow
// Hound {2}{W} funded Skycloud Expanse from Adarkar Wastes beside an
// untapped Azorius Signet, which Talisman of Progress's {C} funds and
// whose {U} funds the Expanse (seed 49406 r19).

const (
	testTap15Wastes   = "test-tap15-adarkar-wastes"
	testTap15Skycloud = "test-tap15-skycloud-expanse"
	testTap15Talisman = "test-tap15-talisman-of-progress"
	testTap15Azorius  = "test-tap15-azorius-signet"
)

func tap15CostedTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	painWU := ManaAbilityShape{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", Rider: rider, RiderSelfDamage: 1}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap15Wastes, testTap15Talisman:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}, painWU}
		case testTap15Skycloud:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		case testTap15Azorius:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		}
		return nil
	})
	return g, p
}

// #7248, seed 49406 r19 as filed: Talisman of Progress's {C} funds Azorius
// Signet, whose {U} funds Skycloud Expanse. Adarkar Wastes stays untapped,
// one more mana to make this turn, and no life is paid.
func TestAutoTapChainsASignetIntoAFilterLandToKeepAPainland(t *testing.T) {
	g, p := tap15CostedTable(t)
	wastes := pushBattlefieldForTest(g, p.ID, "Adarkar Wastes", "Land", testTap15Wastes)
	skycloud := pushBattlefieldForTest(g, p.ID, "Skycloud Expanse", "Land", testTap15Skycloud)
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", testTap15Talisman)
	signet := pushBattlefieldForTest(g, p.ID, "Azorius Signet", "Artifact", testTap15Azorius)
	p.Life = 20

	if err := castAutoTapped(g, p, "{2}{W}"); err != nil {
		t.Fatalf("auto-tapped {2}{W}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Skycloud Expanse": skycloud, "Talisman of Progress": talisman, "Azorius Signet": signet},
		map[string]uuid.UUID{"Adarkar Wastes": wastes})
	if p.Life != 20 {
		t.Errorf("life = %d, want 20", p.Life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// Guard: without the Talisman, funding the Signet takes one more
// permanent than the plan does (the Wastes funds the Signet, whose {U}
// funds the Expanse), so the plan stays: the Wastes' {C} funds the
// Expanse and the Signet stays untapped.
func TestAutoTapKeepsTheShorterChainWhenTheSignetNeedsMoreTaps(t *testing.T) {
	g, p := tap15CostedTable(t)
	wastes := pushBattlefieldForTest(g, p.ID, "Adarkar Wastes", "Land", testTap15Wastes)
	skycloud := pushBattlefieldForTest(g, p.ID, "Skycloud Expanse", "Land", testTap15Skycloud)
	signet := pushBattlefieldForTest(g, p.ID, "Azorius Signet", "Artifact", testTap15Azorius)
	p.Life = 20

	if err := castAutoTapped(g, p, "{W}{U}"); err != nil {
		t.Fatalf("auto-tapped {W}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Adarkar Wastes": wastes, "Skycloud Expanse": skycloud},
		map[string]uuid.UUID{"Azorius Signet": signet})
	if p.Life != 20 {
		t.Errorf("life = %d, want 20", p.Life)
	}
}
