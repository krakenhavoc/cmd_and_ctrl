package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_costed_test.go — #6953. The held-card check (#6857)
// tries only the plans the ordinary planner finds, so it never sees that
// a Signet funded by one land could pay the cost and leave the lands a
// held card needs.

const testHeldCostedDimir = "test-held-costed-dimir-signet"

func heldCostedTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testHeldCostedDimir {
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// Seed 31404 (table 4), round 8: Ornithopter of Paradise {2} beside
// Islands, a Swamp and Dimir Signet, with Wan Shi Tong {X}{U}{U} held.
// The engine paid with an Island and the Swamp, leaving one Island and
// the Signet: one blue at most. The Swamp funds the Signet, whose {U}{B}
// pays the {2}, and both Islands stay for the held card.
func TestAutoTapFundsASignetToKeepAHeldCardsLands(t *testing.T) {
	g, p := heldCostedTable(t)
	i1 := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	i2 := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testHeldCostedDimir)
	pushHandSpell(p, "Wan Shi Tong, Librarian", "Legendary Creature — Bird Spirit", "{X}{U}{U}")

	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{2}"), 0, ManaSpendContext{}, nil, 0)
	if !ok || !planEntriesHave(entries, signet) || planEntriesHave(entries, i1) || planEntriesHave(entries, i2) {
		t.Fatalf("preview = %v ok=%v, want the Swamp and the Signet", entries, ok)
	}
	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	for name, id := range map[string]uuid.UUID{"Swamp": swamp, "Dimir Signet": signet} {
		if !tappedForTest(g, id) {
			t.Errorf("%s was not tapped", name)
		}
	}
	if n := doomedTapped(g, i1, i2); n != 0 {
		t.Errorf("%d Islands were tapped, want 0", n)
	}
}

// The guard: with nothing held, lands pay and the Signet stays, as #2455
// has it. Two Islands and a Swamp pay {2} without the Signet.
func TestAutoTapLeavesTheSignetWhenNoHeldCardNeedsTheLands(t *testing.T) {
	g, p := heldCostedTable(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testHeldCostedDimir)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	if tappedForTest(g, signet) {
		t.Error("the Signet was tapped; two lands pay {2}")
	}
}
