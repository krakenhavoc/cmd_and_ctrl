package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// terminus_sweep_test.go — #8396 (bot151, seed 1511004 round 14). With
// no purpose Terminus was a flat +2.40 cast, and the bot put 18 of its
// own creatures on the bottom against 4. It now declares the exile sweep
// of every creature that #8148 gave Terminus, End of the Line, so the
// cast is priced by the boards.
func terminus(id string) protocol.CardView {
	return sorcery(id, 0, "Terminus", "{4}{W}{W}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "exile"}})
}

func TestTerminusIsPricedByTheBoards(t *testing.T) {
	id := cardID(1)
	lands := manaLands(6, 0, 100)
	const cast = "Cast Terminus"

	mine := append(append([]protocol.CardView{}, lands...), bigArmy(0, 5, 200)...)
	mine = append(mine, creature(cardID(300), 1, "Bear", 2, 2))
	v, moves := wipeInput(t, terminus(id), mine, castMove(t, 0, id, cast))
	in := input(0, v, moves...)
	if got := rankValue(t, heuristic.New(), in, cast); got >= 0 {
		t.Errorf("Terminus onto the bot's own five 4/4s priced %.3f, want below zero", got)
	}
	if d, _ := heuristic.New().Decide(context.Background(), in); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("the heuristic tucked its own board: %+v", d)
	}

	theirs := append(append([]protocol.CardView{}, lands...), bigArmy(1, 3, 200)...)
	theirs = append(theirs, bigArmy(2, 3, 300)...)
	theirs = append(theirs, creature(cardID(400), 0, "Bear", 2, 2))
	v, moves = wipeInput(t, terminus(id), theirs, castMove(t, 0, id, cast))
	in = input(0, v, moves...)
	if d, _ := heuristic.New().Decide(context.Background(), in); in.Moves[d.Index].Label != cast {
		t.Errorf("the heuristic kept Terminus against six opposing 4/4s: %+v", d)
	}
}
