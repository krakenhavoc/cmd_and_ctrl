package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_stranded_test.go — #6931. A payment that taps every land and
// leaves a Signet untapped strands the Signet: nothing is left to pay its
// {1}, so its mana is lost for the turn. A player paying by hand taps a
// land into the Signet instead, and a land stays untapped.

const (
	testStrandedRakdos = "test-stranded-rakdos-signet"
	testStrandedMarsh  = "test-stranded-smoldering-marsh"
)

func withStrandedCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testStrandedRakdos:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		case testStrandedMarsh:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}"}}
		}
		return nil
	})
}

func strandedTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withStrandedCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	return g, g.Seats[0]
}

func strandedTapped(t *testing.T, g *Game, tapped, untapped map[string]uuid.UUID) {
	t.Helper()
	for name, id := range tapped {
		if !tappedForTest(g, id) {
			t.Errorf("%s was not tapped", name)
		}
	}
	for name, id := range untapped {
		if tappedForTest(g, id) {
			t.Errorf("%s was tapped; it should stay untapped", name)
		}
	}
}

// Seed 31900 (table 9), round 5: Harsh Mentor {1}{R} beside Smoldering
// Marsh, a Swamp and Rakdos Signet. The engine tapped the Marsh and the
// Swamp, and the Signet had nothing left to pay its {1}. A land funds the
// Signet, whose {B}{R} pays, and the other land stays untapped.
func TestAutoTapFundsASignetTheLandsWouldStrand(t *testing.T) {
	g, p := strandedTable(t)
	marsh := pushBattlefieldForTest(g, p.ID, "Smoldering Marsh", "Land — Swamp Mountain", testStrandedMarsh)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testStrandedRakdos)

	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{1}{R}"), 0, ManaSpendContext{}, nil, 0)
	if !ok || !planEntriesHave(entries, signet) || len(entries) != 2 {
		t.Fatalf("preview = %v ok=%v, want one land and the Signet", entries, ok)
	}
	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}: %v", err)
	}
	if !tappedForTest(g, signet) {
		t.Error("the Signet was not tapped")
	}
	if n := doomedTapped(g, marsh, swamp); n != 1 {
		t.Errorf("%d lands were tapped, want 1", n)
	}
}

// The same strand with more lands: {2}{B} beside three Swamps and the
// Signet. Two Swamps and the Signet pay, and a Swamp stays.
func TestAutoTapFundsASignetBeforeTappingOut(t *testing.T) {
	g, p := strandedTable(t)
	swamps := []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", ""),
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", ""),
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", ""),
	}
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testStrandedRakdos)

	if err := castAutoTapped(g, p, "{2}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{B}: %v", err)
	}
	if !tappedForTest(g, signet) {
		t.Error("the Signet was not tapped")
	}
	if n := doomedTapped(g, swamps...); n != 2 {
		t.Errorf("%d Swamps were tapped, want 2", n)
	}
}

// Seed 31901 (table 9), round 8: Deadly Dispute sacrificing Rakdos Signet, beside a
// Mountain and a Swamp. The Mountain funds the Signet on its way out,
// whose {B}{R} pays {1}{B}, and the Swamp stays untapped.
func TestAutoTapFundsTheSignetDeadlyDisputeSacrifices(t *testing.T) {
	withDoomedCatalog(t)
	g, p := strandedTable(t)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testStrandedRakdos)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	dispute := catalogSpellInHand(t, g, p, "Deadly Dispute", "Instant", "{1}{B}", testDoomedDispute)

	if err := g.CastSpell(p.ID, dispute, CastSpellParams{SacrificeIDs: []uuid.UUID{signet}, Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Deadly Dispute sacrificing the Signet: %v", err)
	}
	if onBattlefield(g, signet) {
		t.Error("the Signet was not sacrificed")
	}
	strandedTapped(t, g,
		map[string]uuid.UUID{"Mountain": mountain},
		map[string]uuid.UUID{"Swamp": swamp})
}

// The guard: a Signet the lands left can still fund is not stranded. Two
// Swamps and the Signet pay {B} with one Swamp, and the other Swamp and
// the Signet stay untapped, two mana ready for later.
func TestAutoTapLeavesASignetTheLandsCanStillFund(t *testing.T) {
	g, p := strandedTable(t)
	s1 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	s2 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testStrandedRakdos)

	if err := castAutoTapped(g, p, "{B}"); err != nil {
		t.Fatalf("auto-tapped {B}: %v", err)
	}
	if tappedForTest(g, signet) {
		t.Error("the Signet was tapped")
	}
	if n := doomedTapped(g, s1, s2); n != 1 {
		t.Errorf("%d Swamps were tapped, want 1", n)
	}
}
