package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap23_fight_test.go — #7558 (tap23): between two mana creatures equal
// on every other key, the auto-tapper tapped whichever came first on
// the battlefield, so a Werebear (4/4 with threshold) paid a {G} and a
// Llanowar Elves stayed untapped beside it. Tapping the smaller body
// keeps the creature a player attacks or blocks with.

const (
	testTap23Green = "test-tap23-green-dork"
	testTap23Birds = "test-tap23-any-dork"
	testTap23Tribe = "test-tap23-three-green"
)

func tap23Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap23Green:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap23Birds:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		case testTap23Tribe:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{G}{G}", Label: "Add {G}{G}{G}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

func tap23Creature(g *Game, p *Player, name string, power, toughness int, oracleID string) uuid.UUID {
	id := pushBattlefieldForTest(g, p.ID, name, "Creature — Elf", oracleID)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			g.Battlefield.Cards[i].Power = power
			g.Battlefield.Cards[i].Toughness = toughness
		}
	}
	return id
}

func tap23Plan(t *testing.T, g *Game, p *Player, cost string) []uuid.UUID {
	t.Helper()
	g.RecomputeLayersIfStaleLocked()
	plan, ok := g.AutoTapForCost(p.ID, costFor(t, cost), 0)
	if !ok {
		t.Fatalf("%s: no plan", cost)
	}
	return plan
}

// The Werebear entered first, so develop tapped it for a {G} and left
// the Elves. Either order now taps the Elves.
func TestAutoTapTapsTheElvesNotTheWerebearForAGreen(t *testing.T) {
	for _, bigFirst := range []bool{true, false} {
		g, p := tap23Table(t)
		var bear, elves uuid.UUID
		if bigFirst {
			bear = tap23Creature(g, p, "Werebear", 4, 4, testTap23Green)
			elves = tap23Creature(g, p, "Llanowar Elves", 1, 1, testTap23Green)
		} else {
			elves = tap23Creature(g, p, "Llanowar Elves", 1, 1, testTap23Green)
			bear = tap23Creature(g, p, "Werebear", 4, 4, testTap23Green)
		}
		plan := tap23Plan(t, g, p, "{G}")
		if len(plan) != 1 || plan[0] != elves {
			t.Errorf("Werebear first=%v: plan %v, want only the Elves %v (Werebear %v)", bigFirst, plan, elves, bear)
		}
	}
}

// The generic recruit reads the same key: a {1} is paid by the 0/1,
// not the 2/2 that entered first.
func TestAutoTapPaysAGenericWithTheSmallerManaCreature(t *testing.T) {
	g, p := tap23Table(t)
	tap23Creature(g, p, "Steward of Valeron", 2, 2, testTap23Green)
	sprout := tap23Creature(g, p, "Wall of Roots", 0, 5, testTap23Green)
	plan := tap23Plan(t, g, p, "{1}")
	if len(plan) != 1 || plan[0] != sprout {
		t.Errorf("plan %v, want only the 0/5 %v", plan, sprout)
	}
}

// Guard: the body is the last key. Birds of Paradise (any colour, 0/1)
// is still kept over a 4/4 that makes only {G}, since the colour order
// (restrictiveness) comes first, and one Llanowar Tribe still pays
// {G}{G}{G} alone over three 1/1 Elves.
func TestAutoTapBodyIsBelowColoursAndSlotCount(t *testing.T) {
	g, p := tap23Table(t)
	tap23Creature(g, p, "Birds of Paradise", 0, 1, testTap23Birds)
	bear := tap23Creature(g, p, "Werebear", 4, 4, testTap23Green)
	if plan := tap23Plan(t, g, p, "{G}"); len(plan) != 1 || plan[0] != bear {
		t.Errorf("{G}: plan %v, want only the Werebear %v (Birds' colours kept)", plan, bear)
	}

	g, p = tap23Table(t)
	for i := 0; i < 3; i++ {
		tap23Creature(g, p, "Llanowar Elves", 1, 1, testTap23Green)
	}
	tribe := tap23Creature(g, p, "Llanowar Tribe", 3, 3, testTap23Tribe)
	if plan := tap23Plan(t, g, p, "{3}"); len(plan) != 1 || plan[0] != tribe {
		t.Errorf("{3}: plan %v, want only the Tribe %v", plan, tribe)
	}
}
