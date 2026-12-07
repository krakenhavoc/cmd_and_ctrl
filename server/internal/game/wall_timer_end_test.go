package game

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// S8-20: a timer that has run its length is announced once, by the tick,
// with EventWallTimerEnded; the clock held does not run it out; a restore
// point carries the announcement.
func TestAnEndedWallTimerIsAnnouncedOnce(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	id := startTimer(t, g, 10*time.Second)
	var running bool
	g.ReadSnapshot(func() { running = g.WallTimerRunningLocked(g.Seats[0].ID) })
	if !running {
		t.Fatal("a fresh timer is not running")
	}
	wall.Add(9 * time.Second)
	if g.WallTimersDue() || g.FireEndedWallTimers() {
		t.Fatal("announced with a second to go")
	}
	g.SetWallClockHeld(true)
	wall.Add(time.Minute)
	if g.WallTimersDue() {
		t.Fatal("a held clock ran the timer out")
	}
	g.SetWallClockHeld(false)
	wall.Add(time.Second)
	if !g.WallTimersDue() {
		t.Fatal("not due after its length")
	}
	before := len(g.Events)
	if !g.FireEndedWallTimers() {
		t.Fatal("nothing announced")
	}
	var ended []Event
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventWallTimerEnded {
			ended = append(ended, ev)
		}
	}
	if len(ended) != 1 || ended[0].Source != id || ended[0].Actor != g.Seats[0].ID {
		t.Fatalf("ended events %+v, want one naming the timer and its controller", ended)
	}
	if g.WallTimersDue() || g.FireEndedWallTimers() {
		t.Fatal("announced twice")
	}
	g.ReadSnapshot(func() { running = g.WallTimerRunningLocked(g.Seats[0].ID) })
	if running {
		t.Fatal("an ended timer still counts as running")
	}
	// The announcement survives a restore: it is not made again.
	snap := g.CaptureSnapshot()
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if r.WallTimersDue() {
		t.Fatal("the restored game would announce the timer again")
	}
}

// S8-20: a player banned from creating tokens of a subtype creates none
// of them; anyone else, and any other token, is untouched.
func TestATokenSubtypeBanStopsOnlyThatPlayersTokens(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	food := Card{Name: "Food", TypeLine: "Token Artifact — Food"}
	clue := Card{Name: "Clue", TypeLine: "Token Artifact — Clue"}
	g.WithWriteLock(func() {
		g.CantCreateTokensOfSubtypeForEffect(uuid.New(), me.ID, "Food", IndefiniteDuration(), "test")
		for _, p := range []uuid.UUID{me.ID, opp.ID} {
			for _, tmpl := range []Card{food, clue} {
				if _, err := g.CreateTokensForEffect(p, tmpl, 1, TokenEntryOptions{}); err != nil {
					t.Fatalf("create: %v", err)
				}
			}
		}
	})
	count := func(p uuid.UUID, name string) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p && c.Name == name {
				n++
			}
		}
		return n
	}
	if count(me.ID, "Food") != 0 || count(me.ID, "Clue") != 1 || count(opp.ID, "Food") != 1 || count(opp.ID, "Clue") != 1 {
		t.Fatalf("me Food %d Clue %d, opp Food %d Clue %d; want 0 1 1 1",
			count(me.ID, "Food"), count(me.ID, "Clue"), count(opp.ID, "Food"), count(opp.ID, "Clue"))
	}
}
