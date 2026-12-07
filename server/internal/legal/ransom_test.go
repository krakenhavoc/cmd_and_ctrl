package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// ransom_test.go — S9-12: a ransomed card's owner is offered the ransom as
// a special action when they can pay it, nobody else is, and the move is
// one the engine accepts (#544).

func TestARansomIsOfferedToItsOwnerWhoCanPayIt(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%4]
	bolt := game.NewCard("Lightning Bolt", active.ID)
	bolt.TypeLine = "Instant"
	g.Exile.PushTop(bolt)
	g.WithWriteLock(func() { g.RansomExiledCardForEffect(bolt.InstanceID, "{3}") })
	advanceTo(t, g, game.StepPrecombatMain)

	if got := movesOfKindFor(legal.EnumerateFor(g, active.ID), legal.KindSpecialAction, bolt.InstanceID); len(got) != 0 {
		t.Fatalf("a ransom was offered with no mana to pay it: %v", got)
	}
	lands(g, active, "Mountain", "Mountain", 3)
	moves := movesOfKindFor(legal.EnumerateFor(g, active.ID), legal.KindSpecialAction, bolt.InstanceID)
	if len(moves) != 1 {
		t.Fatalf("want one ransom move, got %d", len(moves))
	}
	if got := movesOfKindFor(legal.EnumerateFor(g, other.ID), legal.KindSpecialAction, bolt.InstanceID); len(got) != 0 {
		t.Errorf("a player who does not own the card was offered its ransom")
	}
	dispatchAll(t, g, active.ID, moves)
}
