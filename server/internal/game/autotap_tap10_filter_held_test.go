package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap10_filter_held_test.go — #7108 (tap10). When the lands
// alone pay and strand a Signet, or leave a held card unpayable,
// unstrandCostedLocked tries the costed plans with one of the costed
// plan's ordinary sources left out (#6995). It skipped every permanent
// that has a costed ability, so a filter land tapped for its plain {C}
// was never left out: Boltbender {3}{R} was paid with Orzhov Signet,
// Rugged Prairie's {C}, Spectator Seating and a Swamp, where Isolated
// Chapel in the Prairie's place keeps the {C} that Glaring Fleshraker
// {2}{C} in hand needs (seed 114417, turn 5).

const (
	testTap10Prairie = "test-7108-rugged-prairie"
	testTap10Orzhov  = "test-7108-orzhov-signet"
	testTap10WB      = "test-7108-wb-dual"
	testTap10RW      = "test-7108-rw-dual"
	testTap10Swamp   = "test-7108-swamp"
)

func tap10FilterTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap10Prairie:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{R/W}", Produced: "{R|W}{R|W}", Label: "{R/W}, {T}: Add {R}{R}, {R}{W}, or {W}{W}"},
			}
		case testTap10Orzhov:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{B}", Label: "{1}, {T}: Add {W}{B}"}}
		case testTap10WB:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}}
		case testTap10RW:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}"}}
		case testTap10Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		}
		return nil
	})
	return g, p
}

// The board, as filed: Isolated Chapel, Rugged Prairie, Orzhov Signet,
// Scrubland, Spectator Seating, a Treasure and a Swamp pay {3}{R}, with
// Glaring Fleshraker {2}{C}, Hourglass of the Lost {2}{W} and Selfless
// Spirit {1}{W} held. The Prairie's {C} is the only colourless a land
// makes, so it stays untapped; the Chapel pays in its place.
func TestAutoTapLeavesAFilterLandsColorlessForAHeldCard(t *testing.T) {
	g, p := tap10FilterTable(t)
	chapel := pushBattlefieldForTest(g, p.ID, "Isolated Chapel", "Land", testTap10WB)
	prairie := pushBattlefieldForTest(g, p.ID, "Rugged Prairie", "Land", testTap10Prairie)
	pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTap10Orzhov)
	pushBattlefieldForTest(g, p.ID, "Scrubland", "Land — Plains Swamp", testTap10WB)
	pushBattlefieldForTest(g, p.ID, "Spectator Seating", "Land", testTap10RW)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap10Swamp)
	treasure := pushTreasures(g, p, 1)[0]
	pushHandSpell(p, "Glaring Fleshraker", "Creature — Eldrazi", "{2}{C}")
	pushHandSpell(p, "Hourglass of the Lost", "Artifact", "{2}{W}")
	pushHandSpell(p, "Selfless Spirit", "Creature — Spirit", "{1}{W}")

	if err := castAutoTapped(g, p, "{3}{R}"); err != nil {
		t.Fatalf("auto-tapped {3}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Isolated Chapel": chapel},
		map[string]uuid.UUID{"Rugged Prairie": prairie})
	if !onBattlefieldForTest(g, treasure) {
		t.Error("the Treasure was cracked")
	}
}

// The guard: with nothing in hand that wants a {C}, nothing changes for
// it, and the Treasure is never cracked.
func TestAutoTapFilterLandWithNoColorlessHeldCardCracksNoTreasure(t *testing.T) {
	g, p := tap10FilterTable(t)
	pushBattlefieldForTest(g, p.ID, "Isolated Chapel", "Land", testTap10WB)
	pushBattlefieldForTest(g, p.ID, "Rugged Prairie", "Land", testTap10Prairie)
	pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTap10Orzhov)
	pushBattlefieldForTest(g, p.ID, "Scrubland", "Land — Plains Swamp", testTap10WB)
	pushBattlefieldForTest(g, p.ID, "Spectator Seating", "Land", testTap10RW)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap10Swamp)
	treasure := pushTreasures(g, p, 1)[0]
	pushHandSpell(p, "Selfless Spirit", "Creature — Spirit", "{1}{W}")

	if err := castAutoTapped(g, p, "{3}{R}"); err != nil {
		t.Fatalf("auto-tapped {3}{R}: %v", err)
	}
	if !onBattlefieldForTest(g, treasure) {
		t.Error("the Treasure was cracked")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
