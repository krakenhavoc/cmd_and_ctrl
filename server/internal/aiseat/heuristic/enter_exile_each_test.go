package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_exile_each_test.go pins Config.PriceEnterExileEach (#7986,
// enter_exile_each.go): Grasp of Fate's enters trigger, one nonland
// permanent of each opponent exiled, is priced by each opponent's best
// pick.

const castGrasp = "Cast Grasp of Fate"

// graspWindow is a four-seat main phase with Grasp of Fate in hand and
// three lands. picks names the seats whose creatures are on the
// battlefield, one 4/4 each.
func graspWindow(t *testing.T, picks ...int) aiseat.Input {
	t.Helper()
	id := cardID(20)
	grasp := protocol.CardView{InstanceID: id, Name: "Grasp of Fate", TypeLine: "Enchantment", ManaCost: "{1}{W}{W}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{EntersExilesEachOpponent: true}}
	bf := manaLands(3, 0, 100)
	for i, s := range picks {
		bf = append(bf, creature(cardID(30+i), s, "Opposing Bear", 4, 4))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(grasp)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...),
		withTurn(5, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castGrasp))
}

func noEnterExileEach() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEnterExileEach = false
	return heuristic.NewWithConfig(cfg)
}

func TestEnterExileEachPricesEachOpponentsPick(t *testing.T) {
	in := graspWindow(t, 1)
	on, off := rankValue(t, heuristic.New(), in, castGrasp), rankValue(t, noEnterExileEach(), in, castGrasp)
	if on <= off+1 {
		t.Errorf("Grasp of Fate with an opposing 4/4 is %.2f, %.2f with the switch off: want the exile added", on, off)
	}
	if two := rankValue(t, heuristic.New(), graspWindow(t, 1, 2), castGrasp); two <= on+1 {
		t.Errorf("Grasp of Fate with a 4/4 at each of two opponents is %.2f, one is %.2f: want both picks", two, on)
	}
}

// A pick at every opponent adds a third removal.
func TestEnterExileEachCountsEveryOpponent(t *testing.T) {
	two := rankValue(t, heuristic.New(), graspWindow(t, 1, 2), castGrasp)
	if three := rankValue(t, heuristic.New(), graspWindow(t, 1, 2, 3), castGrasp); three <= two+1 {
		t.Errorf("Grasp of Fate with a 4/4 at each of three opponents is %.2f, two is %.2f: want the third pick", three, two)
	}
}

// The bot's own creatures are no pick.
func TestEnterExileEachSparesItsOwn(t *testing.T) {
	in := graspWindow(t, 0)
	if on, off := rankValue(t, heuristic.New(), in, castGrasp), rankValue(t, noEnterExileEach(), in, castGrasp); !nearly(on, off) {
		t.Errorf("Grasp of Fate with only its own creature is %.2f, want %.2f as before", on, off)
	}
}
