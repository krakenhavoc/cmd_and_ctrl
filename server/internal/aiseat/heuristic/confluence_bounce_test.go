package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6610: Mystic Confluence returning the bot's own Sun Titan three
// times, outside any kill line. The bounce mode declared nothing, so
// the cast was the mode proxy (3.00) and beat drawing three (2.40),
// with or without the bot's own spell on the stack. Declared as an
// answer to a creature (as Unsummon is), a pick of the bot's own
// creature is priced as the loss it is.
func TestConfluenceDoesNotBounceTheBotsOwnCreature(t *testing.T) {
	titan := creature(cardID(1), 0, "Sun Titan", 6, 6)
	titan.ManaCost = "{4}{W}{W}"
	id := cardID(9)
	c := spell(id, 0, "Mystic Confluence", "{3}{U}{U}")
	c.TypeLine = "Instant"
	c.Modes = &protocol.ModeSpecView{Min: 3, Max: 3, Repeatable: true, Options: []protocol.ModeOptionView{
		{Label: "Counter target spell unless its controller pays {3}."},
		{Label: "Return target creature to its owner's hand.", Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}},
		{Label: "Draw a card.", Purpose: &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}},
	}}
	for _, stack := range []bool{false, true} {
		opts := []viewOpt{withBattlefield(append([]protocol.CardView{titan}, manaLands(5, 0, 100)...)...), withTurn(5, 0, "precombat_main")}
		if stack {
			opts = append(opts, withStack(spell(cardID(8), 0, "Exsanguinate", "{X}{B}{B}")))
		}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2)}, opts...)
		cast := func(label string, modes []int, picks ...string) legal.Move {
			m := castMove(t, 0, id, label)
			targets := make([]map[string]any, 0, len(picks))
			for i, p := range picks {
				targets = append(targets, map[string]any{"kind": "card", "id": p, "mode": i})
			}
			m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": targets})
			return m
		}
		in := input(0, v, passMove(0),
			cast("Return the Titan three times", []int{1, 1, 1}, titan.InstanceID, titan.InstanceID, titan.InstanceID),
			cast("Return the Titan and draw two", []int{1, 2, 2}, titan.InstanceID),
			cast("Draw three", []int{2, 2, 2}))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Return the Titan three times" || got == "Return the Titan and draw two" {
			t.Errorf("stack %v: the heuristic chose %q", stack, got)
		}
		if b, d := rankValue(t, heuristic.New(), in, "Return the Titan three times"), rankValue(t, heuristic.New(), in, "Draw three"); b >= 0 || b >= d {
			t.Errorf("stack %v: returning its own Titan priced %.2f, drawing three %.2f", stack, b, d)
		}
	}
}
