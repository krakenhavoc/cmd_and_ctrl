package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// S10-15: {D} parses as a land drop, adds nothing to the mana value or to
// what mana pays, and prints back.
func TestParseCostLandDrop(t *testing.T) {
	c, err := ParseCost("{2}{R}{D}")
	if err != nil {
		t.Fatalf("ParseCost: %v", err)
	}
	if c.LandDrops != 1 || c.ManaValue() != 3 || c.Generic != 2 || len(c.Required) != 1 {
		t.Fatalf("parsed %+v, want {2}{R} with one land drop and mana value 3", c)
	}
	if got := c.String(); got != "{2}{R}{D}" {
		t.Errorf("String() = %q", got)
	}
}

// Giving up land drops lowers the allowance this turn, refuses more than
// is left, and is not a land played.
func TestGiveUpLandDrops(t *testing.T) {
	g := NewGame()
	p, err := g.AddPlayer("A", []Card{NewCard("basic-filler", uuid.Nil)})
	if err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.CanGiveUpLandDropsLocked(p.ID, 1) || g.CanGiveUpLandDropsLocked(p.ID, 2) {
		t.Fatal("one land drop should pay one {D} and not two")
	}
	if err := g.GiveUpLandDropsLocked(p.ID, 2); !errors.Is(err, ErrNoLandDropToGiveUp) {
		t.Fatalf("giving up two of one: %v", err)
	}
	if err := g.GiveUpLandDropsLocked(p.ID, 1); err != nil {
		t.Fatal(err)
	}
	if n := g.LandDropsRemainingLocked(p.ID); n != 0 {
		t.Fatalf("%d land drops left, want 0", n)
	}
	if g.LandsPlayedThisTurnFor(p.ID) != 0 {
		t.Error("a land drop given up counted as a land played")
	}
	if g.CanGiveUpLandDropForEffect(uuid.New()) {
		t.Error("a player not at the table gave up a land drop")
	}
	// Unlimited lands stay unlimited.
	g.ExtraLandDropsThisTurn[p.ID] += UnlimitedLandPlays
	if err := g.GiveUpLandDropsLocked(p.ID, 1); err != nil || g.LandDropsRemainingLocked(p.ID) < UnlimitedLandPlays-1 {
		t.Errorf("under any number of lands: err %v, left %d", err, g.LandDropsRemainingLocked(p.ID))
	}
}
