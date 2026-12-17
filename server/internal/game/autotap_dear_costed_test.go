package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_dear_costed_test.go — #6779. The costed planner (#2455) was
// asked only when the ordinary sources had no plan, so a Treasure was
// cracked, or life paid, where a Signet funded by the same lands would
// have paid. Seen on the wide tables: Lotus Cobra paid with Hinterland
// Harbor and a Treasure beside a Simic Signet.

// A Swamp, an Orzhov Signet and a Treasure pay {W}{B} with the Swamp
// funding the Signet, and the Treasure stays.
func TestAutoTapFundsASignetBeforeCrackingATreasure(t *testing.T) {
	g, p, ids := costedTable(t, "zz-swamp", "zz-orzhov")
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{W}{B}"); err != nil {
		t.Fatalf("auto-tapped {W}{B}: %v", err)
	}
	if !g.Battlefield.Contains(treasure) {
		t.Error("the Treasure was sacrificed; the Swamp could fund the Orzhov Signet")
	}
	if !tappedForDearTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Orzhov Signet was not tapped")
	}
}

// The guard: with nothing to fund the Signet, the Treasure still pays.
func TestAutoTapStillCracksATreasureWhenNoSignetPlanExists(t *testing.T) {
	g, p, _ := costedTable(t, "zz-orzhov")
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{B}"); err != nil {
		t.Fatalf("auto-tapped {B}: %v", err)
	}
	if g.Battlefield.Contains(treasure) {
		t.Error("the Treasure is still there; it was the only source that could pay")
	}
}

func tappedForDearTest(g *Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Tapped
		}
	}
	return false
}

const testDearPainland = "test-6779-painland"

// The retry leaves out dear candidates, not whole permanents: a painland's
// {C} funds an Izzet Signet for {U}, and its coloured half, which costs a
// point of life, is not used. Seen on the wide tables: An Offer You Can't
// Refuse paid with Underground River's {U} beside a Dimir Signet.
func TestAutoTapFundsASignetWithAPainlandsColorlessRatherThanItsPain(t *testing.T) {
	g, p, ids := costedTable(t, "zz-izzet")
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testDearPainland {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	pushBattlefieldForTest(g, p.ID, "Underground River", "Land", testDearPainland)
	p.Life = 20

	if err := castAutoTapped(g, p, "{U}"); err != nil {
		t.Fatalf("auto-tapped {U}: %v", err)
	}
	if p.Life != 20 {
		t.Errorf("life = %d, want 20: the painland's {C} could fund the Izzet Signet", p.Life)
	}
	if !tappedForDearTest(g, ids["zz-izzet"][0]) {
		t.Error("the Izzet Signet was not tapped")
	}
}
