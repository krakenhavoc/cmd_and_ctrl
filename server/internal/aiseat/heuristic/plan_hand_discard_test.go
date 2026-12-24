package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7634: Config.PlanHandDiscardsLast moves the order of a plan only. With
// mana for Windfall or the Bears and not both, there is no plan to order,
// and every price is what it is with the switch off.
func TestHandDiscardOrderChangesNoPrice(t *testing.T) {
	windfall := spell(cardID(1), 0, "Windfall", "{2}{U}")
	windfall.TypeLine = "Sorcery"
	windfall.Purpose = &protocol.PurposeView{DiscardsHand: true}
	bears := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	bears.ManaCost = "{1}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(windfall, bears)), newSeat(1)},
		withBattlefield(manaLands(3, 0, 100)...), withTurn(4, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, windfall.InstanceID, "Cast Windfall"), castMove(t, 0, bears.InstanceID, "Cast Grizzly Bears"))
	off := heuristic.DefaultConfig()
	off.PlanHandDiscardsLast = false
	for _, label := range []string{"Cast Windfall", "Cast Grizzly Bears"} {
		if a, b := rankValue(t, heuristic.New(), in, label), rankValue(t, heuristic.NewWithConfig(off), in, label); a != b {
			t.Errorf("%s is priced %.3f with the switch on and %.3f off", label, a, b)
		}
	}
	if a, b := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); a != b {
		t.Errorf("chose %q with the switch on and %q off, with mana for one cast", a, b)
	}
}
