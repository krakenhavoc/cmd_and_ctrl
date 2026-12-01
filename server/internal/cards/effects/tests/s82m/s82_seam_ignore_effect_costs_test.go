package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_ignore_effect_costs_test.go — S82 seam "ignore-effect-costs"
// (#5458): Volrath's Curse (#5628) and Lost in Thought (#5611), whose
// Aura restriction its creature's controller may ignore until end of turn
// (CR 116.2d), paid by a sacrifice or by exiling three graveyard cards.

const (
	iecVolrathsCurseOracle = "f4ff3efb-c9ed-4451-a7f2-5ff52ffb6cab"
	iecLostInThoughtOracle = "820ba630-c543-491c-8c77-ada69b01c79d"
)

const iecArrested = game.CantAttackOrBlock | game.CantActivate | game.CantActivateMana

func iecOffers(g *game.Game, who uuid.UUID) []game.IgnoreEffectOffer {
	var out []game.IgnoreEffectOffer
	g.WithWriteLock(func() { out = g.IgnoreEffectOffersLocked(who) })
	return out
}

func iecYard(g *game.Game, p *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for i := 0; i < n; i++ {
			id := uuid.New()
			p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Filler", TypeLine: "Instant", Owner: p.ID, Controller: p.ID})
			ids = append(ids, id)
		}
	})
	return ids
}

// Volrath's Curse: the creature can't attack until its controller
// sacrifices a permanent; then it can, for the turn only. An opponent of
// that player is offered nothing.
func TestVolrathsCurseIgnoredBySacrificeUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.AuraBear(g, me.ID)
	fodder := effectstest.AuraBear(g, me.ID)
	curse := effectstest.AuraCast(t, g, "Volrath's Curse", iecVolrathsCurseOracle, bear)
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != iecArrested {
		t.Fatalf("restrictions %v, want can't attack or block and can't activate", r)
	}
	if len(iecOffers(g, opp.ID)) != 0 {
		t.Fatal("an opponent was offered the ignore")
	}
	offers := iecOffers(g, me.ID)
	if len(offers) != 1 || offers[0].Source != curse {
		t.Fatalf("offers %+v, want the Curse's", offers)
	}
	if err := g.PerformSpecialAction(me.ID, curse, game.SpecialActionIgnoreEffect, game.SpecialActionParams{SacrificeID: fodder}); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	if g.Battlefield.Contains(fodder) {
		t.Fatal("the sacrifice was not paid")
	}
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != 0 {
		t.Fatalf("restrictions %v while ignored, want none of the Curse's", r)
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.StepToSeat(t, g, 1, game.StepUpkeep)
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != iecArrested {
		t.Fatalf("restrictions %v next turn, want the Curse's back", r)
	}
}

// Volrath's Curse: "{1}{U}: Return this Aura to its owner's hand." A pool
// that can't pay is refused; one that can returns it.
func TestVolrathsCurseReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.AuraBear(g, me.ID)
	curse := effectstest.AuraCast(t, g, "Volrath's Curse", iecVolrathsCurseOracle, bear)
	if err := effectstest.HobActivateStrict(t, g, me.ID, curse, "{U}"); err == nil {
		t.Fatal("activated with one mana")
	}
	if err := effectstest.HobActivateStrict(t, g, me.ID, curse, "{U}"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(curse) || !me.Hand.Contains(curse) {
		t.Fatal("the Curse did not return to its owner's hand")
	}
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != 0 {
		t.Fatal("the creature is still restricted")
	}
}

// Lost in Thought: the ignore is paid by exiling three graveyard cards
// of the player's choice, and offered only with three there.
func TestLostInThoughtIgnoredByExilingThreeGraveyardCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.AuraBear(g, me.ID)
	lost := effectstest.AuraCast(t, g, "Lost in Thought", iecLostInThoughtOracle, bear)
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != iecArrested {
		t.Fatalf("restrictions %v, want Arrest's", r)
	}
	g.WithWriteLock(func() { me.Graveyard.Cards = nil })
	yard := iecYard(g, me, 2)
	if len(iecOffers(g, me.ID)) != 0 {
		t.Fatal("offered with two cards in the graveyard")
	}
	yard = append(yard, iecYard(g, me, 2)...)
	if err := g.PerformSpecialAction(me.ID, lost, game.SpecialActionIgnoreEffect, game.SpecialActionParams{ExileIDs: yard[:2]}); err == nil {
		t.Fatal("two cards paid a three-card price")
	}
	if err := g.PerformSpecialAction(me.ID, lost, game.SpecialActionIgnoreEffect, game.SpecialActionParams{SacrificeID: bear}); err == nil {
		t.Fatal("a sacrifice paid an exile price")
	}
	if err := g.PerformSpecialAction(me.ID, lost, game.SpecialActionIgnoreEffect, game.SpecialActionParams{ExileIDs: yard[1:]}); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	if me.Graveyard.Size() != 1 || !me.Graveyard.Contains(yard[0]) {
		t.Fatalf("graveyard %d, want only the unchosen card left", me.Graveyard.Size())
	}
	if r := effectstest.AuraRestrictions(t, g, bear); r&iecArrested != 0 {
		t.Fatalf("restrictions %v while ignored", r)
	}
}
