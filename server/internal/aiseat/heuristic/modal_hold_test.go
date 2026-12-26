package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// modal_hold_test.go pins Config.HoldModalInstants (#7718,
// modal_hold.go): a modal instant whose chosen modes only hit players
// waits in the bot's own main phase.

// myCommand is a Command: 2 damage to any target, a discard, or destroy
// target artifact; choose two.
func myCommand(id string) protocol.CardView {
	c := spell(id, 0, "Test Command", "{1}{B}{R}")
	c.Modes = &protocol.ModeSpecView{Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Test Command deals 2 damage to any target.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Damage: 2}}}},
		{Label: "Target player discards a card.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Discards: 1}}}},
		{Label: "Destroy target artifact."},
	}}
	return c
}

const (
	commandFace  = "Command: 2 to the face and a discard"
	commandKills = "Command: 2 to the Bear and a discard"
)

func commandWindow(t *testing.T) aiseat.Input {
	t.Helper()
	id := cardID(20)
	bear := creature(cardID(30), 1, "Bear", 2, 2)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myCommand(id))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(3, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	face := modalCast(t, id, commandFace, []int{0, 1}, 1, 1)
	kills := castMove(t, 0, id, commandKills)
	kills.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": []int{0, 1},
		"targets": []map[string]any{{"kind": "card", "id": bear.InstanceID, "mode": 0}, {"kind": "player", "id": seatID(1).String(), "mode": 1}}})
	return input(0, v, passMove(0), face, kills)
}

func noModalHold() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldModalInstants = false
	// #8116: with the last opponent counted once, 2 to the face and a
	// discard are worth the card and no more, so the off path is shown
	// at the old heads-up weight.
	cfg.CountLastOpponentOnce = false
	return heuristic.NewWithConfig(cfg)
}

// Offered only at the face, the Command waits.
func TestModalInstantAtTheFaceWaits(t *testing.T) {
	in := commandWindow(t)
	in.Moves = []legal.Move{in.Moves[0], in.Moves[1]}
	if got := chose(t, in, decide(t, noModalHold(), in)); got != commandFace {
		t.Fatalf("with HoldModalInstants off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to hold the Command", got)
	}
}

// A pick at a creature is the better pair of modes, and is cast.
func TestModalInstantAtACreatureIsCast(t *testing.T) {
	in := commandWindow(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != commandKills {
		t.Errorf("the heuristic chose %q, want the Command at the Bear", got)
	}
}
