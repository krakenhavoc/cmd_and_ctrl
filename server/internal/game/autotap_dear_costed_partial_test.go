package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_dear_costed_partial_test.go — tapaudit7, #7030. #6779's retry asks the
// costed planner for a plan with no dear candidate at all, so when one
// dear source is unavoidable a Signet that spares a second was never
// tried: Cyclonic Rift cracked a Treasure beside City of Brass where an
// Orzhov Signet paid in its place, and The Ur-Dragon paid Mana
// Confluence's life beside City of Brass where a Dimir Signet did.

const testPartialConfluence = "test-partial-mana-confluence"

func partialTable(t *testing.T, sources ...string) (*Game, *Player, map[string][]uuid.UUID) {
	t.Helper()
	g, p, ids := costedTable(t, sources...)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testPartialConfluence {
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		}
		return nil
	})
	return g, p, ids
}

// confluencesTapped counts the tapped Mana Confluences: the test hook's
// rider deals no damage, so the life it would cost is counted by taps.
func confluencesTapped(g *Game, p *Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Tapped && c.Name == "Mana Confluence" {
			n++
		}
	}
	return n
}

// A Plains, a Swamp, an Orzhov Signet, Mana Confluence and a Treasure pay
// {2}{U}{W}. Only Mana Confluence and the Treasure make {U}, so one of them
// pays it; with the Plains funding the Signet, the Signet's {W}{B}, the
// Swamp and Mana Confluence's {U} pay the rest, and the Treasure stays.
func TestAutoTapFundsASignetToSpareASecondDearSource(t *testing.T) {
	g, p, ids := partialTable(t, "zz-plains", "zz-swamp", "zz-orzhov")
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{2}{U}{W}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}{W}: %v", err)
	}
	if !g.Battlefield.Contains(treasure) {
		t.Error("the Treasure was sacrificed; the Plains could fund the Orzhov Signet")
	}
	if !tappedForDearTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Orzhov Signet was not tapped")
	}
	if n := confluencesTapped(g, p); n != 1 {
		t.Errorf("%d Mana Confluences tapped, want 1: it pays the {U}", n)
	}
}

// The same with two painful sources: Mana Confluence twice and no
// Treasure. One pays the {U}; the Signet spares the other's life.
func TestAutoTapFundsASignetToSpareASecondPoint(t *testing.T) {
	g, p, ids := partialTable(t, "zz-plains", "zz-swamp", "zz-orzhov")
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)

	if err := castAutoTapped(g, p, "{2}{U}{W}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}{W}: %v", err)
	}
	if !tappedForDearTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Orzhov Signet was not tapped")
	}
	if n := confluencesTapped(g, p); n != 1 {
		t.Errorf("%d Mana Confluences tapped, want 1: one pays the {U}, the Signet the rest", n)
	}
}

// The guard: when the cost needs both dear sources' colours ({U}{U}, made
// only by Mana Confluence and the Treasure), both still pay and the Signet
// is not tapped.
func TestAutoTapStillSpendsTwoDearSourcesWhenNoSignetPlanSparesOne(t *testing.T) {
	g, p, ids := partialTable(t, "zz-plains", "zz-swamp", "zz-orzhov")
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{U}{U}{W}"); err != nil {
		t.Fatalf("auto-tapped {U}{U}{W}: %v", err)
	}
	if g.Battlefield.Contains(treasure) {
		t.Error("the Treasure is still there; the cost needs its {U}")
	}
	if n := confluencesTapped(g, p); n != 1 {
		t.Errorf("%d Mana Confluences tapped, want 1", n)
	}
	if tappedForDearTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Orzhov Signet was tapped; the Plains pays the {W}")
	}
}
