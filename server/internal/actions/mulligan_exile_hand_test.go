package actions

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mulligan_exile_hand_test.go — the wire verb for Serum Powder's
// clause (#6126).

const powderKey = "test-actions-serum-powder"

// powderGame is a two-seat game with its mulligan window open and a
// Powder in the deciding seat's hand. The catalog answers powderKey with
// the clause for the test's length.
func powderGame(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	prev := game.CatalogMulliganExileHand
	game.CatalogMulliganExileHand = func(key string) bool { return key == powderKey || prev != nil && prev(key) }
	t.Cleanup(func() { game.CatalogMulliganExileHand = prev })
	g := game.NewGame()
	for i := range 2 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Cmdr %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	p := g.Seats[g.MulliganDecider()]
	powder := game.Card{InstanceID: uuid.New(), Name: "Serum Powder", TypeLine: "Artifact", OracleID: powderKey, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(powder)
	return g, p, powder.InstanceID
}

func powderParams(id uuid.UUID) []byte {
	return []byte(fmt.Sprintf(`{"card_id":%q}`, id))
}

func TestDispatchMulliganExileHand(t *testing.T) {
	g, p, powder := powderGame(t)
	size := len(p.Hand.Cards)
	a, err := Decode(string(TypeMulliganExileHand), p.ID.String(), powderParams(powder))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	a.Caller = p.ID
	if err := Dispatch(g, a); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if p.Hand.Contains(powder) || !g.Exile.Contains(powder) {
		t.Fatal("the Powder did not go to exile with the hand")
	}
	if len(p.Hand.Cards) != size || p.MulligansTaken != 0 || p.HandKept {
		t.Fatalf("hand %d (want %d), mulligans %d, kept %v", len(p.Hand.Cards), size, p.MulligansTaken, p.HandKept)
	}
	if MintsNoUndo(g, TypeMulliganExileHand) {
		t.Error("the Powder is a play and mints an undo entry, like a mulligan")
	}
}

func TestDispatchMulliganExileHandRejectsCrossSeatAndBadParams(t *testing.T) {
	g, p, powder := powderGame(t)
	other := g.Seats[(p.Seat+1)%len(g.Seats)]
	a, _ := Decode(string(TypeMulliganExileHand), p.ID.String(), powderParams(powder))
	a.Caller = other.ID
	if err := Dispatch(g, a); !errors.Is(err, ErrPlayerCallerMismatch) {
		t.Errorf("cross-seat: got %v, want ErrPlayerCallerMismatch", err)
	}
	a, _ = Decode(string(TypeMulliganExileHand), p.ID.String(), nil)
	a.Caller = p.ID
	if err := Dispatch(g, a); !errors.Is(err, ErrMissingParams) {
		t.Errorf("no params: got %v, want ErrMissingParams", err)
	}
	a, _ = Decode(string(TypeMulliganExileHand), p.ID.String(), powderParams(p.Hand.Cards[0].InstanceID))
	a.Caller = p.ID
	if err := Dispatch(g, a); !errors.Is(err, game.ErrNoMulliganExileCard) {
		t.Errorf("a card without the clause: got %v, want game.ErrNoMulliganExileCard", err)
	}
	if !p.Hand.Contains(powder) {
		t.Fatal("a refused action moved the hand")
	}
}
