package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// hand_card_lock_test.go — S82 (#5458): one card in a hand revealed and
// unplayable by its owner until that player's next turn (Firestorm
// Phoenix; hand_card_lock.go). CR 701.20a (revealed to all), CR 305.1 and
// CR 116.2a (no cast, no land play), CR 611.2a (the stated duration),
// CR 400.7 (a card that leaves the hand is a new object), CR 614.6 (an
// instruction a later replacement makes impossible is ignored).

func handLockBoard(t *testing.T) (*Game, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newActiveGameWithSeats(t, 3)
	me := g.Seats[1]
	locked := pushHandCard(g, me, "Locked Bolt")
	free := pushHandCard(g, me, "Free Bolt")
	return g, me, locked, free
}

func lockHandCard(t *testing.T, g *Game, card uuid.UUID) {
	t.Helper()
	ok := false
	g.WithWriteLock(func() { ok = g.LockHandCardForEffect(uuid.Nil, card, "Test Phoenix") })
	if !ok {
		t.Fatal("LockHandCardForEffect wrote no record")
	}
}

func handCastGate(g *Game, player, card uuid.UUID) error {
	var err error
	g.WithWriteLock(func() {
		c, ok := g.LookupCardForEffect(card)
		if !ok {
			err = errors.New("card not found")
			return
		}
		err = g.CastGateLocked(player, c, ZoneHand, CastSpellParams{})
	})
	return err
}

func revealedHandCards(g *Game, player uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() { out = g.RevealedHandCardsLocked(player) })
	return out
}

// CR 305.1 / CR 701.20a: the locked card can't be cast and is revealed;
// the card beside it is neither.
func TestHandCardLockRefusesTheCastOfThatCardOnly(t *testing.T) {
	g, me, locked, free := handLockBoard(t)
	lockHandCard(t, g, locked)
	var cce *CantCastError
	if err := handCastGate(g, me.ID, locked); !errors.As(err, &cce) {
		t.Fatalf("cast gate on the locked card = %v, want a CantCastError", err)
	}
	if err := handCastGate(g, me.ID, free); err != nil {
		t.Errorf("cast gate on the other card = %v, want nil", err)
	}
	got := revealedHandCards(g, me.ID)
	if len(got) != 1 || got[0] != locked {
		t.Errorf("revealed hand cards = %v, want only the locked card", got)
	}
}

// CR 116.2a: a land is not played either.
func TestHandCardLockRefusesALandPlay(t *testing.T) {
	g, me, _, _ := handLockBoard(t)
	land := NewCard("Locked Mountain", me.ID)
	land.TypeLine = "Basic Land — Mountain"
	me.Hand.PushTop(land)
	lockHandCard(t, g, land.InstanceID)
	var err error
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(land.InstanceID)
		err = g.LandPlayGateLocked(me.ID, c, ZoneHand)
	})
	var cpl *CantPlayLandError
	if !errors.As(err, &cpl) {
		t.Errorf("land gate = %v, want a CantPlayLandError", err)
	}
}

// CR 611.2a: until that player's next turn — through every other
// player's turn, over as that player's turn begins.
func TestHandCardLockLastsUntilThatPlayersNextTurn(t *testing.T) {
	g, me, locked, _ := handLockBoard(t)
	advanceToStepOfSeat(t, g, 1, StepPrecombatMain)
	lockHandCard(t, g, locked)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	if err := handCastGate(g, me.ID, locked); err == nil {
		t.Fatal("the lock ended before its player's next turn")
	}
	advanceToStepOfSeat(t, g, 1, StepUpkeep)
	if err := handCastGate(g, me.ID, locked); err != nil {
		t.Errorf("cast gate on that player's next turn = %v, want nil", err)
	}
	if got := revealedHandCards(g, me.ID); len(got) != 0 {
		t.Errorf("still revealed on that player's next turn: %v", got)
	}
}

// CR 400.7: once the card leaves the hand the record names nothing, and
// the card back in the hand is a new object, free to be played.
func TestHandCardLockEndsWhenTheCardLeavesTheHand(t *testing.T) {
	g, me, locked, _ := handLockBoard(t)
	lockHandCard(t, g, locked)
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, locked); err != nil {
		t.Fatalf("hand → graveyard: %v", err)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, locked); err != nil {
		t.Fatalf("graveyard → hand: %v", err)
	}
	if err := handCastGate(g, me.ID, locked); err != nil {
		t.Errorf("cast gate on the new object = %v, want nil", err)
	}
	if got := revealedHandCards(g, me.ID); len(got) != 0 {
		t.Errorf("the new object is revealed: %v", got)
	}
}

