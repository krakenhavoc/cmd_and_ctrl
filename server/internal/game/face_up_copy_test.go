package game

import (
	"testing"

	"github.com/google/uuid"
)

// S82 (#5517): UntilTurnedFaceDown is appended after every kind a restore
// point may already carry, so their persisted ints keep their meaning, and
// it is the last kind this binary knows.
func TestUntilTurnedFaceDownKeepsItsPersistedInt(t *testing.T) {
	if int(UntilTurnedFaceDown) != 17 || !UntilTurnedFaceDown.Known() || (UntilEndOfTurnOrRollOfOne + 1).Known() {
		t.Errorf("UntilTurnedFaceDown = %d; want 17 and the last known kind", UntilTurnedFaceDown)
	}
	if UntilTurnedFaceDown.String() == "unknown duration" {
		t.Error("UntilTurnedFaceDown has no words")
	}
}

// It names the permanent it is about, and may be marked ended.
func TestUntilTurnedFaceDownNeedsAPin(t *testing.T) {
	if p := (Duration{Kind: UntilTurnedFaceDown}).Problem(); p == "" {
		t.Error("an unpinned until-turned-face-down duration was accepted")
	}
	if p := (Duration{Kind: UntilTurnedFaceDown, Pinned: uuid.New(), Ended: true}).Problem(); p != "" {
		t.Errorf("an ended, pinned until-turned-face-down duration was refused: %s", p)
	}
}

// Turning the permanent face down ends a copy that lasts until then, and
// nothing else: the same duration on another permanent stays.
func TestTurningFaceDownEndsTheCopyOnThatPermanentOnly(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	var shifter, other, bears uuid.UUID
	g.WithWriteLock(func() {
		shifter = pushFaceUpTestCreature(g, me, "Shifter")
		other = pushFaceUpTestCreature(g, me, "Other")
		bears = pushFaceUpTestCreature(g, me, "Bears")
		v, _ := g.CopiableValuesForEffect(bears)
		for _, id := range []uuid.UUID{shifter, other} {
			if !g.BecomeCopyForEffect(id, bears, []uuid.UUID{id}, v, Duration{Kind: UntilTurnedFaceDown}, "test") {
				t.Fatal("the copy did not begin")
			}
		}
		if c := findBattlefieldCard(g, shifter); c.Name != "Bears" {
			t.Fatalf("shifter is %q before, want Bears", c.Name)
		}
		g.TurnFaceDownForEffect(uuid.Nil, shifter)
		if c := findBattlefieldCard(g, shifter); !c.FaceDown || c.Name != "Shifter" {
			t.Fatalf("shifter face down %v, name %q; want face down over its own card", c.FaceDown, c.Name)
		}
		if c := findBattlefieldCard(g, other); c.Name != "Bears" {
			t.Fatalf("the other copy ended too: %q", c.Name)
		}
	})
}

// The S82 payload fields are refused on any kind but turn_face_up.
func TestFaceUpCostParamsAreRefusedOnOtherKinds(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	for name, params := range map[string]SpecialActionParams{
		"discard": {DiscardID: uuid.New()},
		"return":  {ReturnIDs: []uuid.UUID{uuid.New()}},
		"copy":    {CopyID: uuid.New()},
	} {
		if err := g.PerformSpecialAction(me, uuid.New(), SpecialActionForetell, params); err != ErrInvalidParam {
			t.Errorf("%s on foretell: %v, want ErrInvalidParam", name, err)
		}
	}
}

func pushFaceUpTestCreature(g *Game, owner uuid.UUID, name string) uuid.UUID {
	c := NewCard(name, owner)
	c.TypeLine = "Creature — Shapeshifter"
	c.OracleID = "test-" + name
	c.Controller = owner
	c.Power, c.Toughness = 2, 2
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// "Morph—Discard a card" and "Morph—Return two Islands you control to
// their owner's hand": the offers carry the cost and say it on the row.
func TestDiscardAndReturnMorphOffersSayTheirCost(t *testing.T) {
	offer := morphOffer(FaceDownMorphed, "", false)
	offer.FaceDown.FaceUpDiscard = true
	g, me, id := morphGame(t, offer)
	castAndLandFaceDown(t, g, me, id, "morph")
	g.WithWriteLock(func() { me.Hand.PushTop(NewCard("Filler", me.ID)) })
	offers := turnUpOffers(g, me, id)
	if len(offers) != 1 || !offers[0].DiscardCost || offers[0].Label != turnFaceUpDiscardLabel {
		t.Fatalf("offers = %+v, want one discard offer", offers)
	}
	if got := turnFaceUpReturnLabel("Island", 2); got != "Turn face up — return two Islands you control to their owner's hand" {
		t.Errorf("return label = %q", got)
	}
}
