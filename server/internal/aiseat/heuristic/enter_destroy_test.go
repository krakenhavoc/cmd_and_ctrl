package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_destroy_test.go pins Config.PriceEnterDestroys (#7716,
// enter_destroy.go): an enters trigger that destroys a target artifact or
// enchantment is priced with the best opposing pick.

const castLoran = "Cast Loran"

func loranWindow(t *testing.T, engineOwner int) aiseat.Input {
	t.Helper()
	id := cardID(20)
	loran := creature(id, 0, "Loran of the Third Path", 2, 1)
	loran.ManaCost = "{2}{W}"
	loran.Purpose = &protocol.PurposeView{EntersDestroys: "artifact,enchantment"}
	engine := protocol.CardView{InstanceID: cardID(30), Name: "Arcane Bombardment", TypeLine: "Enchantment", ManaCost: "{4}{R}{R}",
		Owner: seatID(engineOwner).String(), Controller: seatID(engineOwner).String(), KnownByYou: true}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(loran)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{engine}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castLoran))
}

func noEnterDestroys() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEnterDestroys = false
	return heuristic.NewWithConfig(cfg)
}

func TestEnterDestroyPricesTheOpposingEngine(t *testing.T) {
	in := loranWindow(t, 1)
	if on, off := rankValue(t, heuristic.New(), in, castLoran), rankValue(t, noEnterDestroys(), in, castLoran); on <= off {
		t.Errorf("Loran with an opposing enchantment is %.2f, %.2f with the switch off: want the removal added", on, off)
	}
}

// The bot's own enchantment is no pick.
func TestEnterDestroySparesItsOwn(t *testing.T) {
	in := loranWindow(t, 0)
	if on, off := rankValue(t, heuristic.New(), in, castLoran), rankValue(t, noEnterDestroys(), in, castLoran); !nearly(on, off) {
		t.Errorf("Loran with only its own enchantment is %.2f, want %.2f as before", on, off)
	}
}
