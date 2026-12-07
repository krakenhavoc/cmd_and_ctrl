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

// S9-09: a timed prompt's timer names the prompt it bounds, so the
// chooser's sheet can show the same countdown; a card's own timer names
// none.
func TestATimedPromptsTimerNamesItsPrompt(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	t.Cleanup(game.SetWallClockNowForTest(func() time.Time { return now }))
	g, me, _ := attachTable(t)
	me.Library.Cards = nil
	swamp := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: swamp, Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		if err := g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
			Player: me.ID, Pred: func(c game.Card) bool { return c.Name == "Swamp" },
			Dest: game.ZoneLibrary, HoldFound: true, Limit: 1, Shuffle: true,
			TimeLimit: 10 * time.Second,
		}); err != nil {
			t.Fatal(err)
		}
	})
	v := ViewOfGameFor(g, me.ID.String())
	if len(v.PendingChoices) != 1 {
		t.Fatalf("pending %+v, want the search", v.PendingChoices)
	}
	for i := range v.Seats {
		if v.Seats[i].ID != me.ID.String() {
			continue
		}
		tms := v.Seats[i].Timers
		if len(tms) != 1 || tms[0].PromptID != v.PendingChoices[0].ID || tms[0].LengthMS != 10_000 {
			t.Fatalf("timers %+v, want one 10 s timer naming prompt %s", tms, v.PendingChoices[0].ID)
		}
	}
}
