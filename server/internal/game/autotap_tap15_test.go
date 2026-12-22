package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap15_test.go — tap15, #7246. Beside Goldspan Dragon (a Treasure
// makes two mana of one colour), the auto-tapper paid City of Brass's
// point of life for the last mana where a land that costs nothing, or the
// Treasure's second mana, pays the same:
//
//   - Deathbloom Ritualist {3}{B}{G} paid City of Brass and two Treasures
//     beside an untapped Overgrown Tomb (seed 49904 r8; Rendmaw 49908 r6
//     is the same with a Swamp). feat/sweep8-1 (#7145) lets
//     fewerBesideDearLocked leave the painful entry out, not the land.
//   - Obelisk Spider {1}{B}{G} paid City of Brass, Sulfurous Springs' {B}
//     and a Treasure's one mana, two life, where the Treasure's two and
//     one of the lands pay for one (seed 45103 r7). Every entry of that
//     plan is dear, and fewerBesideDearLocked returned early on such a
//     plan, so #7145's change never ran.

const (
	testTap15City = "test-tap15-city-of-brass"
	testTap15Tomb = "test-tap15-overgrown-tomb"
)

func tap15Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap15City:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTap15Tomb:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|G}", Label: "Add {B} or {G}"}}
		}
		return nil
	})
	return g, p
}

// pushSulfurousSprings is a painland: {C} for nothing, {B} or {R} for a
// point of life.
func pushSulfurousSprings(g *Game, p *Player) uuid.UUID {
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	return pushPlannerSource(g, p, "Sulfurous Springs", "Land", "",
		ManaAbilityShape{TapCost: true, Produced: "{C}", Label: "Add {C}"},
		ManaAbilityShape{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1})
}

// #7246, seed 49904 r8 as filed: Overgrown Tomb pays in City of Brass's
// place, and both Treasures crack for two each.
func TestAutoTapPaysOvergrownTombNotCityOfBrassBesideGoldspanTreasures(t *testing.T) {
	g, p := tap15Table(t)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap15City)
	tomb := pushBattlefieldForTest(g, p.ID, "Overgrown Tomb", "Land", testTap15Tomb)
	first, second := goldspanTreasure(g, p), goldspanTreasure(g, p)

	if err := castAutoTapped(g, p, "{3}{B}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}{G}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Overgrown Tomb": tomb}, map[string]uuid.UUID{"City of Brass": city})
	if left := tap15TreasuresLeft(g, []uuid.UUID{first, second}); left != 0 {
		t.Errorf("%d Treasures left, want 0: both crack for two", left)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// #7246, seed 45103 r7 (via #7238): City of Brass, Sulfurous Springs and
// one Goldspan Treasure pay {1}{B}{G}. The Treasure's two and one of the
// lands pay it for one point of life; the plan paid two.
func TestAutoTapPaysOneLifeNotTwoBesideAGoldspanTreasure(t *testing.T) {
	g, p := tap15Table(t)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap15City)
	springs := pushSulfurousSprings(g, p)
	treasure := goldspanTreasure(g, p)

	if err := castAutoTapped(g, p, "{1}{B}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}{G}: %v", err)
	}
	if tap15TreasuresLeft(g, []uuid.UUID{treasure}) != 0 {
		t.Error("the Treasure was not spent")
	}
	if tappedForTest(g, city) && tappedForTest(g, springs) {
		t.Error("City of Brass and Sulfurous Springs were both tapped: two life where the Treasure's two mana and one land pay for one")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// Guard: City of Brass is the only source of {U}, so its point of life is
// paid. The Treasure's two pay {1}{G}, and the Swamp stays untapped.
func TestAutoTapStillPaysCityOfBrassWhenOnlyItMakesTheColor(t *testing.T) {
	g, p := tap15Table(t)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap15City)
	swamp := pushLandFor(g, p, "Swamp", "Basic Land — Swamp")
	treasure := goldspanTreasure(g, p)

	if err := castAutoTapped(g, p, "{1}{U}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{G}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"City of Brass": city}, map[string]uuid.UUID{"Swamp": swamp})
	if tap15TreasuresLeft(g, []uuid.UUID{treasure}) != 0 {
		t.Error("the Treasure was not spent")
	}
}

// tap15TreasuresLeft is how many of `ids` are still on the battlefield.
func tap15TreasuresLeft(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			n++
		}
	}
	return n
}
