package game

import (
	"testing"

	"github.com/google/uuid"
)

// exile_face_down_looker_test.go — S82 #5458, Jester's Scepter: "exile the top
// five cards of target player's library face down. You may look at those cards
// for as long as they remain exiled." CR 406.3: once a player is allowed to
// look at a card exiled face down, "that player may continue to look at that
// card until it leaves the exile zone".

func lookerScene(t *testing.T) (*Game, *Player, *Player, ObjectRef, []uuid.UUID) {
	t.Helper()
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var top []uuid.UUID
	for i := 0; i < 6; i++ {
		top = append([]uuid.UUID{seedLibraryTop(opp, "Card", "Instant")}, top...)
	}
	src := Card{InstanceID: uuid.New(), Name: "Scepter", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID}
	g.Battlefield.Cards = append(g.Battlefield.Cards, src)
	var ref ObjectRef
	g.WithWriteLock(func() {
		r, ok := g.PermanentRefForEffect(src.InstanceID)
		if !ok {
			t.Fatal("no object ref for the source")
		}
		ref = r
		if err := g.ExileTopFaceDownLinkedSeenByForEffect(ref, opp.ID, me.ID, 5); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, opp, ref, top
}

func TestExileTopFaceDownSeenByStampsTheExilerAlone(t *testing.T) {
	g, me, opp, ref, top := lookerScene(t)
	for i, id := range top {
		c := findZoneCard(g.Exile, id)
		if i == 5 {
			if c != nil {
				t.Error("a sixth card was exiled")
			}
			continue
		}
		if c == nil || !c.FaceDown {
			t.Fatalf("card %d is not face down in exile", i)
		}
		if c.ExiledWith != PermissionCardRef(ref) {
			t.Errorf("card %d is not linked to the source (CR 607.2a)", i)
		}
		if !c.IsKnownTo(me.ID) {
			t.Errorf("card %d: the exiler can't look at it", i)
		}
		if c.IsKnownTo(opp.ID) || c.IsKnownTo(g.Seats[2].ID) {
			t.Errorf("card %d: another player may look at it (CR 406.3a)", i)
		}
	}
	// Leaving exile ends the look; nothing re-derives it from the source.
	g.WithWriteLock(func() {
		if _, err := g.routeCardToZoneLocked(zoneRoute{CardID: top[0], Dst: ZoneGraveyard, Actor: me.ID}); err != nil {
			t.Fatal(err)
		}
	})
	if c := findZoneCard(opp.Graveyard, top[0]); c == nil || c.FaceDown {
		t.Error("the card did not reach its owner's graveyard face up")
	}
}

// A payer who may look at a face-down card exiled with the source picks that
// very card; one who may not has picked only its group (processedCardLocked).
func TestProcessingAFaceDownCardTheProcessorMayLookAtTakesThatCard(t *testing.T) {
	g, me, opp, _, top := lookerScene(t)
	g.WithWriteLock(func() {
		for i := 0; i < 20; i++ {
			if got := g.processedCardLocked(me.ID, uuid.Nil, top[3], []uuid.UUID{top[3]}, nil); got != top[3] {
				t.Fatalf("the looker's pick became %v, want the card named", got)
			}
		}
		seen := map[uuid.UUID]bool{}
		for i := 0; i < 40; i++ {
			seen[g.processedCardLocked(opp.ID, uuid.Nil, top[3], []uuid.UUID{top[3]}, nil)] = true
		}
		if len(seen) < 2 {
			t.Errorf("a player who can't look picked the named card every time (%d distinct)", len(seen))
		}
	})
}

// PaidCost.Processed rides the stack item through a restore point, and the
// exiler's look rides the card's KnownBy.
func TestProcessedAndTheExilersLookSurviveARoundTrip(t *testing.T) {
	g, me, opp, _, top := lookerScene(t)
	spellID := uuid.New()
	g.WithWriteLock(func() {
		g.Stack.PushTop(Card{InstanceID: spellID, Name: "Spell", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		if g.StackMeta == nil {
			g.StackMeta = map[uuid.UUID]*StackItem{}
		}
		g.StackMeta[spellID] = &StackItem{
			ID: spellID, Kind: StackItemSpell, Controller: me.ID, SourceCardID: spellID, Label: "Spell",
			Paid: PaidCost{Processed: []uuid.UUID{top[1]}},
		}
	})
	_, restored := roundTrip(t, g)
	item := restored.StackMeta[spellID]
	if item == nil || len(item.Paid.Processed) != 1 || item.Paid.Processed[0] != top[1] {
		t.Fatalf("restored Processed = %+v, want [%v]", item, top[1])
	}
	c := findZoneCard(restored.Exile, top[0])
	if c == nil || !c.IsKnownTo(me.ID) || c.IsKnownTo(opp.ID) {
		t.Error("the exiler's look did not survive the restore")
	}
}
