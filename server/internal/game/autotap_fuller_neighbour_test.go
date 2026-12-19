package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_fuller_neighbour_test.go — a land tapped for less than it makes
// whose fuller ability pays once a neighbour in the plan is left out
// (fullerPlanLocked, tapaudit7).

const (
	testNeighbourWeirdedIsland = "test-neighbour-weirding-wood-island"
	testNeighbourTower         = "test-neighbour-command-tower"
)

func neighbourTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fullerTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testNeighbourWeirdedIsland:
			// An Island enchanted with Weirding Wood: its own {U}, and the
			// Aura's "{T}: Add two mana of any one color."
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{U}", Label: "Add {U}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		case testNeighbourTower:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|G}", Label: "Add one mana of any color in your commander's color identity"}}
		case "zz-plains":
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	return g, p
}

// Final-Word Phantom's shape (seed 37211, round 12): an Island enchanted
// with Weirding Wood, Command Tower, a Plains and Tocasia's Dig Site pay
// {2}{U}. The Island was tapped for its own {U} beside the Tower and the
// Plains. Leaving the Island out has the planner tap the Dig Site, which
// scores no better, so the plan stood: three lands for three mana. The
// Island's two-mana ability and one of the others pay, and a land stays
// untapped.
func TestAutoTapPaysWithAWeirdingWoodLandsTwoBesideANeighbour(t *testing.T) {
	g, p := neighbourTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testNeighbourWeirdedIsland)
	pushBattlefieldForTest(g, p.ID, "Command Tower", "Land", testNeighbourTower)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	dig := pushBattlefieldForTest(g, p.ID, "Tocasia's Dig Site", "Land", testKeepStripMine)

	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Island": island}, map[string]uuid.UUID{"Tocasia's Dig Site": dig})
	if n := tappedCount(g, p.ID); n != 2 {
		t.Errorf("%d permanents tapped, want 2: the Island's two mana and one land", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Ugin's Mastery's shape (seed 37203, round 8): the enchanted Island, an
// Island, a Plains and Command Tower pay {4}. Three of them do, the
// enchanted Island for two.
func TestAutoTapPaysAGenericCostWithAWeirdingWoodLandsTwo(t *testing.T) {
	g, p := neighbourTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testNeighbourWeirdedIsland)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	pushBattlefieldForTest(g, p.ID, "Command Tower", "Land", testNeighbourTower)

	if err := castAutoTapped(g, p, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	if !tappedForTest(g, island) {
		t.Error("the enchanted Island was left untapped")
	}
	if n := tappedCount(g, p.ID); n != 3 {
		t.Errorf("%d permanents tapped, want 3", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with nothing but the enchanted Island and one other land
// beside a cost of three, both are tapped and nothing floats.
func TestAutoTapStillTapsBothWhenTheWeirdingWoodLandCannotSpareOne(t *testing.T) {
	g, p := neighbourTable(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testNeighbourWeirdedIsland)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")

	if err := castAutoTapped(g, p, "{1}{U}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{W}: %v", err)
	}
	if n := tappedCount(g, p.ID); n != 2 {
		t.Errorf("%d permanents tapped, want 2", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
