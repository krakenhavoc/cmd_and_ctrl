package botarena

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #10043: a table whose passes all apply but whose game never moves is a
// stall. The watch counts rounds with the same fingerprint, and a
// passed priority alone is not progress.
func TestProgressWatchCallsAStillTableStuckAndAMovingOneNot(t *testing.T) {
	g := game.NewGame()
	for i := 0; i < 2; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}

	var w progressWatch
	for i := 0; i < idleRoundLimit; i++ {
		if w.round(g) {
			t.Fatalf("stuck after %d rounds, want %d", i+1, idleRoundLimit+1)
		}
		// Passing priority round the table is not progress.
		g.Turn.PriorityHolder = i % 2
	}
	if !w.round(g) {
		t.Fatalf("not stuck after %d still rounds", idleRoundLimit+1)
	}

	// Any change to what the fingerprint reads starts the count again.
	var m progressWatch
	for i := 0; i < 3*idleRoundLimit; i++ {
		if i%idleRoundLimit == idleRoundLimit-1 {
			g.Seats[0].Life--
		}
		if m.round(g) {
			t.Fatalf("a table whose life totals move was called stuck at round %d", i)
		}
	}
}
