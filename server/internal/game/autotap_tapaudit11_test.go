package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit11_test.go — tapaudit11 (#7240), on top of tap13 (#7222,
// #7223, #7230). A board from the four- and five-colour audit that tap13's
// wider climb does not reach: the costed plan's better plan swaps one
// planned source for one named unplanned source.

const (
	testTA11RotFarm  = "test-ta11-golgari-rot-farm"
	testTA11Golgari  = "test-ta11-golgari-signet"
	testTA11SolRing  = "test-ta11-sol-ring"
	testTA11Yavimaya = "test-ta11-yavimaya-coast"
	testTA11Sanct    = "test-ta11-selesnya-sanctuary"
	testTA11PainOnly = "test-ta11-pain-only"
)

func ta11Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA11RotFarm:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}{G}", Label: "Add {B}{G}"}}
		case testTA11Golgari:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{G}", Label: "{1}, {T}: Add {B}{G}"}}
		case testTA11SolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		case testTA11Yavimaya:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{G|U}", Label: "Add {G} or {U}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTA11PainOnly:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|G}", Label: "Add {B} or {G}. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTA11Sanct:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{W}", Label: "Add {G}{W}"}}
		}
		return nil
	})
	return g, p
}

// The swap step. Nim Shambler {2}{B}{B} (seed 45904 round 6, Atogatog's
// deck) was paid with Golgari Rot Farm and Golgari Signet funded by Sol
// Ring, floating Sol Ring's other {C}. Yavimaya Coast's {C} funds the
// Signet and the four mana are exact: Sol Ring stays untapped, and no
// life is paid.
func TestAutoTapSwapsSolRingForAPainlandsColorlessToFundASignet(t *testing.T) {
	g, p := ta11Table(t)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTA11SolRing)
	signet := pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTA11Golgari)
	pushBattlefieldForTest(g, p.ID, "Selesnya Sanctuary", "Land", testTA11Sanct)
	coast := pushBattlefieldForTest(g, p.ID, "Yavimaya Coast", "Land", testTA11Yavimaya)
	farm := pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testTA11RotFarm)
	pushHandSpell(p, "Kavu Glider", "Creature — Kavu", "{2}{R}")
	pushHandSpell(p, "Cosi's Ravager", "Creature — Elemental", "{3}{R}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{B}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{B}{B}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Golgari Rot Farm": farm, "Golgari Signet": signet, "Yavimaya Coast": coast},
		map[string]uuid.UUID{"Sol Ring": sol})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if p.Life != life {
		t.Errorf("life %d -> %d, want no damage", life, p.Life)
	}
}

// The guard: without the Coast's {C} (a painland whose only mana costs a
// life), funding the Signet from anything but Sol Ring costs life, so
// Sol Ring pays as before and no life is paid for the floated {C}.
func TestAutoTapKeepsSolRingFundingWhenOnlyAPainlandsColorCouldSwapIn(t *testing.T) {
	g, p := ta11Table(t)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTA11SolRing)
	pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTA11Golgari)
	pushBattlefieldForTest(g, p.ID, "Selesnya Sanctuary", "Land", testTA11Sanct)
	pushBattlefieldForTest(g, p.ID, "Llanowar Wastes", "Land", testTA11PainOnly)
	pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testTA11RotFarm)
	pushHandSpell(p, "Kavu Glider", "Creature — Kavu", "{2}{R}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{B}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{B}{B}: %v", err)
	}
	if p.Life != life {
		t.Errorf("life %d -> %d, want no damage", life, p.Life)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Sol Ring": sol}, nil)
}