// A card in no hand gets no record.
func TestHandCardLockNeedsACardInAHand(t *testing.T) {
	g, _, _, _ := handLockBoard(t)
	bear := pushBear(g, g.Seats[0].ID)
	ok := true
	g.WithWriteLock(func() { ok = g.LockHandCardForEffect(uuid.Nil, bear, "Test Phoenix") })
	if ok || len(g.ScopedEffects) != 0 {
		t.Errorf("locked a card on the battlefield: ok=%v, records=%d", ok, len(g.ScopedEffects))
	}
}

func TestHandCardLockModShapeIsChecked(t *testing.T) {
	for _, m := range []Mod{
		{Kind: ModHandCardLocked, Player: uuid.New()},
		{Kind: ModHandCardLocked, Objects: []ObjectRef{{ID: uuid.New()}}},
		{Kind: ModHandCardLocked, Player: uuid.New(), Objects: []ObjectRef{{ID: uuid.New()}, {ID: uuid.New()}}},
	} {
		if handCardLockModProblem(m) == "" {
			t.Errorf("mod %+v passed the shape check", m)
		}
	}
	if p := handCardLockModProblem(Mod{Kind: ModHandCardLocked, Player: uuid.New(), Objects: []ObjectRef{{ID: uuid.New(), Epoch: 3}}}); p != "" {
		t.Errorf("a sound mod was refused: %s", p)
	}
}

// The record is plain data: a restore point keeps it, and the restored
// game still refuses the cast.
func TestHandCardLockSurvivesARestore(t *testing.T) {
	g, me, locked, free := handLockBoard(t)
	lockHandCard(t, g, locked)
	_, restored := roundTrip(t, g)
	if err := handCastGate(restored, me.ID, locked); err == nil {
		t.Error("the restored game lets the locked card be cast")
	}
	if err := handCastGate(restored, me.ID, free); err != nil {
		t.Errorf("the restored game refuses the free card: %v", err)
	}
}

// diesToHandAndLocked is Firestorm Phoenix's replacement as a fixture,
// over every creature.
func diesToHandAndLocked() ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventZoneMove},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventMove && ev.OldZone == ZoneBattlefield && ev.NewZone == ZoneGraveyard
		},
		Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
			ev.NewZone = ZoneHand
			ev.NewZoneOwner = uuid.Nil
			return g.LockHandCardAfterReplacedMoveForEffect(ev, uuid.Nil, "Test Phoenix")
		},
		Label: "return it to its owner's hand instead, locked",
	}
}

// CR 614.1a: the modified event is the return and then the lock, written
// once the card is in the hand.
func TestHandCardLockDeclaredOnAMoveLandsWithTheCard(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	owner := g.Seats[2]
	bear := pushBear(g, owner.ID)
	g.WithWriteLock(func() { g.RegisterReplacementForTest(diesToHandAndLocked()) })
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	if !owner.Hand.Contains(bear) {
		t.Fatal("the creature is not in its owner's hand")
	}
	if err := handCastGate(g, owner.ID, bear); err == nil {
		t.Error("the returned card can be cast")
	}
	if got := revealedHandCards(g, owner.ID); len(got) != 1 || got[0] != bear {
		t.Errorf("revealed = %v, want the returned card", got)
	}
}

// CR 614.6: a later replacement that sends the card anywhere but a hand
// makes the lock impossible, and nothing is written.
func TestHandCardLockIsDroppedWhenTheCardLandsElsewhere(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	bear := pushBear(g, g.Seats[0].ID)
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(diesToHandAndLocked())
		g.RegisterReplacementForTest(ReplacementEffect{
			Watches: []EventKind{EventZoneMove},
			AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
				return ev.Kind == RepEventMove && ev.CardID == bear && ev.NewZone == ZoneHand
			},
			Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
				ev.NewZone = ZoneExile
				return nil
			},
			Label: "exile instead of the hand",
		})
	})
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	if !g.Exile.Contains(bear) {
		t.Fatal("the creature is not in exile")
	}
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d records written for a card that never reached a hand", n)
	}
}

func TestLockHandCardAfterMoveRefusesAnotherEvent(t *testing.T) {
	g := newActiveGame(t)
	var err error
	g.WithWriteLock(func() {
		err = g.LockHandCardAfterReplacedMoveForEffect(&ReplacementEvent{Kind: RepEventDraw}, uuid.Nil, "x")
	})
	if !errors.Is(err, ErrInvalidParam) {
		t.Errorf("err = %v, want ErrInvalidParam", err)
	}
}
