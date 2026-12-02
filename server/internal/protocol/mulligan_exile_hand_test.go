package protocol

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const oracleSerumPowder = "4e734493-9cb8-4409-8a30-cc15d519a27e"

// #6126: Serum Powder's mulligan-window answer reaches the client the
// way every move does, in the deciding seat's own legal_moves, with the
// Powder as its source and {card_id} as the wire params. The seat that
// holds a Powder but is not deciding is offered nothing.
func TestMulliganExileHandReachesOnlyTheDecidingSeat(t *testing.T) {
	g := game.NewGame()
	for i := range 2 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat %d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 7))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	decider := g.Seats[g.MulliganDecider()]
	other := g.Seats[(decider.Seat+1)%2]
	powder := game.Card{Name: "Serum Powder", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleSerumPowder}
	mine := put(decider.Hand, decider, powder)
	put(other.Hand, other, powder)

	v := ViewOfGameFor(g, decider.ID.String())
	var found *LegalMoveView
	for i := range v.LegalMoves {
		if v.LegalMoves[i].Type == legal.TypeMulliganExileHand {
			found = &v.LegalMoves[i]
		}
	}
	if found == nil {
		t.Fatalf("deciding seat's legal_moves have no %s: %v", legal.TypeMulliganExileHand, labelsOf(v.LegalMoves))
	}
	if found.Kind != legal.KindMulligan || found.Source != mine {
		t.Fatalf("move kind %q source %v, want mulligan and the Powder %v", found.Kind, found.Source, mine)
	}
	var p struct {
		CardID string `json:"card_id"`
	}
	if err := json.Unmarshal(found.Params, &p); err != nil || p.CardID != mine.String() {
		t.Fatalf("params %s, want card_id %v (%v)", found.Params, mine, err)
	}

	for _, m := range ViewOfGameFor(g, other.ID.String()).LegalMoves {
		if m.Type == legal.TypeMulliganExileHand {
			t.Fatalf("seat %d is not deciding but was offered %q", other.Seat, m.Label)
		}
	}
}
