package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const oracleSerumPowder = "4e734493-9cb8-4409-8a30-cc15d519a27e"

func moveOfType(moves []legal.Move, typ string) (legal.Move, bool) {
	for _, m := range moves {
		if m.Type == typ {
			return m, true
		}
	}
	return legal.Move{}, false
}

// #6126: the deciding seat holding Serum Powder is offered a third
// mulligan-window move, the engine takes it, and the same seat decides
// again on a new hand with nothing counted.
func TestMulliganExileHandIsOfferedToTheDecidingSeatWithAPowder(t *testing.T) {
	g := newTableMulligans(t)
	decider := g.Seats[g.MulliganDecider()]
	other := g.Seats[(decider.Seat+1)%len(g.Seats)]
	powder := handCard(decider, game.Card{Name: "Serum Powder", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleSerumPowder})
	handCard(other, game.Card{Name: "Serum Powder", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleSerumPowder})

	if moves := legal.EnumerateFor(g, other.ID); len(moves) != 0 {
		t.Fatalf("seat %d is not deciding but is offered %v", other.Seat, labels(moves))
	}
	moves := legal.EnumerateFor(g, decider.ID)
	if n := countKind(moves, legal.KindMulligan); n != 3 {
		t.Fatalf("want keep, mulligan and the Powder, got %v", labels(moves))
	}
	m, ok := moveOfType(moves, legal.TypeMulliganExileHand)
	if !ok {
		t.Fatalf("no %s move: %v", legal.TypeMulliganExileHand, labels(moves))
	}
	if m.Source != powder || m.Player != decider.ID {
		t.Fatalf("move source %v player %v, want the Powder %v and seat %v", m.Source, m.Player, powder, decider.ID)
	}
	var p struct {
		CardID string `json:"card_id"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil || p.CardID != powder.String() {
		t.Fatalf("params %s: want card_id %v (%v)", m.Params, powder, err)
	}
	// Every move the enumerator offers, the engine accepts.
	dispatchAll(t, g, decider.ID, moves)

	size := len(decider.Hand.Cards)
	if err := actions.Dispatch(g, actions.Action{
		Type: actions.Type(m.Type), Player: m.Player, Caller: decider.ID, Params: m.Params,
	}); err != nil {
		t.Fatalf("dispatching the Powder: %v", err)
	}
	if decider.Hand.Contains(powder) || !g.Exile.Contains(powder) {
		t.Fatal("the Powder should have gone to exile with the hand")
	}
	if len(decider.Hand.Cards) != size || decider.MulligansTaken != 0 {
		t.Fatalf("hand %d (want %d), mulligans taken %d (want 0)", len(decider.Hand.Cards), size, decider.MulligansTaken)
	}
	if g.MulliganDecider() != decider.Seat {
		t.Fatalf("decider is seat %d, want %d to decide again", g.MulliganDecider(), decider.Seat)
	}
	moves = legal.EnumerateFor(g, decider.ID)
	if _, ok := moveOfType(moves, legal.TypeMulliganExileHand); ok {
		t.Fatalf("Powder offered again after it left the hand: %v", labels(moves))
	}
	if countKind(moves, legal.KindMulligan) != 2 {
		t.Fatalf("want keep and mulligan again, got %v", labels(moves))
	}
}

// The action refuses a seat that is not deciding, a card that is not a
// Powder in the caller's hand, and a payload with no card.
func TestDispatchMulliganExileHandRefusals(t *testing.T) {
	g := newTableMulligans(t)
	decider := g.Seats[g.MulliganDecider()]
	other := g.Seats[(decider.Seat+1)%len(g.Seats)]
	theirs := handCard(other, game.Card{Name: "Serum Powder", TypeLine: "Artifact", OracleID: oracleSerumPowder})
	params := func(id uuid.UUID) json.RawMessage {
		b, _ := json.Marshal(map[string]string{"card_id": id.String()})
		return b
	}
	cases := []struct {
		name   string
		player uuid.UUID
		card   uuid.UUID
	}{
		{"out of turn", other.ID, theirs},
		{"another seat's Powder", decider.ID, theirs},
		{"a card without the clause", decider.ID, decider.Hand.Cards[0].InstanceID},
	}
	for _, c := range cases {
		err := actions.Dispatch(g.Clone(), actions.Action{
			Type: actions.TypeMulliganExileHand, Player: c.player, Caller: c.player, Params: params(c.card),
		})
		if err == nil {
			t.Errorf("%s: accepted", c.name)
		}
	}
	if err := actions.Dispatch(g.Clone(), actions.Action{
		Type: actions.TypeMulliganExileHand, Player: decider.ID, Caller: decider.ID,
	}); err == nil {
		t.Error("no params: accepted")
	}
}
