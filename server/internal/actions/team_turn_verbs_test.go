package actions

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9322, CR 805.4a: under shared team turns the verbs kept for the active
// player are either teammate's. End turn passes for the one who asked.
func TestActivePlayerVerbsAreEitherTeammates(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	p1, p2, p3 := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID
	do := func(typ Type, player, caller uuid.UUID) error {
		return Dispatch(g, Action{Type: typ, Player: player, Caller: caller})
	}
	for _, typ := range []Type{TypeEndTurn, TypePassTurn} {
		if err := do(typ, p3, p3); !errors.Is(err, ErrNotActivePlayer) {
			t.Errorf("%s from the other team: %v, want ErrNotActivePlayer", typ, err)
		}
	}
	// P2's end turn waits while P1 plays, then passes for P2.
	if err := do(TypeEndTurn, p2, p2); err != nil {
		t.Fatalf("P2's end_turn: %v", err)
	}
	if g.Turn.PriorityHolder != 0 {
		t.Fatalf("P2's end_turn took P1's priority: %d holds it", g.Turn.PriorityHolder)
	}
	if err := do(TypePassPriority, p1, p1); err != nil {
		t.Fatal(err)
	}
	if g.Turn.PriorityHolder != 2 {
		t.Errorf("priority is %d after P1's pass, want 2", g.Turn.PriorityHolder)
	}
	// Priority is with the other team; clearing combat is still P2's.
	if err := do(TypeClearCombat, p2, p2); err != nil {
		t.Errorf("P2's clear_combat: %v", err)
	}
	if err := do(TypePassTurn, p2, p2); err != nil {
		t.Errorf("P2's pass_turn: %v", err)
	}
	if g.Turn.ActiveSeat != 2 {
		t.Errorf("active seat %d after the sandbox jump, want 2", g.Turn.ActiveSeat)
	}
}
