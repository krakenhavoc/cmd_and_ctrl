package testss82v

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7468: a save taken while a later player's target prompt waits (CR
// 101.4b) restores the wait: a Blood Artist each, and one creature dies.
func TestAWaitingTargetPromptStillWaitsAfterARestore(t *testing.T) {
	live := effectstest.NewCatalogGame(t)
	active := live.Turn.ActiveSeat
	first, next := live.Seats[active].ID, live.Seats[(active+1)%len(live.Seats)].ID
	effectstest.PushCatalogPermanent(live, next, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	effectstest.PushCatalogPermanent(live, first, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	victim := effectstest.PushWipeCreature(live, next, "Bear", "Creature — Bear", 2, 2)
	live.WithWriteLock(func() { _ = live.DestroyPermanentForEffect(victim) })
	for i := 0; i < 6 && effectstest.LatestPickTarget(live, first) == nil; i++ {
		if err := live.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}

	g := effectstest.RestoreRoundTrip(t, live, true)
	mine, theirs := effectstest.LatestPickTarget(g, first), effectstest.LatestPickTarget(g, next)
	if mine == nil || theirs == nil {
		t.Fatal("the restored game lost a target prompt")
	}
	if w := g.ChoiceWaitsFor(theirs); w != first {
		t.Fatalf("the next player waits for %s, want the active player", w)
	}
	at := game.TargetRef{Kind: game.TargetPlayer, ID: next}
	if err := g.ResolvePickTarget(theirs.ID, next, at); !errors.Is(err, game.ErrEarlierPlayerChoosing) {
		t.Fatalf("an early answer gave %v, want ErrEarlierPlayerChoosing", err)
	}
	if err := g.ResolvePickTarget(mine.ID, first, at); err != nil {
		t.Fatal(err)
	}
	if w := g.ChoiceWaitsFor(theirs); w != uuid.Nil {
		t.Errorf("still waiting for %s", w)
	}
	if err := g.ResolvePickTarget(theirs.ID, next, at); err != nil {
		t.Errorf("the next player's answer: %v", err)
	}
}
