package testsp

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9966: Prisoner's Dilemma at a Two-Headed Giant table. Both opponents
// are one team with one life total (CR 810.9), so all silence (4 each, 8
// from the team) is the least it can lose: judged128's seed 12810206
// lost a team at 16 life when both of its bots snitched (8 + 8).

// dilemmaTeamOracle is Prisoner's Dilemma's oracle ID.
const dilemmaTeamOracle = "fecbbc79-2f74-46b3-a049-45736f904f58"

// newDilemmaTeamGame is a started Two-Headed Giant table, its active
// player in the draw step.
func newDilemmaTeamGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

func TestPrisonersDilemmaTeamOfOpponentsHintsSilence(t *testing.T) {
	g := newDilemmaTeamGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var opps []*game.Player
	for _, p := range g.Seats {
		if g.IsOpponent(me.ID, p.ID) {
			opps = append(opps, p)
		}
	}
	if len(opps) != 2 {
		t.Fatalf("%d opponents, want the other team's 2", len(opps))
	}
	before := opps[0].Life
	effectstest.CastCatalogSpell(t, g, "Prisoner's Dilemma", "Sorcery", dilemmaTeamOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, o := range opps {
		ballot := effectstest.BallotFor(g, o.ID)
		if ballot == nil || ballot.CouncilVote == nil {
			t.Fatalf("no ballot for %s", o.Name)
		}
		v := ballot.CouncilVote
		if want := []int{1, 0}; !slices.Equal(v.ForOpponents, want) {
			t.Errorf("%s's hints %v, want silence %v: the team loses least when both are silent", o.Name, v.ForOpponents, want)
		}
		if want := []int{0, 1}; !slices.Equal(v.ForController, want) {
			t.Errorf("the caster's hints %v, want snitch %v", v.ForController, want)
		}
		effectstest.VoteFor(t, g, o.ID, "silence")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := opps[0].Life; got != before-8 {
		t.Errorf("the team's life %d to %d, want -8 (4 to each, one life total)", before, got)
	}
}
