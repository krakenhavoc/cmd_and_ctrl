package game

import (
	"testing"

	"github.com/google/uuid"
)

// face_up_sacrifice_test.go — S82 (#5458): "Morph—Sacrifice another
// creature" (Gift of Doom). CR 702.37e: the morph cost is paid as the
// special action (CR 116.2b) is taken, then the permanent turns face up;
// here the cost is sacrificing a creature its controller controls other
// than the face-down permanent (CR 701.21a). The as-turned-face-up attach
// needs the Aura's enchant clause from the catalog and is tested with the
// card (cards/effects tests, Gift of Doom).

// sacrificeMorphGame is morphGame with a "Morph—Sacrifice another
// creature" declaration, cast face down and resolved.
func sacrificeMorphGame(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	offer := morphOffer(FaceDownMorphed, "", false)
	offer.FaceDown.FaceUpSacrificeAnotherCreature = true
	g, me, id := morphGame(t, offer)
	castAndLandFaceDown(t, g, me, id, "morph")
	return g, me, id
}

func pushSacrificeFodder(g *Game, owner *Player, name string) uuid.UUID {
	c := NewCard(name, owner.ID)
	c.TypeLine = "Creature — Bear"
	c.Controller = owner.ID
	c.Power, c.Toughness = 2, 2
	g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
	return c.InstanceID
}

// CR 702.37e / 701.21a: naming another creature turns the permanent up and
// sacrifices that creature; no mana is spent.
func TestSacrificeMorphTurnsFaceUpBySacrificingAnotherCreature(t *testing.T) {
	g, me, id := sacrificeMorphGame(t)
	fodder := pushSacrificeFodder(g, me, "Fodder")
	offers := turnUpOffers(g, me, id)
	if len(offers) != 1 || !offers[0].SacrificeAnotherCreature || offers[0].Cost != "" {
		t.Fatalf("offers = %+v, want one sacrifice offer with no mana cost", offers)
	}
	if offers[0].Label != turnFaceUpSacrificeLabel {
		t.Errorf("label = %q", offers[0].Label)
	}
	var options []uuid.UUID
	g.ReadSnapshot(func() { options = g.FaceUpSacrificeOptionsForEffect(me.ID, id, offers[0]) })
	if len(options) != 1 || options[0] != fodder {
		t.Fatalf("options = %v, want just the other creature", options)
	}
	before := me.ManaPool.Total()
	if err := g.PerformSpecialAction(me.ID, id, SpecialActionTurnFaceUp, SpecialActionParams{Strict: true, SacrificeID: fodder}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if c, _, _ := cardAnywhere(g, id); c.FaceDown {
		t.Fatal("still face down")
	}
	if !me.Graveyard.Contains(fodder) {
		t.Fatal("the creature was not sacrificed")
	}
	if me.ManaPool.Total() != before {
		t.Error("a sacrifice cost spent mana")
	}
}

// CR 118.3: with no other creature the cost can't be paid, so the action
// is not offered; the permanent itself is never "another", an opponent's
// creature is not the actor's to sacrifice, and an attach named for a card
// that prints no such clause is refused. A refused action pays nothing.
func TestSacrificeMorphRefusesWhatCannotPay(t *testing.T) {
	g, me, id := sacrificeMorphGame(t)
	if len(turnUpOffers(g, me, id)) != 0 {
		t.Fatal("offered with no other creature to sacrifice")
	}
	if err := g.PerformSpecialAction(me.ID, id, SpecialActionTurnFaceUp, SpecialActionParams{Strict: true, SacrificeID: id}); err == nil {
		t.Fatal("the permanent sacrificed itself to turn itself up")
	}
	opp := g.Seats[1]
	theirs := pushSacrificeFodder(g, opp, "Theirs")
	mine := pushSacrificeFodder(g, me, "Mine")
	for name, params := range map[string]SpecialActionParams{
		"nothing named":          {},
		"an opponent's creature": {SacrificeID: theirs},
		"an attach not printed":  {SacrificeID: mine, AttachID: theirs},
	} {
		params.Strict = true
		if err := g.PerformSpecialAction(me.ID, id, SpecialActionTurnFaceUp, params); err == nil {
			t.Errorf("%s: turned face up", name)
		}
	}
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(theirs) {
		t.Fatal("a refused action sacrificed a creature")
	}
	// A sacrifice named for an offer that has no sacrifice cost is refused
	// too, as a reveal is.
	if err := g.PerformSpecialAction(me.ID, id, SpecialActionForetell, SpecialActionParams{SacrificeID: mine}); err == nil {
		t.Error("a sacrifice was accepted on another kind")
	}
}
