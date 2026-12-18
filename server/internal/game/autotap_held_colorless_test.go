package game

import "testing"

// autotap_held_colorless_test.go — #6938. The held-card check (#6857)
// read a held card's coloured pips only, so a card that needs colourless
// mana ({C}: Eldritch Immunity, an Eldrazi's {C/W}) was never at stake,
// and the generic recruit's colourless-first order spent the one source
// of {C} on a generic pip a coloured land could pay.

// Seed 32001 (table 10, m3c-eldrazi-incursion's table), round 7: Benthic
// Anomaly {6}{U} tapped Urza's Tower for a generic pip and left Isolated
// Chapel, so Eldritch Immunity {C} in hand had no colourless source left.
// The same shape here: {1}{U} beside an Island, Wastes and a Plains, with
// a {C} instant held. The Island and the Plains pay, and the Wastes stays.
func TestAutoTapKeepsTheColorlessSourceForAHeldColorlessPip(t *testing.T) {
	g, p := heldTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == "zz-wastes" {
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return nil
	})
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	wastes := pushBattlefieldForTest(g, p.ID, "Wastes", "Basic Land", "zz-wastes")
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")

	if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}: %v", err)
	}
	if tappedForTest(g, wastes) {
		t.Error("the Wastes was tapped; it is Eldritch Immunity's only {C}")
	}
	if !tappedForTest(g, island) || !tappedForTest(g, plains) {
		t.Error("want the Island and the Plains tapped")
	}
}
