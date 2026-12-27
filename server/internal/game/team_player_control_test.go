package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_player_control_test.go: the last sentence of CR 805.8 at a
// Two-Headed Giant table (ADR 0248 §7, checked against the pinned CR,
// 2026-09-25): "If an effect causes a player to control another player,
// the first player controls the affected player's team."
// newTwoHeadedGiantGame starts on seat 0, so team 1 is seats 0 (primary)
// and 1, team 2 seats 2 (primary) and 3.

func scheduleTeamTurnControl(t *testing.T, g *Game, controller, controlled int) {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() {
		ok = g.BeginTurnControlForEffect(TurnControl{
			Controller:  g.Seats[controller].ID,
			Controlled:  g.Seats[controlled].ID,
			NoExtraTurn: true,
			Source:      uuid.New(),
			SourceName:  "Mindslaver",
		})
	})
	if !ok {
		t.Fatalf("BeginTurnControlForEffect(%d controls %d) refused", controller, controlled)
	}
}

func liveControlledSeats(g *Game) []int {
	var out []int
	g.ReadSnapshot(func() {
		for _, r := range g.LivePlayerControlsLocked() {
			for i, p := range g.Seats {
				if p.ID == r.Controlled {
					out = append(out, i)
				}
			}
		}
	})
	slices.Sort(out)
	return out
}

// CR 805.8: seat 0 is to control seat 3, team 2's second player, during
// seat 3's next turn. That turn is team 2's (805.4), begun on seat 2, and
// seat 0 controls the whole team for it: both of its players' decisions
// are seat 0's, the view lists both, and seat 0 is playing both turns.
// Before, the record waited for a turn beginning on seat 3's own seat,
// which never comes at a shared-turns table, so it never applied.
func TestCR8058ControllingATeammatesTurnControlsTheirTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	scheduleTeamTurnControl(t, g, 0, 3)
	if got := controllerOfSeat(g, 3); got != 3 {
		t.Fatalf("a waiting record applied: seat 3 is controlled by seat %d", got)
	}
	passTurnT(t, g)
	if g.Turn.ActiveSeat != 2 {
		t.Fatalf("setup: seat %d active, want team 2's turn on seat 2", g.Turn.ActiveSeat)
	}
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != 0 {
			t.Errorf("seat %d is controlled by seat %d, want seat 0 (it controls seat 3's team)", seat, got)
		}
	}
	if got := liveControlledSeats(g); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("the view's live controls name seats %v, want [2 3]", got)
	}
	var playing []uuid.UUID
	g.ReadSnapshot(func() { playing = g.TurnControlledByLocked(g.Seats[0].ID) })
	if len(playing) != 2 {
		t.Errorf("seat 0 is playing %d turns, want both of team 2's players'", len(playing))
	}
	for _, seat := range []int{0, 1} {
		if got := controllerOfSeat(g, seat); got != seat {
			t.Errorf("seat %d is controlled by seat %d; its team is not the affected one", seat, got)
		}
	}
	passTurnT(t, g)
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != seat {
			t.Errorf("after the turn, seat %d is still controlled by seat %d", seat, got)
		}
	}
}

// CR 805.8 with the primary player named: controlling seat 2 controls
// seat 3 too.
func TestCR8058ControllingAPrimaryPlayerControlsTheirTeammate(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	scheduleTeamTurnControl(t, g, 1, 2)
	passTurnT(t, g)
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != 1 {
			t.Errorf("seat %d is controlled by seat %d, want seat 1", seat, got)
		}
	}
}

// CR 805.8 when the controller is on the affected team: seat 0
// controlling its teammate seat 1 controls seat 1, and seat 0 still
// makes its own decisions; no record is read as controlling seat 0.
func TestCR8058ControllingYourTeammateDoesNotControlYou(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	scheduleTeamTurnControl(t, g, 0, 1)
	passTurnT(t, g)
	passTurnT(t, g)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: seat %d active, want team 1's turn on seat 0", g.Turn.ActiveSeat)
	}
	if got := controllerOfSeat(g, 1); got != 0 {
		t.Errorf("seat 1 is controlled by seat %d, want seat 0", got)
	}
	if got := controllerOfSeat(g, 0); got != 0 {
		t.Errorf("seat 0 is controlled by seat %d, want itself", got)
	}
	if st := g.ControlStageOfPlayer(g.Seats[0].ID); st != "" {
		t.Errorf("seat 0's control stage is %q, want none", st)
	}
	if got := liveControlledSeats(g); !slices.Equal(got, []int{1}) {
		t.Errorf("the view's live controls name seats %v, want [1]", got)
	}
}

// CR 805.8 for one combat phase (Secret of Bloodbending's shape): seat 0
// controls seat 3 during their next combat phase, which is team 2's, and
// so controls seat 2 too while it lasts.
func TestCR8058ControllingATeammatesCombatControlsTheirTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var ok bool
	g.WithWriteLock(func() {
		ok = g.BeginCombatControlForEffect(CombatControl{
			Controller: g.Seats[0].ID,
			Controlled: g.Seats[3].ID,
			Source:     uuid.New(),
			SourceName: "Secret of Bloodbending",
		})
	})
	if !ok {
		t.Fatal("BeginCombatControlForEffect refused")
	}
	advanceToStepOfSeat(t, g, 2, StepBeginCombat)
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != 0 {
			t.Errorf("in team 2's combat, seat %d is controlled by seat %d, want seat 0", seat, got)
		}
	}
	advanceToStepOfSeat(t, g, 2, StepPostcombatMain)
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != seat {
			t.Errorf("after combat, seat %d is still controlled by seat %d", seat, got)
		}
	}
}

// A free-for-all table is unchanged: controlling seat 1 controls seat 1
// alone.
func TestControllingAPlayerAtAFreeForAllTableControlsThemAlone(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	scheduleTeamTurnControl(t, g, 0, 1)
	passTurn(t, g)
	if got := controllerOfSeat(g, 1); got != 0 {
		t.Fatalf("seat 1 is controlled by seat %d, want 0", got)
	}
	for _, seat := range []int{2, 3} {
		if got := controllerOfSeat(g, seat); got != seat {
			t.Errorf("seat %d is controlled by seat %d at a free-for-all table", seat, got)
		}
	}
	if got := liveControlledSeats(g); !slices.Equal(got, []int{1}) {
		t.Errorf("live controls name seats %v, want [1]", got)
	}
}
