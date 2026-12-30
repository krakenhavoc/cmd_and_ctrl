package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sink_before_x_test.go is data114's Config.SinkBeforeXSpell: a mana sink
// worth more than an X spell goes before the X spell spends its mana.

func noSinkBeforeX() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SinkBeforeXSpell = false
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	cfg.KillSinkFirst = false
	return heuristic.NewWithConfig(cfg)
}

// stonecoil is Stonecoil Serpent, {X}: an X/X artifact creature.
func stonecoil(id string) protocol.CardView {
	c := creature(id, 0, "Stonecoil Serpent", 0, 0)
	c.ManaCost = "{X}"
	c.TypeLine = "Artifact Creature — Snake"
	c.Abilities = []string{"reach", "trample"}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Enters with +1/+1 counters, based on how it was cast."}}
	c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	return c
}

func castXPermanentMove(t *testing.T, id, label string, x int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: label, Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}),
		Cost:   &legal.MoveCost{Mana: fmt.Sprintf("{%d}", x)},
	}
}

const billDouble = "Bristly Bill, Spine Sower: {3}{G}{G}: Double the number of +1/+1 counters on each creature you control."

// sinkBeforeXBoard is seed 11401000's turn 10 made small: seven Forests,
// Bristly Bill with four counters and a Hydra with four, Stonecoil
// Serpent in hand, the bot's main phase with an empty stack.
func sinkBeforeXBoard(t *testing.T, lands, x int) (protocol.GameView, []legal.Move) {
	t.Helper()
	hydra := creature(cardID(2), 0, "Hydra", 4, 4)
	hydra.Counters = map[string]int{"+1/+1": 4}
	board := append(forests(lands, 40), bristlyBill(cardID(1), 4), hydra)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(stonecoil(cardID(5)))), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castXPermanentMove(t, cardID(5), "Cast Stonecoil Serpent", x),
		activateMove(t, 0, cardID(1), billDouble, nil)}
	return v, moves
}

func TestSinkGoesBeforeAnXSpellThatSpendsItsMana(t *testing.T) {
	v, moves := sinkBeforeXBoard(t, 7, 7)
	xVal := valueOf(t, heuristic.New(), v, 1, moves...)
	sinkVal := valueOf(t, heuristic.New(), v, 2, moves...)
	if sinkVal <= xVal || xVal <= 0 {
		t.Fatalf("premise: the doubling scored %.2f, Stonecoil for X=7 %.2f: want the doubling higher and the cast above passing", sinkVal, xVal)
	}
	if got := chosen(t, heuristic.New(), v, moves...); got != billDouble {
		t.Errorf("with the switch the bot chose %q, want the doubling before the X spell", got)
	}
	// Off, sink-last takes the X spell, which spends all seven Forests.
	if got := chosen(t, noSinkBeforeX(), v, moves...); got != "Cast Stonecoil Serpent" {
		t.Errorf("without the switch the bot chose %q, want the X spell (the logged play)", got)
	}
}

func TestSinkStaysLastWhenTheXSpellLeavesItsMana(t *testing.T) {
	// Twelve Forests: X=7 leaves five, the doubling's cost, so the X
	// spell goes first as before.
	v, moves := sinkBeforeXBoard(t, 12, 7)
	if got, want := chosen(t, heuristic.New(), v, moves...), chosen(t, noSinkBeforeX(), v, moves...); got != want {
		t.Errorf("with five Forests to spare the switch chose %q, without it %q: want the same", got, want)
	}
}

func TestSinkStaysLastBeforeACastWithNoX(t *testing.T) {
	// A fixed-cost cast leaves its change for the sink: SinkBeforeXSpell
	// leaves SinkManaLast's order alone, whatever the sink is worth. The
	// Wurm spends all seven Forests, so #10204 (sink_over_line.go, under
	// KillSinkFirst) takes the doubling first (sink_over_line_test.go);
	// both sides here have it off.
	hydra := creature(cardID(2), 0, "Hydra", 4, 4)
	hydra.Counters = map[string]int{"+1/+1": 4}
	wurm := creature(cardID(5), 0, "Wurm", 6, 6)
	wurm.ManaCost = "{5}{G}{G}"
	board := append(forests(7, 40), bristlyBill(cardID(1), 4), hydra)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wurm)), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Wurm"), activateMove(t, 0, cardID(1), billDouble, nil)}
	on := heuristic.DefaultConfig()
	on.KillSinkFirst = false
	if got, want := chosen(t, heuristic.NewWithConfig(on), v, moves...), chosen(t, noSinkBeforeX(), v, moves...); got != want {
		t.Errorf("before a cast with no X the switch chose %q, without it %q: want the same", got, want)
	}
}
