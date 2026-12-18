package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_fuller_test.go — the two plans the held cards' hill-climb
// (keepHeldCardsLocked) cannot reach: every utility source left out at
// once, and a land tapped for less than it makes left out
// (fullerPlanLocked).

const testFullerWeirdedForest = "test-fuller-weirding-wood-forest"

func fullerTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testFullerWeirdedForest {
			// A Forest enchanted with Weirding Wood: its own {G}, and the
			// Aura's "{T}: Add two mana of any one color."
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		}
		return nil
	})
	return g, p
}

// Wurmcoil Engine's shape (seed 36002, round 11): Inventors' Fair, seven
// Islands and Rogue's Passage pay {6}, with Counterspell and Master of
// Etherium held and an Island in hand to play. Leaving out the Fair alone
// has the planner tap the Passage, which scores no better, so the Fair
// was tapped. Six Islands pay; the land drop still makes Counterspell's
// second {U}, and both utility lands stay untapped.
func TestAutoTapLeavesTwoUtilityLandsWhenTheIslandsPay(t *testing.T) {
	g, p := fullerTable(t)
	fair := pushBattlefieldForTest(g, p.ID, "Inventors' Fair", "Land", testKeepStripMine)
	for i := 0; i < 7; i++ {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	}
	passage := pushBattlefieldForTest(g, p.ID, "Rogue's Passage", "Land", testKeepMindStone)
	pushHandSpell(p, "Master of Etherium", "Artifact Creature — Vedalken Wizard", "{2}{U}")
	pushHandSpell(p, "Counterspell", "Instant", "{U}{U}")
	pushTypedCardToHand(p, "Island", "Basic Land — Island")

	if err := castAutoTapped(g, p, "{6}"); err != nil {
		t.Fatalf("auto-tapped {6}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Inventors' Fair": fair, "Rogue's Passage": passage})
}

// The guard: with no land to play, the Island the Fair saves is
// Counterspell's second {U}, so the Fair is still tapped.
func TestAutoTapStillTapsAUtilityLandForAHeldCardsColor(t *testing.T) {
	g, p := fullerTable(t)
	fair := pushBattlefieldForTest(g, p.ID, "Inventors' Fair", "Land", testKeepStripMine)
	for i := 0; i < 7; i++ {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	}
	pushBattlefieldForTest(g, p.ID, "Rogue's Passage", "Land", testKeepMindStone)
	pushHandSpell(p, "Master of Etherium", "Artifact Creature — Vedalken Wizard", "{2}{U}")
	pushHandSpell(p, "Counterspell", "Instant", "{U}{U}")

	if err := castAutoTapped(g, p, "{6}"); err != nil {
		t.Fatalf("auto-tapped {6}: %v", err)
	}
	if !tappedForTest(g, fair) {
		t.Error("the Fair was left untapped; the Island it saves is Counterspell's second {U}")
	}
}

// Bloodroot Apothecary's shape (seed 36405, round 9): a Forest enchanted
// with Weirding Wood and three Forests pay {2}{G}. The enchanted Forest
// was tapped for its own {G} beside two others, so its two-mana ability
// was lost. Either it pays two of the three, or it stays untapped with its
// two mana: the player keeps two mana to make, not one.
func TestAutoTapDoesNotTapAWeirdingWoodLandForOne(t *testing.T) {
	g, p := fullerTable(t)
	wood := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testFullerWeirdedForest)
	for i := 0; i < 3; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	}

	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	tapped := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Tapped {
			tapped++
		}
	}
	if tappedForTest(g, wood) && tapped != 2 {
		t.Errorf("the enchanted Forest was tapped for one mana beside %d others (pool %v)", tapped-1, p.ManaPool)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Hot Pursuit's shape (seed 36505, round 10): Tocasia's Dig Site, Hostile
// Desert, Labyrinth of Skophos, Sol Ring, a Mountain and a Plains pay
// {1}{R}, with Skysovereign {5} and a {R}{W} card held. Sol Ring paid the
// {1} and floated a {C}: without it the planner kept the Plains for the
// hand and tapped a utility land, which scores no better. The {R}{W} card
// is unpayable either way, so the Mountain and the Plains pay, and Sol
// Ring and the utility lands still make Skysovereign's five.
func TestAutoTapLeavesSolRingWhenOnlyUtilityLandsWouldReplaceIt(t *testing.T) {
	g, p := fullerTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == "zz-plains" {
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	var utility []uuid.UUID
	utility = append(utility, pushBattlefieldForTest(g, p.ID, "Tocasia's Dig Site", "Land", testKeepStripMine))
	utility = append(utility, pushBattlefieldForTest(g, p.ID, "Hostile Desert", "Land", testKeepStripMine))
	utility = append(utility, pushBattlefieldForTest(g, p.ID, "Labyrinth of Skophos", "Land", testKeepMindStone))
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	pushHandSpell(p, "Skysovereign, Consul Flagship", "Legendary Artifact — Vehicle", "{5}")
	pushHandSpell(p, "Boros Charm", "Instant", "{R}{W}")

	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": mountain, "Plains": plains},
		map[string]uuid.UUID{"Sol Ring": ring, "Tocasia's Dig Site": utility[0], "Hostile Desert": utility[1], "Labyrinth of Skophos": utility[2]})
}
