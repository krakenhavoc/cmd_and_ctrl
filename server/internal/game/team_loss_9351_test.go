package game

import (
	"testing"

	"github.com/google/uuid"
)

// team_loss_9351_test.go: #9351, a player who goes out only because their
// team does is recorded as that, never with their teammate's cause.

// wantCauses checks each seat's recorded cause and the label of its one
// elimination event.
func wantCauses(t *testing.T, g *Game, want map[int]LossCause) {
	t.Helper()
	for seat, cause := range want {
		p := g.Seats[seat]
		if !p.Eliminated || p.LossCause != cause {
			t.Errorf("seat %d: eliminated %v, cause %q, want %q", seat, p.Eliminated, p.LossCause, cause)
		}
		n := 0
		for _, ev := range g.Events {
			if ev.Kind == EventPlayerEliminated && ev.Actor == p.ID {
				n++
				if ev.Label != string(cause) {
					t.Errorf("seat %d: event %q, want %q", seat, ev.Label, cause)
				}
			}
		}
		if n != 1 {
			t.Errorf("seat %d: %d elimination events, want 1", seat, n)
		}
	}
}

func TestTwoHeadedGiantTeammateGoesOutWithTheTeam(t *testing.T) {
	t.Run("concession", func(t *testing.T) {
		g := newTwoHeadedGiantGame(t)
		if err := g.Concede(g.Seats[1].ID); err != nil {
			t.Fatal(err)
		}
		wantCauses(t, g, map[int]LossCause{0: "team", 1: LossConcede})
		// The team loss names who it was, and survives a snapshot.
		ev, _ := lastEvent(g, EventPlayerEliminated)
		if ev.Actor != g.Seats[0].ID || ev.Target != g.Seats[1].ID {
			t.Errorf("last elimination %+v, want seat 0 going out with seat 1", ev)
		}
		r, err := g.CaptureSnapshot().Restore()
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Seats[0].LossCause; got != "team" {
			t.Errorf("restored cause %q", got)
		}
	})
	t.Run("empty library", func(t *testing.T) {
		g := newTwoHeadedGiantGame(t)
		g.WithWriteLock(func() {
			g.Seats[2].Library.Cards = nil
			if err := g.DrawNForEffect(g.Seats[2].ID, 1); err != nil {
				t.Fatal(err)
			}
		})
		runChecks(g)
		wantCauses(t, g, map[int]LossCause{2: LossEmptyDraw, 3: "team"})
	})
	t.Run("commander damage", func(t *testing.T) {
		g := newTwoHeadedGiantGame(t)
		g.WithWriteLock(func() { g.Seats[3].RecordCommanderDamage(uuid.New(), 21) })
		runChecks(g)
		wantCauses(t, g, map[int]LossCause{2: "team", 3: LossCommanderDamage})
	})
	t.Run("effect", func(t *testing.T) {
		g := newTwoHeadedGiantGame(t)
		src := uuid.New()
		g.WithWriteLock(func() {
			if _, err := g.LoseTheGameForEffect(g.Seats[3].ID, src); err != nil {
				t.Fatal(err)
			}
		})
		wantCauses(t, g, map[int]LossCause{2: "team", 3: LossEffect})
		if ev, _ := lastEvent(g, EventPlayerEliminated); ev.Source != uuid.Nil {
			t.Errorf("the teammate's loss names a source: %+v", ev)
		}
	})
}

// A teammate whose own loss applies in the same check keeps their own
// cause: the shared life total or poison, or two empty libraries.
func TestTwoHeadedGiantBothTeammatesLoseOfTheirOwn(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[2], 30)
	wantCauses(t, g, map[int]LossCause{2: LossLife, 3: LossLife})

	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if err := g.AddPlayerCounterForEffect(g.Seats[2].ID, CounterPoison, 15); err != nil {
			t.Fatal(err)
		}
	})
	runChecks(g)
	wantCauses(t, g, map[int]LossCause{2: LossPoison, 3: LossPoison})

	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		for _, p := range g.Seats[2:] {
			p.Library.Cards = nil
			p.AttemptedEmptyDraw = true
		}
	})
	runChecks(g)
	wantCauses(t, g, map[int]LossCause{2: LossEmptyDraw, 3: LossEmptyDraw})

	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if _, err := g.LoseTheGameTogetherForEffect([]uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}, uuid.New()); err != nil {
			t.Fatal(err)
		}
	})
	wantCauses(t, g, map[int]LossCause{2: LossEffect, 3: LossEffect})
}

// CR 809.5b: an emperor's generals go out with them; a general who is
// also at 0 life lost of their own.
func TestEmperorGeneralsGoOutWithTheEmperor(t *testing.T) {
	g := newEmperorGame(t)
	g.WithWriteLock(func() {
		g.Seats[4].Life = 0
		g.Seats[5].Life = 0
		g.runStateChecksLocked()
	})
	wantCauses(t, g, map[int]LossCause{3: "team", 4: LossLife, 5: LossLife})
}

// CR 704.6b, 704.5c: the loss records the poison count that applied when
// it is not ten, and a free-for-all loss to ten records nothing new.
func TestPoisonLossRecordsTheCountThatApplied(t *testing.T) {
	for _, tc := range []struct {
		name string
		g    *Game
		n    int
		want int
	}{
		{"two-headed giant", newTwoHeadedGiantGame(t), 16, TeamPoisonLethal},
		{"free-for-all", newFourPlayerActiveGame(t), 12, 0},
	} {
		tc.g.WithWriteLock(func() {
			if err := tc.g.AddPlayerCounterForEffect(tc.g.Seats[2].ID, CounterPoison, tc.n); err != nil {
				t.Fatal(err)
			}
		})
		runChecks(tc.g)
		ev, ok := lastEvent(tc.g, EventPlayerEliminated)
		if !ok || ev.Label != string(LossPoison) || ev.PoisonLethal != tc.want {
			t.Errorf("%s: %+v, want a poison loss with PoisonLethal %d", tc.name, ev, tc.want)
		}
	}
}
