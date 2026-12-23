package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap21_twins_test.go — tap21's second audit batch (seed 7523302,
// round 6): the costed plan's one-out retry left out one Island, and the
// planner booked its twin.

const (
	testTap21cGlade = "test-tap21-cinder-glade"
	testTap21cLake  = "test-tap21-ferrous-lake"
)

func tap21cTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap21Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap21cGlade:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}"}}
		case testTap21cLake:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// 7523302 r6: Star Compass {2} from two Islands, Cinder Glade and Ferrous
// Lake ({1}, {T}: add {U}{R}), with Illusionary Terrain {U}{U}, Sulfuric
// Vortex {1}{R}{R} and Renet {3}{U}{U} held. The engine tapped both
// Islands, which leaves no {U}{U}. Cinder Glade funds Ferrous Lake, whose
// {U}{R} pays the same, and the Islands stay for Illusionary Terrain.
func TestAutoTapFundsFerrousLakeFromCinderGladeBesideTwoIslands(t *testing.T) {
	g, p := tap21cTable(t)
	glade := pushBattlefieldForTest(g, p.ID, "Cinder Glade", "Land — Mountain Forest", testTap21cGlade)
	lake := pushBattlefieldForTest(g, p.ID, "Ferrous Lake", "Land", testTap21cLake)
	a := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	b := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushTypedCardToHandWithCost(p, "Renet, Temporal Apprentice", "Creature", "{3}{U}{U}")
	pushTypedCardToHandWithCost(p, "Sulfuric Vortex", "Enchantment", "{1}{R}{R}")
	pushTypedCardToHandWithCost(p, "Illusionary Terrain", "Enchantment", "{U}{U}")

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Cinder Glade": glade, "Ferrous Lake": lake},
		map[string]uuid.UUID{"Island": a, "second Island": b})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with no card held there is nothing to keep the Islands for,
// so the two Islands pay {2} and both other lands stay untapped.
func TestAutoTapPaysWithTwoIslandsBesideFerrousLakeWithNothingHeld(t *testing.T) {
	g, p := tap21cTable(t)
	glade := pushBattlefieldForTest(g, p.ID, "Cinder Glade", "Land — Mountain Forest", testTap21cGlade)
	lake := pushBattlefieldForTest(g, p.ID, "Ferrous Lake", "Land", testTap21cLake)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Cinder Glade": glade, "Ferrous Lake": lake})
}
