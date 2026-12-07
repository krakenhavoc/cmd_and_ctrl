package game

import (
	"testing"

	"github.com/google/uuid"
)

// draw_from_library_test.go — seam S8-10 (#6479): a draw whose card comes
// from another player's library (ReplacementEvent.DrawFrom). The draw is the
// drawer's (CR 121.1); an empty library is the drawer's attempted draw (CR
// 121.4).

func TestDrawFromAnotherLibraryTakesItsTopCardIntoTheDrawersHand(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.mu.Lock()
	defer g.mu.Unlock()
	top, err := opp.Library.Top()
	if err != nil {
		t.Fatalf("opponent's library: %v", err)
	}
	myLib, oppLib, hand := me.Library.Size(), opp.Library.Size(), me.Hand.Size()
	events := len(g.Events)
	if err := g.DrawFromLibraryThenForEffect(me.ID, opp.ID, DrawThen{}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(top.InstanceID) || me.Hand.Size() != hand+1 {
		t.Fatal("the opponent's top card is not in the drawer's hand")
	}
	if opp.Library.Size() != oppLib-1 || me.Library.Size() != myLib {
		t.Fatalf("libraries %d/%d, want %d/%d", me.Library.Size(), opp.Library.Size(), myLib, oppLib-1)
	}
	for _, c := range me.Hand.Cards {
		if c.InstanceID == top.InstanceID && c.Owner != opp.ID {
			t.Fatal("the drawn card changed owner")
		}
	}
	drew := false
	for _, ev := range g.Events[events:] {
		if ev.Kind == EventDrawCard && ev.CardID == top.InstanceID {
			drew = ev.Actor == me.ID
		}
	}
	if !drew {
		t.Error("no draw event names the drawer")
	}
	if got := g.DrawnThisTurn[me.ID]; len(got) == 0 || got[len(got)-1] != top.InstanceID {
		t.Error("the draw is not the drawer's in the turn's draws")
	}
}

func TestDrawFromAnEmptyLibraryIsTheDrawersAttemptedDraw(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.mu.Lock()
	defer g.mu.Unlock()
	opp.Library.Cards = nil
	if err := g.DrawFromLibraryThenForEffect(me.ID, opp.ID, DrawThen{}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.AttemptedEmptyDraw || opp.AttemptedEmptyDraw {
		t.Errorf("attempted empty draw: drawer %v, library owner %v; want the drawer only", me.AttemptedEmptyDraw, opp.AttemptedEmptyDraw)
	}
}

func TestDrawFromOwnLibraryIsAnOrdinaryDraw(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	g.mu.Lock()
	defer g.mu.Unlock()
	top, _ := me.Library.Top()
	if err := g.DrawFromLibraryThenForEffect(me.ID, me.ID, DrawThen{}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(top.InstanceID) {
		t.Error("drawing from your own library did not draw your top card")
	}
}

// The library rides a parked draw frame to a restore point.
func TestParkedDrawCarriesTheLibraryItDrawsFrom(t *testing.T) {
	g := newActiveGame(t)
	from := uuid.New()
	ev := &ReplacementEvent{Kind: RepEventDraw, Actor: g.Seats[0].ID, DrawPlayer: g.Seats[0].ID, DrawCount: 1, DrawFrom: from}
	done := DrawDone{frame: newParkedDraw(ev)}
	g.mu.Lock()
	defer g.mu.Unlock()
	id := done.Park(g)
	restored := restoreParkedDraws(snapshotParkedDraws(g.parkedDraws))
	if restored[id] == nil || restored[id].from != from || restored[id].event().DrawFrom != from {
		t.Fatalf("the parked frame lost the library: %+v", restored[id])
	}
}
