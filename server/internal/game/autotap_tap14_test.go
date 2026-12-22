package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap14_test.go — tap14, #7238. #7030's retry
// (lessDearCostedLocked) leaves out one dear permanent at a time, and
// #7160 keeps those earlier rounds left out. With several Treasures out,
// leaving out the painful source had the costed planner crack another
// Treasure for a filter land's {1} rather than chain the filter land's
// mana into a Signet or a second filter land, so a plan that spends one
// dear source fewer was never weighed:
//
//   - Consult the Necrosages {1}{U}{B} paid Mana Confluence's life and a
//     Treasure into Darkwater Catacombs beside an untapped Dimir Signet
//     (seed 47402 r11, cube).
//   - Atraxa, Praetors' Voice {4}{G}{W}{U}{B} paid City of Brass's life
//     and a Treasure beside an untapped Sungrass Prairie (seed 45909 r17).

const (
	testTap14Catacombs = "test-tap14-darkwater-catacombs"
	testTap14Dimir     = "test-tap14-dimir-signet"
	testTap14Fluence   = "test-tap14-mana-confluence"
	testTap14City      = "test-tap14-city-of-brass"
	testTap14Skycloud  = "test-tap14-skycloud-expanse"
	testTap14Sungrass  = "test-tap14-sungrass-prairie"
	testTap14Chancery  = "test-tap14-azorius-chancery"
	testTap14Wastes    = "test-tap14-llanowar-wastes"
	testTap14Grave     = "test-tap14-watery-grave"
	testTap14Tower     = "test-tap14-command-tower"
)

func tap14Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap14Catacombs:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap14Dimir:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap14Skycloud:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		case testTap14Sungrass:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{W}", Label: "{1}, {T}: Add {G}{W}"}}
		case testTap14Fluence:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Pay 1 life: Add one mana of any color", Rider: rider, RiderSelfDamage: 1}}
		case testTap14City:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTap14Chancery:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}{U}", Label: "Add {W}{U}"}}
		case testTap14Wastes:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{B|G}", Label: "Add {B} or {G}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap14Grave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testTap14Tower:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|G}", Label: "Add one mana of any color in your commander's color identity"}}
		}
		return nil
	})
	return g, p
}

func tap14Tapped(g *Game, id uuid.UUID) int {
	if tappedForTest(g, id) {
		return 1
	}
	return 0
}

func treasuresLeft(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			n++
		}
	}
	return n
}

// #7238, seed 47402 r11 as filed: Darkwater Catacombs, Mana Confluence,
// Dimir Signet and four Treasures pay {1}{U}{B}. One dear source is
// unavoidable (only it can fund the first {1}), and the Catacombs' {U}
// funds the Signet, so one dear source pays where the plan spent two:
// Mana Confluence's life and a Treasure. Of the two plans that spend one,
// the one that keeps every Treasure is taken, the planner's tier order (a
// sacrifice is reached for after life; tapSource.lastResort).
func TestAutoTapChainsAFilterLandIntoASignetBesideTreasures(t *testing.T) {
	g, p := tap14Table(t)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap14Catacombs)
	fluence := pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testTap14Fluence)
	dimir := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap14Dimir)
	treasures := pushTreasures(g, p, 4)

	if err := castAutoTapped(g, p, "{1}{U}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{B}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Darkwater Catacombs": catacombs, "Dimir Signet": dimir}, nil)
	left := treasuresLeft(g, treasures)
	if spent := 4 - left + tap14Tapped(g, fluence); spent != 1 {
		t.Errorf("%d dear sources spent (%d Treasures), want 1: the Signet spares the second", spent, 4-left)
	}
	if left != 4 {
		t.Errorf("%d Treasures left, want 4: Mana Confluence's life is reached for before a sacrifice", left)
	}
}

// #7238, seed 45909 r17 as filed: Atraxa's {4}{G}{W}{U}{B} from City of
// Brass, Skycloud Expanse, Sungrass Prairie, Azorius Chancery, Llanowar
// Wastes, Watery Grave, Command Tower and three Treasures. The plan paid
// City of Brass's life and cracked a Treasure, where the Skycloud
// Expanse's {W} funds the Sungrass Prairie and one dear source pays.
func TestAutoTapChainsTwoFilterLandsBesideTreasures(t *testing.T) {
	g, p := tap14Table(t)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap14City)
	skycloud := pushBattlefieldForTest(g, p.ID, "Skycloud Expanse", "Land", testTap14Skycloud)
	sungrass := pushBattlefieldForTest(g, p.ID, "Sungrass Prairie", "Land", testTap14Sungrass)
	treasures := pushTreasures(g, p, 3)
	pushBattlefieldForTest(g, p.ID, "Azorius Chancery", "Land", testTap14Chancery)
	pushBattlefieldForTest(g, p.ID, "Llanowar Wastes", "Land", testTap14Wastes)
	pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTap14Grave)
	pushBattlefieldForTest(g, p.ID, "Command Tower", "Land", testTap14Tower)

	if err := castAutoTapped(g, p, "{4}{G}{W}{U}{B}"); err != nil {
		t.Fatalf("auto-tapped {4}{G}{W}{U}{B}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Skycloud Expanse": skycloud, "Sungrass Prairie": sungrass}, nil)
	left := treasuresLeft(g, treasures)
	if spent := 3 - left + tap14Tapped(g, city); spent != 1 {
		t.Errorf("%d dear sources spent (%d Treasures), want 1: the Sungrass Prairie spares the second", spent, 3-left)
	}
	if left != 3 {
		t.Errorf("%d Treasures left, want 3: City of Brass's life is reached for before a sacrifice", left)
	}
}

// The guard: with no Treasure, the Catacombs and the Signet need a first
// {1} only Mana Confluence makes, so its life is paid, as before.
func TestAutoTapStillPaysConfluenceLifeWhenOnlyItStartsTheChain(t *testing.T) {
	g, p := tap14Table(t)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap14Catacombs)
	fluence := pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testTap14Fluence)
	dimir := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap14Dimir)

	if err := castAutoTapped(g, p, "{1}{U}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{B}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Darkwater Catacombs": catacombs, "Dimir Signet": dimir}, nil)
	if !tappedForTest(g, fluence) {
		t.Error("Mana Confluence was not tapped: only it starts the chain")
	}
}

// The guard: with no Signet, one Treasure and Mana Confluence both pay
// for the Catacombs' {1} and the cost's (two Treasures would spend no
// life but two sacrifices), as before.
func TestAutoTapStillSpendsTwoDearSourcesWithNoSignetBesideTheCatacombs(t *testing.T) {
	g, p := tap14Table(t)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap14Catacombs)
	fluence := pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testTap14Fluence)
	treasures := pushTreasures(g, p, 4)

	if err := castAutoTapped(g, p, "{1}{U}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{B}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Darkwater Catacombs": catacombs}, nil)
	if spent := 4 - treasuresLeft(g, treasures) + tap14Tapped(g, fluence); spent != 2 {
		t.Errorf("%d dear sources spent, want 2", spent)
	}
}
