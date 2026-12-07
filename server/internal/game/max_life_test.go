package game

import (
	"testing"

	"github.com/google/uuid"
)

// max_life_test.go — a player's maximum life total (You Compleat Me,
// max_life.go): every gain through the life window stops at the cap, a
// gain at the cap is no gain (CR 119.9, 119.10), losses are untouched, the
// lower of two caps stands, and the cap survives an undo clone and a
// snapshot round trip.

func TestMaxLifeCapsEveryGainThroughTheWindow(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		me.Life = 7
		g.LimitMaxLifeTotalForEffect(me.ID, 10)
	})
	if got := g.MaxLifeTotalForEffect(me.ID); got != 10 {
		t.Fatalf("max life %d, want 10", got)
	}
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 5) })
	if me.Life != 10 {
		t.Fatalf("7 + 5 under a cap of 10: %d", me.Life)
	}
	// A gain at the cap is a gain of 0 life: no EventChangeLife.
	cut := len(g.Events)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
	if me.Life != 10 || lifeChangesFor(g, cut, me.ID) != 0 {
		t.Fatalf("a gain at the cap: life %d, %d events; want 10 and none", me.Life, lifeChangesFor(g, cut, me.ID))
	}
	// The sandbox verb runs the same window.
	if _, err := g.ChangePlayerLife(me.ID, 4); err != nil {
		t.Fatal(err)
	}
	if me.Life != 10 {
		t.Fatalf("the sandbox gain carried the total to %d", me.Life)
	}
	// Losses are untouched, and only the capped player is capped.
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, -15) })
	if me.Life != -5 {
		t.Fatalf("a loss of 15 from 10: %d", me.Life)
	}
	before := them.Life
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, them.ID, 5) })
	if them.Life != before+5 {
		t.Errorf("an uncapped player gained %d, want 5", them.Life-before)
	}
	// A higher cap never raises a lower one; a lower one replaces it.
	g.WithWriteLock(func() { g.LimitMaxLifeTotalForEffect(me.ID, 20) })
	if me.MaxLife != 10 {
		t.Errorf("a cap of 20 over 10 left %d", me.MaxLife)
	}
	g.WithWriteLock(func() { g.LimitMaxLifeTotalForEffect(me.ID, 5) })
	if me.MaxLife != 5 {
		t.Errorf("a cap of 5 over 10 left %d", me.MaxLife)
	}

	_, restored := roundTrip(t, g)
	if got := restored.Seats[0].MaxLife; got != 5 {
		t.Errorf("restored max life %d, want 5", got)
	}
	if got := g.Clone().Seats[0].MaxLife; got != 5 {
		t.Errorf("cloned max life %d, want 5", got)
	}
}

// A doubler applies to the gain the cap leaves room for, and the doubled
// gain is cut to the cap again as it lands.
func TestMaxLifeCapsAGainADoublerGrew(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	seen := 0
	g.WithWriteLock(func() {
		me.Life = 6
		g.LimitMaxLifeTotalForEffect(me.ID, 10)
		g.RegisterReplacementForTest(ReplacementEffect{
			Watches: []EventKind{EventChangeLife},
			AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
				return ev.Kind == RepEventLife && ev.LifeDelta > 0
			},
			Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
				seen = ev.LifeDelta
				ev.LifeDelta *= 2
				return nil
			},
		})
	})
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 9) })
	if seen != 4 {
		t.Errorf("the doubler saw a gain of %d, want the 4 the cap leaves room for", seen)
	}
	if me.Life != 10 {
		t.Fatalf("life %d after a doubled gain, want the cap of 10", me.Life)
	}
	// At the cap the doubler never sees a gain (CR 119.10).
	seen = 0
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2) })
	if seen != 0 || me.Life != 10 {
		t.Errorf("at the cap: doubler saw %d, life %d", seen, me.Life)
	}
}
