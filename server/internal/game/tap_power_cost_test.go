package game

import (
	"testing"

	"github.com/google/uuid"
)

// tap_power_cost_test.go — S82 (#5458): AbilityCost.TapPower, "Tap any
// number of untapped creatures you control other than this creature with
// total power N or greater" (Mossbridge Troll). Saddle's walk with no
// keyword: CR 118.3 (a cost is paid in full or not at all), CR 302.6
// (summoning sickness is about a creature's own {T}), and no crew or
// saddle record or event.

// pushTapPowerSource seats a creature with "Tap creatures with total
// power `n` other than this: mark".
func pushTapPowerSource(g *Game, owner *Player, n int) uuid.UUID {
	c := NewCard("Test Troll", owner.ID)
	c.TypeLine = "Creature — Troll"
	c.Controller = owner.ID
	c.Power, c.Toughness = 5, 5
	c.ActivatedAbilities = []ActivatedAbilityShape{{
		Label: "Tap creatures with total power: mark",
		Cost:  AbilityCost{TapPower: n},
		Effect: func(g *Game, item *StackItem) error {
			return g.applyCounterLocked(item.SourceCardID, "effect-ran", 1)
		},
	}}
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

func tapPowerHelper(g *Game, owner *Player, power int) uuid.UUID {
	c := NewCard("Helper", owner.ID)
	c.TypeLine = "Creature — Beast"
	c.Controller = owner.ID
	c.Power, c.Toughness = power, power
	c.SummonedThisTurn = true
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// CR 118.3 / 302.6: summoning-sick creatures whose total power reaches
// the number pay it, the source stays untapped, and nothing crewed.
func TestATapPowerCostTapsOthersWithEnoughPower(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	src := pushTapPowerSource(g, me, 5)
	a, b := tapPowerHelper(g, me, 3), tapPowerHelper(g, me, 2)
	before := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{CrewIDs: []uuid.UUID{a, b}, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	for _, id := range []uuid.UUID{a, b} {
		if c := findBattlefieldCard(g, id); c == nil || !c.Tapped {
			t.Fatal("a paying creature is untapped")
		}
	}
	if c := findBattlefieldCard(g, src); c.Tapped {
		t.Error("the source tapped")
	}
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventCrewedVehicle || ev.Kind == EventSaddledMount {
			t.Errorf("%s emitted for a cost that is no keyword", ev.Kind)
		}
	}
	if len(g.TurnTally.Crews) != 0 {
		t.Errorf("crew records written: %+v", g.TurnTally.Crews)
	}
}

// The refusals: too little power, the source itself, an opponent's
// creature, a tapped creature, a creature named twice.
func TestATapPowerCostRefusesWhatCannotPay(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushTapPowerSource(g, me, 5)
	a, b := tapPowerHelper(g, me, 3), tapPowerHelper(g, me, 4)
	theirs := tapPowerHelper(g, opp, 9)
	tapped := tapPowerHelper(g, me, 9)
	findBattlefieldCard(g, tapped).Tapped = true
	for name, crew := range map[string][]uuid.UUID{
		"too little power": {a},
		"the source":       {src},
		"source and one":   {src, a},
		"an opponent's":    {theirs},
		"a tapped one":     {tapped},
		"one named twice":  {a, a},
		"none":             nil,
	} {
		if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{CrewIDs: crew, Strict: true}); err == nil {
			t.Errorf("%s paid the cost", name)
		}
	}
	if c := findBattlefieldCard(g, a); c.Tapped {
		t.Error("a refused payment tapped a creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{CrewIDs: []uuid.UUID{a, b}, Strict: true}); err != nil {
		t.Fatalf("a payable set refused: %v", err)
	}
}
