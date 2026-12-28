package ws

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A concession can be undone by the player who made it while it is still
// the newest action (ADR 0060), and an action the game refuses them
// afterwards (#9501) does not take that away. The Concede box says so
// (#9505), so these hold its words to what the room does.

func concessionRoom(t *testing.T, undos int) (*Room, *game.Game) {
	t.Helper()
	g := game.NewGame()
	for i := range 3 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Cmdr %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	setUndoLimit(t, g, undos)
	return NewRoom(g, slog.New(slog.NewTextHandler(io.Discard, nil)), ""), g
}

func concedeAt(t *testing.T, room *Room, p uuid.UUID) {
	t.Helper()
	if _, err := send(room, p, actions.TypeConcede, nil); err != nil {
		t.Fatalf("concede: %v", err)
	}
}

func isOut(g *game.Game, p uuid.UUID) bool {
	for _, s := range g.Snapshot().Seats {
		if s.ID == p {
			return s.Eliminated
		}
	}
	return false
}

func TestAConcessionCanBeUndoneUntilSomebodyElseActs(t *testing.T) {
	room, g := concessionRoom(t, 1)
	me, other := g.Seats[1].ID, g.Seats[0].ID

	concedeAt(t, room, me)
	for _, typ := range []actions.Type{actions.TypeShuffleLibrary, actions.TypeUntapAll, actions.TypeDrawCard} {
		if _, err := send(room, me, typ, nil); !errors.Is(err, game.ErrPlayerEliminated) {
			t.Errorf("%s after conceding: %v, want ErrPlayerEliminated", typ, err)
		}
	}
	if _, _, err := room.Undo(other); !errors.Is(err, ErrNotYourUndo) {
		t.Errorf("another player undid the concession: %v", err)
	}
	mustUndo(t, room, me)
	if isOut(g, me) {
		t.Fatal("still out after undoing the concession")
	}
}

func TestAConcessionStandsOnceSomebodyElseHasActed(t *testing.T) {
	room, g := concessionRoom(t, 1)
	me, other := g.Seats[1].ID, g.Seats[0].ID
	concedeAt(t, room, me)
	gainLife(t, room, other)
	if _, _, err := room.Undo(me); !errors.Is(err, ErrNotYourUndo) {
		t.Errorf("undo after somebody else acted: %v, want ErrNotYourUndo", err)
	}
	if !isOut(g, me) {
		t.Error("back in the game")
	}
	// Nor does the seat that is out get in the way of the other's undo.
	if _, err := send(room, me, actions.TypeShuffleLibrary, nil); !errors.Is(err, game.ErrPlayerEliminated) {
		t.Errorf("shuffle: %v", err)
	}
	mustUndo(t, room, other)
}

func TestAConcessionNeedsAnUndoLeft(t *testing.T) {
	room, g := concessionRoom(t, 0)
	me := g.Seats[1].ID
	concedeAt(t, room, me)
	if _, _, err := room.Undo(me); !errors.Is(err, game.ErrNoUndosRemaining) {
		t.Errorf("undo with none left: %v, want ErrNoUndosRemaining", err)
	}
}

func TestAConcessionThatEndsTheGameStands(t *testing.T) {
	room, g := concessionRoom(t, 1)
	concedeAt(t, room, g.Seats[2].ID)
	me := g.Seats[0].ID
	concedeAt(t, room, me)
	if g.CurrentState() != game.StateEnded {
		t.Fatal("setup: the game goes on")
	}
	if _, _, err := room.Undo(me); !errors.Is(err, ErrGameOverUndo) {
		t.Errorf("undo of the concession that ended the game: %v, want ErrGameOverUndo", err)
	}
}
