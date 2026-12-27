package game

import (
	"testing"

	"github.com/google/uuid"
)

// cast_timing_team_opponent_test.go — tap73 (#8712). Captain Mar-Vell's
// "an opponent has cast a spell this turn" and Final-Word Phantom's "each
// opponent's end step" read CR 102.3's opponent: at an Emperor table a
// teammate is not one. Both readers asked "another player", so a
// teammate's spell or end step opened the flash window, and the
// auto-tapper's held-card judge (#7678) kept mana for it.

// emperorSides is the active seat, one of their teammates and one of
// their opponents.
func emperorSides(t *testing.T, g *Game) (active, mate, opp *Player) {
	t.Helper()
	active = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		switch {
		case p == active:
		case mate == nil && g.AreTeammates(active.ID, p.ID):
			mate = p
		case opp == nil && g.IsOpponent(active.ID, p.ID):
			opp = p
		}
	}
	if mate == nil || opp == nil {
		t.Fatal("no teammate or opponent of the active seat")
	}
	return active, mate, opp
}

func TestOpponentCastASpellThisTurnSkipsATeammate(t *testing.T) {
	g := newEmperorGame(t)
	active, mate, opp := emperorSides(t, g)
	g.WithWriteLock(func() {
		for _, c := range []struct {
			caster *Player
			want   bool
		}{{mate, false}, {opp, true}} {
			g.SpellsCastThisTurn = map[uuid.UUID]CastTally{c.caster.ID: {Total: 1}}
			if got := g.opponentCastASpellThisTurnLocked(active.ID); got != c.want {
				t.Errorf("a spell cast by the %s: opponent cast a spell = %v, want %v",
					map[bool]string{false: "teammate", true: "opponent"}[c.want], got, c.want)
			}
		}
	})
}

func TestOpponentsEndStepSkipsATeammatesTurn(t *testing.T) {
	g := newEmperorGame(t)
	_, mate, opp := emperorSides(t, g)
	g.WithWriteLock(func() {
		g.Turn.Step = StepEnd
		if g.opponentsEndStepLocked(mate.ID) {
			t.Error("the active seat's teammate: their teammate's end step read as an opponent's")
		}
		if !g.opponentsEndStepLocked(opp.ID) {
			t.Error("an opponent of the active seat: the end step did not read as an opponent's")
		}
	})
}
