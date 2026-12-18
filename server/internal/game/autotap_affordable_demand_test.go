package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_affordable_demand_test.go — #6777. The generic recruit's colour
// hold (#3604, #6704) keeps a source back only for a card in hand that
// what is left after the payment could still pay for, and reads a
// source's colours across all of its permanent's mana abilities.

const testAffordPainland = "test-6777-painland"

func withAffordCatalog(t *testing.T) {
	t.Helper()
	withKeepCatalog(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testAffordPainland {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
}

// Four Mountains and a Strip Mine pay Person of Interest's {3}{R}. The one
// source left cannot pay any red card in hand ({2}{R} is the cheapest),
// so no Mountain is held back and the Strip Mine stays untapped. Seen on
// curated table A, seed 19000.
func TestAutoTapHoldsNoColorForACardTheRestCannotPay(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Person of Interest", "Creature — Human Rogue", "{3}{R}")
	pushHandSpell(p, "Goblin Matron", "Creature — Goblin", "{2}{R}")
	pushHandSpell(p, "Impact Tremors", "Enchantment", "{1}{R}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{3}{R}"); got[strip] || len(got) != 4 {
		t.Errorf("plan = %v, want the four Mountains and not the Strip Mine (%v)", got, strip)
	}
}

// The guard: when what is left can pay the held card, the hold stands.
// With six sources, {2}{R} leaves three, enough for Impact Tremors'
// {1}{R}; one Mountain is kept for it and the Strip Mine pays.
func TestAutoTapStillHoldsAColorForACardTheRestCanPay(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Goblin Matron", "Creature — Goblin", "{2}{R}")
	pushHandSpell(p, "Impact Tremors", "Enchantment", "{1}{R}")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	mind := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	mountains := map[uuid.UUID]bool{}
	for range 3 {
		mountains[pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")] = true
	}
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")

	got := paidDemandPlan(t, g, p, spell, "{2}{R}")
	n := 0
	for id := range got {
		if mountains[id] {
			n++
		}
	}
	if len(got) != 3 || n != 2 || (!got[strip] && !got[mind] && n == 3) {
		t.Errorf("plan = %v, want two Mountains and one Mountain kept for Impact Tremors", got)
	}
}

// A painland's {C} spends the {U} it could have made: Cyclonic Rift's {1}
// is paid by the Plains, not by the painland's colourless, so the Island
// and the painland are left for the Counterspell in hand.
func TestAutoTapHoldsAPainlandsColorWhenItsColorlessWouldPay(t *testing.T) {
	withAffordCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	p.Life = 20
	spell := pushHandSpell(p, "Cyclonic Rift", "Instant", "{1}{U}")
	pushHandSpell(p, "Counterspell", "Instant", "{U}{U}")
	pain := pushBattlefieldForTest(g, p.ID, "Underground River", "Land", testAffordPainland)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")

	if got := paidDemandPlan(t, g, p, spell, "{1}{U}"); got[pain] || !got[plains] || len(got) != 2 {
		t.Errorf("plan = %v, want an Island and the Plains (%v), not the painland (%v)", got, plains, pain)
	}
}

const testAffordShock = "test-6777-shock-under-urborg"

// A permanent's other mana abilities count toward its colours in the
// generic recruit's colour-count tier: under Urborg, Hallowed Fountain's
// {B} candidate makes one colour, but tapping it spends the {W} and {U}
// it could have made, so a {2} is paid by the Wastes and the Swamp.
func TestAutoTapRanksAPermanentByAllTheColorsItMakes(t *testing.T) {
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testAffordShock {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"},
				{TapCost: true, Produced: "{B}", Label: "Add {B}"},
			}
		}
		return nil
	})
	g := newActiveGame(t)
	p := g.Seats[0]
	fountain := pushBattlefieldForTest(g, p.ID, "Hallowed Fountain", "Land — Plains Island", testAffordShock)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	pushBattlefieldForTest(g, p.ID, "Wastes", "Basic Land", "zz-wastes-6777")
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == "zz-wastes-6777" {
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return nil
	})

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{2}"), 0)
	if !ok || len(plan) != 2 {
		t.Fatalf("plan = %v (%v), want two sources", plan, ok)
	}
	for _, id := range plan {
		if id == fountain {
			t.Errorf("plan = %v, want the Wastes and the Swamp, not Hallowed Fountain (%v)", plan, fountain)
		}
	}
}

// A land still to be played this turn counts as one more source: with a
// Plains in hand and the land drop unused, the one source left after
// {3}{R} plus the Plains can pay Impact Tremors' {1}{R}, so a Mountain
// is held and the Strip Mine pays. (#6858: with a Mountain in hand the
// land drop makes the red itself, so the Strip Mine stays untapped; see
// autotap_spare_keep_test.go.)
func TestAutoTapHoldsAColorForACardTheLandDropMakesAffordable(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Person of Interest", "Creature — Human Rogue", "{3}{R}")
	pushHandSpell(p, "Impact Tremors", "Enchantment", "{1}{R}")
	pushTypedCardToHandWithCost(p, "Plains", "Basic Land — Plains", "")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{3}{R}"); !got[strip] || len(got) != 4 {
		t.Errorf("plan = %v, want the Strip Mine (%v) and three Mountains", got, strip)
	}
}
