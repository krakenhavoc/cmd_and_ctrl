package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_timing_test.go — #7678: a held card that can't be cast
// before its player's lands untap keeps no mana.

// heldTimingBoard is a table in seat 0's main phase with nothing in
// anyone's hand; the payer is seat 1, on an opponent's turn, or seat 0.
func heldTimingBoard(t *testing.T, own bool) (*Game, *Player) {
	t.Helper()
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[1]
	if own {
		p = g.Seats[0]
	}
	p.Hand.Cards = nil
	return g, p
}

// pushLands puts the named basics onto the battlefield in order.
func pushLands(t *testing.T, g *Game, p *Player, names ...string) map[string]uuid.UUID {
	t.Helper()
	out := map[string]uuid.UUID{}
	for _, n := range names {
		out[n] = pushBattlefieldForTest(g, p.ID, n, "Basic Land — "+n, "")
	}
	return out
}

// paidLands pays `cost` for a held card of the given type and returns the
// names of the lands the preview taps, which is what the cast taps.
func paidLands(t *testing.T, g *Game, p *Player, typeLine, cost string) map[string]bool {
	t.Helper()
	c := NewCard("Paid", p.ID)
	c.TypeLine, c.ManaCost, c.Controller = typeLine, cost, p.ID
	p.Hand.PushTop(c)
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, cost), 0, ManaSpendForCast(c).PaidBy(p.ID), nil, 0)
	if !ok {
		t.Fatalf("no plan for %s", cost)
	}
	out := map[string]bool{}
	for _, e := range entries {
		out[e.Name] = true
	}
	return out
}

var landOrders = [][]string{
	{"Island", "Forest", "Mountain"}, {"Island", "Mountain", "Forest"},
	{"Forest", "Island", "Mountain"}, {"Forest", "Mountain", "Island"},
	{"Mountain", "Island", "Forest"}, {"Mountain", "Forest", "Island"},
}

// The issue: on an opponent's turn, Think Twice {1}{U} with Lightning
// Bolt and green creatures held. The Forest was kept for the creatures,
// which can't be cast before the lands untap, and the Bolt was stranded.
func TestAutoTapKeepsAHeldInstantOverCreaturesOnAnOpponentsTurn(t *testing.T) {
	for _, creatures := range [][]string{{"Llanowar Elves"}, {"Llanowar Elves", "Elvish Mystic"}} {
		for _, order := range landOrders {
			g, p := heldTimingBoard(t, false)
			pushLands(t, g, p, order...)
			pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
			for _, n := range creatures {
				pushHandSpell(p, n, "Creature — Elf Druid", "{G}")
			}
			if got := paidLands(t, g, p, "Instant", "{1}{U}"); !got["Island"] || !got["Forest"] {
				t.Errorf("lands %v, %d creatures: tapped %v, want the Island and the Forest", order, len(creatures), got)
			}
		}
	}
}

// Flash, printed or granted, makes the same creatures count again: two
// green cards outweigh one red one.
func TestAutoTapStillKeepsManaForCreaturesWithFlashOnAnOpponentsTurn(t *testing.T) {
	const orrery = "test-7678-orrery"
	withCatalogCastTimings(t, orrery, CastTimingRule{Timing: TimingFlash})
	for name, setup := range map[string]func(g *Game, p *Player, c *Card){
		"the keyword":            func(_ *Game, _ *Player, c *Card) { c.Keywords = []string{"flash"} },
		"a flash permission":     func(g *Game, p *Player, _ *Card) { timingSource(g, p, "Orrery", orrery) },
		"split second meanwhile": func(g *Game, _ *Player, c *Card) { c.Keywords = []string{"flash"}; g.SplitSecondActive = true },
	} {
		for _, order := range landOrders {
			g, p := heldTimingBoard(t, false)
			pushLands(t, g, p, order...)
			pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
			for _, n := range []string{"Briarpack Alpha", "Another Alpha"} {
				pushHandSpell(p, n, "Creature — Wolf", "{G}")
				setup(g, p, &p.Hand.Cards[len(p.Hand.Cards)-1])
			}
			if got := paidLands(t, g, p, "Instant", "{1}{U}"); !got["Island"] || !got["Mountain"] {
				t.Errorf("%s, lands %v: tapped %v, want the Island and the Mountain", name, order, got)
			}
		}
	}
}

// On the payer's own turn a creature counts from the upkeep to the end of
// the second main phase, a spell on the stack or not, and no longer in
// the end step.
func TestAutoTapKeepsManaForCreaturesUntilTheOwnMainPhasesAreOver(t *testing.T) {
	for _, tc := range []struct {
		step  Step
		stack bool
		keeps string
	}{
		{StepPrecombatMain, false, "Forest"},
		{StepPrecombatMain, true, "Forest"},
		{StepBeginCombat, false, "Forest"},
		{StepPostcombatMain, false, "Forest"},
		{StepPostcombatMain, true, "Forest"},
		{StepEnd, false, "Mountain"},
	} {
		for _, order := range landOrders {
			g, p := heldTimingBoard(t, true)
			advanceTo(t, g, tc.step)
			pushLands(t, g, p, order...)
			pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
			pushHandSpell(p, "Llanowar Elves", "Creature — Elf Druid", "{G}")
			pushHandSpell(p, "Elvish Mystic", "Creature — Elf Druid", "{G}")
			if tc.stack {
				s := NewCard("Pending", p.ID)
				s.TypeLine = "Instant"
				g.Stack.PushTop(s)
			}
			if got := paidLands(t, g, p, "Instant", "{1}{U}"); !got["Island"] || got[tc.keeps] {
				t.Errorf("%s stack=%v lands %v: tapped %v, want the Island and not the %s", tc.step, tc.stack, order, got, tc.keeps)
			}
		}
	}
}

// A card with an ability that works from the hand keeps counting: the
// mana kept for it can still cycle it.
func TestHeldCardWithAHandAbilityCountsOnAnOpponentsTurn(t *testing.T) {
	const cycler = "test-7678-cycler"
	prev := CatalogActivatedAbilities
	CatalogActivatedAbilities = func(key string) []ActivatedAbilityShape {
		if key == cycler {
			return []ActivatedAbilityShape{{Label: "Cycling {G}", Zones: []ZoneKind{ZoneHand}, Cycling: true}}
		}
		return nil
	}
	t.Cleanup(func() { CatalogActivatedAbilities = prev })
	g, p := heldTimingBoard(t, false)
	pushHandSpell(p, "Plain Beast", "Creature — Beast", "{G}")
	pushHandSpell(p, "Cycling Beast", "Creature — Beast", "{G}")
	p.Hand.Cards[len(p.Hand.Cards)-1].OracleID = cycler
	if held := heldCardsFor(g, p.ID, uuid.Nil); len(held) != 1 {
		t.Errorf("%d cards count, want the one that can be cycled", len(held))
	}
}
