package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// defined_cost_values_test.go — #5458 (S82): costs whose value the text
// defines from the board.
//
//	107.3c If a spell or activated ability has an {X}, [-X], or X in its
//	       cost and/or its text, and the value of X is defined by the text
//	       of that spell or ability, then that's the value of X while that
//	       spell or ability is on the stack. The controller of that spell
//	       or ability doesn't get to choose the value. ...
//	107.3h If an effect instructs a player to pay an object's mana cost
//	       that includes {X}, the value of X is treated as 0 unless the
//	       object is a spell on the stack. ...
//	118.6. Some objects have no mana cost. This represents an unpayable
//	       cost. An ability can also have an unpayable cost if its cost is
//	       based on the mana cost of an object with no mana cost. ...

const (
	testDefinedXTable = "test-s82-defined-x-hand"
	testHostCostAura  = "test-s82-host-cost-aura"
)

func definedXHand(p *Player, n int) {
	p.Hand.Cards = nil
	for i := 0; i < n; i++ {
		p.Hand.PushTop(NewCard("Card", p.ID))
	}
}

func definedXTable(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	stubActivatedFor(t, testDefinedXTable, ActivatedAbilityShape{
		Label: "{X}, {T}: Draw a card. X is the number of cards in an opponent's hand.",
		Cost:  AbilityCost{Mana: "{X}", Tap: true, DefinedX: &DefinedX{Kind: DefinedXOpponentHandSize}},
	})
	g := newFourPlayerActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	definedXHand(g.Seats[1], 1)
	definedXHand(g.Seats[2], 4)
	definedXHand(g.Seats[3], 1)
	return g, me, pushGateCard(g, "Test Table", "Artifact", testDefinedXTable, me.ID)
}

// The legal values are one per opponent, distinct, ascending; the
// activator's own hand is not one of them.
func TestDefinedXValuesAreTheOpponentsCounts(t *testing.T) {
	g, me, _ := definedXTable(t)
	definedXHand(me, 7)
	got := g.DefinedXValuesLocked(me.ID, &DefinedX{Kind: DefinedXOpponentHandSize})
	if len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Errorf("values = %v, want [1 4]", got)
	}
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if got := g.DefinedXValuesLocked(me.ID, &DefinedX{Kind: DefinedXOpponentHandSize}); len(got) != 1 || got[0] != 1 {
		t.Errorf("after a concession, values = %v, want [1]", got)
	}
}

// CR 107.3c: an X that is no opponent's count is refused before anything
// is paid; one that is pays {X} at it.
func TestDefinedXGatesTheActivation(t *testing.T) {
	g, me, src := definedXTable(t)
	floatMana(me, "CCCCC")
	for _, x := range []int{0, 2, 7} {
		if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true, XValue: x}); err == nil {
			t.Fatalf("X = %d accepted", x)
		}
	}
	if findBattlefieldCard(g, src).Tapped || me.ManaPool.Total() != 5 {
		t.Fatal("a refused activation paid something")
	}
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true, XValue: 4}); err != nil {
		t.Fatalf("X = 4: %v", err)
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("pool = %v, want {4} spent", me.ManaPool)
	}
}

func hostCostAuraTable(t *testing.T, hostCost string) (*Game, *Player, *Player, uuid.UUID) {
	t.Helper()
	stubActivatedFor(t, testHostCostAura, ActivatedAbilityShape{
		Label:                   "Pay enchanted creature's mana cost: Draw a card.",
		Cost:                    AbilityCost{ManaFromAttachedHost: true},
		EnchantedControllerOnly: true,
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	host := NewCard("Host", opp.ID)
	host.TypeLine, host.ManaCost, host.Controller = "Creature — Ogre", hostCost, opp.ID
	g.Battlefield.PushTop(host)
	aura := pushGateCard(g, "Test Net", "Enchantment — Aura", testHostCostAura, me.ID)
	findBattlefieldCard(g, aura).AttachedTo = TargetRef{Kind: TargetCard, ID: host.InstanceID}
	return g, me, opp, aura
}

// The enchanted creature's controller pays its mana cost, {X} as 0 (CR
// 107.3h); the Aura's controller may not activate the row.
func TestHostManaCostIsPaidByTheEnchantedCreaturesController(t *testing.T) {
	g, me, opp, aura := hostCostAuraTable(t, "{X}{1}{R}")
	floatMana(me, "CR")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the Aura's controller activated an enchanted-controller-only row")
	}
	floatMana(opp, "R")
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{R} paid {1}{R}")
	}
	floatMana(opp, "C")
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the creature's controller pays {1}{R}: %v", err)
	}
	if opp.ManaPool.Total() != 0 || me.ManaPool.Total() != 2 {
		t.Errorf("pools: me %v opp %v, want the opponent's {1}{R} spent", me.ManaPool, opp.ManaPool)
	}
}

// CR 118.6: a creature with no mana cost makes the cost unpayable.
func TestHostManaCostWithNoManaCostIsUnpayable(t *testing.T) {
	g, _, opp, aura := hostCostAuraTable(t, "")
	floatMana(opp, "CCC")
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, ActivateAbilityParams{Strict: true}); !errors.Is(err, ErrUnpayableCost) {
		t.Errorf("err = %v, want ErrUnpayableCost", err)
	}
	if opp.ManaPool.Total() != 3 {
		t.Error("an unpayable activation spent mana")
	}
}
