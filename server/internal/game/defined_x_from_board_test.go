package game

import (
	"testing"

	"github.com/google/uuid"
)

// defined_x_from_board_test.go — #5458 (S82 seam defined-x-from-board): an
// activated ability's {X} the text defines from the board.
//
//	107.3c If a spell or activated ability has an {X}, [-X], or X in its
//	       cost and/or its text, and the value of X is defined by the text
//	       of that spell or ability, then that's the value of X while that
//	       spell or ability is on the stack. The controller of that spell
//	       or ability doesn't get to choose the value. ...
//	202.3e When calculating the mana value of an object with an {X} in its
//	       mana cost, X is treated as 0 while the object is not on the
//	       stack, and X is treated as the number chosen for it while the
//	       object is on the stack.
//	602.2b The remainder of the process for activating an ability is
//	       identical to the process for casting a spell listed in rules
//	       601.2b–i. ...
//	601.2c The player announces their choice of an appropriate object or
//	       player for each target the spell requires. ...
//	601.2f The player determines the total cost of the spell. ...

const (
	testDollOracle   = "test-s82-xx-per-counter"
	testMirrorOracle = "test-s82-x-from-target-spell"
)

// The doll: {X}{X}, {T}, X is the number of pin counters on it.
func xxPerCounterTable(t *testing.T, pins int) (*Game, *Player, uuid.UUID) {
	t.Helper()
	stubActivatedFor(t, testDollOracle, ActivatedAbilityShape{
		Label: "{X}{X}, {T}: Draw a card. X is the number of pin counters on this artifact.",
		Cost:  AbilityCost{ManaPerCounter: "pin", ManaPerCounterTimes: 2, Tap: true},
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	src := pushGateCard(g, "Test Doll", "Artifact", testDollOracle, me.ID)
	if pins > 0 {
		findBattlefieldCard(g, src).Counters = map[string]int{"pin": pins}
	}
	return g, me, src
}

// CR 107.3c: two counters price {X}{X} at {4}; {3} is refused before
// anything is paid, {4} is accepted. The activator names no X.
func TestXXPerCounterChargesTwoPerCounter(t *testing.T) {
	g, me, src := xxPerCounterTable(t, 2)
	var priced ParsedCost
	g.ReadSnapshot(func() {
		c := *findBattlefieldCard(g, src)
		var err error
		priced, err = g.AbilityManaCostForEffect(me.ID, c, ZoneBattlefield, activatedAbilitiesOf(&c)[0])
		if err != nil {
			t.Fatal(err)
		}
	})
	if priced.ManaValue() != 4 {
		t.Fatalf("priced %v, want {4}", priced)
	}
	floatMana(me, "CCC")
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{3} paid {X}{X} with two pin counters")
	}
	if findBattlefieldCard(g, src).Tapped || me.ManaPool.Total() != 3 {
		t.Fatal("a refused activation paid something")
	}
	floatMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("{4} for two pin counters: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool = %v, want {4} spent", me.ManaPool)
	}
}

// With no counter the cost is {0}: X is 0 (CR 107.3c), and only the {T}
// is paid.
func TestXXPerCounterWithNoCounterIsFree(t *testing.T) {
	g, me, src := xxPerCounterTable(t, 0)
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("no pin counters: %v", err)
	}
	if !findBattlefieldCard(g, src).Tapped {
		t.Error("the {T} was not paid")
	}
}

func targetSpellPriceTable(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	stubActivatedFor(t, testMirrorOracle, ActivatedAbilityShape{
		Label:   "{X}, {T}: Do nothing to target spell. X is twice the mana value of that spell.",
		Cost:    AbilityCost{ManaFromTargetSpellManaValue: 2, Tap: true},
		Targets: spellOnlySpec(),
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	return g, me, pushGateCard(g, "Test Mirror", "Artifact", testMirrorOracle, me.ID)
}

// castXSpellForPrice puts an instant with mana cost {X}{R} on the stack
// with X announced, paid from a floated pool.
func castXSpellForPrice(t *testing.T, g *Game, p *Player, x int) uuid.UUID {
	t.Helper()
	spell := NewCard("Test Blast", p.ID)
	spell.TypeLine, spell.ManaCost, spell.Controller = "Instant", "{X}{R}", p.ID
	p.Hand.PushTop(spell)
	floatMana(p, "R")
	for i := 0; i < x; i++ {
		floatMana(p, "C")
	}
	if err := g.CastSpell(p.ID, spell.InstanceID, CastSpellParams{XValue: x}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	return spell.InstanceID
}

// CR 602.2b through 601.2c and 601.2f: the price is read off the spell the
// activation targets, its announced X counted (CR 202.3e): {X}{R} cast with
// X = 2 has mana value 3, so the ability costs {6}. Before a target is
// chosen it prices {0}, and the enumerator and the view are told the price
// reads the targets.
func TestTargetSpellManaValuePricesOffTheTarget(t *testing.T) {
	g, me, src := targetSpellPriceTable(t)
	spell := castXSpellForPrice(t, g, me, 2)
	g.ReadSnapshot(func() {
		c := *findBattlefieldCard(g, src)
		ab := activatedAbilitiesOf(&c)[0]
		if !g.AbilityPriceReadsTargetsForEffect(ab) {
			t.Error("the price does not report that it reads the targets")
		}
		none, err := g.AbilityManaCostForEffect(me.ID, c, ZoneBattlefield, ab)
		if err != nil || none.ManaValue() != 0 {
			t.Errorf("before a target: %v, %v; want {0}", none, err)
		}
		at, err := g.AbilityManaCostForTargetsForEffect(me.ID, c, ZoneBattlefield, ab, []TargetRef{{Kind: TargetCard, ID: spell}})
		if err != nil || at.ManaValue() != 6 {
			t.Errorf("at the spell: %v, %v; want {6}", at, err)
		}
		// A target that is not a spell on the stack prices {0}.
		at, err = g.AbilityManaCostForTargetsForEffect(me.ID, c, ZoneBattlefield, ab, []TargetRef{{Kind: TargetCard, ID: src}})
		if err != nil || at.ManaValue() != 0 {
			t.Errorf("at a permanent: %v, %v; want {0}", at, err)
		}
	})
}

// The activation pays the target's price: {5} is refused with the spell's
// mana value 3, {6} is accepted.
func TestTargetSpellManaValueGatesTheActivation(t *testing.T) {
	g, me, src := targetSpellPriceTable(t)
	spell := castXSpellForPrice(t, g, me, 2)
	floatMana(me, "CCCCC")
	params := ActivateAbilityParams{Strict: true, Targets: []TargetRef{{Kind: TargetCard, ID: spell}}}
	if err := g.ActivateCatalogAbility(me.ID, src, 0, params); err == nil {
		t.Fatal("{5} paid twice a mana value of 3")
	}
	if findBattlefieldCard(g, src).Tapped || me.ManaPool.Total() != 5 {
		t.Fatal("a refused activation paid something")
	}
	floatMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, src, 0, params); err != nil {
		t.Fatalf("{6}: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool = %v, want {6} spent", me.ManaPool)
	}
}
