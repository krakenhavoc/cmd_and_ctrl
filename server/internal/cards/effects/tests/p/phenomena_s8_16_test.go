package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// phenomena_s8_16_test.go — Team-Up! (GAP8 seam S8-16, #6479), played
// through the real encounter (CR 312.5) like the S7-01 phenomena.

var phTeamUp = effectstest.PlaneFixture{Oracle: "7a7fbcc2-b139-44c7-a524-6d69651067d3", Name: "Team-Up!", TypeLine: "Phenomenon"}

func TestS816TeamUpIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, phTeamUp)
}

func TestS816TeamUpOppositeSeatsWinTogether(t *testing.T) {
	g, _ := encounterPhenomenon(t, phTeamUp)
	resolveEncounter(t, g, phTeamUp)
	if !g.NeighboursOutWinForEffect() {
		t.Fatal("Team-Up!'s rule is not in force after the encounter")
	}
	if g.State != game.StateActive {
		t.Fatal("the encounter ended the game with every seat in it")
	}
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != game.StateActive {
		t.Fatal("one departure ended the game")
	}
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	o := g.Result()
	if g.State != game.StateEnded || o == nil || o.Kind != game.OutcomeWin || o.Cause != game.OutcomeCauseEffect {
		t.Fatalf("state %s outcome %+v", g.State, o)
	}
	if got := o.WinnerSeatList(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Errorf("winning seats %v, want 0 and 2", got)
	}
}

func TestS816TeamUpAdjacentDeparturesDoNotQualify(t *testing.T) {
	g, _ := encounterPhenomenon(t, phTeamUp)
	resolveEncounter(t, g, phTeamUp)
	// Seats 1 and 2 leave: seat 0 has seat 3 still beside it, seat 3 has
	// seat 0. Nobody's two neighbours are both out.
	for _, i := range []int{1, 2} {
		if err := g.Concede(g.Seats[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	if g.State != game.StateActive {
		t.Fatalf("the game ended: %+v", g.Result())
	}
}
