package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const oracleNoRegretsEgret = "9ee38cb1-6a7f-42b7-814b-3c633f6762ac"

// S9-13: the deciding seat holding No-Regrets Egret is offered a further
// mulligan-window move, the engine takes it through the action layer, and
// the move is gone once the look would show nothing new.
func TestMulliganRevealLookIsOfferedToTheDecidingSeatWithAnEgret(t *testing.T) {
	g := newTableMulligans(t)
	decider := g.Seats[g.MulliganDecider()]
	other := g.Seats[(decider.Seat+1)%len(g.Seats)]
	egret := game.Card{Name: "No-Regrets Egret", TypeLine: "Creature — Bird Scout", ManaCost: "{1}{U}", OracleID: oracleNoRegretsEgret}
	id := handCard(decider, egret)
	handCard(other, egret)

	if moves := legal.EnumerateFor(g, other.ID); len(moves) != 0 {
		t.Fatalf("seat %d is not deciding but is offered %v", other.Seat, labels(moves))
	}
	moves := legal.EnumerateFor(g, decider.ID)
	m, ok := moveOfType(moves, legal.TypeMulliganRevealLook)
	if !ok {
		t.Fatalf("no %s move: %v", legal.TypeMulliganRevealLook, labels(moves))
	}
	var p struct {
		CardID string `json:"card_id"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil || p.CardID != id.String() || m.Source != id {
		t.Fatalf("params %s source %v: want card_id %v (%v)", m.Params, m.Source, id, err)
	}
	if err := actions.Dispatch(g, actions.Action{
		Type: actions.Type(m.Type), Player: m.Player, Caller: decider.ID, Params: m.Params,
	}); err != nil {
		t.Fatalf("dispatching the look: %v", err)
	}
	if g.MulliganDecider() != decider.Seat || decider.MulligansTaken != 0 {
		t.Fatalf("decider %d mulligans %d, want seat %d to decide again", g.MulliganDecider(), decider.MulligansTaken, decider.Seat)
	}
	moves = legal.EnumerateFor(g, decider.ID)
	if _, ok := moveOfType(moves, legal.TypeMulliganRevealLook); ok {
		t.Fatalf("offered again with nothing new to see: %v", labels(moves))
	}
	if err := actions.Dispatch(g, actions.Action{
		Type: actions.Type(m.Type), Player: m.Player, Caller: decider.ID, Params: m.Params,
	}); err == nil {
		t.Fatal("a second look with nothing new to see was accepted")
	}
}
