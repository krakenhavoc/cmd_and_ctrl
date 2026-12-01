package game

import "testing"

// TestUntappedLandsAsTurnBeganCountsBeforeTheUntapStep pins Power Surge's
// reading: the lands a player left untapped as the turn began, not the lands
// the untap step then untapped, and a snapshot taken mid-turn keeps it.
func TestUntappedLandsAsTurnBeganCountsBeforeTheUntapStep(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	for i := 0; i < 3; i++ {
		c := NewCard("Forest", me.ID)
		c.TypeLine = "Basic Land — Forest"
		c.Controller = me.ID
		c.Tapped = i != 0
		g.Battlefield.PushTop(c)
	}
	g.Turn.Seq++
	g.stampLifeAsTurnBeganLocked()
	if got := g.UntappedLandsAsTurnBeganForEffect(me.ID); got != 1 {
		t.Fatalf("untapped lands as the turn began = %d, want 1", got)
	}
	for i := range g.Battlefield.Cards {
		g.Battlefield.Cards[i].Tapped = false
	}
	if got := g.UntappedLandsAsTurnBeganForEffect(me.ID); got != 1 {
		t.Errorf("after untapping the record is %d, want 1 (taken as the turn began)", got)
	}
	g.Turn.Seq++
	if got := g.UntappedLandsAsTurnBeganForEffect(me.ID); got != 0 {
		t.Errorf("a record from an earlier turn reads %d, want 0", got)
	}
}
