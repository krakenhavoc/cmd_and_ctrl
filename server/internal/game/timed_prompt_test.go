package game

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// timed_prompt_test.go — seam S9-09: a timed search ("you have ten seconds
// to search your library") is bounded by a timer on the table clock.

func timedSearch(t *testing.T, g *Game, me *Player, limit time.Duration, found *[]int) []uuid.UUID {
	t.Helper()
	ids := searchLibraryOf(me, "Island", "Swamp", "Mountain")
	runSearch(t, g, SearchLibrarySpec{
		Player:    me.ID,
		Pred:      func(c Card) bool { return c.Name == "Swamp" },
		Dest:      ZoneLibrary,
		Limit:     1,
		Reveal:    true,
		Shuffle:   true,
		HoldFound: true,
		TimeLimit: limit,
		ThenTail: searchHook(func(_ *Game, ids []uuid.UUID) error {
			*found = append(*found, len(ids))
			return nil
		}),
	})
	return ids
}

func promptTimers(g *Game) []WallTimer {
	var out []WallTimer
	g.ReadSnapshot(func() {
		for _, tm := range g.WallTimers {
			if tm.Prompt != uuid.Nil {
				out = append(out, tm)
			}
		}
	})
	return out
}

// Answered in time: the pick counts, and the timer leaves the seat.
func TestATimedSearchAnsweredInTimeTakesThePick(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var found []int
	ids := timedSearch(t, g, me, 10*time.Second, &found)
	c := openSearch(g, me.ID)
	if c == nil {
		t.Fatal("no prompt")
	}
	timers := promptTimers(g)
	if len(timers) != 1 || timers[0].Prompt != c.ID || timers[0].LengthMS != 10000 || timers[0].Controller != me.ID {
		t.Fatalf("prompt timers %+v, want one 10 s timer of mine bounding the prompt", timers)
	}
	var status []WallTimerStatus
	g.ReadSnapshot(func() { status = g.WallTimersForLocked(me.ID) })
	if len(status) != 1 || status[0].Prompt != c.ID || !status[0].Running {
		t.Fatalf("seat timers %+v, want the running prompt timer", status)
	}
	wall.Add(9 * time.Second)
	if g.WallTimersDue() {
		t.Fatal("due with a second to go")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[1]}); err != nil {
		t.Fatalf("answer in time: %v", err)
	}
	if len(found) != 1 || found[0] != 1 {
		t.Fatalf("then saw %v, want one card found", found)
	}
	if len(promptTimers(g)) != 0 {
		t.Fatal("the timer outlived its prompt")
	}
	wall.Add(time.Minute)
	if g.WallTimersDue() {
		t.Fatal("a closed prompt's timer is still due")
	}
}

// Time runs out: the tick closes the prompt as a search that found
// nothing (CR 701.23b), still shuffled, and the rest of the effect runs.
func TestATimedSearchRunsOutAsFindingNothing(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var found []int
	timedSearch(t, g, me, 10*time.Second, &found)
	if openSearch(g, me.ID) == nil {
		t.Fatal("no prompt")
	}
	// A held table clock (a seat away) does not run it out.
	g.SetWallClockHeld(true)
	wall.Add(time.Minute)
	if g.WallTimersDue() {
		t.Fatal("ran out while the table clock was held")
	}
	g.SetWallClockHeld(false)
	wall.Add(10 * time.Second)
	if !g.WallTimersDue() || !g.FireEndedWallTimers() {
		t.Fatal("the tick did not end the timed prompt")
	}
	if openSearch(g, me.ID) != nil {
		t.Fatal("the prompt is still open after its time ran out")
	}
	if len(found) != 1 || found[0] != 0 {
		t.Fatalf("then saw %v, want one run with nothing found", found)
	}
	if searchEvents(g) != 1 {
		t.Fatalf("search events %d, want 1: a search that found nothing is still a search", searchEvents(g))
	}
	if libraryKnownTo(me, me.ID) != 0 {
		t.Fatal("the library was not shuffled")
	}
	if len(promptTimers(g)) != 0 {
		t.Fatal("the ended timer stayed on the seat")
	}
}

// A pick that arrives after the table clock says time is up, before the
// tick, does not count.
func TestALatePickOnATimedSearchDoesNotCount(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var found []int
	ids := timedSearch(t, g, me, 10*time.Second, &found)
	c := openSearch(g, me.ID)
	if c == nil {
		t.Fatal("no prompt")
	}
	wall.Add(11 * time.Second)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[1]}); err != nil {
		t.Fatalf("a late answer: %v", err)
	}
	if len(found) != 1 || found[0] != 0 {
		t.Fatalf("then saw %v, want the late pick ignored (nothing found)", found)
	}
	if openSearch(g, me.ID) != nil || len(promptTimers(g)) != 0 {
		t.Fatal("the prompt or its timer survived a late answer")
	}
}

// A restore point taken while the prompt is open keeps the timer with the
// time it had left, bound to the same prompt.
func TestATimedSearchSurvivesARestore(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var found []int
	timedSearch(t, g, me, 10*time.Second, &found)
	c := openSearch(g, me.ID)
	if c == nil {
		t.Fatal("no prompt")
	}
	wall.Add(4 * time.Second)
	r, err := g.CaptureSnapshot().Restore()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	var tm WallTimer
	var ok bool
	var left time.Duration
	r.ReadSnapshot(func() {
		tm, ok = r.PromptTimerLocked(c.ID)
		if ok {
			left, _ = r.WallTimerRemainingLocked(tm.ID)
		}
	})
	if !ok || left != 6*time.Second {
		t.Fatalf("restored prompt timer ok=%v left=%v, want 6s", ok, left)
	}
	wall.Add(6 * time.Second)
	if !r.FireEndedWallTimers() {
		t.Fatal("the restored timer did not end")
	}
	if openSearch(r, me.ID) != nil {
		t.Fatal("the restored prompt did not close")
	}
}

// An untimed search starts no timer.
func TestAnUntimedSearchHasNoTimer(t *testing.T) {
	useFakeWall(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var found []int
	timedSearch(t, g, me, 0, &found)
	if openSearch(g, me.ID) == nil {
		t.Fatal("no prompt")
	}
	if len(promptTimers(g)) != 0 {
		t.Fatal("an untimed search started a timer")
	}
}
