package effectstest

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// NewEmperorCatalogGame is NewCatalogGame at a six-seat Emperor table
// (ADR 0250): two teams of three, seats 0–2 and 3–5, each with its
// emperor in the middle seat. Every hand is kept, and the cursor is on
// the starting emperor's turn-1 draw step, as NewCatalogGame leaves it.
func NewEmperorCatalogGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := 0; i < game.EmperorSeats; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// The opening hands are kept in turn order from the starting seat.
	for i := range g.Seats {
		p := g.Seats[(g.StartingSeat+i)%len(g.Seats)]
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	for i := 0; g.Turn.Step != game.StepDraw; i++ {
		if i >= 8 {
			t.Fatalf("never reached the turn-1 draw step (stuck at %v)", g.Turn.Step)
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	return g
}
