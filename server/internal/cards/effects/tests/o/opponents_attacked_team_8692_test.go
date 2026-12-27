package testso

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponents_attacked_team_8692_test.go — #8692: battlefront's count
// (Galvanizing Tenor, Own the Day, Dimir Strandcatcher) and Rose,
// Cutthroat Raider's read the attacks of creatures their player
// controlled. Under shared team turns both teammates attack (CR 805.10b),
// so each counts its own: the non-active teammate's is not zero, and the
// teammate's attack is not the active seat's.
func TestOpponentsAttackedThisTurnAtATeamTable(t *testing.T) {
	g := game.NewGame()
	for i := 0; i < 4; i++ {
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
	me := g.Seats[g.Turn.ActiveSeat]
	var mate *game.Player
	var opps []*game.Player
	for _, p := range g.Seats {
		switch {
		case p.ID == me.ID:
		case p.Team == me.Team:
			mate = p
		default:
			opps = append(opps, p)
		}
	}
	if mate == nil || len(opps) != 2 {
		t.Fatal("no team table")
	}
	// The active seat attacked one opponent; its teammate attacked both.
	g.TurnTally.Attacks = []game.AttackRecord{
		{Attacker: uuid.New(), Defender: opps[0].ID, PhaseID: g.Turn.PhaseID, Controller: me.ID},
		{Attacker: uuid.New(), Defender: opps[0].ID, PhaseID: g.Turn.PhaseID, Controller: mate.ID},
		{Attacker: uuid.New(), Defender: opps[1].ID, PhaseID: g.Turn.PhaseID, Controller: mate.ID},
	}
	for name, count := range map[string]func(*game.Game, uuid.UUID) int{
		"battlefront": effects.TrekB37OpponentsAttackedThisTurn,
		"Rose":        effects.GapB63OpponentsAttackedThisTurn,
	} {
		var mine, mates int
		g.WithWriteLock(func() { mine, mates = count(g, me.ID), count(g, mate.ID) })
		if mine != 1 || mates != 2 {
			t.Errorf("%s: the active seat attacked %d opponents and its teammate %d, want 1 and 2", name, mine, mates)
		}
	}
	var melee int
	g.WithWriteLock(func() { melee = g.OpponentsAttackedThisCombat(mate.ID) })
	if melee != 2 {
		t.Errorf("melee's count for the teammate is %d, want 2", melee)
	}
}
