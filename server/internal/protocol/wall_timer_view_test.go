package protocol

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// wall_timer_view_test.go — S8-20: a card's real-time timer is on its
// controller's PlayerView, named after the card that started it, with what
// is left and whether it is counting down, the same for every viewer.
func TestAWallTimerIsOnItsControllersPlayerView(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	t.Cleanup(game.SetWallClockNowForTest(func() time.Time { return now }))
	g, me, _ := attachTable(t)
	noyd := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: noyd, Name: "Noyd, Keeper of the Void", TypeLine: "Legendary Creature — Alien Rabbit", Owner: me.ID, Controller: me.ID})
		if _, err := g.StartWallTimerForEffect(me.ID, noyd, 30*time.Minute); err != nil {
			t.Fatal(err)
		}
	})
	g.SetWallClockHeld(true)
	g.SetWallClockHeld(false)
	now = now.Add(time.Minute)
	for _, viewer := range allViewers(g) {
		var mine *PlayerView
		v := ViewOfGameFor(g, viewer)
		for i := range v.Seats {
			if v.Seats[i].ID == me.ID.String() {
				mine = &v.Seats[i]
			}
		}
		if mine == nil || len(mine.Timers) != 1 {
			t.Fatalf("viewer %q: timers %+v, want one", viewer, mine)
		}
		tm := mine.Timers[0]
		if tm.SourceName != "Noyd, Keeper of the Void" || tm.LengthMS != 1_800_000 || !tm.Running {
			t.Errorf("viewer %q: timer %+v", viewer, tm)
		}
		if tm.RemainingMS > 1_800_000 || tm.RemainingMS < 1_700_000 {
			t.Errorf("viewer %q: remaining %d", viewer, tm.RemainingMS)
		}
	}
}
