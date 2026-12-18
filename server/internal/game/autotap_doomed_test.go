package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_doomed_test.go — #6856. A permanent the cast sacrifices as a
// cost is tapped for its mana first (CR 601.2g before 601.2h; ADR 0135
// §4), so the payment spends one source fewer of the ones that stay.

const (
	testDoomedHarrow   = "test-6856-harrow"
	testDoomedDispute  = "test-6856-deadly-dispute"
	testDoomedCrag     = "test-6856-rootbound-crag"
	testDoomedTower    = "test-6856-command-tower"
	testDoomedSeating  = "test-6856-spectator-seating"
	testDoomedTalisman = "test-6856-talisman"
)

func withDoomedCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testDoomedCrag:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}"}}
		case testDoomedTower:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G|W}", Label: "Add one mana of any color in your commander's color identity"}}
		case testDoomedSeating:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}"}}
		case testDoomedTalisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", RiderSelfDamage: 1, Rider: func(*Game, uuid.UUID, uuid.UUID) error { return nil }},
			}
		}
		return nil
	})
	withCatalogAdditionalCost(t, func(id string) *AdditionalCost {
		switch id {
		case testDoomedHarrow:
			return &AdditionalCost{Label: "Sacrifice a land", Sacrifice: &TargetSpec{
				Mode: "permanent", Label: "a land", Min: 1, Max: 1,
				Zones:  []ZoneKind{ZoneBattlefield},
				CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return c.IsLand() },
			}}
		case testDoomedDispute:
			return &AdditionalCost{Label: "Sacrifice an artifact or creature", Sacrifice: &TargetSpec{
				Mode: "permanent", Label: "an artifact or creature", Min: 1, Max: 1,
				Zones: []ZoneKind{ZoneBattlefield},
				CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
					return c.IsCreature() || c.IsArtifact()
				},
			}}
		}
		return nil
	})
}

// doomedTapped counts the tapped permanents among ids.
func doomedTapped(g *Game, ids ...uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if tappedForTest(g, id) {
			n++
		}
	}
	return n
}

// Seed 21801, otc-desert-bloom: Harrow sacrificing Rootbound Crag. The
// Crag pays the {G} on its way out, so two of the five other lands pay
// the {2} and three stay untapped (the engine used to tap three).
func TestAutoTapTapsTheLandHarrowSacrificesFirst(t *testing.T) {
	withDoomedCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	crag := pushBattlefieldForTest(g, p.ID, "Rootbound Crag", "Land", testDoomedCrag)
	others := []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Command Tower", "Land", testDoomedTower),
		pushBattlefieldForTest(g, p.ID, "Spectator Seating", "Land", testDoomedSeating),
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", ""),
	}
	harrow := catalogSpellInHand(t, g, p, "Harrow", "Instant", "{2}{G}", testDoomedHarrow)

	params := CastSpellParams{SacrificeIDs: []uuid.UUID{crag}}
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{2}{G}"), 0, ManaSpendContext{}, g.CastAutoTapExclusionsFor(p.ID, Card{}, params), 0)
	if !ok || !planEntriesHave(entries, crag) || len(entries) != 3 {
		t.Fatalf("preview = %v ok=%v, want the Crag and two others", entries, ok)
	}
	params.Strict, params.AutoTap = true, true
	if err := g.CastSpell(p.ID, harrow, params); err != nil {
		t.Fatalf("Harrow sacrificing the Crag: %v", err)
	}
	if onBattlefield(g, crag) {
		t.Error("the Crag was not sacrificed")
	}
	if n := doomedTapped(g, others...); n != 2 {
		t.Errorf("%d of the other lands were tapped, want 2 (the Crag pays one mana)", n)
	}
}

// Seed 21906, dsc-miracle-worker: Deadly Dispute sacrificing a Talisman.
// The Talisman's {C} pays the {1} and one Swamp the {B}; a Swamp stays.
func TestAutoTapTapsTheTalismanDeadlyDisputeSacrificesFirst(t *testing.T) {
	withDoomedCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Life = 20
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Progress", "Artifact", testDoomedTalisman)
	s1 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	s2 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	dispute := catalogSpellInHand(t, g, p, "Deadly Dispute", "Instant", "{1}{B}", testDoomedDispute)

	if err := g.CastSpell(p.ID, dispute, CastSpellParams{SacrificeIDs: []uuid.UUID{talisman}, Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Deadly Dispute sacrificing the Talisman: %v", err)
	}
	if onBattlefield(g, talisman) {
		t.Error("the Talisman was not sacrificed")
	}
	if n := doomedTapped(g, s1, s2); n != 1 {
		t.Errorf("%d Swamps were tapped, want 1", n)
	}
	if p.Life != 20 {
		t.Errorf("life = %d, want 20: the Talisman's {C} pays, not its painful colour", p.Life)
	}
}

// Strict payment is unchanged when the doomed permanent's mana cannot
// pay: a Mountain named to Harrow's sacrifice pays no {G}, so the Forest
// pays it, and the two other Forests pay the {2}.
func TestAutoTapPaysAroundADoomedSourceThatCannotPay(t *testing.T) {
	withDoomedCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	f1 := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")

	params := CastSpellParams{SacrificeIDs: []uuid.UUID{mountain}}
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, "{G}"), 0, ManaSpendContext{}, g.CastAutoTapExclusionsFor(p.ID, Card{}, params), 0)
	if !ok || len(entries) != 1 || entries[0].CardID == mountain {
		t.Fatalf("preview = %v ok=%v, want one Forest (%v)", entries, ok, f1)
	}
}

func planEntriesHave(entries []AutoTapPlanEntry, id uuid.UUID) bool {
	for _, e := range entries {
		if e.CardID == id {
			return true
		}
	}
	return false
}
