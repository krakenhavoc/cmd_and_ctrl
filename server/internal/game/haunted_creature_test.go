package game

import (
	"testing"

	"github.com/google/uuid"
)

// S82 S9-20 (Kaya, Ghost Haunter): "haunted" as a predicate and as a
// duration condition, and MarkHauntingForEffect for a card exiled another
// way.
func TestHauntedCreaturePredicateAndDuration(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	me, opp := g.Seats[0], g.Seats[1]
	var haunter, victim, other uuid.UUID
	g.WithWriteLock(func() {
		haunter = seedHauntCreature(g, me, "Haunter")
		victim = seedHauntCreature(g, opp, "Victim")
		other = seedHauntCreature(g, opp, "Other")
	})
	g.WithWriteLock(func() {
		if g.IsHauntedForEffect(victim) {
			t.Fatal("haunted before anything haunts it")
		}
		if _, ok := g.ForAsLongAsPinnedHauntedDuration(victim); ok {
			t.Fatal("a while-haunted duration started on an unhaunted creature")
		}
		epoch, ok := g.HauntingEpochForEffect(victim)
		if !ok {
			t.Fatal("no epoch for a creature on the battlefield")
		}
		if err := g.ExileCardForEffect(haunter); err != nil {
			t.Fatal(err)
		}
		if g.MarkHauntingForEffect(haunter, victim, epoch+1) {
			t.Fatal("linked to a stale epoch")
		}
		if !g.MarkHauntingForEffect(haunter, victim, epoch) {
			t.Fatal("MarkHauntingForEffect reported no link")
		}
		if !g.IsHauntedForEffect(victim) || g.IsHauntedForEffect(other) {
			t.Fatal("only the victim is haunted")
		}
		d, ok := g.ForAsLongAsPinnedHauntedDuration(victim)
		if !ok || d.Condition != WhilePinnedIsHaunted || d.Problem() != "" || !g.durationConditionHoldsLocked(d) {
			t.Fatalf("duration %+v, %v", d, ok)
		}
	})
	// The haunting card leaves exile: no longer haunted, and the duration's
	// condition fails.
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneExile}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, haunter); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if g.IsHauntedForEffect(victim) {
			t.Fatal("still haunted after the haunting card left exile")
		}
	})
}

func TestEmblemVariantKey(t *testing.T) {
	for n, want := range map[int]string{0: "emblem:x", 1: "emblem:x", 2: "emblem:x+2", 3: "emblem:x+3"} {
		if got := EmblemVariantKey("x", n); got != want {
			t.Errorf("EmblemVariantKey(x, %d) = %q, want %q", n, got, want)
		}
	}
	if EmblemVariantKey("", 2) != "" {
		t.Error("an empty source key has no emblem")
	}
}
