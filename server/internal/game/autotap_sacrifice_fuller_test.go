package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_sacrifice_fuller_test.go — #6994's second half. Under Goldspan
// Dragon a Treasure has two abilities, "{T}, Sacrifice: Add one mana of
// any color" and the granted "{T}, Sacrifice: Add two mana of any one
// color". Seed 36907, r8: Spirit Mantle {1}{W} was paid with Battlefield
// Forge's {W} (1 damage) and the Treasure's one; the Treasure's two pay
// it alone, and the Treasure is spent either way.

const testGoldspanForge = "test-goldspan-forge"

func goldspanTable(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	g := newActiveGame(t)
	toMainPhase(t, g)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testGoldspanForge {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	me := g.Seats[0]
	treasure := pushIntrinsicPermanent(g, me, "Treasure", "Token Artifact — Treasure", []ManaAbilityShape{
		{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"},
		{TapCost: true, SacrificeCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
	}, nil)
	me.Life = 20
	return g, me, treasure
}

func TestAutoTapUsesATreasuresTwoManaRatherThanAPainland(t *testing.T) {
	g, me, treasure := goldspanTable(t)
	forge := pushBattlefieldForTest(g, me.ID, "Battlefield Forge", "Land", testGoldspanForge)

	if err := castAutoTapped(g, me, "{1}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}: %v", err)
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20: the Treasure's two mana pay {1}{W} alone", me.Life)
	}
	if c := findBattlefieldCard(g, forge); c == nil || c.Tapped {
		t.Error("Battlefield Forge was tapped beside a Treasure that pays alone")
	}
	if findBattlefieldCard(g, treasure) != nil {
		t.Error("the Treasure was not spent")
	}
}

// Guard: a land that pays the whole cost for nothing still comes before
// any Treasure.
func TestAutoTapStillKeepsAGoldspanTreasureWhenLandsPay(t *testing.T) {
	g, me, treasure := goldspanTable(t)
	pushUntappedLands(t, g, me, 2, "Basic Land — Plains")

	if err := castAutoTapped(g, me, "{1}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}: %v", err)
	}
	if findBattlefieldCard(g, treasure) == nil {
		t.Error("the Treasure was cracked where two Plains pay")
	}
}

// goldspanTreasure is one more Treasure with Goldspan Dragon's grant.
func goldspanTreasure(g *Game, me *Player) uuid.UUID {
	return pushIntrinsicPermanent(g, me, "Treasure", "Token Artifact — Treasure", []ManaAbilityShape{
		{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"},
		{TapCost: true, SacrificeCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
	}, nil)
}

// #7032, seed 37705 r7: Aetherborn Marauder {3}{B} was paid with two
// Treasures and a Swamp. The two Treasures make two mana each and pay it
// alone, so the Swamp stays untapped: they are spent either way.
func TestAutoTapLeavesALandOutBesideTreasuresThatPay(t *testing.T) {
	g, me, first := goldspanTable(t)
	second := goldspanTreasure(g, me)
	swamp := pushLandFor(g, me, "Swamp", "Basic Land — Swamp")

	if err := castAutoTapped(g, me, "{3}{B}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}: %v", err)
	}
	if findBattlefieldCard(g, first) != nil || findBattlefieldCard(g, second) != nil {
		t.Error("a Treasure was not spent")
	}
	if isTapped(t, g, swamp) {
		t.Error("the Swamp was tapped beside two Treasures that pay {3}{B} alone")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// #7032, seed 37902 r10: Strike It Rich's flashback {2}{R} was paid with
// Command Tower, a Mountain and a Goldspan Treasure. The Treasure's two
// and one land pay it.
func TestAutoTapTapsOneLandBesideAGoldspanTreasure(t *testing.T) {
	g, me, treasure := goldspanTable(t)
	tower := pushPlannerSource(g, me, "Command Tower", "Land", "", tapAbility("{W|U|B|R|G}"))
	mountain := pushLandFor(g, me, "Mountain", "Basic Land — Mountain")

	if err := castAutoTapped(g, me, "{2}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}: %v", err)
	}
	if findBattlefieldCard(g, treasure) != nil {
		t.Error("the Treasure was not spent")
	}
	if isTapped(t, g, tower) && isTapped(t, g, mountain) {
		t.Error("both lands were tapped beside a Treasure that makes two")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// Guard: the lands pay {1}{B} alone, so no Treasure is cracked.
func TestAutoTapKeepsGoldspanTreasuresWhenTwoLandsPay(t *testing.T) {
	g, me, first := goldspanTable(t)
	second := goldspanTreasure(g, me)
	pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	pushLandFor(g, me, "Swamp", "Basic Land — Swamp")

	if err := castAutoTapped(g, me, "{1}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}: %v", err)
	}
	if findBattlefieldCard(g, first) == nil || findBattlefieldCard(g, second) == nil {
		t.Error("a Treasure was cracked where two Swamps pay")
	}
}
