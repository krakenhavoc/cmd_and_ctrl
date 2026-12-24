package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_three_pip_test.go — #7740. A held card that needs three
// mana of one colour pair ({U/B}{U/B}{U/B}, Voracious Tome-Skimmer) beside
// a cast whose spare generic source is a utility land (Arena of Glory's
// exert) or an artifact land (Great Furnace). The plan tapped two U/B
// lands, leaving two, where the utility or artifact land in an Island's
// place pays the same cost with the same number of taps and leaves three.

const (
	test7740Arena   = "test-7740-arena-of-glory"
	test7740Furnace = "test-7740-great-furnace"
)

func with7740Catalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case test7740Arena, test7740Furnace:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		}
		return nil
	})
	stubActivatedFor(t, test7740Arena, ActivatedAbilityShape{
		Label:  "{R}, {T}, Exert Arena of Glory: Add {R}{R}. If that mana is spent on a creature spell, it gains haste until end of turn.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
}

// board7740 is 2 Swamps, 2 Islands, 2 Mountains and `spare` (a name and
// oracle), with `held` in hand. It returns the four U/B lands.
func board7740(t *testing.T, spareName, spareType, spareOracle string, held ...string) (*Game, *Player, []uuid.UUID) {
	t.Helper()
	with7740Catalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Life = 40
	var ub []uuid.UUID
	for range 2 {
		ub = append(ub, pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", ""))
	}
	for range 2 {
		ub = append(ub, pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", ""))
	}
	for range 2 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}
	if spareName != "" {
		pushBattlefieldForTest(g, p.ID, spareName, spareType, spareOracle)
	}
	for i, cost := range held {
		pushHandSpell(p, []string{"Voracious Tome-Skimmer", "Held Two", "Held Three"}[i], "Creature — Faerie Rogue", cost)
	}
	return g, p, ub
}

// untappedOf counts the ids in `ids` left untapped.
func untappedOf(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if !tappedForTest(g, id) {
			n++
		}
	}
	return n
}

func TestAutoTapLeavesThreeUBLandsForAHeldThreePipCard(t *testing.T) {
	spares := []struct{ name, typ, oracle string }{
		{"Arena of Glory", "Land", test7740Arena},
		{"Great Furnace", "Artifact Land", test7740Furnace},
	}
	casts := []string{"{3}{U/B}", "{3}{B}"}
	helds := [][]string{{"{U/B}{U/B}{U/B}"}, {"{U}{U}{B}", "{U}{B}{B}"}}
	for _, sp := range spares {
		for _, cast := range casts {
			for _, held := range helds {
				t.Run(sp.name+" "+cast+" "+held[0], func(t *testing.T) {
					g, p, ub := board7740(t, sp.name, sp.typ, sp.oracle, held...)
					spell := pushHandSpell(p, "Paid Spell", "Sorcery", cast)
					castHeld(t, g, p, spell)
					if got := untappedOf(g, ub); got != 3 {
						t.Errorf("%d U/B lands untapped after %s, want 3 for the held %v", got, cast, held)
					}
				})
			}
		}
	}
}

// The basics-only board, pinned: four Mountains, no utility land.
func TestAutoTapLeavesThreeUBLandsBesideFourMountains(t *testing.T) {
	g, p, ub := board7740(t, "Mountain", "Basic Land — Mountain", "", "{U/B}{U/B}{U/B}")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	spell := pushHandSpell(p, "Paid Spell", "Sorcery", "{3}{U/B}")
	castHeld(t, g, p, spell)
	if got := untappedOf(g, ub); got != 3 {
		t.Errorf("%d U/B lands untapped, want 3", got)
	}
}

// #6690 unchanged: with no held card, the plain lands pay before Arena.
func TestAutoTapPaysPlainLandsBeforeArenaWithNothingHeld(t *testing.T) {
	g, p, _ := board7740(t, "Arena of Glory", "Land", test7740Arena)
	var arena uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Arena of Glory" {
			arena = c.InstanceID
		}
	}
	spell := pushHandSpell(p, "Paid Spell", "Sorcery", "{3}{B}")
	castHeld(t, g, p, spell)
	if tappedForTest(g, arena) {
		t.Error("Arena of Glory was tapped with no held card at stake")
	}
}
