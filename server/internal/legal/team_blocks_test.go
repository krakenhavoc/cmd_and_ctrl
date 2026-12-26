package legal_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// team_blocks_test.go: CR 805.10d (ADR 0248 §7). A defending teammate
// with no attacker aimed at it still owes the team's block declaration,
// so it is offered "No blocks" and the blocks it may make. Before the fix
// every Two-Headed Giant bot table stalled in declare_blockers (#8521).
func TestDefendingTeammateIsOfferedTheTeamsBlocks(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	attacker := battlefieldCard(g, g.Seats[0], game.Card{Name: "Attacker", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
	blocker := battlefieldCard(g, g.Seats[3], game.Card{Name: "Blocker", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareBlockers)

	moves := legal.EnumerateFor(g, g.Seats[3].ID)
	finish := 0
	for _, m := range moves {
		if m.Kind == legal.KindFinishBlocks {
			finish++
		}
	}
	if finish == 0 {
		t.Fatalf("the defending teammate is not offered No blocks: %v", labels(moves))
	}
	if n := blocksBy(moves, blocker); n == 0 {
		t.Errorf("the defending teammate is not offered its block on an attacker aimed at seat 2: %v", labels(moves))
	}
	dispatchAll(t, g, g.Seats[3].ID, moves)
}
