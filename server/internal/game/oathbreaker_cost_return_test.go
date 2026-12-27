package game

import (
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_cost_return_test.go: rule 906.10 for a COST (#8655, ADR
// 0249 §9). "If an Oathbreaker would be exiled from anywhere or put into
// its owner's hand, graveyard, or library from anywhere, its owner may put
// it into the command zone instead." A cost that sacrifices, discards or
// exiles the Oathbreaker asks before anything is paid (the #1397 path), so
// on a yes it never reaches the graveyard, and a no is not asked again by
// CR 903.9a afterwards.

// walkerCostSpec admits a planeswalker you control: the Oathbreaker.
func walkerCostSpec() *TargetSpec {
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a planeswalker you control",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return c.IsPlaneswalker()
		},
		Min: 1, Max: 1,
	}
}

// assertNoCommanderReturnAsked fails if CR 903.9a's after-the-move
// question is open, or opens on the next state-based check.
func assertNoCommanderReturnAsked(t *testing.T, g *Game) {
	t.Helper()
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	if g.commanderReturnOpenLocked() {
		t.Error("CR 903.9a asked after rule 906.10 was answered before the payment")
	}
}

// A sacrifice cost (Viscera Seer's "Sacrifice a creature", here any
// planeswalker) asks the Oathbreaker's owner first. Nothing is paid until
// they answer, and the answer lands it where it says.
func TestOathbreakerSacrificedForACostIsAskedFirst(t *testing.T) {
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g, me, id := oathbreakerOnBattlefield(t)
			outlet := abilitySource(g, me, AbilityCost{SacrificeOther: walkerCostSpec()})
			if err := g.ActivateCatalogAbility(me.ID, outlet, 0, ActivateAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
				t.Fatalf("announce: %v", err)
			}
			if !g.Battlefield.Contains(id) || len(g.StackMeta) != 0 {
				t.Fatal("the sacrifice was paid before the Oathbreaker's owner was asked (906.10 is a replacement)")
			}
			c := parkedCostPrompt(t, g, me.ID, id)
			if got := c.CommanderHeadedFor(); got != ZoneGraveyard {
				t.Errorf("CommanderHeadedFor() = %q, want the graveyard", got)
			}
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if len(g.StackMeta) != 1 {
				t.Fatalf("StackMeta = %d after the answer, want the one ability", len(g.StackMeta))
			}
			if apply {
				assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
			} else {
				assertOnlyIn(t, id, me.Graveyard, me.Command, g.Battlefield)
			}
			assertNoCommanderReturnAsked(t, g)
		})
	}
}

// A discard cost (Thrill of Possibility) asks first too, with the
// Oathbreaker in its owner's hand.
func TestOathbreakerDiscardedForACostIsAskedFirst(t *testing.T) {
	const oracle = "test-thrill-8655"
	withCatalogAdditionalCost(t, func(id string) *AdditionalCost {
		if id == oracle {
			return &AdditionalCost{DiscardCards: 1, Label: "Discard a card"}
		}
		return nil
	})
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g := newOathbreakerTable(t)
			me := g.Seats[0]
			spell, _ := thrillInHand(t, g, me, oracle, 0)
			ob, _ := commandCards(t, me)
			id := ob.InstanceID
			g.WithWriteLock(func() {
				if _, err := MoveCard(me.Command, me.Hand, id); err != nil {
					t.Fatal(err)
				}
			})
			if err := g.CastSpell(me.ID, spell, CastSpellParams{DiscardIDs: []uuid.UUID{id}}); err != nil {
				t.Fatalf("CastSpell: %v", err)
			}
			if g.Stack.Contains(spell) || !me.Hand.Contains(id) {
				t.Fatal("the discard was paid before the Oathbreaker's owner was asked")
			}
			c := parkedCostPrompt(t, g, me.ID, id)
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if !g.Stack.Contains(spell) {
				t.Fatal("the spell was not cast after the answer")
			}
			if apply {
				assertOnlyIn(t, id, me.Command, me.Graveyard, me.Hand)
			} else {
				assertOnlyIn(t, id, me.Graveyard, me.Command, me.Hand)
			}
			assertNoCommanderReturnAsked(t, g)
		})
	}
}

// A card that is not the Oathbreaker is paid as before, unasked; so is the
// signature spell, whose own return is mandatory (906.12).
func TestOathbreakerCostAsksOnlyForTheOathbreaker(t *testing.T) {
	g, me, _ := oathbreakerOnBattlefield(t)
	other := seedCostCard(g.Battlefield, me.ID, me.ID, false, func(c *Card) {
		c.TypeLine = "Legendary Planeswalker — Test"
		c.Power, c.Toughness = 0, 0
		c.Counters = map[string]int{"loyalty": 3}
	})
	outlet := abilitySource(g, me, AbilityCost{SacrificeOther: walkerCostSpec()})
	if err := g.ActivateCatalogAbility(me.ID, outlet, 0, ActivateAbilityParams{SacrificeIDs: []uuid.UUID{other}}); err != nil {
		t.Fatalf("announce: %v", err)
	}
	if pendingChoiceOfKind(g, PendingChoiceOptionalReplacement) != nil {
		t.Fatal("a cost asked rule 906.10 about a card that is not an Oathbreaker")
	}
	assertOnlyIn(t, other, me.Graveyard, g.Battlefield)
}

// A mana ability can't ask (CR 605.3a, no parked announcement): the
// Oathbreaker sacrificed to one lands first and CR 903.9a asks afterwards.
// This pins the one fallback ADR 0249 §9 names.
func TestOathbreakerPaidToAManaAbilityIsOfferedAfterwards(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	altar := manaSource(g, me, ManaAbilityShape{
		SacrificeOther: walkerCostSpec(),
		Produced:       "{C}{C}",
		Label:          "Sacrifice a planeswalker: Add {C}{C}",
	})
	if err := g.ActivateManaAbility(me.ID, altar, 0, ManaAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	answerCommanderReturn(t, g, me, id, true)
	assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
}
